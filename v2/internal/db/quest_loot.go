package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const questLootCountersSchema = `CREATE TABLE IF NOT EXISTS quest_loot_counters (
 character_id TEXT PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
 next_allocation_id BIGINT NOT NULL)`

const questLootAllocationsSchema = `CREATE TABLE IF NOT EXISTS quest_loot_allocations (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 allocation_id BIGINT NOT NULL,
 instance_id TEXT NOT NULL REFERENCES game_instances(id) ON DELETE CASCADE,
 lifetime_id TEXT NOT NULL,
 slot BIGINT NOT NULL,
 binding_json TEXT NOT NULL,
 pickup_json TEXT,
 PRIMARY KEY(character_id,allocation_id))`

const questLootPickupsSchema = `CREATE TABLE IF NOT EXISTS quest_loot_pickups (
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 request_id TEXT NOT NULL,
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 request_json TEXT NOT NULL,
 receipt_json TEXT NOT NULL,
 PRIMARY KEY(account_id,request_id))`

type QuestLootAllocation struct {
	Slot            int    `json:"slot"`
	RawKind         int    `json:"raw_kind"`
	Quantity        int32  `json:"quantity"`
	Category        int    `json:"category"`
	SourceSerial    int32  `json:"source_serial"`
	SourceCharacter uint64 `json:"source_character"`
	AllocationID    int32  `json:"allocation_id"`
}

type QuestLootState struct {
	Counter int32                 `json:"counter"`
	Slots   []QuestLootAllocation `json:"slots"`
}

type QuestLootPickupRequest struct {
	AccountID       string `json:"account_id"`
	CharacterID     string `json:"character_id"`
	RequestID       string `json:"request_id"`
	InstanceID      string `json:"instance_id"`
	LifetimeID      string `json:"lifetime_id"`
	Category        int    `json:"category"`
	SourceSerial    int32  `json:"source_serial"`
	SourceCharacter uint64 `json:"source_character"`
	AllocationID    int32  `json:"allocation_id"`
}

type questLootBinding struct {
	Allocation        QuestLootAllocation        `json:"allocation"`
	PolicyID          string                     `json:"policy_id"`
	PolicyVersion     string                     `json:"policy_version"`
	QuestKey          string                     `json:"quest_key"`
	Definition        investment.QuestDefinition `json:"definition"`
	DefinitionVersion string                     `json:"definition_version"`
	ObjectiveHash     uint32                     `json:"objective_hash"`
	SourceEventID     string                     `json:"source_event_id"`
	SourcePayloadHash string                     `json:"source_payload_sha256"`
}

func questCombatBindingMatches(binding investment.QuestCombatBinding, request QuestCombatFactRequest, snapshot game.Snapshot) bool {
	if binding.Destination != request.Destination || !slices.Contains(binding.CombatantHashes, request.CombatantHash) {
		return false
	}
	for _, activity := range binding.ActivityBindings {
		if (activity.Kind == "" || activity.Kind == snapshot.Activity) && (activity.ActivityHash == 0 || activity.ActivityHash == snapshot.ActivityHash) {
			return true
		}
	}
	return false
}

func questLootCounterTx(ctx context.Context, tx *transaction, cid string) (int32, error) {
	var counter int64
	err := tx.QueryRowContext(ctx, `SELECT next_allocation_id FROM quest_loot_counters WHERE character_id=?`, cid).Scan(&counter)
	if errors.Is(err, sql.ErrNoRows) {
		// Nonzero nonce IDs are a server-owned reconstruction baseline. The
		// native monotonic counter never reuses a retired allocation identity.
		return 1, nil
	}
	if err != nil {
		return 0, err
	}
	if counter < 1 || counter > math.MaxInt32 {
		return 0, fmt.Errorf("native loot allocation counter exceeds signed range")
	}
	return int32(counter), nil
}

