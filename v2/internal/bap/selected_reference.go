package bap

import "fmt"

const (
	selectedReferenceArraySlotCount = 0x140
	selectedReferenceArrayStartBit  = 0x26
	selectedReferenceTopFieldCount  = 18
	selectedReferenceFirstTailField = 4
	selectedReferenceCountBias      = 0x80000000
	selectedCharacterResourceKey    = 0x200000000ef35ec8
)

type SelectedReferenceEntry struct {
	Slot int
	Kind *uint16
	Key  *uint64
	Meta [3]*int32
}

func BuildSelectedReferenceDeltaBody(count uint32, entries []SelectedReferenceEntry) ([]byte, error) {
	return buildSelectedReferenceDeltaBody(&count, entries)
}

// Removal changes membership without rewinding the next ordering index.
func BuildSelectedReferenceEntriesBody(entries []SelectedReferenceEntry) ([]byte, error) {
	return buildSelectedReferenceDeltaBody(nil, entries)
}
func buildSelectedReferenceDeltaBody(count *uint32, entries []SelectedReferenceEntry) ([]byte, error) {
	if count != nil && *count > 0x7fffffff {
		return nil, fmt.Errorf("selected reference count %d exceeds biased i32 max", *count)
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

	w.WriteBit(count != nil) // root.0.3.0 optional next ordering index
	if count != nil {
		w.WriteUint(uint64(selectedReferenceCountBias+*count), 32)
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
		writeOptionalSelectedUint16(&w, entry.Kind)
		writeOptionalSelectedUint64(&w, entry.Key)
		writeOptionalSelectedBiasedInt32(&w, entry.Meta[0])
		writeOptionalSelectedBiasedInt32(&w, entry.Meta[1])
		writeOptionalSelectedBiasedInt32(&w, entry.Meta[2])
	}

	for field := selectedReferenceFirstTailField; field < selectedReferenceTopFieldCount; field++ {
		w.WriteBit(false)
	}
	return w.Bytes(), nil
}

func BuildSelectedReferenceResourcePayload(sequence uint32, count uint32, entries []SelectedReferenceEntry) ([]byte, ResourceList, error) {
	body, err := BuildSelectedReferenceDeltaBody(count, entries)
	if err != nil {
		return nil, ResourceList{}, err
	}
	list := ResourceList{Parents: []ResourceParent{{
		Type:     4,
		Key:      defaultAccountParentKey,
		Sequence: sequence,
		Flags:    0,
		Children: []ResourceChild{{
			Token: selectedCharacterSummaryChildToken,
			Key:   selectedCharacterResourceKey,
			Body:  body,
		}},
	}}}
	payload, err := list.MarshalPayload()
	if err != nil {
		return nil, ResourceList{}, err
	}
	return payload, list, nil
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
	w.WriteUint(uint64(uint32(int64(*value)+selectedReferenceCountBias)), 32)
}
