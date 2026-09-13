package bap

import "fmt"

// Filter complete S05 record frames without interpreting their payloads.
// The fixed header variant omits the optional ownership map. Unknown headers,
// truncated records and nonzero/unrecognized tails are rejected.
func filterSensorRecordKeys(body []byte, keep map[uint32]bool) ([]byte, int, error) {
	return filterSensorRecords(body, func(key StorySensorKey) bool { return keep[key.Key] })
}

func filterSensorRecords(body []byte, keep func(StorySensorKey) bool) ([]byte, int, error) {
	r := newBubbleReader(body)
	var w SchemaBitWriter
	w.WriteUint(r.u(8), 8)
	if r.bit() {
		return nil, 0, fmt.Errorf("sensor record filter requires separate ownership map")
	}
	w.WriteBit(false)
	w.WriteUint(r.u(32), 32)
	w.WriteBit(r.bit())
	count := 0
	for r.bit() {
		key, variant, index := uint32(r.u(32)), r.u(7), r.u(16)
		n := r.u(32)
		if r.err != nil || n > uint64(len(body)*8-r.BitOffset()) {
			return nil, 0, fmt.Errorf("sensor record exceeds body")
		}
		selected := keep(StorySensorKey{Key: key, Variant: int(variant) - 1, Index: int(index) - 32768})
		if selected {
			w.WriteBit(true)
			w.WriteUint(uint64(key), 32)
			w.WriteUint(variant, 7)
			w.WriteUint(index, 16)
			w.WriteUint(n, 32)
			count++
		}
		for n > 0 {
			bits := 64
			if n < 64 {
				bits = int(n)
			}
			v := r.u(bits)
			if selected {
				w.WriteUint(v, bits)
			}
			n -= uint64(bits)
		}
	}
	if !r.padding() {
		return nil, 0, fmt.Errorf("invalid sensor record tail")
	}
	w.WriteBit(false)
	return w.Bytes(), count, nil
}
