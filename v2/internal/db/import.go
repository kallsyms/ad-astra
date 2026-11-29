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
	CharacterID            string   `json:"characterId"`
	ImportedItems          int      `json:"importedItems"`
	ImportedVaultItems     int      `json:"importedVaultItems"`
	ImportedCurrencies     int      `json:"importedCurrencies"`
	ImportedProgressions   int      `json:"importedProgressions"`
	ImportedActivities     int      `json:"importedActivities"`
	ImportedQuestHistory   int      `json:"importedQuestHistory"`
	AccountAlreadyImported bool     `json:"accountAlreadyImported"`
	Skipped                []uint32 `json:"skippedItemHashes"`
	Warnings               []string `json:"warnings"`
	AlreadyImported        bool     `json:"alreadyImported"`
}

func (s *Store) ImportBungieCharacter(ctx context.Context, snapshot identity.Snapshot) (ImportResult, error) {
	return retryValue(ctx, func(ctx context.Context) (ImportResult, error) {
		return s.importBungieCharacterAttempt(ctx, snapshot)
	})
}

func (s *Store) importBungieCharacterAttempt(ctx context.Context, snapshot identity.Snapshot) (ImportResult, error) {
	var result ImportResult
	if s.accountID == "" {
		return result, errors.New("authenticated account required")
	}
	c := snapshot.Character
	if c.Base.CharacterID == "" || c.Base.MembershipID != snapshot.MembershipID || c.Base.ClassType < 0 || c.Base.ClassType > 2 || c.Level < 1 || c.Level > 40 || c.Base.PowerLevel < 0 {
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
		result.ImportedVaultItems, result.ImportedCurrencies = 0, 0
		result.Warnings = append(result.Warnings, snapshot.Warnings...)
		// Add previously unavailable components without recreating a deleted
		// character, rewinding a live counter, or claiming a quest/reward.
		var live int
		if e = tx.QueryRowContext(ctx, `SELECT count(*) FROM characters WHERE id=? AND account_id=?`, result.CharacterID, s.accountID).Scan(&live); e != nil {
			return result, e
		}
		if live > 0 {
			if e = importProgressionsTx(ctx, tx, snapshot, result.CharacterID, &result); e != nil {
				return result, e
			}
			if e = repairImportedHistoryTx(ctx, tx, result.CharacterID, true); e != nil {
				return result, e
			}
		}
		if e = s.importAccountTx(ctx, tx, snapshot, time.Now().UTC().Format(time.RFC3339Nano), &result); e != nil {
			return result, e
		}
		return result, tx.Commit()
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return result, e
	}

	var oldSelected sql.NullString
	if e = tx.QueryRowContext(ctx, `SELECT selected_character_id FROM accounts WHERE id=?`, s.accountID).Scan(&oldSelected); e != nil {
		return result, e
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	raceCode, knownRace := investment.RaceByHash(c.Base.RaceHash)
	race := ""
	if knownRace {
		race = raceCode.String()
	}
	if race == "" && c.Base.RaceHash == 0 {
		race = "human"
	}
	if race == "" {
		return result, errors.New("unsupported Bungie race")
	}
	gender := "masculine"
	if c.Base.GenderType == int(investment.GenderFeminine) {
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
	progression, _ := json.Marshal(map[string]any{"created_by": "bungie-import", "first_run_cinematics_played": true, "bungie_progression": json.RawMessage(snapshot.Progression), "bungie_source_character_id": c.Base.CharacterID, "bungie_character": c.Raw, "bungie_advisors": snapshot.Advisors, "bungie_activities": snapshot.Activities})
	light := min(c.Base.PowerLevel, investment.MaxLightTakenKing)
	if _, e = tx.ExecContext(ctx, `UPDATE characters SET level=?,light=?,power=?,progression_json=? WHERE id=?`, c.Level, light, light, string(progression), cid); e != nil {
		return result, e
	}
	if oldSelected.Valid && oldSelected.String != "" {
		if _, e = tx.ExecContext(ctx, `UPDATE accounts SET selected_character_id=? WHERE id=?`, oldSelected.String, s.accountID); e != nil {
			return result, e
		}
	}
	// Character creation grants starter items. An import owns exactly the
	// supported exported inventory; omitted/unsupported slots must stay empty.
	if _, e = tx.ExecContext(ctx, `DELETE FROM items WHERE character_id=?`, cid); e != nil {
		return result, e
	}
	result.CharacterID = cid
	result.Skipped = []uint32{}
	result.Warnings = append(appearanceWarnings, snapshot.Warnings...)
	if light != c.Base.PowerLevel {
		result.Warnings = append(result.Warnings, fmt.Sprintf("Character Light reduced from %d to the PS3 Taken King maximum of %d", c.Base.PowerLevel, light))
	}
	if e = s.importItemsTx(ctx, tx, snapshot, snapshot.Inventory, cid, false, now, &result); e != nil {
		return result, e
	}
	if e = rebuildCharacterReferencesTx(ctx, tx, cid, now); e != nil {
		return result, e
	}
	if e = importProgressionsTx(ctx, tx, snapshot, cid, &result); e != nil {
		return result, e
	}
	if e = s.importAccountTx(ctx, tx, snapshot, now, &result); e != nil {
		return result, e
	}
	if e = repairImportedHistoryTx(ctx, tx, cid, true); e != nil {
		return result, e
	}

	raw, _ := json.Marshal(snapshot)
	encoded, _ := json.Marshal(result)
	_, e = tx.ExecContext(ctx, `INSERT INTO bungie_imports(membership_type,membership_id,source_character_id,account_id,character_id,snapshot_json,result_json,created_at) VALUES(?,?,?,?,?,?,?,?)`, snapshot.MembershipType, snapshot.MembershipID, c.Base.CharacterID, s.accountID, cid, string(raw), string(encoded), now)
	if e != nil {
		return result, e
	}
	return result, tx.Commit()
}

func (s *Store) importItemsTx(ctx context.Context, tx *transaction, snapshot identity.Snapshot, inventory identity.Inventory, cid string, shared bool, now string, result *ImportResult) error {
	var e error
	seen := map[string]bool{}
	equipped := map[string]bool{}
	used := map[uint32]int{}
	var vaultCounts map[uint32]int
	if shared {
		vaultCounts = map[uint32]int{}
	}
	// Stable category order makes allocated IDs deterministic for the snapshot.
	for _, category := range []string{"Equippable", "Item", "Invisible", "Currency"} {
		for _, bucket := range inventory.Buckets[category] {
			for _, i := range bucket.Items {
				if i.ID != "" && i.ID != "0" {
					if seen[i.ID] {
						continue
					}
					seen[i.ID] = true
					var exists int
					if e = tx.QueryRowContext(ctx, `SELECT count(*) FROM bungie_item_receipts WHERE membership_type=? AND membership_id=? AND source_item_id=?`, snapshot.MembershipType, snapshot.MembershipID, i.ID).Scan(&exists); e != nil {
						return e
					}
					if exists != 0 {
						continue
					}
				}
				def, ok := investment.APIItemByHash(i.Hash)
				// This catalog is joined against the active PS3 package kind table,
				// not the full final D1 manifest. Never alias a newer item by name:
				// e.g. Year 1 and Rise of Iron Gjallarhorn have distinct hashes.
				if !ok {
					result.Skipped = append(result.Skipped, i.Hash)
					result.Warnings = append(result.Warnings, fmt.Sprintf("Item %d skipped: unavailable in the PS3 Taken King item catalog", i.Hash))
					continue
				}
				name := investment.BucketName(def.BucketHash)
				if name == "" || i.Stack < 1 || i.Stack > def.MaxStack {
					result.Skipped = append(result.Skipped, i.Hash)
					continue
				}
				var questDef investment.QuestDefinition
				var questValues [8]int32
				if shared && (name == "quest" || name == "bounty") {
					result.Skipped = append(result.Skipped, i.Hash)
					result.Warnings = append(result.Warnings, "Shared quest/bounty item has no character owner")
					continue
				}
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
				var vaultLayoutHash uint32
				if shared {
					container = "vault"
					vaultLayoutHash = investment.VaultBucketHash(name)
					layout, _ := investment.InventoryLayout(vaultLayoutHash)
					// Count both account and vault source batches, including earlier imports.
					count, loaded := vaultCounts[vaultLayoutHash]
					if !loaded {
						var err error
						count, err = vaultBucketCountTx(ctx, tx, s.accountID, vaultLayoutHash)
						if err != nil {
							return err
						}
						vaultCounts[vaultLayoutHash] = count
					}
					if count >= layout.Capacity {
						return fmt.Errorf("import exceeds vault bucket %d capacity", vaultLayoutHash)
					}
				}
				if bucket.Hash == investment.BucketLostItems {
					container = "postmaster"
				}
				if !shared && i.Equipped && def.Equippable && !equipped[name] {
					container = "equipped"
					equipped[name] = true
					if _, e = tx.ExecContext(ctx, `DELETE FROM items WHERE character_id=? AND bucket=? AND container='equipped'`, cid, name); e != nil {
						return e
					}
				}
				power := 0
				if i.PrimaryStat != nil && i.PrimaryStat.Value > 0 {
					power = i.PrimaryStat.Value
				}
				if def.ContributesToLight() && power > investment.MaxLightTakenKing {
					result.Warnings = append(result.Warnings, fmt.Sprintf("%s (%d, source item %s): Attack/Defense reduced from %d to the PS3 Taken King maximum of %d", def.Name, i.Hash, i.ID, power, investment.MaxLightTakenKing))
					power = investment.MaxLightTakenKing
				}
				key, err := nextItemRuntimeKeyTx(ctx, tx)
				if err != nil {
					return err
				}
				item := GrantItemInput{OwnerAccountID: s.accountID, CharacterID: cid, RuntimeKeyHex: fmt.Sprintf("%016x", key), PublicHash: int64(i.Hash), RawBAPKind: int(def.RawKind), Name: def.Name, Bucket: name, Container: container, PowerLevel: power, StackCount: i.Stack, Locked: i.Locked || i.State&investment.ItemStateLocked != 0}
				if !shared {
					layoutHash := def.BucketHash
					if container == "postmaster" {
						layoutHash = investment.BucketLostItems
					}
					layout, ok := investment.InventoryLayout(layoutHash)
					if !ok || layout.Shared {
						return fmt.Errorf("missing character inventory layout for %d", layoutHash)
					}
					if used[layoutHash] >= layout.Capacity {
						return fmt.Errorf("import exceeds %s reference capacity", name)
					}
					gearSlot := layout.Start + used[layoutHash]
					zero := 0
					item.SelectedRef = &SelectedItemReferenceInput{Slot: gearSlot, Meta0: &i.Stack, Meta2: &zero, Source: "bungie-import"}
					used[layoutHash]++
				}
				if e = grantItemWithPoliciesTx(ctx, tx, item, now, false, true, grantDeliveryBaseline); e != nil {
					return e
				}
				dyes := i.Dyes
				if dyes == nil && i.Equipped {
					for _, equipment := range snapshot.Character.Base.PeerView.Equipment {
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
							return e
						}
					}
				}
				if talent != nil {
					state, _ := json.Marshal(talent)
					if _, e = tx.ExecContext(ctx, `INSERT INTO item_talent_state(item_id,state_json) VALUES(?,?) ON CONFLICT(item_id) DO UPDATE SET state_json=excluded.state_json`, item.RuntimeKeyHex, string(state)); e != nil {
						return e
					}
				}

				if len(questDef.Objectives) != 0 {
					if e = importQuestTx(ctx, tx, item, questDef, questValues, now); e != nil {
						return e
					}
				}
				if i.State&investment.ItemStateTracked != 0 {
					if _, e = tx.ExecContext(ctx, `INSERT INTO api_item_state(item_id,tracked) VALUES(?,1)`, item.RuntimeKeyHex); e != nil {
						return e
					}
				}
				if len(i.Raw) == 0 {
					i.Raw, e = json.Marshal(i)
					if e != nil {
						return e
					}
				}
				if len(i.Raw) > 0 {
					if _, e = tx.ExecContext(ctx, `INSERT INTO api_imported_items(item_id,source_json,equip_required_level) VALUES(?,?,?)`, item.RuntimeKeyHex, string(i.Raw), i.EquipRequiredLevel); e != nil {
						return e
					}
				}
				if container == "equipped" {
					if _, e = tx.ExecContext(ctx, `INSERT INTO character_equipment(character_id,bucket,item_id,created_at,updated_at) VALUES(?,?,?,?,?) ON CONFLICT(character_id,bucket) DO UPDATE SET item_id=excluded.item_id,updated_at=excluded.updated_at`, cid, name, item.RuntimeKeyHex, now, now); e != nil {
						return e
					}
				}
				if i.ID != "" && i.ID != "0" {
					if _, e = tx.ExecContext(ctx, `INSERT INTO bungie_item_receipts(membership_type,membership_id,source_item_id,runtime_key_hex) VALUES(?,?,?,?)`, snapshot.MembershipType, snapshot.MembershipID, i.ID, item.RuntimeKeyHex); e != nil {
						return e
					}
				}
				result.ImportedItems++
				if shared {
					vaultCounts[vaultLayoutHash]++
					result.ImportedVaultItems++
				}
			}
		}
	}
	return nil
}

// Import history survives character deletion: a source can be imported only once
// per environment, even after its local character has been removed.
type BungieImportSource struct {
	MembershipType int    `json:"membershipType"`
	MembershipID   string `json:"membershipId"`
	CharacterID    string `json:"characterId"`
}

func (s *Store) BungieImportSources(ctx context.Context) ([]BungieImportSource, error) {
	if s.accountID == "" {
		return nil, errors.New("authenticated account required")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT membership_type,membership_id,source_character_id FROM bungie_imports WHERE account_id=? ORDER BY membership_type,membership_id,source_character_id`, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sources := []BungieImportSource{}
	for rows.Next() {
		var source BungieImportSource
		if err := rows.Scan(&source.MembershipType, &source.MembershipID, &source.CharacterID); err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}
	return sources, rows.Err()
}
