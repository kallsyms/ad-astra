package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

const (
	selectedReferenceArraySlotCount = 0x140
	selectedReferenceArrayStartBit  = 0x26
	selectedReferenceTopFieldCount  = 18
	selectedReferenceFirstTailField = 4
	selectedReferenceCountBias      = 0x80000000
)

type selectedReferenceEntry struct {
	Slot int
	Kind *uint16
	Key  *uint64
	Meta [3]*int32
}

func selectedReferenceDeltaBody(count uint32, entries []selectedReferenceEntry) ([]byte, error) {
	slotEntries := make(map[int]selectedReferenceEntry, len(entries))
	for _, entry := range entries {
		if entry.Slot < 0 || entry.Slot >= selectedReferenceArraySlotCount {
			return nil, fmt.Errorf("selected reference slot %d out of range 0..%d", entry.Slot, selectedReferenceArraySlotCount-1)
		}
		if _, exists := slotEntries[entry.Slot]; exists {
			return nil, fmt.Errorf("duplicate selected reference slot %d", entry.Slot)
		}
		slotEntries[entry.Slot] = entry
	}

	var w bitstream.SchemaBitWriter
	// 0x80801743 -> 0x80801714 starts directly at the nested selected row.
	w.WriteBit(false) // root.0.0 absent
	w.WriteBit(false) // root.0.1 absent
	w.WriteBit(false) // root.0.2 absent
	w.WriteBit(true)  // root.0.3 present

	w.WriteBit(true) // root.0.3.0 present
	w.WriteUint(uint64(selectedReferenceCountBias+count), 32)
	w.WriteBit(true) // root.0.3.1 array present

	for slot := 0; slot < selectedReferenceArraySlotCount; slot++ {
		entry, ok := slotEntries[slot]
		if !ok {
			for field := 0; field < 5; field++ {
				w.WriteBit(false)
			}
			continue
		}
		writeOptionalUint16(&w, entry.Kind)
		writeOptionalUint64(&w, entry.Key)
		writeOptionalBiasedInt32(&w, entry.Meta[0])
		writeOptionalBiasedInt32(&w, entry.Meta[1])
		writeOptionalBiasedInt32(&w, entry.Meta[2])
	}

	for field := selectedReferenceFirstTailField; field < selectedReferenceTopFieldCount; field++ {
		w.WriteBit(false)
	}
	return w.Bytes(), nil
}

func selectedReferenceDeltaFrame(context uint32, sequence uint32, count uint32, entries []selectedReferenceEntry) (capturedBAPFrame, error) {
	body, err := selectedReferenceDeltaBody(count, entries)
	if err != nil {
		return capturedBAPFrame{}, err
	}
	list := ResourceList{Parents: []ResourceParent{{
		Type:     demoVaultResourceParentType,
		Key:      demoVaultResourceParentKey,
		Sequence: sequence,
		Flags:    0,
		Children: []ResourceChild{{
			Token: demoVaultSelectedToken,
			Key:   demoVaultCapturedWeaponSelectedChildKey,
			Body:  body,
		}},
	}}}
	return capturedBAPFrame{
		direction: "server_to_client",
		frameKind: 1,
		id:        0x7b,
		context:   context,
		resource:  &list,
	}, nil
}

func writeOptionalUint16(w *bitstream.SchemaBitWriter, value *uint16) {
	if value == nil {
		w.WriteBit(false)
		return
	}
	w.WriteBit(true)
	w.WriteUint(uint64(*value), 16)
}

func writeOptionalUint64(w *bitstream.SchemaBitWriter, value *uint64) {
	if value == nil {
		w.WriteBit(false)
		return
	}
	w.WriteBit(true)
	w.WriteUint(*value, 64)
}

func writeOptionalBiasedInt32(w *bitstream.SchemaBitWriter, value *int32) {
	if value == nil {
		w.WriteBit(false)
		return
	}
	w.WriteBit(true)
	w.WriteUint(uint64(uint32(int64(*value)+selectedReferenceCountBias)), 32)
}
