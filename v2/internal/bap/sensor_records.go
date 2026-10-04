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
	header := readSensorHeader(r)
	if r.err != nil {
		return nil, 0, fmt.Errorf("invalid sensor record header: %w", r.err)
	}
	if header.Ownership != nil {
		return nil, 0, fmt.Errorf("sensor record filter requires separate ownership map")
	}
	records, err := readSensorRecords(r, body)
	if err != nil {
		return nil, 0, err
	}
	var w SchemaBitWriter
	header.write(&w)
	count := 0
	for _, record := range records {
		if keep(record.Key) {
			record.write(&w)
			count++
		}
	}
	w.WriteBit(false)
	return w.Bytes(), count, nil
}
