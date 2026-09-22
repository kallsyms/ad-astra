package bap

import (
	"fmt"
	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// sensorStateRecord separates S05 framing from native auth/sense schemas.
// UnknownSensePrefix is the three bits preceding the sensed schema in the
// two June 16 vendor deltas. Their meaning is not established; this encoder
// intentionally models only that bounded form, not every S05 sense variant.
type sensorStateRecord struct {
	Key                StorySensorKey
	Reset              bool
	Authority          *bapwire.SchemaRecord
	Sense              *bapwire.SchemaRecord
	UnknownSensePrefix uint8
	SenseSequence      uint32
}

func marshalVendorSensorUpdate(sequence uint32, records []sensorStateRecord) ([]byte, error) {
	var w SchemaBitWriter
	w.WriteUint(0, 8) // epoch
	w.WriteBit(false) // no ownership map
	w.WriteUint(uint64(sequence), 32)
	w.WriteBit(false) // incremental stream
	for _, record := range records {
		if record.Key.Variant < 0 || record.Key.Variant > 125 || record.Key.Index < 0 || record.Key.Index > 32767 || record.UnknownSensePrefix > 7 {
			return nil, fmt.Errorf("invalid vendor sensor record")
		}
		var body SchemaBitWriter
		body.WriteBit(record.Reset)
		body.WriteBit(record.Authority != nil)
		if record.Authority != nil {
			if err := record.Authority.WriteTo(&body); err != nil {
				return nil, err
			}
		}
		if record.Sense != nil {
			body.WriteBit(true)
			body.WriteUint(uint64(record.UnknownSensePrefix), 3)
			if err := record.Sense.WriteTo(&body); err != nil {
				return nil, err
			}
			body.WriteUint(uint64(record.SenseSequence), 32)
		}
		w.WriteBit(true)
		w.WriteUint(uint64(record.Key.Key), 32)
		w.WriteUint(uint64(record.Key.Variant+1), 7)
		w.WriteUint(uint64(record.Key.Index+32768), 16)
		w.WriteUint(uint64(body.BitLen()), 32)
		copySchemaBits(&w, body.Bytes(), 0, body.BitLen())
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
