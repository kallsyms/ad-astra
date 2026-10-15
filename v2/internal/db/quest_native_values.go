package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Source-qualified assignments preserve the full existing scalar vector. An
// imported or legacy character without a trusted vector cannot publish field12.
func applyQuestNativeValuesTx(ctx context.Context, tx *transaction, cid string, effects []investment.QuestNativeValue) (bool, error) {
	if len(effects) == 0 {
		return false, nil
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, cid).Scan(&raw); err != nil {
		return false, err
	}
	values, err := investment.CharacterNativeValues(raw)
	if err != nil {
		return false, err
	}
	for _, effect := range effects {
		source, known := investment.QuestNativeScalarDefinitionByRuntimeID(effect.RuntimeID)
		if effect.Comparison != "" || !known || source.Scope != "character_values" || source.SourceSlot != effect.SourceSlot || effect.SourceSlot < 0 || effect.SourceSlot >= investment.NativeValueEntryCount {
			return false, fmt.Errorf("quest scalar does not match its active source definition")
		}
	}
	// Counter/reward transitions remain valid for imported characters. Defer
	// only the scalar overlay when its full baseline is unavailable.
	if values == nil {
		return false, nil
	}
	for _, effect := range effects {
		values[effect.SourceSlot] = effect.Value
	}
	var profile map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &profile); err != nil {
		return false, err
	}
	profile[investment.NativeValuesProgressionKey], err = json.Marshal(values)
	if err != nil {
		return false, err
	}
	encoded, err := json.Marshal(profile)
	if err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(encoded), cid)
	return err == nil, err
}

func questNativeValuesKnownTx(ctx context.Context, tx *transaction, cid string) (bool, error) {
	var profile string
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, cid).Scan(&profile); err != nil {
		return false, err
	}
	values, err := investment.CharacterNativeValues(profile)
	return values != nil, err
}

// Reconstruct only source-qualified stage assignments from an exact active
// owned step or a retained terminal claim. Unknown vectors stay absent.
func reconcileQuestStagesTx(ctx context.Context, tx *transaction, account, cid string) (bool, error) {
	var profile string
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, cid).Scan(&profile); err != nil {
		return false, err
	}
	values, err := investment.CharacterNativeValues(profile)
	if err != nil || values == nil {
		return false, err
	}
	items, err := allActiveQuestItemsTx(ctx, tx, account, cid)
	if err != nil {
		return false, err
	}
	parents := map[uint32]uint16{}
	conflicts := conflictedQuestParents(items)
	var effects []investment.QuestNativeValue
	for _, item := range items {
		definition, known := investment.APIItemByRawKind(item.kind)
		if !known || definition.QuestlineHash == 0 {
			continue
		}
		parents[definition.QuestlineHash] = item.kind
		if conflicts[definition.QuestlineHash] {
			continue
		}
		stage, known := investment.QuestStageByKind(item.kind)
		if !known {
			continue
		}
		if item.publicHash != 0 && item.publicHash != definition.Hash {
			return false, fmt.Errorf("owned quest stage item identity mismatch")
		}
		progress, progressErr := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE runtime_key_hex=?`, item.key))
		if progressErr == nil {
			current, known := investment.QuestByRawKind(item.kind)
			if !known || !reflect.DeepEqual(current, progress.Definition) {
				return false, fmt.Errorf("stored quest definition changed; explicit migration required")
			}
			if transition, known := investment.QuestStepTransitionByKind(item.kind); known {
				if err := validateQuestPolicyVersion(progress, transition); err != nil {
					return false, err
				}
			}
		} else if !errors.Is(progressErr, sql.ErrNoRows) {
			return false, progressErr
		}

		completed, err := questCompletedTx(ctx, tx, cid, definition.QuestlineHash)
		if err != nil {
			return false, err
		}
		if completed {
			continue
		}
		if values[stage.SourceSlot] != stage.Value {
			effects = append(effects, stage)
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? ORDER BY step_hash`, cid)
	if err != nil {
		return false, err
	}
	var claims []QuestRewardClaim
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return false, err
		}
		var claim QuestRewardClaim
		if err := json.Unmarshal([]byte(raw), &claim); err != nil {
			rows.Close()
			return false, err
		}
		claims = append(claims, claim)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return false, err
	}
	for _, claim := range claims {
		transition, known := investment.QuestStepTransitionByKind(claim.CompletedProgress.Definition.RawKind)
		if !known || transition.StepHash != claim.StepHash || transition.SuccessorHash != 0 || parents[transition.QuestHash] != 0 {
			continue
		}
		definition, known := investment.QuestByRawKind(transition.RawKind)
		completed := claim.CompletedProgress
		completed.evaluate()
		if !known || !reflect.DeepEqual(definition, completed.Definition) || !completed.ObjectivesComplete {
			return false, fmt.Errorf("completed quest stage receipt definition mismatch")
		}
		// Historical receipts remain readable, but a later policy version cannot
		// reinterpret a versioned completed claim's scalar effects.
		if claim.DefinitionVersion != "" && claim.DefinitionVersion != transition.DefinitionVersion {
			return false, fmt.Errorf("stored completed quest policy changed; explicit migration required")
		}
		for _, effect := range transition.NativeValues {
			if values[effect.SourceSlot] != effect.Value {
				effects = append(effects, effect)
			}
		}
	}
	return applyQuestNativeValuesTx(ctx, tx, cid, effects)
}
