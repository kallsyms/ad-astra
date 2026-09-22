package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

// The admission template is one player-sense record, not an opaque bit mask.
func guardianAdmissionTemplate() ([]byte, error) {
	return (bapwire.SenseUpdate{Prefix: 512, Records: []bapwire.SenseRecord{{Namespace: 0x4786c0e0, Family: 12, Index: 5, Sequence: 1, State: bapwire.SchemaRecord{Schema: 0x80802c30, Fields: bapwire.SchemaFields{
		0: {Fields: bapwire.SchemaFields{
			0: {Scalar: 0x8000000e},
			1: {Scalar: 0x811c9dc5},
			2: {Scalar: 0x1},
			5: {Scalar: 0x2},
			6: {Scalar: 0x1},
		}},
		1: {Fields: bapwire.SchemaFields{
			0: {Fields: bapwire.SchemaFields{
				1: {Array: &bapwire.SchemaArray{Count: 0, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
			}},
			1: {Scalar: 0x3f800000},
		}},
		2: {Fields: bapwire.SchemaFields{
			2: {Scalar: 0x3},
			3: {Fields: bapwire.SchemaFields{
				1: {Array: &bapwire.SchemaArray{Count: 0, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
			}},
		}},
		3: {Fields: bapwire.SchemaFields{}},
		4: {Scalar: 0x80000000},
	}}}}}).Marshal()
}
