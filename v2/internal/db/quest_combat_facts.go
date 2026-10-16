package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// QuestCombatEvidence is attached only by the authenticated native personal
// kill adapter, after its existing scene, owner and incident admission guards.
type QuestCombatEvidence struct {
	Destination     string `json:"destination"`
	CombatantHash   uint32 `json:"combatant_hash"`
	PayloadSHA256   string `json:"payload_sha256"`
	SourceSerial    int32  `json:"source_serial,omitempty"`
	SourceCharacter uint64 `json:"source_character,omitempty"`
	LifetimeID      string `json:"lifetime_id,omitempty"`
}

type QuestCombatFactRequest struct {
	AccountID       string `json:"account_id"`
	CharacterID     string `json:"character_id"`
	InstanceID      string `json:"instance_id"`
	Destination     string `json:"destination"`
	EventID         string `json:"event_id"`
	CombatantHash   uint32 `json:"combatant_hash"`
	PayloadSHA256   string `json:"payload_sha256"`
	SourceSerial    int32  `json:"source_serial,omitempty"`
	SourceCharacter uint64 `json:"source_character,omitempty"`
	LifetimeID      string `json:"lifetime_id,omitempty"`
}

func questCombatRequestFromEvent(instanceID string, state, event []byte) (*QuestCombatFactRequest, error) {
	var source struct {
		ID   string                     `json:"event_id"`
		Type string                     `json:"type"`
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(event, &source); err != nil {
		return nil, err
	}
	raw, present := source.Data["quest_combat_fact"]
	if !present {
		return nil, nil
	}
	var kind string
	var evidence QuestCombatEvidence
	if err := json.Unmarshal(source.Data["kind"], &kind); err != nil {
		return nil, err
	}
	if source.Type != "combat.report" || kind != "kill" {
		return nil, fmt.Errorf("quest combat evidence requires a personal kill report")
	}
	if err := json.Unmarshal(raw, &evidence); err != nil {
		return nil, err
	}
	var snapshot game.Snapshot
	if err := json.Unmarshal(state, &snapshot); err != nil {
		return nil, err
	}
	participant := snapshot.Owner
	if raw := source.Data["participant"]; len(raw) != 0 {
		if err := json.Unmarshal(raw, &participant); err != nil {
			return nil, err
		}
	}
	owner := strings.Split(participant, "/")
	if snapshot.ID != instanceID || len(owner) != 2 {
		return nil, fmt.Errorf("quest combat source owner mismatch")
	}
	return &QuestCombatFactRequest{AccountID: owner[0], CharacterID: owner[1], InstanceID: instanceID, EventID: source.ID, Destination: evidence.Destination, CombatantHash: evidence.CombatantHash, PayloadSHA256: evidence.PayloadSHA256, SourceSerial: evidence.SourceSerial, SourceCharacter: evidence.SourceCharacter, LifetimeID: evidence.LifetimeID}, nil
}

func questCombatInstanceTx(ctx context.Context, tx *transaction, request QuestCombatFactRequest) (game.Snapshot, error) {
	var snapshot game.Snapshot
	digest, err := hex.DecodeString(request.PayloadSHA256)
	if request.AccountID == "" || request.CharacterID == "" || request.InstanceID == "" || strings.TrimSpace(request.EventID) == "" || len(request.EventID) > 256 || request.Destination == "" || request.CombatantHash == 0 || err != nil || len(digest) != sha256.Size || request.PayloadSHA256 != strings.ToLower(request.PayloadSHA256) {
		return snapshot, fmt.Errorf("invalid quest combat source identity")
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, request.InstanceID).Scan(&raw); err != nil {
		return snapshot, err
	}
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return snapshot, err
	}
	participant, err := gameParticipantTx(ctx, tx, request.InstanceID, snapshot.Owner, request.AccountID, request.CharacterID, true)
	if err != nil {
		return snapshot, err
	}
	if snapshot.ID != request.InstanceID || !participant || snapshot.Activity == "" {
		return snapshot, fmt.Errorf("quest combat requires its exact owned activity")
	}
	if request.SourceCharacter != 0 || request.LifetimeID != "" || request.SourceSerial != 0 {
		if request.SourceCharacter == 0 || strings.TrimSpace(request.LifetimeID) == "" || len(request.LifetimeID) > 200 {
			return snapshot, fmt.Errorf("incomplete native loot source lifetime")
		}
		var key string
		if err := tx.QueryRowContext(ctx, `SELECT runtime_key_hex FROM characters WHERE id=? AND account_id=?`, request.CharacterID, request.AccountID).Scan(&key); err != nil || key != fmt.Sprintf("%016x", request.SourceCharacter) {
			return snapshot, fmt.Errorf("native loot source character identity mismatch")
		}
	}
	return snapshot, nil
}

