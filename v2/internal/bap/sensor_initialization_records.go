package bap

import "fmt"

// Keep the serialized ownership map opaque: its optional count is a biased
// schema scalar, not a wire-controlled number of entries. The map always has
// 65 slots. HeaderBits includes epoch, map, sequence and stream-start bit.
type sensorInitializationRecords struct {
	HeaderBits int
	Records    []orderedInitialSensorRecord
}

type orderedInitialSensorRecord struct {
	Key StorySensorKey
	initialSensorRecord
}

// parseSensorInitializationRecords accepts either separate or inline ownership.
// It validates the complete framing before a caller can replace any records.
func parseSensorInitializationRecords(body []byte) (sensorInitializationRecords, error) {
	var out sensorInitializationRecords
	r := newBubbleReader(body)
	r.u(8)
	if r.bit() {
		for range 65 {
			r.bit()
		}
		if r.bit() {
			if r.bit() {
				r.u(32)
			}
			for range 65 {
				if r.bit() {
					r.u(64)
				}
				if r.bit() {
					r.u(16)
				}
				r.bit()
			}
		}
	}
	r.u(32)
	r.bit()
	if r.err != nil {
		return out, fmt.Errorf("invalid initial sensor header: %w", r.err)
	}
	out.HeaderBits = r.BitOffset()
	seen := map[StorySensorKey]bool{}
	// Each record consumes at least 89 bits including presence and one data bit.
	// This limit is derived from the available bytes, never an untrusted count.
	maxRecords := (len(body)*8 - out.HeaderBits) / 89
	for r.bit() && r.err == nil {
		key := StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}
		n := r.u(32)
		if r.err != nil || n == 0 || n > uint64(len(body)*8-r.BitOffset()) {
			return out, fmt.Errorf("invalid initial sensor extent")
		}
		if key.Variant < 0 || key.Variant > 125 || key.Index < 0 {
			return out, fmt.Errorf("invalid initial sensor key %+v", key)
		}
		if seen[key] {
			return out, fmt.Errorf("duplicate initial sensor %+v", key)
		}
		if len(out.Records) >= maxRecords {
			return out, fmt.Errorf("initial sensor record count exceeds framing")
		}
		seen[key] = true
		out.Records = append(out.Records, orderedInitialSensorRecord{key, initialSensorRecord{readOpaqueBits(r, int(n)), int(n)}})
	}
	if !r.padding() {
		return out, fmt.Errorf("invalid initial sensor padding")
	}
	return out, nil
}

// replaceInitialSensorRecords preserves the full source header, record order
// and every non-replaced payload. It cannot add resources to another lifetime.
func replaceInitialSensorRecords(source []byte, parsed sensorInitializationRecords, replacements map[StorySensorKey]initialSensorRecord) ([]byte, error) {
	known := make(map[StorySensorKey]bool, len(parsed.Records))
	for _, record := range parsed.Records {
		known[record.Key] = true
	}
	for key, record := range replacements {
		if !known[key] {
			return nil, fmt.Errorf("replacement sensor %+v absent from source", key)
		}
		if record.Bits <= 0 || record.Bits > len(record.Data)*8 {
			return nil, fmt.Errorf("invalid replacement sensor extent")
		}
	}
	var w SchemaBitWriter
	copySchemaBits(&w, source, 0, parsed.HeaderBits)
	for _, record := range parsed.Records {
		value := record.initialSensorRecord
		if replacement, ok := replacements[record.Key]; ok {
			value = replacement
		}
		w.WriteBit(true)
		w.WriteUint(uint64(record.Key.Key), 32)
		w.WriteUint(uint64(record.Key.Variant+1), 7)
		w.WriteUint(uint64(record.Key.Index+32768), 16)
		w.WriteUint(uint64(value.Bits), 32)
		writeOpaqueBits(&w, value.Data, value.Bits)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
