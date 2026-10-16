package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const questFactsSchema = `CREATE TABLE IF NOT EXISTS quest_fact_receipts (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 event_id TEXT NOT NULL,
 request_json TEXT NOT NULL,
 receipt_json TEXT NOT NULL,
 PRIMARY KEY(character_id,event_id))`

type QuestFactRequest struct {
	AccountID     string `json:"account_id"`
	CharacterID   string `json:"character_id"`
	EventID       string `json:"event_id"`
	Kind          string `json:"kind"`
	ItemKey       string `json:"item_key,omitempty"`
	BountyKey     string `json:"bounty_key,omitempty"`
	InstanceID    string `json:"instance_id,omitempty"`
	AwardEventID  string `json:"award_event_id,omitempty"`
	ActivityHash  uint32 `json:"activity_hash,omitempty"`
	ItemHash      uint32 `json:"item_hash,omitempty"`
	PriorStepHash uint32 `json:"prior_step_hash,omitempty"`
	SubclassHash  uint32 `json:"subclass_hash,omitempty"`
	VendorIndex   int    `json:"vendor_index,omitempty"`
	Event         int    `json:"event,omitempty"`
	Action        int    `json:"action,omitempty"`
	Sale          int    `json:"sale,omitempty"`
}

type questFactEvidence struct {
	identity, activityKind string
	activityHash, itemHash uint32
}

func validateQuestFactTx(ctx context.Context, tx *transaction, request QuestFactRequest) (questFactEvidence, error) {
	evidence := questFactEvidence{identity: request.Kind + "/" + request.EventID}
	switch request.Kind {
	case "bounty-claimed":
		var raw string
		if request.BountyKey == "" {
			return evidence, fmt.Errorf("bounty claim identity required")
		}
		if err := tx.QueryRowContext(ctx, `SELECT receipt_json FROM bounty_claims WHERE character_id=? AND runtime_key_hex=?`, request.CharacterID, request.BountyKey).Scan(&raw); err != nil {
			return evidence, err
		}
		var claim BountyClaim
		if err := json.Unmarshal([]byte(raw), &claim); err != nil {
			return evidence, err
		}
		if claim.CharacterID != request.CharacterID || claim.RuntimeKeyHex != request.BountyKey {
			return evidence, fmt.Errorf("bounty claim identity mismatch")
		}
		definition, known := investment.QuestByRawKind(claim.Definition.RawKind)
		if !known {
			return evidence, fmt.Errorf("bounty claim definition unavailable")
		}
		evidence.itemHash = definition.PublicHash
		evidence.identity = "bounty-claimed/" + request.BountyKey
	case "activity-completed":
		var raw string
		if request.InstanceID == "" || request.AwardEventID == "" {
			return evidence, fmt.Errorf("persisted activity completion award required")
		}
		if err := tx.QueryRowContext(ctx, `SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id=? AND character_id=?`, request.InstanceID, request.AwardEventID, request.CharacterID).Scan(&raw); err != nil {
			return evidence, err
		}
		var award ActivityAward
		if err := json.Unmarshal([]byte(raw), &award); err != nil {
			return evidence, err
		}
		if award.AccountID != request.AccountID || award.CharacterID != request.CharacterID || award.InstanceID != request.InstanceID || award.EventID != request.AwardEventID || award.CompletionCommandID == "" {
			return evidence, fmt.Errorf("activity completion award identity mismatch")
		}
		if err := tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, request.InstanceID).Scan(&raw); err != nil {
			return evidence, err
		}
		var snapshot game.Snapshot
		if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
			return evidence, err
		}
		participant, err := gameParticipantTx(ctx, tx, request.InstanceID, snapshot.Owner, request.AccountID, request.CharacterID, false)
		if err != nil {
			return evidence, err
		}
		if !participant || snapshot.State["completed"] != true {
			return evidence, fmt.Errorf("owned completed activity required")
		}
		evidence.activityKind = snapshot.Activity
		evidence.activityHash = snapshot.ActivityHash
		if award.ActivityHash != 0 && award.ActivityHash != snapshot.ActivityHash {
			return evidence, fmt.Errorf("activity award definition mismatch")
		}
		evidence.identity = fmt.Sprintf("activity-completed/%x", sha256.Sum256([]byte(request.InstanceID+"\x00"+request.AwardEventID)))
	case "vendor-visited":
		if request.VendorIndex < 0 || request.Event < 0 || request.Action < 0 || request.Sale < -1 {
			return evidence, fmt.Errorf("native vendor identity required")
		}
	case "patrol-completed":
		return evidence, fmt.Errorf("patrol completion source binding unavailable")
	default:
		return evidence, fmt.Errorf("unsupported quest delivery fact")
	}
	if request.ActivityHash != 0 && request.ActivityHash != evidence.activityHash || request.ItemHash != 0 && request.ItemHash != evidence.itemHash {
		return evidence, fmt.Errorf("quest fact contradicts persisted source")
	}
	return evidence, nil
}