func questLootStateTx(ctx context.Context, tx *transaction, cid, instance, lifetime string) (QuestLootState, error) {
	counter, err := questLootCounterTx(ctx, tx, cid)
	if err != nil {
		return QuestLootState{}, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT binding_json,pickup_json FROM quest_loot_allocations WHERE character_id=? AND instance_id=? AND lifetime_id=? ORDER BY allocation_id`, cid, instance, lifetime)
	if err != nil {
		return QuestLootState{}, err
	}
	defer rows.Close()
	latest := map[int]QuestLootAllocation{}
	for rows.Next() {
		var raw string
		var pickup sql.NullString
		if err := rows.Scan(&raw, &pickup); err != nil {
			return QuestLootState{}, err
		}
		var binding questLootBinding
		if err := json.Unmarshal([]byte(raw), &binding); err != nil {
			return QuestLootState{}, err
		}
		allocation := binding.Allocation
		if allocation.Slot < 0 || allocation.Slot >= 64 {
			return QuestLootState{}, fmt.Errorf("native loot slot lies outside source capacity")
		}
		if pickup.Valid {
			allocation = QuestLootAllocation{Slot: allocation.Slot, RawKind: -1}
		}
		latest[allocation.Slot] = allocation
	}
	if err := rows.Err(); err != nil {
		return QuestLootState{}, err
	}
	result := QuestLootState{Counter: counter}
	for _, allocation := range latest {
		result.Slots = append(result.Slots, allocation)
	}
	sort.Slice(result.Slots, func(i, j int) bool { return result.Slots[i].Slot < result.Slots[j].Slot })
	return result, nil
}

// The owned set was captured before any acquisition caused by this same kill.
// A full native64-slot pool refuses the drop and fixes an EMPTY source decision;
// it neither evicts another allocation nor delays the kill for later ownership.
func allocateQuestLootTx(ctx context.Context, tx *transaction, request QuestCombatFactRequest, snapshot game.Snapshot, owned []questActiveItem) (bool, error) {
	if request.SourceCharacter == 0 || request.LifetimeID == "" {
		return false, nil // Legacy received events do not acquire invented nonces.
	}
	changed := false
	for _, policy := range investment.QuestLootDropPolicies() {
		matched := false
		for _, binding := range policy.CombatBindings {
			matched = matched || questCombatBindingMatches(binding, request, snapshot)
		}
		if !matched {
			continue
		}
		count := 0
		for _, item := range owned {
			if item.kind == policy.RawKind {
				count++
			}
		}
		if count > 1 {
			return false, fmt.Errorf("ambiguous original owned quest loot step")
		}
		for _, item := range owned {
			if item.kind != policy.RawKind {
				continue
			}
			completed, err := completedOwnedQuestItemTx(ctx, tx, request.CharacterID, item)
			if err != nil {
				return false, err
			}
			if completed {
				continue
			}
			progress, err := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE character_id=? AND runtime_key_hex=?`, request.CharacterID, item.key))
			if errors.Is(err, sql.ErrNoRows) {
				continue // Unknown imported counters are not zero drop baselines.
			}
			if err != nil {
				return false, err
			}
			definition, known := investment.QuestByRawKind(item.kind)
			if !known || !reflect.DeepEqual(progress.Definition, definition) || item.publicHash != 0 && item.publicHash != definition.PublicHash {
				return false, fmt.Errorf("quest loot original definition changed; explicit migration required")
			}
			transition, supported := investment.QuestStepTransitionByKind(item.kind)
			if err := validateQuestProgressPolicyTx(ctx, tx, request.CharacterID, item.key, progress, transition, supported); err != nil {
				return false, err
			}
			unfinished := false
			for index, objective := range definition.Objectives {
				unfinished = unfinished || objective.Hash == policy.ObjectiveHash && progress.Values[index] < objective.Target
			}
			if !unfinished {
				continue
			}
			state, err := questLootStateTx(ctx, tx, request.CharacterID, request.InstanceID, request.LifetimeID)
			if err != nil {
				return false, err
			}
			occupied := [64]bool{}
			for _, allocation := range state.Slots {
				occupied[allocation.Slot] = allocation.RawKind != -1
			}
			slot := -1
			for index, active := range occupied {
				if !active {
					slot = index
					break
				}
			}
			if slot == -1 {
				continue
			}
			if state.Counter == math.MaxInt32 {
				continue // Exhausted nonce IDs fix no-drop without blocking combat.
			}
			allocation := QuestLootAllocation{Slot: slot, RawKind: int(policy.Item.RawKind), Quantity: int32(policy.Item.Quantity), Category: 5, SourceSerial: request.SourceSerial, SourceCharacter: request.SourceCharacter, AllocationID: state.Counter}
			binding := questLootBinding{Allocation: allocation, PolicyID: policy.ID, PolicyVersion: policy.DefinitionVersion, QuestKey: item.key, Definition: definition, DefinitionVersion: progress.DefinitionVersion, ObjectiveHash: policy.ObjectiveHash, SourceEventID: request.EventID, SourcePayloadHash: request.PayloadSHA256}
			encoded, _ := json.Marshal(binding)
			if _, err := tx.ExecContext(ctx, `INSERT INTO quest_loot_allocations(character_id,allocation_id,instance_id,lifetime_id,slot,binding_json) VALUES(?,?,?,?,?,?)`, request.CharacterID, allocation.AllocationID, request.InstanceID, request.LifetimeID, slot, string(encoded)); err != nil {
				return false, err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO quest_loot_counters(character_id,next_allocation_id) VALUES(?,?) ON CONFLICT(character_id) DO UPDATE SET next_allocation_id=excluded.next_allocation_id`, request.CharacterID, state.Counter+1); err != nil {
				return false, err
			}
			changed = true
		}
	}
	return changed, nil
}

func (s *Store) ListQuestLootState(ctx context.Context, account, cid, instance, lifetime string) (QuestLootState, error) {
	if s.accountID != "" && s.accountID != account || instance == "" || strings.TrimSpace(lifetime) == "" || len(lifetime) > 200 {
		return QuestLootState{}, fmt.Errorf("owned native loot lifetime required")
	}
	return retryValue(ctx, func(ctx context.Context) (QuestLootState, error) {
		tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			return QuestLootState{}, err
		}
		defer tx.Rollback()
		if _, err := questCharacterTx(ctx, tx, account, cid, false); err != nil {
			return QuestLootState{}, err
		}
		var raw string
		if err := tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, instance).Scan(&raw); err != nil {
			return QuestLootState{}, err
		}
		var snapshot game.Snapshot
		if json.Unmarshal([]byte(raw), &snapshot) != nil || snapshot.ID != instance {
			return QuestLootState{}, fmt.Errorf("native loot projection activity ownership mismatch")
		}
		participant, err := gameParticipantTx(ctx, tx, instance, snapshot.Owner, account, cid, true)
		if err != nil || !participant {
			return QuestLootState{}, fmt.Errorf("native loot projection activity ownership mismatch")
		}
		return questLootStateTx(ctx, tx, cid, instance, lifetime)
	})
}

func (s *Store) creditQuestLootBindingTx(ctx context.Context, tx *transaction, request QuestLootPickupRequest, binding questLootBinding, result *QuestVendorActionResult) error {
	var currentHash uint32
	var currentKind uint16
	err := tx.QueryRowContext(ctx, `SELECT i.public_hash,i.raw_bap_kind FROM items i JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind WHERE i.runtime_key_hex=? AND i.character_id=? AND i.owner_account_id=? AND i.bucket='quest'`, binding.QuestKey, request.CharacterID, request.AccountID).Scan(&currentHash, &currentKind)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // A real pickup retires its bauble, but cannot borrow a new step.
	}
	if err != nil {
		return err
	}
	if currentKind != binding.Definition.RawKind || currentHash != 0 && currentHash != binding.Definition.PublicHash {
		return fmt.Errorf("original quest loot item identity changed")
	}
	completed, err := completedOwnedQuestItemTx(ctx, tx, request.CharacterID, questActiveItem{key: binding.QuestKey, kind: currentKind, publicHash: currentHash})
	if err != nil || completed {
		return err
	}
	var policy investment.QuestLootDropPolicy
	for _, candidate := range investment.QuestLootDropPolicies() {
		if candidate.ID == binding.PolicyID {
			policy = candidate
		}
	}
	if policy.DefinitionVersion != binding.PolicyVersion || policy.RawKind != currentKind || policy.ObjectiveHash != binding.ObjectiveHash || policy.Item.RawKind != uint16(binding.Allocation.RawKind) || policy.Item.Quantity != int(binding.Allocation.Quantity) {
		return fmt.Errorf("original quest loot policy changed; explicit migration required")
	}
	progress, err := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE character_id=? AND runtime_key_hex=?`, request.CharacterID, binding.QuestKey))
	if err != nil {
		return err
	}
	definition, known := investment.QuestByRawKind(currentKind)
	if !known || !reflect.DeepEqual(definition, binding.Definition) || !reflect.DeepEqual(progress.Definition, binding.Definition) || progress.DefinitionVersion != binding.DefinitionVersion {
		return fmt.Errorf("original quest loot definition changed; explicit migration required")
	}
	if progress.ObjectivesComplete {
		return nil
	}
	if _, _, err := s.applyQuestProgressTx(ctx, tx, QuestProgressMutation{CharacterID: request.CharacterID, RuntimeKeyHex: binding.QuestKey, EventID: fmt.Sprintf("native-loot/%d", request.AllocationID), Mode: "increment", Objectives: []QuestObjectiveChange{{Hash: binding.ObjectiveHash, Value: binding.Allocation.Quantity}}}); err != nil {
		return err
	}
	return appendQuestClaimByKeyTx(ctx, tx, request.CharacterID, binding.QuestKey, result)
}

