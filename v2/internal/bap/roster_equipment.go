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
	type entry struct {
		key                        uint64
		dyes                       []db.ItemDye
		kind, pattern, arrangement int
	}
	var slots [20]entry
	for i := range slots {
		slots[i] = entry{kind: 0x7fff, pattern: -1, arrangement: -1}
	}
	// The fresh Warlock in hardware frame389 (20260528-235221) has
	// key-zero default ship/Sparrow visuals. These are not inventory grants.
	for slot, kind := range map[int]int{9: 0x8dbd, 10: 0x8dc9} {
		d, ok := investment.APIItemByRawKind(uint16(kind))
		if !ok || d.Visual == nil {
			return fmt.Errorf("missing default vehicle visual %04x", kind)
		}
		slots[slot] = entry{kind: kind, pattern: d.Visual.WeaponPattern, arrangement: d.Visual.ArrangementForClass(c.Class)}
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
		e := entry{key: key, kind: item.RawBAPKind, pattern: -1, arrangement: -1, dyes: resolvedEquipmentDyes(item, items)}
		if d, ok := investment.APIItemByRawKind(uint16(item.RawBAPKind)); ok && d.Visual != nil {
			e.pattern, e.arrangement = d.Visual.WeaponPattern, d.Visual.ArrangementForClass(c.Class)
		}
		if e.pattern < -1 || e.pattern > 32767 || e.arrangement < -1 || e.arrangement > 32767 {
			return fmt.Errorf("invalid visual indices for roster equipment %04x", item.RawBAPKind)
		}
		slots[slot] = e
	}
	w.WriteBit(true)
	for _, e := range slots {
		w.WriteBit(true)
		w.WriteUint(e.key, 64)
		for _, v := range []int{e.kind, 0x8000 + e.pattern, 0x8000 + e.arrangement} {
			w.WriteBit(true)
			w.WriteUint(uint64(v), 16)
		}
		// 80801069 initial metadata: the captured FNV offset-basis value
		// and zero. Presence matters for loading a fresh preview; the full
		// semantics of this pair are not yet established.
		w.WriteBit(true)
		w.WriteBit(true)
		w.WriteUint(EmptyDefinitionHash, 32)
		w.WriteBit(true)
		w.WriteUint(0x80000000, 32)
		writeEquipmentDyes(w, e.dyes)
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
			channel, color = dyes[n].Channel, dyes[n].Color
		}
		w.WriteBit(true)
		w.WriteUint(uint64(channel+128), 8)
		w.WriteBit(true)
		w.WriteUint(uint64(color+32768), 16)
	}
}