func (s *Store) ApplyQuestFact(ctx context.Context, request QuestFactRequest) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		return s.applyQuestFactAttempt(ctx, request)
	})
}

func (s *Store) applyQuestFactAttempt(ctx context.Context, request QuestFactRequest) (QuestVendorActionResult, bool, error) {
	fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
	if request.AccountID == "" || request.CharacterID == "" || strings.TrimSpace(request.EventID) == "" || len(request.EventID) > 200 || s.accountID != "" && s.accountID != request.AccountID {
		return fail(fmt.Errorf("invalid quest fact identity"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	if _, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID); err != nil {
		return fail(err)
	}
	result, applied, err := s.applyQuestFactTx(ctx, tx, request, request.Kind == "vendor-visited")
	if err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return result, applied, nil
}

// evaluate is true only at the original trusted source transaction. An older
// persisted award lacking an owned-set decision can only acquire an empty one.
func (s *Store) applyQuestFactTx(ctx context.Context, tx *transaction, request QuestFactRequest, evaluate bool) (QuestVendorActionResult, bool, error) {
	fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
	// Canonical source identities do not depend on a delivery alias.
	if request.Kind == "bounty-claimed" {
		request.EventID = "bounty/" + request.BountyKey
	}
	if request.Kind == "activity-completed" {
		request.EventID = "activity/" + request.InstanceID + "/" + request.AwardEventID
	}
	evidence, err := validateQuestFactTx(ctx, tx, request)
	if err != nil {
		return fail(err)
	}
	encodedRequest, _ := json.Marshal(request)
	var previous, raw string
	err = tx.QueryRowContext(ctx, `SELECT request_json,receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, request.CharacterID, evidence.identity).Scan(&previous, &raw)
	if err == nil {
		if previous != string(encodedRequest) {
			return fail(fmt.Errorf("quest fact identity reused with different input"))
		}
		var result QuestVendorActionResult
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return fail(err)
		}
		return result, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	items, err := activeQuestItemsTx(ctx, tx, request.AccountID, request.CharacterID)
	if err != nil {
		return fail(err)
	}
	result := QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "credited"}
	if evaluate {
		if err := applyRelicActivityRewardTx(ctx, tx, request, evidence, &result); err != nil {
			return fail(err)
		}
		for _, item := range items {
			completed, err := completedOwnedQuestItemTx(ctx, tx, request.CharacterID, item)
			if err != nil {
				return fail(err)
			}
			if completed {
				continue
			}
			var changes []QuestObjectiveChange
			increment := request.Kind == "bounty-claimed"
			for _, binding := range investment.QuestObjectiveEventBindings() {
				if binding.RawKind != item.kind || binding.EventKind != request.Kind || binding.ActivityHash != 0 && binding.ActivityHash != evidence.activityHash || binding.ActivityKind != "" && binding.ActivityKind != evidence.activityKind || binding.ItemHash != 0 && binding.ItemHash != evidence.itemHash || request.Kind == "vendor-visited" && binding.VendorIndex != request.VendorIndex {
					continue
				}
				if request.Kind == "vendor-visited" {
					_, matched := matchingQuestVendorBinding(binding.VendorBindings, QuestVendorActionRequest{Vendor: request.VendorIndex, Event: request.Event, Action: request.Action, Sale: request.Sale})
					if !matched {
						continue
					}
				}
				definition, _ := investment.QuestByRawKind(item.kind)
				for _, objective := range definition.Objectives {
					if objective.Hash == binding.ObjectiveHash {
						value := objective.Target
						if increment {
							value = 1
						}
						changes = append(changes, QuestObjectiveChange{Hash: objective.Hash, Value: value})
					}
				}
			}
			if len(changes) == 0 {
				continue
			}
			// A delivered event cannot invent unknown counters on an old imported
			// instance. Retain an empty owned-set decision rather than replaying later.
			var baseline int
			baselineErr := tx.QueryRowContext(ctx, `SELECT 1 FROM quest_progress WHERE runtime_key_hex=?`, item.key).Scan(&baseline)
			if errors.Is(baselineErr, sql.ErrNoRows) {
				definition, _ := investment.QuestByRawKind(item.kind)
				if increment || len(changes) != len(definition.Objectives) {
					continue
				}
			} else if baselineErr != nil {
				return fail(baselineErr)
			}
			mode := "set"
			if increment {
				mode = "increment"
			}
			if _, _, err := s.applyQuestProgressTx(ctx, tx, QuestProgressMutation{CharacterID: request.CharacterID, RuntimeKeyHex: item.key, EventID: fmt.Sprintf("quest-fact/%x", sha256.Sum256([]byte(evidence.identity))), Mode: mode, Objectives: changes}); err != nil {
				return fail(err)
			}
			if err := appendQuestClaimByKeyTx(ctx, tx, request.CharacterID, item.key, &result); err != nil {
				return fail(err)
			}
		}
	}
	encoded, _ := json.Marshal(result)
	if _, err := tx.ExecContext(ctx, `INSERT INTO quest_fact_receipts(character_id,event_id,request_json,receipt_json) VALUES(?,?,?,?)`, request.CharacterID, evidence.identity, string(encodedRequest), string(encoded)); err != nil {
		return fail(err)
	}
	// An empty decision is still committed and must survive a later acquisition.
	return result, true, nil
}

type questActiveItem struct {
	key        string
	kind       uint16
	publicHash uint32
}

// Reconnecting or receiving a new unrelated fact must not revive a stale
// runtime item for an authoritatively completed parent. Still diagnose changed
// definitions/versions rather than silently reinterpreting imported counters.
func completedOwnedQuestItemTx(ctx context.Context, tx *transaction, cid string, item questActiveItem) (bool, error) {
	definition, known := investment.APIItemByRawKind(item.kind)
	if !known || definition.QuestlineHash == 0 {
		return false, nil
	}
	completed, err := questCompletedTx(ctx, tx, cid, definition.QuestlineHash)
	if err != nil || !completed {
		return completed, err
	}
	current, known := investment.QuestByRawKind(item.kind)
	if !known || item.publicHash != 0 && item.publicHash != current.PublicHash {
		return false, fmt.Errorf("completed owned quest source definition mismatch")
	}
	progress, err := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE runtime_key_hex=?`, item.key))
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if !reflect.DeepEqual(progress.Definition, current) {
		return false, fmt.Errorf("stored quest definition changed; explicit migration required")
	}
	transition, supported := investment.QuestStepTransitionByKind(item.kind)
	if err := validateQuestProgressPolicyTx(ctx, tx, cid, item.key, progress, transition, supported); err != nil {
		return false, err
	}
	return true, nil
}

func activeQuestItemsTx(ctx context.Context, tx *transaction, account, cid string) ([]questActiveItem, error) {
	items, err := allActiveQuestItemsTx(ctx, tx, account, cid)
	if err != nil {
		return nil, err
	}
	return unambiguousQuestItems(items), nil
}

func allActiveQuestItemsTx(ctx context.Context, tx *transaction, account, cid string) ([]questActiveItem, error) {
	rows, err := tx.QueryContext(ctx, `SELECT i.runtime_key_hex,i.raw_bap_kind,i.public_hash FROM items i JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind WHERE i.owner_account_id=? AND i.character_id=? AND i.bucket='quest' ORDER BY r.slot`, account, cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []questActiveItem
	for rows.Next() {
		var item questActiveItem
		if err := rows.Scan(&item.key, &item.kind, &item.publicHash); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func appendQuestClaimByKeyTx(ctx context.Context, tx *transaction, cid, key string, result *QuestVendorActionResult) error {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND runtime_key_hex=?`, cid, key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var claim QuestRewardClaim
	if err := json.Unmarshal([]byte(raw), &claim); err != nil {
		return err
	}
	result.appendClaim(claim)
	return nil
}

func questEquipmentConditionTx(ctx context.Context, tx *transaction, account, cid string, binding investment.QuestObjectiveEventBinding) (bool, error) {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, cid, binding.PriorStepHash).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var claim QuestRewardClaim
	if err := json.Unmarshal([]byte(raw), &claim); err != nil {
		return false, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT i.runtime_key_hex,i.public_hash FROM character_equipment e JOIN items i ON i.id=e.item_id AND i.character_id=e.character_id JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind WHERE e.character_id=? AND i.owner_account_id=? AND i.container='equipped'`, cid, account)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	satisfied := false
	for rows.Next() {
		var key string
		var hash uint32
		if err := rows.Scan(&key, &hash); err != nil {
			return false, err
		}
		if slices.Contains(claim.GrantedItems, key) && (binding.ItemHash == 0 || binding.ItemHash == hash) && (binding.SubclassHash == 0 || binding.SubclassHash == hash) {
			satisfied = true
		}
	}
	return satisfied, rows.Err()
}

// ReconcileQuestConditions evaluates current persistent facts. A high-level
// character need not earn another level after acquiring a level-gated step.
func (s *Store) ReconcileQuestConditions(ctx context.Context, account, cid string) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
		if s.accountID != "" && s.accountID != account {
			return fail(fmt.Errorf("quest account ownership mismatch"))
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fail(err)
		}
		defer tx.Rollback()
		result, applied, err := s.reconcileQuestConditionsTx(ctx, tx, account, cid)
		if err != nil {
			return fail(err)
		}
		if err := tx.Commit(); err != nil {
			return fail(err)
		}
		return result, applied, nil
	})
}