func (s *Store) PickupQuestLoot(ctx context.Context, request QuestLootPickupRequest) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
		if request.AccountID == "" || request.CharacterID == "" || strings.TrimSpace(request.RequestID) == "" || len(request.RequestID) > 256 || request.InstanceID == "" || strings.TrimSpace(request.LifetimeID) == "" || len(request.LifetimeID) > 200 || request.Category != 5 || request.SourceCharacter == 0 || request.AllocationID <= 0 || s.accountID != "" && s.accountID != request.AccountID {
			return fail(fmt.Errorf("invalid native loot pickup identity"))
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fail(err)
		}
		defer tx.Rollback()
		if _, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID); err != nil {
			return fail(err)
		}
		var snapshotJSON, characterKey string
		if err := tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, request.InstanceID).Scan(&snapshotJSON); err != nil {
			return fail(err)
		}
		var snapshot game.Snapshot
		if json.Unmarshal([]byte(snapshotJSON), &snapshot) != nil || snapshot.ID != request.InstanceID {
			return fail(fmt.Errorf("native pickup current activity ownership mismatch"))
		}
		participant, err := gameParticipantTx(ctx, tx, request.InstanceID, snapshot.Owner, request.AccountID, request.CharacterID, true)
		if err != nil || !participant {
			return fail(fmt.Errorf("native pickup current activity ownership mismatch"))
		}
		if err := tx.QueryRowContext(ctx, `SELECT runtime_key_hex FROM characters WHERE id=?`, request.CharacterID).Scan(&characterKey); err != nil || characterKey != fmt.Sprintf("%016x", request.SourceCharacter) {
			return fail(fmt.Errorf("native pickup current character identity mismatch"))
		}
		encodedRequest, _ := json.Marshal(request)
		var previous, raw string
		err = tx.QueryRowContext(ctx, `SELECT request_json,receipt_json FROM quest_loot_pickups WHERE account_id=? AND request_id=?`, request.AccountID, request.RequestID).Scan(&previous, &raw)
		if err == nil {
			if previous != string(encodedRequest) {
				return fail(fmt.Errorf("loot request identity reused with different pickup"))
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
		var pickup sql.NullString
		err = tx.QueryRowContext(ctx, `SELECT binding_json,pickup_json FROM quest_loot_allocations WHERE character_id=? AND allocation_id=? AND instance_id=? AND lifetime_id=?`, request.CharacterID, request.AllocationID, request.InstanceID, request.LifetimeID).Scan(&raw, &pickup)
		if err != nil {
			return fail(fmt.Errorf("current native loot allocation required: %w", err))
		}
		var binding questLootBinding
		if err := json.Unmarshal([]byte(raw), &binding); err != nil {
			return fail(err)
		}
		allocation := binding.Allocation
		if allocation.Category != request.Category || allocation.SourceSerial != request.SourceSerial || allocation.SourceCharacter != request.SourceCharacter || allocation.AllocationID != request.AllocationID {
			return fail(fmt.Errorf("native loot pickup nonce mismatch"))
		}
		result := QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "loot-picked-up", LootUpdated: true}
		applied := !pickup.Valid
		if pickup.Valid {
			if err := json.Unmarshal([]byte(pickup.String), &result); err != nil {
				return fail(err)
			}
		} else {
			if err := s.creditQuestLootBindingTx(ctx, tx, request, binding, &result); err != nil {
				return fail(err)
			}
			encoded, _ := json.Marshal(result)
			if _, err := tx.ExecContext(ctx, `UPDATE quest_loot_allocations SET pickup_json=? WHERE character_id=? AND allocation_id=? AND pickup_json IS NULL`, string(encoded), request.CharacterID, request.AllocationID); err != nil {
				return fail(err)
			}
		}
		encoded, _ := json.Marshal(result)
		if _, err := tx.ExecContext(ctx, `INSERT INTO quest_loot_pickups(account_id,request_id,character_id,request_json,receipt_json) VALUES(?,?,?,?,?)`, request.AccountID, request.RequestID, request.CharacterID, string(encodedRequest), string(encoded)); err != nil {
			return fail(err)
		}
		if err := tx.Commit(); err != nil {
			return fail(err)
		}
		return result, applied, nil
	})
}
