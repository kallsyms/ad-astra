package bap

import (
	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/bitstream"
)

// The captured C15 authority state follows the account selector and presence
// bit. Field indices refer to native schema 80800c56, not arbitrary byte chunks.
func patrolPostMembershipAuthority() []byte {
	record := bapwire.SchemaRecord{Schema: 0x80800c56, Fields: bapwire.SchemaFields{
		1: {Fields: bapwire.SchemaFields{
			0: {Fields: bapwire.SchemaFields{
				0: {Scalar: 0x92},
				1: {Scalar: 0x811c9dc5},
				2: {Scalar: 0x80000091},
				3: {Scalar: 0x1},
				4: {Scalar: 0x1},
			}},
			1: {Fields: bapwire.SchemaFields{
				1: {Scalar: 0x811c9dc5},
				2: {Scalar: 0x7fffffff},
				3: {Scalar: 0x1},
				4: {Scalar: 0x1},
			}},
			4: {Scalar: 0x1},
		}},
		3: {Fields: bapwire.SchemaFields{
			0: {Scalar: 0x1},
			1: {Fields: bapwire.SchemaFields{
				0: {Scalar: 0x1},
				1: {Scalar: 0x92},
				2: {Scalar: 0x811c9dc5},
			}},
			2: {Scalar: 0x80000000},
		}},
	}}
	var w bitstream.SchemaBitWriter
	w.WriteUint(0, 32) // Account selector.
	w.WriteBit(true)
	if err := record.WriteTo(&w); err != nil {
		panic(err)
	}
	return w.Bytes()
}
