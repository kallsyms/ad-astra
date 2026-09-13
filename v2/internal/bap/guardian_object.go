package bap

// This bounded family-2 report precedes reference frame 1065. Schema
// 808005d9 has a nine-bit quantized real in field 1; retain the code until
// its scaling and meaning are established. It is not a pickup counter.
type guardianObjectReport struct {
	Code     uint16
	Sequence uint32
}

func decodeGuardianObjectReport(data []byte) (guardianObjectReport, bool) {
	r := newBubbleReader(data)
	prefix := r.u(10)
	if (prefix != 0 && prefix != 512) || !r.bit() || r.u(32) != 0xfc0e45a3 || r.u(7) != 3 || r.u(16) != 0x805b || !r.bit() {
		return guardianObjectReport{}, false
	}
	r.absent()    // Field 0.
	if !r.bit() { // Field 1.
		return guardianObjectReport{}, false
	}
	x := guardianObjectReport{Code: uint16(r.u(9))}
	for range 4 {
		r.absent()
	} // Fields 2..5.
	if r.u(2) != 1 { // Field 6, biased enum zero.
		return guardianObjectReport{}, false
	}
	for range 3 {
		r.absent()
	} // Fields 7..9.
	if r.bit() || !r.bit() { // Fields 10 and 11 in this observed report.
		return guardianObjectReport{}, false
	}
	x.Sequence = uint32(r.u(32))
	r.absent() // No second record; mixed batches are unsupported here.
	return x, r.padding()
}
