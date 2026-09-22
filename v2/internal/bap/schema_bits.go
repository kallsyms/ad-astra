package bap

import "github.com/kallsyms/ad-astra/internal/bitstream"

// Both server generations use the same MSB-first schema codec.
type SchemaBitWriter = bitstream.SchemaBitWriter
type SchemaBitReader = bitstream.SchemaBitReader

func NewSchemaBitReader(data []byte) *SchemaBitReader {
	return bitstream.NewSchemaBitReader(data)
}
