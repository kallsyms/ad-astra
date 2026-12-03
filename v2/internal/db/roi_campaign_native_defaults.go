package db

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// AdoptLocalROICampaignNativeDefaults explicitly adopts the qualified fresh
// native scalar baseline for an operator-verified local Store fixture. It is
// never called by ordinary login, subscription or quest traffic. evidence must
// name the retained fixture provenance; absence is not proof of local origin.
// Imported profiles are rejected and any existing native vector is preserved.
func (s *Store) AdoptLocalROICampaignNativeDefaults(ctx context.Context, characterID, evidence string) (bool, error) {
	if strings.TrimSpace(evidence) == "" || len(evidence) > 512 {
		return false, fmt.Errorf("local native-default adoption requires bounded provenance evidence")
	}
	return retryValue(ctx, func(ctx context.Context) (bool, error) {
		return s.adoptLocalROICampaignNativeDefaultsAttempt(ctx, characterID, evidence)
	})
}

func (s *Store) adoptLocalROICampaignNativeDefaultsAttempt(ctx context.Context, characterID, evidence string) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	character, err := s.readCharacter(ctx, tx, characterID)
	if err != nil {
		return false, err
	}
	locked, err := lockQuestCharacterTx(ctx, tx, character.AccountID, characterID)
	if err != nil {
		return false, err
	}
	values, err := investment.OrbisCharacterNativeValues(locked.ProgressionJSON)
	if err != nil || values != nil {
		return false, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(locked.ProgressionJSON), &fields); err != nil {
		return false, err
	}
	if fields == nil {
		return false, fmt.Errorf("native-default adoption requires a selected profile object")
	}
	var creator string
	if raw, present := fields["created_by"]; present {
		if err := json.Unmarshal(raw, &creator); err != nil {
			return false, err
		}
	}
	if creator == "bungie-import" {
		return false, fmt.Errorf("imported profile cannot adopt fresh native scalar defaults")
	}
	for key := range fields {
		if strings.HasPrefix(key, "bungie_") {
			return false, fmt.Errorf("imported profile cannot adopt fresh native scalar defaults")
		}
	}
	values = investment.NewOrbisCharacterNativeValues()
	active, err := ownedOrbisQuestScalarStagesTx(ctx, tx, characterID)
	if err != nil {
		return false, err
	}
	for slot, stage := range active {
		values[slot] = stage
	}
	rows, err := tx.QueryContext(ctx, `SELECT step_hash FROM quest_reward_claims WHERE character_id=?`, characterID)
	if err != nil {
		return false, err
	}
	for rows.Next() {
		var hash uint32
		if err := rows.Scan(&hash); err != nil {
			rows.Close()
			return false, err
		}
		if slot, terminal := investment.OrbisQuestTerminalScalarByStepHash(hash); terminal {
			if _, retained := active[slot]; retained {
				rows.Close()
				return false, fmt.Errorf("terminal native quest retains an active child")
			}
			values[slot] = -1
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return false, err
	}
	for key, value := range map[string]any{
		"orbis_native_values": values, "orbis_native_values_origin": investment.OrbisNativeScalarDefaultsVersion,
		"orbis_native_values_evidence": evidence,
	} {
		fields[key], err = json.Marshal(value)
		if err != nil {
			return false, err
		}
	}
	encoded, err := json.Marshal(fields)
	if err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE characters SET progression_json=?,updated_at=? WHERE id=?`,
		string(encoded), time.Now().UTC().Format(time.RFC3339Nano), characterID); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func ownedOrbisQuestScalarStagesTx(ctx context.Context, tx *transaction, characterID string) (map[int]int32, error) {
	rows, err := tx.QueryContext(ctx, `SELECT i.public_hash,i.raw_bap_kind FROM items i
JOIN characters c ON c.id=i.character_id AND c.account_id=i.owner_account_id
JOIN selected_item_references r ON r.character_id=i.character_id AND r.runtime_key_hex=i.runtime_key_hex AND r.raw_bap_kind=i.raw_bap_kind
WHERE i.character_id=? AND i.bucket='quest'`, characterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stages := map[int]int32{}
	for rows.Next() {
		var hash uint32
		var kind int
		if err := rows.Scan(&hash, &kind); err != nil {
			return nil, err
		}
		if slot, stage, known := investment.OrbisQuestStageByPublicHash(hash); known {
			definition, declared := investment.OrbisQuestByPublicHash(hash)
			if !declared || int(definition.RawKind) != kind {
				return nil, fmt.Errorf("owned native quest definition does not match its source")
			}
			if previous, exists := stages[slot]; exists && previous != stage {
				return nil, fmt.Errorf("native quest has conflicting retained stages")
			}
			stages[slot] = stage
		}
	}
	return stages, rows.Err()
}
