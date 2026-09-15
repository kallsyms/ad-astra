package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Materialize the old demo's implicit inventory exactly once. Only profiles
// explicitly marked as that demo qualify; a real/new/imported account never
// receives captured possessions. A persisted version prevents resurrection.
func (s *Store) materializeLegacyDemoInventories(ctx context.Context) error {
	chars, err := s.ListCharacters(ctx)
	if err != nil {
		return err
	}
	for _, c := range chars {
		var appearance struct {
			Source string `json:"source"`
		}
		if json.Unmarshal([]byte(c.AppearanceJSON), &appearance) != nil || appearance.Source != "titan-light8" {
			continue
		}
		var p map[string]any
		if err = json.Unmarshal([]byte(c.ProgressionJSON), &p); err != nil {
			return err
		}
		if p["inventory_state_version"] != nil {
			continue
		}
		if err = s.materializeDemoInventory(ctx, c, p); err != nil {
			return err
		}
	}
	return nil
}
func (s *Store) materializeDemoInventory(ctx context.Context, c Character, p map[string]any) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Serialize migration against other servers and re-read the version under lock.
	if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=progression_json WHERE id=?`, c.ID); err != nil {
		return err
	}
	if err = tx.QueryRowContext(ctx, `SELECT progression_json,appearance_json FROM characters WHERE id=?`, c.ID).Scan(&c.ProgressionJSON, &c.AppearanceJSON); err != nil {
		return err
	}
	p = nil
	if err = json.Unmarshal([]byte(c.ProgressionJSON), &p); err != nil {
		return err
	}
	if p["inventory_state_version"] != nil {
		return tx.Commit()
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	seed := investment.DemoInventory(p["guardian_intro"] == true)
	aliases := map[string]string{}
	if b, err := json.Marshal(p["fixture_runtime_key_aliases"]); err == nil {
		_ = json.Unmarshal(b, &aliases)
	}
	if aliases == nil {
		aliases = map[string]string{}
	}
	for _, i := range seed.Items {
		key := i.Key
		if aliases[key] != "" {
			key = aliases[key]
		}
		var owner string
		var ownerCharacter sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT owner_account_id,character_id FROM items WHERE runtime_key_hex=?`, key).Scan(&owner, &ownerCharacter)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil && (owner != c.AccountID || (ownerCharacter.Valid && ownerCharacter.String != c.ID)) {
			k, e := nextItemRuntimeKeyTx(ctx, tx)
			if e != nil {
				return e
			}
			key = fmt.Sprintf("%016x", k)
			aliases[i.Key] = key
		}
		var count int
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE runtime_key_hex=?`, key).Scan(&count); err != nil {
			return err
		}
		d, ok := investment.APIItemByRawKind(i.Kind)
		if !ok {
			return fmt.Errorf("missing demo item definition")
		}
		if count == 0 {
			container := "backpack"
			if i.Equipped {
				container = "equipped"
			}
			// A later DB equipment choice supersedes the seed's slot.
			var occupied int
			if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE character_id=? AND bucket=? AND container='equipped'`, c.ID, i.Bucket).Scan(&occupied); err != nil {
				return err
			}
			if occupied > 0 {
				container = "backpack"
			}
			zero := 0
			grant := GrantItemInput{OwnerAccountID: c.AccountID, CharacterID: c.ID, RuntimeKeyHex: key, PublicHash: int64(d.Hash), RawBAPKind: int(i.Kind), Name: d.Name, Bucket: i.Bucket, Container: container, PowerLevel: i.Talents.ItemLevel, StackCount: i.Count, SelectedRef: &SelectedItemReferenceInput{Slot: i.Slot, SelectedCount: 320, Meta0: &i.Count, Meta1: &i.Order, Meta2: &zero, Source: "explicit-demo-seed"}}
			if err = grantItemTx(ctx, tx, grant, now); err != nil {
				return err
			}
		}
		var kind int
		if err = tx.QueryRowContext(ctx, `SELECT raw_bap_kind FROM items WHERE runtime_key_hex=?`, key).Scan(&kind); err != nil {
			return err
		}
		if kind == int(i.Kind) {
			state, err := json.Marshal(i.Talents)
			if err != nil {
				return err
			}
			query := `INSERT INTO item_talent_state(item_id,state_json) VALUES(?,?) ON CONFLICT(item_id) DO NOTHING`
			if count == 0 {
				query = `INSERT INTO item_talent_state(item_id,state_json) VALUES(?,?) ON CONFLICT(item_id) DO UPDATE SET state_json=excluded.state_json`
			}
			if _, err = tx.ExecContext(ctx, query, key, string(state)); err != nil {
				return err
			}
		}
	}
	flags, err := investment.CharacterUnlockFlags(c.ProgressionJSON)
	if err != nil {
		return err
	}
	p[investment.UnlockFlagProgressionKey] = flags
	p["inventory_state_version"] = 1
	if p["initial_progressions"] == nil {
		p["initial_progressions"] = seed.Progressions
	}
	if p["native_history"] == nil {
		p["native_history"] = seed.History
	}
	if p["grimoire_score"] == nil {
		p["grimoire_score"] = seed.GrimoireScore
	}
	if len(aliases) > 0 {
		p["fixture_runtime_key_aliases"] = aliases
	}
	profile, err := json.Marshal(p)
	if err != nil {
		return err
	}
	appearanceProfile := map[string]any{}
	if err := json.Unmarshal([]byte(c.AppearanceJSON), &appearanceProfile); err != nil {
		return err
	}
	if _, ok := appearanceProfile["schema_8080181a_hex"]; !ok {
		appearanceProfile["schema_8080181a_hex"] = seed.Appearance
	}
	appearance, err := json.Marshal(appearanceProfile)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=?,appearance_json=? WHERE id=?`, string(profile), string(appearance), c.ID); err != nil {
		return err
	}
	glimmer := 50
	if p["guardian_intro"] == true {
		glimmer = 0
	}
	if err = rebuildCharacterReferencesTx(ctx, tx, c.ID, now); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,?) ON CONFLICT(account_id,public_hash) DO NOTHING`, c.AccountID, 3159615086, glimmer); err != nil {
		return err
	}
	return tx.Commit()
}
