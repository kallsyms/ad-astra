package bap

// This bounded family-2 report precedes reference frame 1065. Schema
// 808005d9 has a nine-bit quantized real in field 1; retain the code until
// its scaling and meaning are established. It is not a pickup counter.
type guardianObjectReport struct {
	Code     uint16
	Sequence uint32
}

func decodeGuardianObjectReport(data []byte) (guardianObjectReport, bool) {
	update, err := DecodeStorySense(data)
	if err != nil {
		return guardianObjectReport{}, false
	}
	for _, record := range update.Records {
		if record.Sensor != (StorySensorKey{0xfc0e45a3, 2, 91}) {
			continue
		}
		code, present := record.NativeFields[1]
		if present {
			return guardianObjectReport{Code: uint16(code), Sequence: record.Sequence}, true
		}
	}
	return guardianObjectReport{}, false
}
