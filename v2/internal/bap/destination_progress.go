package bap

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
)

const (
	eb4bProgressCountRawBit    = 0x149
	eb4bProgressArrayStartBit  = 0x16b
	eb4bProgressSlotCount      = 256
	eb4bMoonProgressGroupStart = 52
	eb4bProgressGroupSlots     = 16
)

var eb4bProgressFieldWidths = [4]int{16, 64, 32, 32}

var eb4bDestinationProgressGroupStarts = []int{97, 142, 187, 232}

var eb4bLowProgressTriplet = []byte{
	0x00, 0x00, 0x00, 0x0c,
	0x00, 0x00, 0x00, 0x06,
	0x00, 0x00, 0x00, 0x03,
}

type eb4bProgressEntry struct {
	present [4]bool
	values  [4]uint64
}

func applyEB4BProgressUnlockMutation(body []byte, mutation resourceMutation) ([]byte, error) {
	entries, arrayEndBit, err := parseEB4BProgressEntries(body)
	if err != nil {
		return nil, err
	}
	limit, err := validateEB4BProgressUnlockSlotLimit(mutation)
	if err != nil {
		return nil, err
	}

	replacement, err := eb4bProgressReplacementEntry(entries, mutation.mode)
	if err != nil {
		return nil, err
	}
	mode := normalizeEB4BProgressUnlockMode(mutation.mode)
	for i := 0; i < limit; i++ {
		if mode == "fill-absent-earth" && entries[i].hasAnyField() {
			continue
		}
		entries[i] = replacement
	}

	var bits SchemaBitWriter
	if err := writeMSBBitRange(&bits, body, 0, eb4bProgressArrayStartBit); err != nil {
		return nil, err
	}
	for _, entry := range entries {
		writeEB4BProgressEntry(&bits, entry)
	}
	if err := writeMSBBitRange(&bits, body, arrayEndBit, len(body)*8); err != nil {
		return nil, err
	}

	out := bits.Bytes()
	if mutation.countRaw != nil {
		if eb4bProgressCountRawBit+32 > len(out)*8 {
			return nil, fmt.Errorf("progress count bit range exceeds rewritten body length %d", len(out))
		}
		writeMSBUintBits(out, eb4bProgressCountRawBit, 32, uint64(*mutation.countRaw))
	}
	return out, nil
}

func applyEB4BProgressMoonCloneGroupsMutation(body []byte) ([]byte, error) {
	entries, arrayEndBit, err := parseEB4BProgressEntries(body)
	if err != nil {
		return nil, err
	}
	if eb4bMoonProgressGroupStart+eb4bProgressGroupSlots > len(entries) {
		return nil, fmt.Errorf("moon progress group exceeds progress entry count %d", len(entries))
	}
	source := append([]eb4bProgressEntry(nil), entries[eb4bMoonProgressGroupStart:eb4bMoonProgressGroupStart+eb4bProgressGroupSlots]...)
	if !source[1].hasAnyField() || !source[6].hasAnyField() || !source[10].hasAnyField() {
		return nil, fmt.Errorf("source Moon progress group does not look unlocked")
	}
	for _, start := range eb4bDestinationProgressGroupStarts {
		if start < 0 || start+len(source) > len(entries) {
			return nil, fmt.Errorf("destination progress group start %d exceeds progress entry count %d", start, len(entries))
		}
		copy(entries[start:start+len(source)], source)
	}
	return rebuildEB4BProgressBody(body, entries, arrayEndBit)
}

func rebuildEB4BProgressBody(body []byte, entries []eb4bProgressEntry, arrayEndBit int) ([]byte, error) {
	var bits SchemaBitWriter
	if err := writeMSBBitRange(&bits, body, 0, eb4bProgressArrayStartBit); err != nil {
		return nil, err
	}
	for _, entry := range entries {
		writeEB4BProgressEntry(&bits, entry)
	}
	if err := writeMSBBitRange(&bits, body, arrayEndBit, len(body)*8); err != nil {
		return nil, err
	}
	return bits.Bytes(), nil
}

func parseEB4BProgressEntries(body []byte) ([]eb4bProgressEntry, int, error) {
	bitLen := len(body) * 8
	if bitLen < eb4bProgressArrayStartBit {
		return nil, 0, fmt.Errorf("selected-character body too short for progress array start: bit len %d", bitLen)
	}
	entries := make([]eb4bProgressEntry, eb4bProgressSlotCount)
	bit := eb4bProgressArrayStartBit
	for i := range entries {
		for field, width := range eb4bProgressFieldWidths {
			if bit+1 > bitLen {
				return nil, 0, fmt.Errorf("progress entry %d field %d presence exceeds body bit length %d", i, field, bitLen)
			}
			present := readMSBUintBits(body, bit, 1) != 0
			bit++
			entries[i].present[field] = present
			if !present {
				continue
			}
			if bit+width > bitLen {
				return nil, 0, fmt.Errorf("progress entry %d field %d value width %d exceeds body bit length %d", i, field, width, bitLen)
			}
			entries[i].values[field] = readMSBUintBits(body, bit, width)
			bit += width
		}
	}
	return entries, bit, nil
}

