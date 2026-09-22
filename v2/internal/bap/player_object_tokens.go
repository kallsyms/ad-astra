package bap

import "fmt"

// replacePlayerObjectTokens replaces only authoritative 808022a5.root2.3.
// Callers select the scoped family-12 sensor; tokens are package object identities,
// not client-provided unlocks. Identity and stream metadata survive. This narrow
// helper accepts authority-only updates; initial records with sensed observations
// require their separate envelope codec and are explicitly rejected.
func replacePlayerObjectTokens(record initialSensorRecord, tokens []uint32) (initialSensorRecord, error) {
	if len(tokens) > 8 {
		return initialSensorRecord{}, fmt.Errorf("player object tokens exceed capacity 8")
	}
	start, end, err := playerObjectTokenSpan(record)
	if err != nil {
		return initialSensorRecord{}, err
	}
	var w SchemaBitWriter
	copySchemaBits(&w, record.Data, 0, start)
	w.WriteUint(uint64(len(tokens)), 4)
	for _, token := range tokens {
		w.WriteUint(uint64(token), 32)
	}
	copySchemaBits(&w, record.Data, end, record.Bits)
	return initialSensorRecord{Data: w.Bytes(), Bits: w.BitLen()}, nil
}

func playerObjectTokenSpan(record initialSensorRecord) (int, int, error) {
	if record.Bits < 2 || len(record.Data) != (record.Bits+7)/8 {
		return 0, 0, fmt.Errorf("invalid player record extent")
	}
	r := newBubbleReader(record.Data)
	r.bit() // reset is preserved; both reset and ordinary updates are legal
	if !r.bit() {
		return 0, 0, fmt.Errorf("player record has no authoritative state")
	}
	// 808022a5 has these mandatory children. In particular 80802619 contains
	// a variable capacity-four array, so the object list is not at a fixed bit.
	for _, schema := range []uint32{0x80800540, 0x80802619} {
		if _, err := scanSelectedSchema(r, schema, -1, 0); err != nil {
			return 0, 0, err
		}
	}
	fields, err := scanSelectedSchema(r, 0x80800646, -1, 0)
	if err != nil {
		return 0, 0, err
	}
	span := fields[3]
	if _, err := scanSelectedSchema(r, 0x808023a5, -1, 0); err != nil {
		return 0, 0, err
	}
	r.u(32) // authoritative root4 is stream-specific
	if r.bit() {
		return 0, 0, fmt.Errorf("player token replacement does not support sensed observations")
	}
	if r.err != nil || r.Position != record.Bits {
		return 0, 0, fmt.Errorf("invalid player record schema extent: got %d want %d", r.Position, record.Bits)
	}
	if !r.padding() {
		return 0, 0, fmt.Errorf("invalid player record padding")
	}
	return span.Start, span.End, nil
}
