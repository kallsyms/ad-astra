package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// 808045d9 contains twenty 8080183c records. Slots 0..15 are identified
// by the equipment kinds in the hardware character roster. The alternate
// subclass (our class_ability bucket) is inventory, not a second active slot.
var rosterEquipmentSlots = map[string]int{
	"subclass": 0, "helmet": 1, "gauntlets": 2, "chest": 3,
	"legs": 4, "class_item": 5, "primary": 6, "special": 7, "heavy": 8,
	"ship": 9, "vehicle": 10, "ghost": 11, "emblem": 12, "shader": 13,
	"emote": 14, "horn": 15,
}

func writeRosterEquipment(w *SchemaBitWriter, c db.Character, items []db.Item) error {
	var slots [20]equipmentRecord
	for i := range slots {
		slots[i] = equipmentRecord{kind: 0x7fff, pattern: -1, arrangement: -1}
	}
	// The fresh Warlock in hardware frame389 (20260528-235221) has
	// key-zero default ship/Sparrow visuals. These are not inventory grants.
	for slot, kind := range map[int]int{9: 0x8dbd, 10: 0x8dc9} {
		d, ok := investment.APIItemByRawKind(uint16(kind))
		if !ok || d.Visual == nil {
			return fmt.Errorf("missing default vehicle visual %04x", kind)
		}
		slots[slot] = equipmentRecord{kind: kind, pattern: d.Visual.WeaponPattern, arrangement: d.Visual.ArrangementForClass(c.Class)}
	}
	for _, item := range items {
		if item.CharacterID != c.ID || item.OwnerAccountID != c.AccountID || item.Container != "equipped" {
			continue
		}
		slot, ok := rosterEquipmentSlots[item.Bucket]
		if !ok {
			continue
		}
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil || key == 0 || item.RawBAPKind < 0x8000 || item.RawBAPKind > 0xffff {
			return fmt.Errorf("invalid roster equipment %q", item.RuntimeKeyHex)
		}
		if slots[slot].key != 0 {
			return fmt.Errorf("duplicate roster equipment slot %d for %s", slot, c.ID)
		}
		e, err := equipmentRecordForItem(item, items, c.Class)
		if err != nil {
			return err
		}
		slots[slot] = e
	}
	w.WriteBit(true)
	for _, e := range slots {
		e.write(w)
	}
	return nil
}

// 808046bc holds six optional (channel index, palette index) pairs.
func writeEquipmentDyes(w *SchemaBitWriter, dyes []db.ItemDye) {
	w.WriteBit(dyes != nil)
	if dyes == nil {
		return
	}
	for n := range 6 {
		channel, color := -1, -1
		if n < len(dyes) {
			channel, color = dyes[n].PaletteLookupIndex, dyes[n].Color
		}
		w.WriteBit(true)
		w.WriteUint(uint64(channel+128), 8)
		w.WriteBit(true)
		w.WriteUint(uint64(color+32768), 16)
	}
}
