package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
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
	if snapshot.MembershipID == "" || !investment.IsBungieImportMembershipType(snapshot.MembershipType) || c.Base.CharacterID == "" || c.Base.MembershipID != snapshot.MembershipID || c.Base.ClassType < 0 || c.Base.ClassType > 2 || c.Base.GenderType < 0 || c.Base.GenderType > 1 || c.Level < 1 || c.Level > 40 || c.Base.PowerLevel < 0 {
		return result, errors.New("invalid Bungie character")
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return result, e
	}
	defer tx.Rollback()
	if e = lockAccountTx(ctx, tx, s.accountID); e != nil {
		return result, e
	}
	// Reserve ownership even when Bungie exported only character data. The
	// same membership can provide its account snapshot on a later retry.
	if _, e = tx.ExecContext(ctx, `INSERT INTO bungie_account_imports(membership_type,membership_id,account_id) VALUES(?,?,?) ON CONFLICT DO NOTHING`, snapshot.MembershipType, snapshot.MembershipID, s.accountID); e != nil {
		return result, e
	}
	var memberOwner string
	e = tx.QueryRowContext(ctx, `SELECT account_id FROM bungie_account_imports WHERE membership_type=? AND membership_id=?`, snapshot.MembershipType, snapshot.MembershipID).Scan(&memberOwner)
	if errors.Is(e, sql.ErrNoRows) || e == nil && memberOwner != s.accountID {
		return result, errors.New("source membership or destination account is already bound to another import")
	}
	if e != nil {
		return result, e
	}
	var owner, previous string
	e = tx.QueryRowContext(ctx, `SELECT account_id,result_json FROM bungie_imports WHERE membership_type=? AND membership_id=? AND source_character_id=?`, snapshot.MembershipType, snapshot.MembershipID, c.Base.CharacterID).Scan(&owner, &previous)
	if e == nil {
		if owner != s.accountID {
			return result, errors.New("character was already imported to another account in this environment")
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
			if e = applyImportedHistoryTx(ctx, tx, result.CharacterID); e != nil {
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
	if c.Base.RaceHash == 0 && c.Base.RaceType >= 0 && c.Base.RaceType <= int(investment.RaceExo) {
		race = investment.Race(c.Base.RaceType).String()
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
	// Imported characters use the same native scalar defaults. Their history
	// and inventory come exclusively from exported facts and items.
	profile := nativeCharacterProfile()
	profile["native_history"] = make([]uint8, investment.HistoryEntryCount)
	profile["created_by"] = "bungie-import"
	profile["first_run_cinematics_played"] = true
	profile["bungie_source_character_id"] = c.Base.CharacterID
	profile["bungie_character"] = c.Raw
	profile["bungie_progression"] = snapshot.Progression
	profile["bungie_advisors"] = snapshot.Advisors
	profile["bungie_activities"] = snapshot.Activities
	input := CreateCharacterInput{AccountID: s.accountID, Class: []string{"titan", "hunter", "warlock"}[c.Base.ClassType], Race: race, Gender: gender, AppearanceJSON: appearance}
	cid, e := s.createCharacterTx(ctx, tx, input, now, profile, nil)
	if e != nil {
		return result, e
	}
	light := min(c.Base.PowerLevel, investment.MaxLightRiseOfIron)
	if _, e = tx.ExecContext(ctx, `UPDATE characters SET level=?,light=?,power=? WHERE id=?`, c.Level, light, light, cid); e != nil {
		return result, e
	}
	if oldSelected.Valid && oldSelected.String != "" {
		if _, e = tx.ExecContext(ctx, `UPDATE accounts SET selected_character_id=? WHERE id=?`, oldSelected.String, s.accountID); e != nil {
			return result, e
		}
	}
	result.CharacterID = cid
	result.Skipped = []uint32{}
	result.Warnings = append(appearanceWarnings, snapshot.Warnings...)
	if light != c.Base.PowerLevel {
		result.Warnings = append(result.Warnings, fmt.Sprintf("Character Light reduced from %d to the PS4 Rise of Iron maximum of %d", c.Base.PowerLevel, light))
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
	if e = applyImportedHistoryTx(ctx, tx, cid); e != nil {
		return result, e
	}

	raw, e := json.Marshal(snapshot)
	if e != nil {
		return result, e
	}
	encoded, e := json.Marshal(result)
	if e != nil {
		return result, e
	}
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
	vaultCounts := map[uint32]int{}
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
				_, installed := investment.OrbisItemIndex(i.Hash)
				if !ok || !installed {
					result.Skipped = append(result.Skipped, i.Hash)
					result.Warnings = append(result.Warnings, fmt.Sprintf("Item %d skipped: unavailable in the installed PS4 item catalog", i.Hash))
					continue
				}
				name := investment.BucketName(def.BucketHash)
				if name == "" || i.Stack < 1 || i.Stack > def.MaxStack {
					result.Skipped = append(result.Skipped, i.Hash)
					continue
				}
				nativeBucket, supportedBucket := investment.OrbisInventoryLayout(def.BucketHash)
				if !supportedBucket {
					result.Skipped = append(result.Skipped, i.Hash)
					result.Warnings = append(result.Warnings, fmt.Sprintf("%s (%d) skipped: bucket %d is unavailable", def.Name, i.Hash, def.BucketHash))
					continue
				}
				accountOwned := shared || nativeBucket.Shared
				ownerCharacter := cid
				if accountOwned {
					ownerCharacter = ""
				}
				var questDef investment.QuestDefinition
				var questValues [8]int32
				if accountOwned && (name == "quest" || name == "bounty") {
					result.Skipped = append(result.Skipped, i.Hash)
					result.Warnings = append(result.Warnings, "Shared quest/bounty item has no character owner")
					continue
				}
				if name == "quest" || name == "bounty" {
					var nativeObjectives bool
					questDef, nativeObjectives = investment.OrbisQuestByPublicHash(i.Hash)
					supported := nativeObjectives
					if !nativeObjectives {
						questDef, supported = investment.QuestByRawKind(def.RawKind)
					}
					var questErr error
					if !supported || questDef.PublicHash != i.Hash {
						questErr = fmt.Errorf("no matching objective definition")
					} else {
						questValues, questErr = importedQuestProgress(i, questDef)
					}
					if questErr != nil {
						result.Skipped = append(result.Skipped, i.Hash)
						result.Warnings = append(result.Warnings, fmt.Sprintf("%s (%d): %v", def.Name, i.Hash, questErr))
						continue
					}
					if !nativeObjectives {
						result.Warnings = append(result.Warnings, fmt.Sprintf("%s (%d): objective progress imported, but its PS4 display mapping is unavailable", def.Name, i.Hash))
					}
				}
				if i.ItemLevel < 0 || i.ItemLevel > math.MaxInt32 || i.EquipRequiredLevel < 0 || i.EquipRequiredLevel > 40 || i.QualityLevel < 0 || i.QualityLevel > math.MaxInt16 {
					return fmt.Errorf("item %d has out-of-range creation parameters", i.Hash)
				}
				talent, talentWarning := importItemTalentState(i, def)
				if talentWarning != "" {
					result.Warnings = append(result.Warnings, fmt.Sprintf("%s (%d, source item %s): %s", def.Name, i.Hash, i.ID, talentWarning))
				}
				container := "backpack"
				var vaultLayoutHash uint32
				if accountOwned {
					container = "vault"
					vaultLayoutHash = investment.VaultBucketHash(name)
					if nativeBucket.Shared && (i.ID == "" || i.ID == "0") {
						// Account-wide records can recur in character and account
						// bucket lists without an instance ID.
						var n int
						if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE owner_account_id=? AND public_hash=? AND container='vault'`, s.accountID, i.Hash).Scan(&n); err != nil {
							return err
						}
						if n != 0 {
							continue
						}
					}
					layout, _ := investment.OrbisInventoryLayout(vaultLayoutHash)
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
				if !accountOwned && bucket.Hash == investment.BucketLostItems {
					container = "postmaster"
				}
				if !accountOwned && i.Equipped && def.Equippable && !equipped[name] {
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
				if def.ContributesToLight() && power > investment.MaxLightRiseOfIron {
					result.Warnings = append(result.Warnings, fmt.Sprintf("%s (%d, source item %s): Attack/Defense reduced from %d to the PS4 Rise of Iron maximum of %d", def.Name, i.Hash, i.ID, power, investment.MaxLightRiseOfIron))
					power = investment.MaxLightRiseOfIron
				}
				key, err := nextItemRuntimeKeyTx(ctx, tx)
				if err != nil {
					return err
				}
				item := GrantItemInput{OwnerAccountID: s.accountID, CharacterID: ownerCharacter, RuntimeKeyHex: fmt.Sprintf("%016x", key), PublicHash: int64(i.Hash), RawBAPKind: int(def.RawKind), Name: def.Name, Bucket: name, Container: container, PowerLevel: power, StackCount: i.Stack, Locked: i.Locked || i.State&investment.ItemStateLocked != 0}
				item.NativeCreation = &investment.ItemCreationParameters{ItemLevel: int32(i.ItemLevel), RequiredLevel: int32(i.EquipRequiredLevel), QualityLevel: int16(i.QualityLevel)}
				if !accountOwned {
					layoutHash := def.BucketHash
					if container == "postmaster" {
						layoutHash = investment.BucketLostItems
					}
					layout, ok := investment.InventoryLayout(layoutHash)
					if !ok || layout.Shared {
						return fmt.Errorf("missing character inventory layout for %d", layoutHash)
					}
					nativeLayout, available := investment.OrbisInventoryLayout(layoutHash)
					if !available || used[layoutHash] >= min(layout.Capacity, nativeLayout.Capacity) {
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
				if dyes == nil && container == "equipped" {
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
				source, err := importedItemSource(i, dyes)
				if err != nil {
					return err
				}
				if _, e = tx.ExecContext(ctx, `INSERT INTO api_imported_items(item_id,source_json,equip_required_level) VALUES(?,?,?)`, item.RuntimeKeyHex, string(source), i.EquipRequiredLevel); e != nil {
					return e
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
				if accountOwned {
					vaultCounts[vaultLayoutHash]++
					result.ImportedVaultItems++
				}
			}
		}
	}
	return nil
}

// Retain owned items and their creation inputs even when their exported roll
// cannot be represented. The sentinel prevents granting a default roll in
// place of a missing or incompatible source roll.
func importItemTalentState(item identity.Item, def investment.APIItemDefinition) (*investment.TalentState, string) {
	if def.TalentGridHash == 0 && item.TalentGridHash == 0 {
		return nil, ""
	}
	blank := investment.TalentState{
		Grid: -1, Progression: -1, ItemLevel: item.ItemLevel,
		RequiredLevel: item.EquipRequiredLevel, QualityLevel: item.QualityLevel,
	}
	for i := range blank.Abilities {
		blank.Abilities[i] = [3]int8{-1, -1, -1}
	}
	if item.TalentGridHash != 0 && item.TalentGridHash != def.TalentGridHash {
		return &blank, "source talent grid differs from the installed item definition; original roll retained in the source record"
	}
	if _, known := investment.TalentGridByHash(def.TalentGridHash); !known {
		return &blank, fmt.Sprintf("talent grid %d retained in the source record; gameplay talents are unavailable", def.TalentGridHash)
	}
	state, err := importTalents(item, def)
	if err != nil {
		return &blank, fmt.Sprintf("%v; original roll retained in the source record", err)
	}
	if _, _, qualified := investment.OrbisTalentIndices(def.TalentGridHash); !qualified {
		return &state, fmt.Sprintf("exported roll retained; PS4 gameplay talent fields are unverified for grid %d", def.TalentGridHash)
	}
	return &state, ""
}

// Keep the upstream item fields for the companion API. Bungie sometimes
// supplies dyes only in the selected character's equipped peer view.
func importedItemSource(item identity.Item, dyes []identity.Dye) ([]byte, error) {
	if len(item.Raw) == 0 {
		item.Dyes = dyes
		return json.Marshal(item)
	}
	if dyes == nil || item.Dyes != nil {
		return item.Raw, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(item.Raw, &fields); err != nil || fields == nil {
		return nil, fmt.Errorf("invalid exported item %d", item.Hash)
	}
	value, err := json.Marshal(dyes)
	if err != nil {
		return nil, err
	}
	fields["dyes"] = value
	return json.Marshal(fields)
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
