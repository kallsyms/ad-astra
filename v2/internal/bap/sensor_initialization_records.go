package bap

import (
	"fmt"
	"sort"
)

// HeaderBits includes epoch, typed ownership, sequence and stream-start bit.
// Ownership always has 65 slots; its optional scalar is not an array length.
type sensorInitializationRecords struct {
	HeaderBits int
	Header     SensorStreamHeader
	Records    []orderedInitialSensorRecord
}

type orderedInitialSensorRecord struct {
	Key StorySensorKey
	initialSensorRecord
}

// readSensorStreamHeader shares the variable ownership-map boundary with idle receipts.
func readSensorStreamHeader(r *bubbleReader) (epoch byte, sequence uint32, start bool) {
	header := readSensorHeader(r)
	return header.Epoch, header.Sequence, header.StreamStart
}

// parseSensorInitializationRecords accepts either separate or inline ownership.
// It validates the complete framing before a caller can replace any records.
func parseSensorInitializationRecords(body []byte) (sensorInitializationRecords, error) {
	var out sensorInitializationRecords
	r := newBubbleReader(body)
	out.Header = readSensorHeader(r)
	if r.err != nil {
		return out, fmt.Errorf("invalid initial sensor header: %w", r.err)
	}
	out.HeaderBits = r.BitOffset()
	var err error
	out.Records, err = readSensorRecords(r, body)
	if err != nil {
		return out, err
	}
	seen := map[StorySensorKey]bool{}
	for _, record := range out.Records {
		key := record.Key
		if key.Variant < 0 || key.Variant > 125 || key.Index < 0 || record.Bits == 0 {
			return out, fmt.Errorf("invalid initial sensor %+v", key)
		}
		if seen[key] {
			return out, fmt.Errorf("duplicate initial sensor %+v", key)
		}
		seen[key] = true
	}
	return out, nil
}

// readSensorRecords owns S05 record framing independently of initializer policy.
// Opaque filtering preserves empty records and repeated/unknown identities;
// initialization validates its stronger identity and extent rules separately.
func readSensorRecords(r *bubbleReader, body []byte) ([]orderedInitialSensorRecord, error) {
	var records []orderedInitialSensorRecord
	for r.bit() && r.err == nil {
		key := StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}
		n := r.u(32)
		if r.err != nil || n > uint64(len(body)*8-r.BitOffset()) {
			return nil, fmt.Errorf("sensor record exceeds body")
		}
		records = append(records, orderedInitialSensorRecord{key, initialSensorRecord{readOpaqueBits(r, int(n)), int(n)}})
	}
	if !r.padding() {
		return nil, fmt.Errorf("invalid sensor record tail")
	}
	return records, nil
}

func (record orderedInitialSensorRecord) write(w *SchemaBitWriter) {
	w.WriteBit(true)
	w.WriteUint(uint64(record.Key.Key), 32)
	w.WriteUint(uint64(record.Key.Variant+1), 7)
	w.WriteUint(uint64(record.Key.Index+32768), 16)
	w.WriteUint(uint64(record.Bits), 32)
	writeOpaqueBits(w, record.Data, record.Bits)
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
	records := append([]orderedInitialSensorRecord(nil), parsed.Records...)
	for i := range records {
		if replacement, ok := replacements[records[i].Key]; ok {
			records[i].initialSensorRecord = replacement
		}
	}
	return marshalSensorStream(parsed.Header, records)
}

// marshalSensorUpdates frames already typed sensor deltas in deterministic key
// order. StreamStart is false: this must not reset the activity registry.
func marshalSensorUpdates(records map[StorySensorKey]initialSensorRecord) ([]byte, error) {
	return marshalSensorRecords(records, false)
}

// Full admission and reset snapshots open the native manager gate. An ordinary
// authority delta or refresh of an active stream keeps that gate unchanged.
func marshalSensorRecords(records map[StorySensorKey]initialSensorRecord, streamStart bool) ([]byte, error) {
	keys := make([]StorySensorKey, 0, len(records))
	for key := range records {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		if a.Variant != b.Variant {
			return a.Variant < b.Variant
		}
		return a.Index < b.Index
	})
	ordered := make([]orderedInitialSensorRecord, 0, len(keys))
	for _, key := range keys {
		ordered = append(ordered, orderedInitialSensorRecord{key, records[key]})
	}
	return marshalOrderedSensorRecords(ordered, streamStart)
}

// Ordered command stages preserve authored record order. Snapshots use the same
// framing with sorted keys; duplicate identities cannot create native barriers.
func marshalOrderedSensorRecords(records []orderedInitialSensorRecord, streamStart bool) ([]byte, error) {
	return marshalSensorStream(SensorStreamHeader{StreamStart: streamStart}, records)
}

func marshalSensorStream(header SensorStreamHeader, records []orderedInitialSensorRecord) ([]byte, error) {
	var w SchemaBitWriter
	header.write(&w)
	seen := make(map[StorySensorKey]bool, len(records))
	for _, entry := range records {
		key, record := entry.Key, entry.initialSensorRecord
		if seen[key] {
			return nil, fmt.Errorf("duplicate sensor update %v", key)
		}
		seen[key] = true
		if key.Variant < 0 || key.Variant > 125 || key.Index < 0 || key.Index > 32767 || record.Bits <= 0 || record.Bits > len(record.Data)*8 {
			return nil, fmt.Errorf("invalid sensor update %v", key)
		}
		entry.write(&w)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