func applyQuestCombatFactTx(ctx context.Context, tx *transaction, request QuestCombatFactRequest, evaluate bool) (QuestVendorActionResult, bool, error) {
	fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
	character, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID)
	if err != nil {
		return fail(err)
	}
	snapshot, err := questCombatInstanceTx(ctx, tx, request)
	if err != nil {
		return fail(err)
	}
	identity := questCombatEventIdentity(request)
	encodedRequest, _ := json.Marshal(request)
	var previous, raw string
	err = tx.QueryRowContext(ctx, `SELECT request_json,receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, request.CharacterID, identity).Scan(&previous, &raw)
	if err == nil {
		if previous != string(encodedRequest) {
			return fail(fmt.Errorf("quest combat source identity reused with different input"))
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
	result := QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "acquired"}
	// The attached and ambient streams can both report one native kill under
	// different event identities. Like the Dvalin drop, decide each native
	// occurrence once: an alias is frozen as an empty decision.
	occurrence := questCombatOccurrenceIdentity(request)
	recordOccurrence := false
	if occurrence != "" {
		err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, request.CharacterID, occurrence).Scan(&raw)
		switch {
		case err == nil:
			evaluate = false
		case errors.Is(err, sql.ErrNoRows):
			recordOccurrence = true
		default:
			return fail(err)
		}
	}
	if evaluate {
		if err := applyDvalinDropTx(ctx, tx, request, character, &result); err != nil {
			return fail(err)
		}
		owned, err := activeQuestItemsTx(ctx, tx, request.AccountID, request.CharacterID)
		if err != nil {
			return fail(err)
		}
		parents := map[uint32]bool{}
		for _, policy := range investment.QuestAcquisitions() {
			matched := false
			for _, binding := range policy.CombatBindings {
				if binding.Destination != request.Destination || !slices.Contains(binding.CombatantHashes, request.CombatantHash) {
					continue
				}
				for _, activity := range binding.ActivityBindings {
					if (activity.Kind == "" || activity.Kind == snapshot.Activity) && (activity.ActivityHash == 0 || activity.ActivityHash == snapshot.ActivityHash) {
						matched = true
					}
				}
			}
			if !matched {
				continue
			}
			eligible, _, err := questAcquisitionEligibilityTx(ctx, tx, request.AccountID, request.CharacterID, character, policy, "")
			if err != nil {
				return fail(err)
			}
			if !eligible {
				continue
			}
			if parents[policy.QuestHash] {
				return fail(fmt.Errorf("ambiguous quest combat acquisition"))
			}
			parents[policy.QuestHash] = true
			receipt, _, err := acquireQuestTx(ctx, tx, request.AccountID, request.CharacterID, policy, "")
			if err != nil {
				return fail(err)
			}
			result.Acquisitions = append(result.Acquisitions, receipt)
			result.GrantedKeys = append(result.GrantedKeys, receipt.RuntimeKeyHex)
			result.NativeValuesUpdated = result.NativeValuesUpdated || receipt.NativeValuesUpdated
		}
		loot, err := allocateQuestLootTx(ctx, tx, request, snapshot, owned)
		if err != nil {
			return fail(err)
		}
		result.LootUpdated = loot
	}
	encoded, _ := json.Marshal(result)
	if _, err := tx.ExecContext(ctx, `INSERT INTO quest_fact_receipts(character_id,event_id,request_json,receipt_json) VALUES(?,?,?,?)`, request.CharacterID, identity, string(encodedRequest), string(encoded)); err != nil {
		return fail(err)
	}
	if recordOccurrence {
		if _, err := tx.ExecContext(ctx, `INSERT INTO quest_fact_receipts(character_id,event_id,request_json,receipt_json) VALUES(?,?,?,?)`, request.CharacterID, occurrence, string(encodedRequest), string(encoded)); err != nil {
			return fail(err)
		}
	}
	return result, len(result.GrantedKeys) != 0 || result.LootUpdated, nil
}

func questCombatEventIdentity(request QuestCombatFactRequest) string {
	return fmt.Sprintf("native-combat/%x", sha256.Sum256([]byte(request.InstanceID+"\x00"+request.EventID)))
}

// questCombatOccurrenceIdentity names a native kill independently of the
// stream that reported it: its admission lifetime, reporting character and
// producer serial. Legacy requests without that evidence have none.
func questCombatOccurrenceIdentity(request QuestCombatFactRequest) string {
	if request.SourceCharacter == 0 || request.LifetimeID == "" {
		return ""
	}
	source := fmt.Sprintf("%s/%s/%016x/%08x", request.InstanceID, request.LifetimeID, request.SourceCharacter, uint32(request.SourceSerial))
	return fmt.Sprintf("native-combat-occurrence/%x", sha256.Sum256([]byte(source)))
}

// Delivery can replay the original decision only. A legacy persisted combat
// event without a decision is frozen EMPTY, never reevaluated against quests
// acquired after that event. Only CommitGameState evaluates the original kill.
func (s *Store) ApplyQuestCombatFact(ctx context.Context, request QuestCombatFactRequest) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
		if s.accountID != "" && s.accountID != request.AccountID {
			return fail(fmt.Errorf("quest combat account ownership mismatch"))
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fail(err)
		}
		defer tx.Rollback()
		// Bind the replay to an actually persisted combat event, rather than
		// accepting an arbitrary request alias as historical evidence.
		var raw []byte
		// Decode the persisted evidence directly from raw JSON. Event.Data is
		// otherwise map[string]any, whose float64 values round native uint64
		// character keys before the replay identity comparison.
		var event struct {
			ID   string                     `json:"event_id"`
			Type string                     `json:"type"`
			Data map[string]json.RawMessage `json:"data"`
		}
		err = tx.QueryRowContext(ctx, `SELECT e.event_json FROM game_event_receipts r JOIN game_events e ON e.instance_id=r.instance_id AND e.revision=r.revision WHERE r.instance_id=? AND r.event_id=?`, request.InstanceID, request.EventID).Scan(&raw)
		if err != nil || json.Unmarshal(raw, &event) != nil || event.ID != request.EventID || event.Type != "combat.report" || string(event.Data["kind"]) != `"kill"` {
			return fail(fmt.Errorf("persisted native combat source required"))
		}
		var participant string
		if original := event.Data["participant"]; len(original) != 0 {
			if err := json.Unmarshal(original, &participant); err != nil {
				return fail(err)
			}
		} else {
			// Historical untagged events belong to the original solo owner.
			// A later admitted guest cannot reinterpret one as personal evidence.
			var snapshot struct{ Owner string }
			if err := tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, request.InstanceID).Scan(&raw); err != nil {
				return fail(err)
			}
			if err := json.Unmarshal(raw, &snapshot); err != nil {
				return fail(err)
			}
			participant = snapshot.Owner
		}
		if participant != request.AccountID+"/"+request.CharacterID {
			return fail(fmt.Errorf("quest combat delivery belongs to another participant"))
		}
		if original, present := event.Data["quest_combat_fact"]; present {
			var evidence QuestCombatEvidence
			if json.Unmarshal(original, &evidence) != nil || evidence.Destination != request.Destination || evidence.CombatantHash != request.CombatantHash || evidence.PayloadSHA256 != request.PayloadSHA256 || evidence.SourceSerial != request.SourceSerial || evidence.SourceCharacter != request.SourceCharacter || evidence.LifetimeID != request.LifetimeID {
				return fail(fmt.Errorf("quest combat delivery contradicts its original source"))
			}
		}
		result, applied, err := applyQuestCombatFactTx(ctx, tx, request, false)
		if err != nil {
			return fail(err)
		}
		if err := tx.Commit(); err != nil {
			return fail(err)
		}
		return result, applied, nil
	})
}

// Unscripted destinations have an admitted owned snapshot but no JavaScript
// combat event. Their authenticated native producer fixes the original decision
// directly; it does not manufacture a game event or an activity completion.
func (s *Store) RecordQuestPersonalKill(ctx context.Context, request QuestCombatFactRequest) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
		if s.accountID != "" && s.accountID != request.AccountID || request.SourceCharacter == 0 || request.LifetimeID == "" {
			return fail(fmt.Errorf("native personal kill ownership and lifetime required"))
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fail(err)
		}
		defer tx.Rollback()
		if _, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID); err != nil {
			return fail(err)
		}
		snapshot, err := questCombatInstanceTx(ctx, tx, request)
		if err != nil {
			return fail(err)
		}
		if snapshot.ScriptHash != "" || snapshot.DefinitionHash != "" || snapshot.State["phase"] != "active" {
			return fail(fmt.Errorf("native personal kill requires an owned unscripted activity"))
		}
		result, applied, err := applyQuestCombatFactTx(ctx, tx, request, true)
		if err != nil {
			return fail(err)
		}
		if err := tx.Commit(); err != nil {
			return fail(err)
		}
		return result, applied, nil
	})
}
