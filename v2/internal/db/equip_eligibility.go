package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

// Bungie EquipFailureReason flags. D1 calls bit16 ItemNotOnCharacter;
// newer API documentation calls it ItemWrapped.
// https://bungie-net.github.io/multi/schema_Destiny-EquipFailureReason.html
const (
	EquipUnequippable     = 1
	EquipUniqueRestricted = 2
	EquipFailedUnlock     = 4
	EquipFailedLevel      = 8
	EquipNotOnCharacter   = 16
	EquipNotLoaded        = 32
)

type EquipEligibility struct {
	Reason        int
	RequiredLevel int
	message       string
}

func (e EquipEligibility) Err() error {
	if e.Reason == 0 {
		return nil
	}
	return errors.New(e.message)
}

type equipQuery interface {
	QueryRowContext(context.Context, string, ...any) persistence.Scanner
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// Shared individual checks. Exotic limits are evaluated on the resulting
// loadout separately so multi-item swaps do not depend on request order.
func itemEquipEligibility(ctx context.Context, q equipQuery, item Item, character Character) (EquipEligibility, error) {
	var result EquipEligibility
	var raw string
	err := q.QueryRowContext(ctx, `SELECT state_json FROM item_talent_state WHERE item_id=?`, item.ID).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	if err == nil {
		var talent investment.TalentState
		if err = json.Unmarshal([]byte(raw), &talent); err != nil {
			return result, err
		}
		result.RequiredLevel = talent.RequiredLevel
	}
	reject := func(reason int, message string) {
		result.Reason |= reason
		if result.message == "" {
			result.message = message
		}
	}
	if character.Level < result.RequiredLevel {
		reject(EquipFailedLevel, "character level is too low for this item")
	}
	_, def, known := investment.ResolveAPIItem(uint32(item.PublicHash), uint16(item.RawBAPKind))
	if !known || !def.Equippable {
		reject(EquipUnequippable, "item cannot be equipped by this character")
	}
	if character.ID == "" || item.CharacterID != character.ID || item.OwnerAccountID != character.AccountID ||
		(item.Container != "backpack" && item.Container != "inventory" && item.Container != "equipped") {
		reject(EquipNotOnCharacter, "item not in character inventory")
	}
	class, valid := investment.ParseClass(character.Class)
	if !valid {
		reject(EquipFailedUnlock, "invalid character class")
	} else if known && def.ClassType != int(investment.ClassAny) && def.ClassType != int(class) {
		reject(EquipFailedUnlock, "wrong item class")
	}
	return result, nil
}

func equippedItems(ctx context.Context, q equipQuery, cid string) ([]Item, error) {
	rows, err := q.QueryContext(ctx, `SELECT id,public_hash,raw_bap_kind,bucket FROM items WHERE character_id=? AND container='equipped'`, cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Item
	for rows.Next() {
		var item Item
		if err = rows.Scan(&item.ID, &item.PublicHash, &item.RawBAPKind, &item.Bucket); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func exoticEquipEligibility(items []Item) EquipEligibility {
	groups := map[int]int{}
	for _, item := range items {
		_, def, known := investment.ResolveAPIItem(uint32(item.PublicHash), uint16(item.RawBAPKind))
		if known && def.TierType == investment.TierExotic && item.Bucket != "class_item" &&
			(def.ItemType == investment.ItemTypeArmor || def.ItemType == investment.ItemTypeWeapon) {
			groups[def.ItemType]++
		}
	}
	if groups[investment.ItemTypeArmor] > 1 || groups[investment.ItemTypeWeapon] > 1 {
		return EquipEligibility{Reason: EquipUniqueRestricted, message: "only one exotic weapon and one exotic armor item can be equipped"}
	}
	return EquipEligibility{}
}

// ItemEquipEligibility describes an individual equip on the item's current
// character. Vault items need a transfer first; this is not a destinationless
// promise that any character can equip them. Mutations recheck inside their tx.
func (s *Store) ItemEquipEligibility(ctx context.Context, item Item) (EquipEligibility, error) {
	if item.CharacterID == "" || item.Container == "vault" {
		return EquipEligibility{Reason: EquipNotOnCharacter, message: "item not in character inventory"}, nil
	}
	character, err := s.Character(ctx, item.CharacterID)
	if err != nil {
		return EquipEligibility{}, err
	}
	result, err := itemEquipEligibility(ctx, s.db, item, character)
	if err != nil {
		return result, err
	}
	equipped, err := equippedItems(ctx, s.db, character.ID)
	if err != nil {
		return result, err
	}
	final := []Item{item}
	for _, current := range equipped {
		if current.Bucket != item.Bucket {
			final = append(final, current)
		}
	}
	exotic := exoticEquipEligibility(final)
	result.Reason |= exotic.Reason
	if result.message == "" {
		result.message = exotic.message
	}
	return result, nil
}