func eb4bProgressReplacementEntry(entries []eb4bProgressEntry, mode string) (eb4bProgressEntry, error) {
	switch normalizeEB4BProgressUnlockMode(mode) {
	case "earth-clone", "fill-absent-earth":
		if len(entries) > 0 && entries[0].hasAnyField() {
			return entries[0], nil
		}
		return eb4bProgressEarthCloneFallbackEntry(), nil
	case "minimal":
		return eb4bProgressMinimalEntry(), nil
	case "zero-complete":
		return eb4bProgressZeroCompleteEntry(), nil
	default:
		return eb4bProgressEntry{}, fmt.Errorf("unknown eb4b progress unlock mode %q", mode)
	}
}

func normalizeEB4BProgressUnlockMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "earth", "earth-clone", "clone", "complete":
		return "earth-clone"
	case "fill-absent", "fill-absent-earth", "earth-fill-absent":
		return "fill-absent-earth"
	case "minimal", "field0", "f0":
		return "minimal"
	case "zero-complete", "zero", "biased-zero":
		return "zero-complete"
	default:
		return strings.ToLower(strings.TrimSpace(mode))
	}
}

func eb4bProgressUnlockSlotLimit(mutation resourceMutation) int {
	if mutation.lengthSet {
		return mutation.length
	}
	return 32
}

func validateEB4BProgressUnlockSlotLimit(mutation resourceMutation) (int, error) {
	limit := eb4bProgressUnlockSlotLimit(mutation)
	if limit < 0 || limit > eb4bProgressSlotCount {
		return 0, fmt.Errorf("progress unlock slot count %d outside [0,%d]", limit, eb4bProgressSlotCount)
	}
	return limit, nil
}

func eb4bProgressEarthCloneFallbackEntry() eb4bProgressEntry {
	return eb4bProgressEntry{
		present: [4]bool{true, true, true, true},
		values:  [4]uint64{0x9603, 0x0000000000000000, 0x80000001, 0x8000002a},
	}
}

func eb4bProgressMinimalEntry() eb4bProgressEntry {
	return eb4bProgressEntry{
		present: [4]bool{true, false, false, false},
		values:  [4]uint64{0x8000, 0, 0, 0},
	}
}

func eb4bProgressZeroCompleteEntry() eb4bProgressEntry {
	return eb4bProgressEntry{
		present: [4]bool{true, true, true, true},
		values:  [4]uint64{0x8000, 0x0000000000000000, 0x80000000, 0x80000000},
	}
}

func writeEB4BProgressEntry(bits *SchemaBitWriter, entry eb4bProgressEntry) {
	for field, width := range eb4bProgressFieldWidths {
		bits.WriteBit(entry.present[field])
		if entry.present[field] {
			bits.WriteUint(entry.values[field], width)
		}
	}
}

func applyEB4BProgressTripletMaxMutation(body []byte, mutation resourceMutation) (int, error) {
	if !mutation.valueSet {
		return 0, fmt.Errorf("eb4b-progress-triplet-max requires value")
	}
	if mutation.value > 0xffffffff {
		return 0, fmt.Errorf("eb4b-progress-triplet-max value 0x%x exceeds uint32", mutation.value)
	}
	start := mutation.offset
	end := len(body)
	if mutation.lengthSet {
		end = start + mutation.length
	}
	if start < 0 || end < start || end > len(body) {
		return 0, fmt.Errorf("eb4b-progress-triplet-max range offset=%d len=%d exceeds body length %d", mutation.offset, mutation.length, len(body))
	}
	if end-start < len(eb4bLowProgressTriplet) {
		return 0, nil
	}

	value := uint32(mutation.value)
	count := 0
	for offset := start; offset <= end-len(eb4bLowProgressTriplet); offset++ {
		if !bytes.Equal(body[offset:offset+len(eb4bLowProgressTriplet)], eb4bLowProgressTriplet) {
			continue
		}
		binary.BigEndian.PutUint32(body[offset:offset+4], value)
		binary.BigEndian.PutUint32(body[offset+4:offset+8], value)
		binary.BigEndian.PutUint32(body[offset+8:offset+12], value)
		count++
		offset += len(eb4bLowProgressTriplet) - 1
	}
	return count, nil
}

func writeMSBBitRange(bits *SchemaBitWriter, body []byte, startBit int, endBit int) error {
	if startBit < 0 || endBit < startBit || endBit > len(body)*8 {
		return fmt.Errorf("bit range [%d,%d) outside body bit length %d", startBit, endBit, len(body)*8)
	}
	for bit := startBit; bit < endBit; bit++ {
		bits.WriteBit(readMSBUintBits(body, bit, 1) != 0)
	}
	return nil
}

func (entry eb4bProgressEntry) hasAnyField() bool {
	for _, present := range entry.present {
		if present {
			return true
		}
	}
	return false
}
