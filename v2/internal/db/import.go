package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type ImportResult struct {
	CharacterID     string   `json:"characterId"`
	ImportedItems   int      `json:"importedItems"`
	Skipped         []uint32 `json:"skippedItemHashes"`
	Warnings        []string `json:"warnings"`
	AlreadyImported bool     `json:"alreadyImported"`
}

func (s *Store) ImportBungieCharacter(ctx context.Context, snapshot identity.Snapshot) (ImportResult, error) {
	var result ImportResult
	if s.accountID == "" {
		return result, errors.New("authenticated account required")
	}
	c := snapshot.Character
	if c.Base.CharacterID == "" || c.Base.MembershipID != snapshot.MembershipID || c.Base.ClassType < 0 || c.Base.ClassType > 2 || c.Level < 1 || c.Level > 40 {
		return result, errors.New("invalid Bungie character")
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return result, e
	}
	defer tx.Rollback()
	var owner, previous string
	e = tx.QueryRowContext(ctx, `SELECT account_id,result_json FROM bungie_imports WHERE membership_type=? AND membership_id=? AND source_character_id=?`, snapshot.MembershipType, snapshot.MembershipID, c.Base.CharacterID).Scan(&owner, &previous)
	if e == nil {
		if owner != s.accountID {
			return result, errors.New("character was already imported to another RPCN account in this environment")
		}
		if e = json.Unmarshal([]byte(previous), &result); e != nil {
			return result, e
		}
		result.AlreadyImported = true
		return result, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return result, e
	}

	var count int
	if e = tx.QueryRowContext(ctx, `SELECT count(*) FROM characters WHERE account_id=?`, s.accountID).Scan(&count); e != nil {
		return result, e
	}
	if count >= 3 {
		return result, errors.New("account already has three characters")
	}
	var oldSelected sql.NullString
	if e = tx.QueryRowContext(ctx, `SELECT selected_character_id FROM accounts WHERE id=?`, s.accountID).Scan(&oldSelected); e != nil {
		return result, e
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	race := map[uint32]string{2803282938: "awoken", 3887404748: "human", 898834093: "exo"}[c.Base.RaceHash]
	if race == "" {
		race = "human"
	}
	gender := "masculine"
	if c.Base.GenderType == 1 {
		gender = "feminine"
	}
	appearance, appearanceWarnings, e := importAppearance(c.Base.Customization)
	if e != nil {
		return result, e
	}
	cid, e := s.createCharacterTx(ctx, tx, CreateCharacterInput{AccountID: s.accountID, Class: []string{"titan", "hunter", "warlock"}[c.Base.ClassType], Race: race, Gender: gender, AppearanceJSON: appearance}, now)
	if e != nil {
		return result, e
	}
	progression, _ := json.Marshal(map[string]any{"created_by": "bungie-import", "first_run_cinematics_played": true, "bungie_progression": json.RawMessage(snapshot.Progression), "bungie_source_character_id": c.Base.CharacterID, "bungie_character": c.Raw})
	if _, e = tx.ExecContext(ctx, `UPDATE characters SET level=?,light=?,power=?,progression_json=? WHERE id=?`, c.Level, c.Base.PowerLevel, c.Base.PowerLevel, string(progression), cid); e != nil {
		return result, e
	}
	if oldSelected.Valid && oldSelected.String != "" {
		if _, e = tx.ExecContext(ctx, `UPDATE accounts SET selected_character_id=? WHERE id=?`, oldSelected.String, s.accountID); e != nil {
			return result, e
		}
	}
	result.CharacterID = cid
	result.Skipped = []uint32{}
	result.Warnings = append(appearanceWarnings, "Starter equipment remains in slots without a supported imported item. Account vault, shared currencies, and account-wide unlock flags are not included in character imports.")
	key, e := nextItemRuntimeKeyTx(ctx, tx)
	if e != nil {
		return result, e
	}
	seen := map[string]bool{}
	equipped := map[string]bool{}
	gearSlot := 0
	// Stable category order makes allocated IDs deterministic for the snapshot.
	for _, category := range []string{"Equippable", "Item", "Invisible"} {
		for _, bucket := range snapshot.Inventory.Buckets[category] {
			for _, i := range bucket.Items {
				if i.ID != "" && i.ID != "0" {
					if seen[i.ID] {
						continue
					}
					seen[i.ID] = true
				}
				def, ok := investment.APIItemByHash(i.Hash)
				name := investment.BucketName(def.BucketHash)
				if !ok || name == "" || i.Stack < 1 || i.Stack > def.MaxStack {
					result.Skipped = append(result.Skipped, i.Hash)
					continue
				}
				var questDef investment.QuestDefinition
				var questValues [8]int32
				if name == "quest" || name == "bounty" {
					var supported bool
					questDef, supported = investment.QuestByRawKind(def.RawKind)
					var questErr error
					if !supported || questDef.PublicHash != i.Hash {
						questErr = fmt.Errorf("no matching PS3 objective definition")
					} else {
						questValues, questErr = importedQuestProgress(i, questDef)
					}
					if questErr != nil {
						result.Skipped = append(result.Skipped, i.Hash)
						result.Warnings = append(result.Warnings, fmt.Sprintf("%s (%d): %v", def.Name, i.Hash, questErr))
						continue
					}
				}
				var talent *investment.TalentState
				if def.TalentGridHash != 0 {
					state, talentErr := importTalents(i, def)
					if talentErr != nil {
						result.Skipped = append(result.Skipped, i.Hash)
						result.Warnings = append(result.Warnings, fmt.Sprintf("%s (%d) skipped: %v", def.Name, i.Hash, talentErr))
						continue
					}
					talent = &state
				}
				container := "backpack"
				if bucket.Hash == 215593132 {
					container = "postmaster"
				}
				if i.Equipped && def.Equippable && !equipped[name] {
					container = "equipped"
					equipped[name] = true
					if _, e = tx.ExecContext(ctx, `UPDATE items SET container='backpack' WHERE character_id=? AND bucket=? AND container='equipped'`, cid, name); e != nil {
						return result, e
					}
				}
				power := 0
				if i.PrimaryStat != nil {
					power = i.PrimaryStat.Value
				}
				item := GrantItemInput{OwnerAccountID: s.accountID, CharacterID: cid, RuntimeKeyHex: fmt.Sprintf("%016x", key), PublicHash: int64(i.Hash), RawBAPKind: int(def.RawKind), Name: def.Name, Bucket: name, Container: container, PowerLevel: power, StackCount: i.Stack, Locked: i.Locked || i.State&1 != 0}
				if len(questDef.Objectives) == 0 {
					if gearSlot >= 256 {
						return result, fmt.Errorf("import exceeds inventory reference capacity")
					}
					zero := 0
					item.SelectedRef = &SelectedItemReferenceInput{Slot: gearSlot, SelectedCount: 320, Meta0: &i.Stack, Meta1: &zero, Meta2: &zero, Source: "bungie-import"}
					gearSlot++
				}
				if e = grantItemTx(ctx, tx, item, now); e != nil {
					return result, e
				}
				dyes := i.Dyes
				if dyes == nil && i.Equipped {
					for _, equipment := range c.Base.PeerView.Equipment {
						if equipment.Hash == i.Hash {
							dyes = equipment.Dyes
							break
						}
					}
				}
				if dyes != nil {
					visual, visualErr := importDyes(dyes)
					if visualErr != nil {
						result.Warnings = append(result.Warnings, fmt.Sprintf("%s (%d) dyes: %v", def.Name, i.Hash, visualErr))
					} else {
						encoded, _ := json.Marshal(visual)
						if _, e = tx.ExecContext(ctx, `INSERT INTO item_visual_state(item_id,state_json) VALUES(?,?)`, item.RuntimeKeyHex, string(encoded)); e != nil {
							return result, e
						}
					}
				}
				if talent != nil {
					state, _ := json.Marshal(talent)
					if _, e = tx.ExecContext(ctx, `INSERT INTO item_talent_state(item_id,state_json) VALUES(?,?)`, item.RuntimeKeyHex, string(state)); e != nil {
						return result, e
					}
				}

				if len(questDef.Objectives) != 0 {
					if e = importQuestTx(ctx, tx, item, questDef, questValues, now); e != nil {
						return result, e
					}
				}
				if i.State&2 != 0 {
					if _, e = tx.ExecContext(ctx, `INSERT INTO api_item_state(item_id,tracked) VALUES(?,1)`, item.RuntimeKeyHex); e != nil {
						return result, e
					}
				}
				if len(i.Raw) == 0 {
					i.Raw, e = json.Marshal(i)
					if e != nil {
						return result, e
					}
				}
				if len(i.Raw) > 0 {
					if _, e = tx.ExecContext(ctx, `INSERT INTO api_imported_items(item_id,source_json,equip_required_level) VALUES(?,?,?)`, item.RuntimeKeyHex, string(i.Raw), i.EquipRequiredLevel); e != nil {
						return result, e
					}
				}
				if container == "equipped" {
					if _, e = tx.ExecContext(ctx, `INSERT INTO character_equipment(character_id,bucket,item_id,created_at,updated_at) VALUES(?,?,?,?,?) ON CONFLICT(character_id,bucket) DO UPDATE SET item_id=excluded.item_id,updated_at=excluded.updated_at`, cid, name, item.RuntimeKeyHex, now, now); e != nil {
						return result, e
					}
				}
				key++
				result.ImportedItems++
			}
		}
	}
	raw, _ := json.Marshal(snapshot)
	encoded, _ := json.Marshal(result)
	_, e = tx.ExecContext(ctx, `INSERT INTO bungie_imports(membership_type,membership_id,source_character_id,account_id,character_id,snapshot_json,result_json,created_at) VALUES(?,?,?,?,?,?,?,?)`, snapshot.MembershipType, snapshot.MembershipID, c.Base.CharacterID, s.accountID, cid, string(raw), string(encoded), now)
	if e != nil {
		return result, e
	}
	return result, tx.Commit()
}
