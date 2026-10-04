package db

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// UpdateCharacterUnlockFlag changes one override without replacing concurrent
// changes to other slots. A nil value removes the override. The previous value
// belongs to the committed transaction, not a pre-transaction read.
func (s *Store) UpdateCharacterUnlockFlag(ctx context.Context, characterID string, slot int, value *uint8) (Character, *uint8, error) {
	if slot < 0 || slot >= investment.UnlockFlagCount || value != nil && *value > 7 {
		return Character{}, nil, fmt.Errorf("invalid unlock flag slot or value")
	}
	var previous *uint8
	var character Character
	err := retryWrite(ctx, func(ctx context.Context) error {
		previous = nil
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		character, err = s.readCharacter(ctx, tx, characterID)
		if err != nil {
			return err
		}
		raw := character.ProgressionJSON
		flags, err := investment.CharacterUnlockFlags(raw)
		if err != nil {
			return err
		}
		if old, ok := flags[slot]; ok {
			previous = &old
		}
		if value == nil {
			delete(flags, slot)
		} else {
			flags[slot] = *value
		}
		var profile map[string]json.RawMessage
		if err = json.Unmarshal([]byte(raw), &profile); err != nil {
			return err
		}
		if profile == nil {
			profile = map[string]json.RawMessage{}
		}
		if len(flags) == 0 {
			delete(profile, investment.UnlockFlagProgressionKey)
		} else {
			profile[investment.UnlockFlagProgressionKey], err = json.Marshal(flags)
			if err != nil {
				return err
			}
		}
		encoded, err := json.Marshal(profile)
		if err != nil {
			return err
		}
		character.ProgressionJSON = string(encoded)
		character.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
		if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=?,updated_at=? WHERE id=?`, character.ProgressionJSON, character.UpdatedAt, characterID); err != nil {
			return err
		}
		return tx.Commit()
	})
	if err != nil {
		return Character{}, nil, err
	}
	return character, previous, nil
}
