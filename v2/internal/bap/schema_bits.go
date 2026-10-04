package bap

import "github.com/kallsyms/ad-astra/internal/bitstream"

// Protocol projections use the shared MSB-first schema codec.
type SchemaBitWriter = bitstream.SchemaBitWriter
type SchemaBitReader = bitstream.SchemaBitReader

func NewSchemaBitReader(data []byte) *SchemaBitReader {
	return bitstream.NewSchemaBitReader(data)
}