func (s *Store) reconcileQuestConditionsTx(ctx context.Context, tx *transaction, account, cid string) (QuestVendorActionResult, bool, error) {
	fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
	_, err := lockQuestCharacterTx(ctx, tx, account, cid)
	if err != nil {
		return fail(err)
	}
	result := QuestVendorActionResult{CharacterID: cid, Outcome: "credited"}
	applied, err := reconcileRelicUnlocksTx(ctx, tx, account, cid, time.Now().UTC())
	if err != nil {
		return fail(err)
	}
	result.NativeValuesUpdated = applied
	for pass := 0; pass < 256; pass++ {
		acquisitions, acquired, err := reconcileQuestAcquisitionsTx(ctx, tx, account, cid)
		if err != nil {
			return fail(err)
		}
		mergeQuestChanges(&result, acquisitions)
		applied = applied || acquired
		// Acquisitions may update scoped prerequisites used in this pass.
		character, err := questCharacterTx(ctx, tx, account, cid, false)
		if err != nil {
			return fail(err)
		}
		items, err := activeQuestItemsTx(ctx, tx, account, cid)
		if err != nil {
			return fail(err)
		}
		changed := acquired
		for _, item := range items {
			completed, err := completedOwnedQuestItemTx(ctx, tx, cid, item)
			if err != nil {
				return fail(err)
			}
			if completed {
				continue
			}
			var changes []QuestObjectiveChange
			for _, binding := range investment.QuestObjectiveEventBindings() {
				if binding.RawKind != item.kind {
					continue
				}
				satisfied := false
				switch binding.EventKind {
				case "character-level":
					rank, known, rankErr := questProgressionRankTx(ctx, tx, cid, character, investment.ProgressionCharacterLevel)
					if rankErr != nil {
						return fail(rankErr)
					}
					satisfied = known && rank >= int(binding.Threshold)
				case "item-equipped":
					satisfied, err = questEquipmentConditionTx(ctx, tx, account, cid, binding)
					if err != nil {
						return fail(err)
					}
				default:
					continue
				}
				if satisfied {
					definition, _ := investment.QuestByRawKind(item.kind)
					for _, objective := range definition.Objectives {
						if objective.Hash == binding.ObjectiveHash {
							changes = append(changes, QuestObjectiveChange{Hash: objective.Hash, Value: objective.Target})
						}
					}
				}
			}
			if len(changes) == 0 {
				continue
			}
			_, updated, err := s.applyQuestProgressTx(ctx, tx, QuestProgressMutation{CharacterID: cid, RuntimeKeyHex: item.key, EventID: conditionQuestEventID(changes), Mode: "set", Objectives: changes})
			if err != nil {
				return fail(err)
			}
			if updated {
				changed = true
				applied = true
				if err := appendQuestClaimByKeyTx(ctx, tx, cid, item.key, &result); err != nil {
					return fail(err)
				}
			}
		}
		if !changed {
			return result, applied, nil
		}
	}
	return fail(fmt.Errorf("quest condition transition limit exceeded"))
}

func conditionQuestEventID(changes []QuestObjectiveChange) string {
	encoded, _ := json.Marshal(changes)
	return fmt.Sprintf("quest-current-conditions/%x", sha256.Sum256(encoded))
}
