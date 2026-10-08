package bapwire

import (
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

// GeneratedSummaryState is the full 80801941 snapshot shared by 00cd
// (80801827) and 01f7 (80801825). Unknown names refer to native object offsets,
// not bitstream positions. These are bounded, counted native vectors.
// See notes/capture-replacement-plan.md for descriptor and consumer evidence.
type GeneratedSummaryState struct {
	Unknown00    uint64
	ServerTime   uint64
	Unknown10    []int16
	UnlockFlags  []RuntimeUnlockFlag
	UnlockValues []RuntimeUnlockValue
	Unknown29C   []SummaryUnknown29CEntry
	Unknown2DC   uint32
	Unknown2E0   []uint32
}

// RuntimeUnlockFlag is 8080185c, stride 4. ApplyUnlockSourceToMergedState
// (00c5b068, source1) copies ID/status into the merged runtime flag table.
// Status2 is true (00c5be74); the wire status is biased by one.
type RuntimeUnlockFlag struct {
	ID     int16
	Status int8
}

// RuntimeUnlockValue is 80801a3c, stride 8. The same source1 consumer copies
// ID/value into the merged scalar table, read by expression opcode10.
type RuntimeUnlockValue struct {
	ID    int16
	Value int32
}

// 80801747, stride 12.
type SummaryUnknown29CEntry struct {
	Unknown00 uint32
	Unknown04 uint32
	Unknown08 int16
}

func (s GeneratedSummaryState) writeTo(w *bitstream.SchemaBitWriter) error {
	if len(s.Unknown10) > 20 || len(s.UnlockFlags) > 50 || len(s.UnlockValues) > 50 || len(s.Unknown29C) > 5 || len(s.Unknown2E0) > 50 {
		return fmt.Errorf("generated summary vector exceeds native capacity")
	}
	w.WriteBit(true)
	w.WriteUint(s.Unknown00, 64)
	w.WriteBit(true)
	w.WriteUint(s.ServerTime, 64)
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.Unknown10)), 5)
	for _, value := range s.Unknown10 {
		w.WriteUint(uint64(int64(value)+0x8000), 16)
	}
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.UnlockFlags)), 6)
	for _, entry := range s.UnlockFlags {
		if entry.Status < -1 || entry.Status > 2 {
			return fmt.Errorf("summary 8080185c.1 outside native range")
		}
		w.WriteBit(true)
		w.WriteUint(uint64(int64(entry.ID)+0x8000), 16)
		w.WriteBit(true)
		w.WriteUint(uint64(entry.Status+1), 2)
	}
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.UnlockValues)), 6)
	for _, entry := range s.UnlockValues {
		w.WriteBit(true)
		w.WriteUint(uint64(int64(entry.ID)+0x8000), 16)
		w.WriteBit(true)
		w.WriteUint(uint64(int64(entry.Value)+0x80000000), 32)
	}
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.Unknown29C)), 3)
	for _, entry := range s.Unknown29C {
		w.WriteUint(uint64(entry.Unknown00), 32)
		w.WriteUint(uint64(entry.Unknown04), 32)
		w.WriteUint(uint64(int64(entry.Unknown08)+0x8000), 16)
	}
	w.WriteBit(true)
	w.WriteUint(uint64(s.Unknown2DC), 32)
	w.WriteBit(true)
	w.WriteUint(uint64(len(s.Unknown2E0)), 6)
	for _, value := range s.Unknown2E0 {
		w.WriteUint(uint64(value), 32)
	}
	return nil
}

type GeneratedSummaryResponse struct {
	Status uint16
	Result int8 // 80801827.0: four-bit scalar biased by one; zero is success.
	State  GeneratedSummaryState
}

func (r GeneratedSummaryResponse) Marshal() ([]byte, error) {
	if r.Result < -1 || r.Result > 14 {
		return nil, fmt.Errorf("summary result outside native range")
	}
	var w bitstream.SchemaBitWriter
	w.WriteUint(uint64(r.Result+1), 4)
	if err := r.State.writeTo(&w); err != nil {
		return nil, err
	}
	return generatedResponseBody(r.Status, 0x00cd, generatedSchemaBytes(&w)), nil
}

type GeneratedProfileResponse struct {
	Status     uint16
	Result     int8
	Sequence   int32 // Native sequence, before the old API's four-bit shift.
	AccountKey uint64
	Unknown10  uint32
	Unknown14  uint32
	State      GeneratedSummaryState
}

func (r GeneratedProfileResponse) Marshal() ([]byte, error) {
	if r.Result < -1 || r.Result > 14 {
		return nil, fmt.Errorf("profile result outside native range")
	}
	var w bitstream.SchemaBitWriter
	w.WriteUint(uint64(r.Result+1), 4)
	w.WriteUint(uint64(int64(r.Sequence)+0x80000000), 32)
	w.WriteUint(r.AccountKey, 64)
	w.WriteUint(uint64(r.Unknown10), 32)
	w.WriteUint(uint64(r.Unknown14), 32)
	if err := r.State.writeTo(&w); err != nil {
		return nil, err
	}
	return generatedResponseBody(r.Status, 0x01f7, generatedSchemaBytes(&w)), nil
}

func generatedResponseBody(status, token uint16, body []byte) []byte {
	out := binary.BigEndian.AppendUint16(nil, status)
	out = binary.BigEndian.AppendUint16(out, token)
	return append(out, body...)
}

// Retail generated replies include zero fill through the next byte, even
// when their schema ends on a byte boundary. This is outside 80801941.
func generatedSchemaBytes(w *bitstream.SchemaBitWriter) []byte {
	w.WriteBit(false)
	return w.Bytes()
}
