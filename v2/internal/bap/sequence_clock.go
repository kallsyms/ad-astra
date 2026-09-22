package bap

import "fmt"

// rebaseNewSequenceStart preserves the native one-tick age of a newly emitted
// sequence effect. The caller must resolve the sensor to family5/808029a1 in
// the activity catalog, and must never use this on admission/retained snapshots.
// outgoingOuter is the FINAL outgoing S05 clock, after transport clock selection.
//
// The concrete client consumer uses field0 to calculate elapsed sequence time;
// changing field0 does not retrigger an already applied field1 marker. This
// helper therefore neither manufactures new markers nor restarts sequences.
func rebaseNewSequenceStart(record initialSensorRecord, capturedOuter, outgoingOuter uint32) (initialSensorRecord, error) {
	// Clock zero has no nonnegative predecessor; upper-half values cannot be
	// represented by the schema's nonnegative signed activation clock. Refuse
	// wraparound rather than accidentally encoding a stop or negative age.
	if capturedOuter == 0 || capturedOuter > 0x7fffffff || outgoingOuter == 0 || outgoingOuter > 0x7fffffff {
		return initialSensorRecord{}, fmt.Errorf("sequence clock outside supported positive int32 range")
	}
	if record.Bits < 2 || len(record.Data) != (record.Bits+7)/8 {
		return initialSensorRecord{}, fmt.Errorf("invalid sequence record extent")
	}
	if padding := len(record.Data)*8 - record.Bits; padding > 0 && record.Data[len(record.Data)-1]&byte((1<<padding)-1) != 0 {
		return initialSensorRecord{}, fmt.Errorf("invalid sequence record padding")
	}
	r := newBubbleReader(record.Data)
	reset, authoritative := r.bit(), r.bit()
	if !reset || !authoritative {
		return record, nil
	}
	if record.Bits < 42 {
		return initialSensorRecord{}, fmt.Errorf("truncated sequence authoritative header")
	}
	activation := int64(r.u(32)) - 0x80000000
	marker := r.u(8)
	if activation < 0 || marker == 255 || activation != int64(capturedOuter)-1 {
		// Stops and older retained starts keep their original age and marker.
		return record, nil
	}
	// Retail descriptor 808029a1 (root011ed98c) has four mandatory fields:
	// int32 clock, byte marker, 80805cf5 arguments, and 808004b1 reference.
	// Arguments are a 2-bit count and capacity-three array80805c64 of uint32.
	// The final reference is key32/family7/index16; it need not be empty.
	// None of these schemas are in selected_schema.json, so walk these exact
	// bounded descriptors here rather than extending the account-schema table.
	count := r.u(2)
	if record.Bits != 99+32*int(count) {
		return initialSensorRecord{}, fmt.Errorf("invalid fresh sequence start layout")
	}
	for range count {
		r.u(32)
	}
	r.u(32)
	r.u(7)
	r.u(16)
	if r.err != nil || r.Position != record.Bits {
		return initialSensorRecord{}, fmt.Errorf("invalid fresh sequence start schema extent")
	}
	var w SchemaBitWriter
	copySchemaBits(&w, record.Data, 0, 2)
	w.WriteUint(uint64((outgoingOuter-1)^0x80000000), 32)
	copySchemaBits(&w, record.Data, 34, record.Bits)
	return initialSensorRecord{Data: w.Bytes(), Bits: w.BitLen()}, nil
}
