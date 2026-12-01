package investment

import (
	_ "embed"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// One public item hash per compact native index in CUSA00219 01.33, indexed
// from zero. Regenerate with tools/ps4/item_index.py --hash-order.
//
//go:embed orbis56578_items.txt
var orbisItemOrder string

//go:embed orbis56578_history.txt
var orbisHistoryOrder string

var orbisHistoryIndices = sync.OnceValue(func() map[uint32]int16 { return orbisIndices(orbisHistoryOrder) })
var orbisItemIndices = sync.OnceValue(func() map[uint32]int16 { return orbisIndices(orbisItemOrder) })

func orbisIndices(order string) map[uint32]int16 {
	indices := make(map[uint32]int16)
	for row := range strings.Lines(order) {
		hash, err := strconv.ParseUint(strings.TrimSuffix(row, "\n"), 10, 32)
		if err != nil || len(indices) > 32767 {
			panic("invalid embedded Orbis index")
		}
		if _, exists := indices[uint32(hash)]; exists {
			panic("duplicate embedded Orbis hash")
		}
		indices[uint32(hash)] = int16(len(indices))
	}
	return indices
}

func OrbisItemIndex(publicHash uint32) (int16, bool) {
	index, present := orbisItemIndices()[publicHash]
	return index, present
}

// OrbisCharacterHistory projects earned values by public flag hash to the
// 2,560-slot native array. Flags without a counterpart remain uninitialized.
func OrbisCharacterHistory(previous []uint8) []uint8 {
	history := make([]uint8, 2560)
	indices := orbisHistoryIndices()
	for _, definition := range loadUnlockFlagIndex().definitions {
		if slot, ok := indices[definition.PublicHash]; ok && definition.SourceSlot < len(previous) {
			history[slot] = previous[definition.SourceSlot]
		}
	}
	return history
}

type OrbisProgression struct {
	PublicHash uint32
	Index      int16
}

//go:embed orbis56578_progressions.csv
var orbisProgressionCSV string

var orbisProgressions = sync.OnceValue(func() []OrbisProgression {
	var rows []OrbisProgression
	for row := range strings.Lines(orbisProgressionCSV) {
		hash, index, ok := strings.Cut(strings.TrimSpace(row), ",")
		h, e1 := strconv.ParseUint(hash, 10, 32)
		i, e2 := strconv.ParseInt(index, 10, 16)
		if !ok || e1 != nil || e2 != nil || i < 0 || len(rows) >= 127 {
			panic("invalid embedded progression index")
		}
		rows = append(rows, OrbisProgression{uint32(h), int16(i)})
	}
	return rows
})

//go:embed orbis56578_activities.txt
var orbisActivityOrder string

var orbisActivityIndices = sync.OnceValue(func() map[uint32]int16 { return orbisIndices(orbisActivityOrder) })

func OrbisActivityIndex(publicHash uint32) (int16, bool) {
	i, ok := orbisActivityIndices()[publicHash]
	return i, ok
}

func OrbisProgressions() []OrbisProgression { return slices.Clone(orbisProgressions()) }
