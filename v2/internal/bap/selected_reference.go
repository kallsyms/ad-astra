package bap

import (
	"fmt"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	selectedReferenceArraySlotCount = investment.SelectedReferenceCapacity
	selectedReferenceArrayStartBit  = 0x26
	selectedReferenceTopFieldCount  = 18
	selectedReferenceFirstTailField = 4
	selectedReferenceInt32Bias      = 0x80000000
	selectedCharacterResourceKey    = 0x200000000ef35ec8
)

type SelectedReferenceEntry struct {
	Slot int
	// Kind is the reference's compact installed kind, separate from item RawKind.
	// A native tooltip control changes the name, flavor text and icon.
	Kind *uint16
	Key  *uint64
	// Meta[1] is the item order at native entry +0x14. The other fields
	// retain their existing representation.
	Meta [3]*int32
}

func BuildSelectedReferenceDeltaBody(nextItemOrder uint32, entries []SelectedReferenceEntry) ([]byte, error) {
	return buildSelectedReferenceDeltaBody(&nextItemOrder, entries)
}

// Removal changes membership without publishing the independent +0x30 header.
func BuildSelectedReferenceEntriesBody(entries []SelectedReferenceEntry) ([]byte, error) {
	return buildSelectedReferenceDeltaBody(nil, entries)
}
func buildSelectedReferenceDeltaBody(nextItemOrder *uint32, entries []SelectedReferenceEntry) ([]byte, error) {
	if nextItemOrder != nil && *nextItemOrder > 0x7fffffff {
		return nil, fmt.Errorf("selected reference next item order %d exceeds biased i32 max", *nextItemOrder)
	}
	slotEntries := make(map[int]SelectedReferenceEntry, len(entries))
	for _, entry := range entries {
		if entry.Slot < 0 || entry.Slot >= selectedReferenceArraySlotCount {
			return nil, fmt.Errorf("selected reference slot %d out of range 0..%d", entry.Slot, selectedReferenceArraySlotCount-1)
		}
		if _, exists := slotEntries[entry.Slot]; exists {
			return nil, fmt.Errorf("duplicate selected reference slot %d", entry.Slot)
		}
		slotEntries[entry.Slot] = entry
	}

	var w SchemaBitWriter
	// 0x80801743 -> 0x80801714 starts directly at the nested selected row.
	w.WriteBit(false) // root.0.0 absent
	w.WriteBit(false) // root.0.1 absent
	w.WriteBit(false) // root.0.2 absent
	w.WriteBit(true)  // root.0.3 present

	w.WriteBit(nextItemOrder != nil) // root.0.3.0 optional next item order (+0x30)
	if nextItemOrder != nil {
		w.WriteUint(uint64(selectedReferenceInt32Bias+*nextItemOrder), 32)
	}
	w.WriteBit(true) // root.0.3.1 array present

	for slot := 0; slot < selectedReferenceArraySlotCount; slot++ {
		entry, ok := slotEntries[slot]
		if !ok {
			for field := 0; field < 5; field++ {
				w.WriteBit(false)
			}
			continue
		}
		entry.writeTo(&w)
	}

	for field := selectedReferenceFirstTailField; field < selectedReferenceTopFieldCount; field++ {
		w.WriteBit(false)
	}
	return w.Bytes(), nil
}

func (entry SelectedReferenceEntry) writeTo(w *SchemaBitWriter) {
	writeOptionalSelectedUint16(w, entry.Kind)
	writeOptionalSelectedUint64(w, entry.Key)
	writeOptionalSelectedBiasedInt32(w, entry.Meta[0])
	writeOptionalSelectedBiasedInt32(w, entry.Meta[1])
	writeOptionalSelectedBiasedInt32(w, entry.Meta[2])
}

func writeOptionalSelectedUint16(w *SchemaBitWriter, value *uint16) {
	if value == nil {
		w.WriteBit(false)
		return
	}
	w.WriteBit(true)
	w.WriteUint(uint64(*value), 16)
}

func writeOptionalSelectedUint64(w *SchemaBitWriter, value *uint64) {
	if value == nil {
		w.WriteBit(false)
		return
	}
	w.WriteBit(true)
	w.WriteUint(*value, 64)
}

func writeOptionalSelectedBiasedInt32(w *SchemaBitWriter, value *int32) {
	if value == nil {
		w.WriteBit(false)
		return
	}
	w.WriteBit(true)
	w.WriteUint(uint64(uint32(int64(*value)+selectedReferenceInt32Bias)), 32)
}
