package bapwire

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

// SenseUpdate is the selected-account C06 schema stream. Prefix includes the
// observed reset flag; each linked record has its own native schema and clock.
type SenseUpdate struct {
	Prefix  uint16
	Records []SenseRecord
}
type SenseRecord struct {
	Namespace uint32
	Family    uint8
	Index     int16
	State     SchemaRecord
	Sequence  uint32
}

func (update SenseUpdate) Marshal() ([]byte, error) {
	if update.Prefix >= 1<<10 {
		return nil, fmt.Errorf("sense prefix overflow")
	}
	var w bitstream.SchemaBitWriter
	w.WriteUint(uint64(update.Prefix), 10)
	for _, record := range update.Records {
		if record.Family > 125 {
			return nil, fmt.Errorf("sense family overflow")
		}
		w.WriteBit(true)
		w.WriteUint(uint64(record.Namespace), 32)
		w.WriteUint(uint64(record.Family)+1, 7)
		w.WriteUint(uint64(uint16(record.Index)^0x8000), 16)
		w.WriteBit(true)
		if err := record.State.WriteTo(&w); err != nil {
			return nil, err
		}
		w.WriteUint(uint64(record.Sequence), 32)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
