package bap

import (
	"fmt"
)

// BuildQuestObjectiveDelta writes only 80801732.root.6: eight positional
// objective values (biased i32). Trailing unspecified slots are zeroed.
// Essential Elements (Arc): slot 0 = materials / 10, slot 1 = Arc kills / 500.
// Live controls showed root.5 selectors do not determine their UI association;
// root.6 alone works even with all root.5 entries set to -1.
// This serializes progress; it awards no loot and changes no item identity.
func BuildQuestObjectiveDelta(progress []int32) ([]byte, error) {
	if len(progress) > 8 {
		return nil, fmt.Errorf("quest supports at most eight objective slots")
	}
	var values [8]int32
	copy(values[:], progress)
	var w SchemaBitWriter
	w.WriteUint(0, 6) // root.0..5 absent
	w.WriteBit(true)  // root.6 present
	for _, value := range values {
		if value < 0 {
			return nil, fmt.Errorf("negative quest progress is unsupported")
		}
		w.WriteUint(uint64(uint32(value)+0x80000000), 32)
	}
	return w.Bytes(), nil
}

// DecodeQuestObjectiveDelta accepts only this 263-bit / 33-byte sparse form.
// Other item fields and full snapshots require a general item decoder.
func DecodeQuestObjectiveDelta(body []byte) ([8]int32, error) {
	var values [8]int32
	r := newBubbleReader(body)
	if len(body) != 33 || r.u(6) != 0 || !r.bit() {
		return values, fmt.Errorf("unsupported quest objective delta")
	}
	for i := range values {
		values[i] = int32(r.u(32) - 0x80000000)
		if values[i] < 0 {
			return [8]int32{}, fmt.Errorf("negative quest progress is unsupported")
		}
	}
	if err := storyPadding(r, len(body)); err != nil {
		return [8]int32{}, err
	}
	return values, nil
}
