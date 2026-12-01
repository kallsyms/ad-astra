package db

import (
	"context"
	"fmt"
	"reflect"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// ReconcileQuestTransitions repairs an interrupted delivery using only already
// persisted complete objectives. It never supplies gameplay credit or performs
// an NPC turn-in. Mission-context XP remains in the mission award transaction.
func (s *Store) ReconcileQuestTransitions(ctx context.Context, account, cid string) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		if s.accountID != "" && s.accountID != account {
			return QuestVendorActionResult{}, false, fmt.Errorf("quest account ownership mismatch")
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return QuestVendorActionResult{}, false, err
		}
		defer tx.Rollback()
		if _, err := lockQuestCharacterTx(ctx, tx, account, cid); err != nil {
			return QuestVendorActionResult{}, false, err
		}
		result, applied, err := reconcileQuestTransitionsTx(ctx, tx, account, cid)
		if err != nil {
			return QuestVendorActionResult{}, false, err
		}
		if err := tx.Commit(); err != nil {
			return QuestVendorActionResult{}, false, err
		}
		return result, applied, nil
	})
}

func activeQuestProgressTx(ctx context.Context, tx *transaction, cid string) ([]QuestProgress, error) {
	rows, err := tx.QueryContext(ctx, `SELECT p.character_id,p.runtime_key_hex,p.definition_json,p.values_json,p.revision,p.updated_at,p.policy_version FROM quest_progress p JOIN selected_item_references r ON r.character_id=p.character_id AND r.runtime_key_hex=p.runtime_key_hex JOIN items i ON i.runtime_key_hex=r.runtime_key_hex AND i.character_id=r.character_id AND i.raw_bap_kind=r.raw_bap_kind WHERE p.character_id=? AND i.bucket='quest' ORDER BY r.slot`, cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var progress []QuestProgress
	for rows.Next() {
		state, err := scanQuestProgress(rows)
		if err != nil {
			return nil, err
		}
		progress = append(progress, state)
	}
	return progress, rows.Err()
}

func reconcileQuestTransitionsTx(ctx context.Context, tx *transaction, account, cid string) (QuestVendorActionResult, bool, error) {
	result := QuestVendorActionResult{CharacterID: cid, Outcome: "advanced"}
	stagesUpdated, err := reconcileQuestStagesTx(ctx, tx, account, cid)
	if err != nil {
		return QuestVendorActionResult{}, false, err
	}
	result.NativeValuesUpdated = stagesUpdated
	visited := map[uint32]bool{}
	for pass := 0; pass < 256; pass++ {
		progress, err := activeQuestProgressTx(ctx, tx, cid)
		if err != nil {
			return QuestVendorActionResult{}, false, err
		}
		changed := false
		items, err := allActiveQuestItemsTx(ctx, tx, account, cid)
		if err != nil {
			return QuestVendorActionResult{}, false, err
		}
		conflicts := conflictedQuestParents(items)
		for _, state := range progress {
			transition, known := investment.QuestStepTransitionByKind(state.Definition.RawKind)
			if !known || conflicts[transition.QuestHash] || transition.Trigger != investment.QuestTransitionAutomatic || investment.QuestStepRequiresMissionCompletion(transition.RawKind) || investment.QuestStepRequiresNativeInteraction(transition.RawKind) || !state.ObjectivesComplete {
				continue
			}
			definition, defined := investment.QuestByRawKind(state.Definition.RawKind)
			if !defined || !reflect.DeepEqual(state.Definition, definition) {
				return QuestVendorActionResult{}, false, fmt.Errorf("stored quest definition changed; explicit migration required")
			}
			if err := validateQuestPolicyVersion(state, transition); err != nil {
				return QuestVendorActionResult{}, false, err
			}
			completed, err := questCompletedTx(ctx, tx, cid, transition.QuestHash)
			if err != nil {
				return QuestVendorActionResult{}, false, err
			}
			if completed {
				continue
			}
			if visited[transition.StepHash] {
				return QuestVendorActionResult{}, false, fmt.Errorf("quest transition cycle detected")
			}
			visited[transition.StepHash] = true
			claim, applied, err := claimQuestStepTx(ctx, tx, account, cid, state.RuntimeKeyHex, transition, 0, false)
			if err != nil {
				return QuestVendorActionResult{}, false, err
			}
			if applied {
				changed = true
				result.appendClaim(claim)
			}
		}
		if !changed {
			return result, len(result.Claims) != 0 || result.NativeValuesUpdated, nil
		}
	}
	return QuestVendorActionResult{}, false, fmt.Errorf("quest transition limit exceeded")
}
