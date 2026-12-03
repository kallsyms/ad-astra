package bap

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Selected metadata contains capture-time acquisition notifications, timers,
// ancillary counters and cached display values. Optional fields without an
// implemented state owner are omitted, rather than attributed to this player.
// Activity preparation (6) is owned by the live activity adapter.
func writeStoredSelectedMetadata(w *SchemaBitWriter, field int, c db.Character, progress [][3]int32, items []db.Item) bool {
	switch field {
	case 4, 9, 10, 13, 14, 15, 16:
		w.WriteBit(false)
		return true
	case 17:

		w.WriteBit(true)
		for _, value := range []int{c.Level, c.Light} {
			w.WriteBit(true)
			w.WriteUint(uint64(uint32(value)^0x80000000), 32)
		}
		writeStoredDisplay(w, c, progress, items)
		return true
	}
	return false
}

func storedLevelFraction(progress [][3]int32) float32 {
	if d, ok := investment.ProgressionByHash(investment.ProgressionCharacterLevel); ok && d.Slot < len(progress) {
		_, current, next := d.Rank(int64(progress[d.Slot][0]))
		if next > 0 {
			return float32(current) / float32(next)
		}
	}
	return 0
}

// 80801923 caches fractional level, Grimoire score and the equipped emblem's
// compact kind. The full world record carries the same structure at root.4.
func writeStoredDisplay(w *SchemaBitWriter, c db.Character, progress [][3]int32, items []db.Item) {
	w.WriteBit(true)
	display := storedCharacterDisplay(c, progress, items)
	display.WriteTo(w)
}

func projectStoredWorldMetadata(body []byte, c db.Character, progress [][3]int32, items []db.Item, talents []db.ItemTalentState, complete ...bool) ([]byte, error) {
	replace := replaceSchemaPath
	if len(complete) > 0 && complete[0] {
		replace = setSchemaPath
	}
	var w SchemaBitWriter
	for range 3 {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	w.WriteBit(true)
	w.WriteUint(uint64(uint32(c.Level)^0x80000000), 32)
	fractional := float32(c.Level) + storedLevelFraction(progress)
	for _, value := range []float32{fractional, characterEffectiveRank(fractional, c.Light), float32(c.Light)} {
		w.WriteBit(true)
		w.WriteUint(uint64(math.Float32bits(value)), 32)
	}
	for range 12 {
		w.WriteBit(false)
	}
	writeStoredDisplay(&w, c, progress, items)
	replacement := w.Bytes()
	var err error
	for field := range 4 {
		body, err = replace(body, replacement, SchemaWorldCharacter, 3, field)
		if err != nil {
			return nil, err
		}
	}
	body, err = replace(body, replacement, SchemaWorldCharacter, 4)
	if err != nil {
		return nil, err
	}
	// Build current Light, active talents and raw equipped-weapon stat tables.
	// Other aggregate modifiers remain omitted; no captured player totals
	// are allowed to survive an equipment change.
	perks := []int16{}
	seenPerks := map[int16]bool{}
	patterns := [5]int8{-1, -1, -1, -1, -1}
	equipped := map[string]bool{}
	for _, item := range items {
		if _, hasSlot := rosterEquipmentSlots[item.Bucket]; hasSlot && item.Container == "equipped" {
			equipped[item.RuntimeKeyHex] = true
		}
	}
	for _, talent := range talents {
		if !equipped[talent.RuntimeKeyHex] {
			continue
		}
		for _, perk := range investment.ActivePassivePerks(talent.State) {
			if !seenPerks[perk] {
				perks = append(perks, perk)
				seenPerks[perk] = true
			}
		}
		for slot, pattern := range investment.ActiveAbilityPatterns(talent.State) {
			if pattern >= 0 {
				patterns[slot] = pattern
			}
		}
	}
	if len(perks) > 16 {
		return nil, fmt.Errorf("active sandbox perks exceed native capacity")
	}
	weaponStats := map[int][]investment.NativeStat{}
	for _, item := range items {
		if item.Container != "equipped" {
			continue
		}
		field := map[string]int{"primary": 13, "special": 14, "heavy": 15}[item.Bucket]
		if field != 0 {
			weaponStats[field] = investment.BaseWeaponStats(uint16(item.RawBAPKind), item.PowerLevel)
		}
	}
	var stats SchemaBitWriter
	for range 3 {
		stats.WriteBit(false)
	}
	stats.WriteBit(true)
	for field := range 16 {
		stats.WriteBit(field == 4 || field == 9 || field >= 12)
		if field == 4 {
			writeAbilityPatternSlots(&stats, worldAbilitySlots{patterns: patterns})
			continue
		}
		if field == 9 {
			for i := range 16 {
				perk := int16(-1)
				if i < len(perks) {
					perk = perks[i]
				}
				stats.WriteBit(true)
				stats.WriteUint(uint64(int32(perk)+32768), 16)
			}
			continue
		}
		if field >= 13 {
			if err := writeWeaponStatVector(&stats, weaponStats[field]); err != nil {
				return nil, err
			}
			continue
		}
		if field != 12 {
			continue
		}
		for slot := range 16 {
			id, value := int64(-1), int64(0)
			if slot == 0 {
				id, value = 0, int64(c.Light)
			}
			stats.WriteBit(true)
			stats.WriteUint(uint64(id+128), 8)
			stats.WriteBit(true)
			stats.WriteUint(uint64(value+0x80000000), 32)
		}
	}
	stats.WriteBit(false)
	for _, field := range []int{4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15} {
		body, err = replace(body, stats.Bytes(), SchemaWorldCharacter, 3, field)
		if err != nil {
			return nil, err
		}
	}
	return body, nil
}

func writeWeaponStatVector(writer *SchemaBitWriter, values []investment.NativeStat) error {
	if len(values) > 16 {
		return fmt.Errorf("weapon stats exceed native capacity")
	}
	for index := range 16 {
		stat := investment.NativeStat{Index: -1}
		if index < len(values) {
			stat = values[index]
		}
		writer.WriteBit(true)
		writer.WriteUint(uint64(uint8(stat.Index)^0x80), 8)
		writer.WriteBit(true)
		writer.WriteUint(uint64(uint32(stat.Value)^0x80000000), 32)
	}
	return nil
}

type worldAbilitySlots struct {
	patterns [5]int8
	// Only one qualified exclusive-set modifier is published per slot.
	modifiers [5]uint32
}

// The executable descriptors match in both builds: five 8080196c slots, each
// with a signed byte and sixteen 32-bit modifier hashes (80805ba4).
func writeAbilityPatternSlots(w *SchemaBitWriter, abilities worldAbilitySlots) {
	for slot, pattern := range abilities.patterns {
		w.WriteBit(true)
		w.WriteUint(uint64(int(pattern)+128), 8)
		w.WriteBit(true)
		for index := range 16 {
			hash := uint32(EmptyDefinitionHash)
			if index == 0 && abilities.modifiers[slot] != 0 {
				hash = abilities.modifiers[slot]
			}
			w.WriteUint(uint64(hash), 32)
		}
	}
}
