package bapwire

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

// SchemaID identifies a retail 1.24 schema descriptor, not a resource token.
type SchemaID uint32

const (
	SchemaRuntimeItem       SchemaID = 0x80801732
	SchemaSelectedCharacter SchemaID = 0x80801714
	SchemaAccountInvestment SchemaID = 0x808018c7
	SchemaWorldCharacter    SchemaID = 0x808017fd
)

// SchemaField describes one native field, including its presence bit and any
// nested array. Width is the encoded width; signed biases belong to the native
// field descriptor. SchemaValue retains the encoded scalar, including that bias.
type SchemaField struct {
	Presence bool   `json:"presence"`
	Width    int    `json:"width"`
	Nested   uint32 `json:"nested"`
	Counted  bool   `json:"counted"`
	Dynamic  bool   `json:"dynamic"`
}
type SchemaDefinition struct {
	Capacity int           `json:"capacity"`
	Fields   []SchemaField `json:"fields"`
}

//go:embed schema.json
var schemaJSON []byte

func SchemaDefinitions() map[uint32]SchemaDefinition {
	var definitions map[uint32]SchemaDefinition
	if err := json.Unmarshal(schemaJSON, &definitions); err != nil {
		panic(err)
	}
	return definitions
}

var schemaDefinitions = SchemaDefinitions()

// SchemaFields indexes actual descriptor fields. An omitted optional field is
// absent; a present zero must have an entry. Numbered fields deliberately avoid
// assigning speculative gameplay meanings to the native schema.
type SchemaFields map[int]SchemaValue

type SchemaValue struct {
	// Dynamic is type-34/41's runtime-selected schema; nil encodes the absent selector.
	Dynamic *SchemaRecord
	Scalar  uint64
	Fields  SchemaFields
	Array   *SchemaArray
}

// SchemaArray models a native array with a repeated default and sparse changes.
// Entries index elements, whose own fields retain independent presence bits.
// This represents arrays such as 1024 counters without embedding their bitstream.
type SchemaArray struct {
	Count   int
	Default SchemaFields
	Entries map[int]SchemaFields
}

type SchemaRecord struct {
	Schema SchemaID
	Fields SchemaFields
}

func (record SchemaRecord) Marshal() ([]byte, error) {
	var w bitstream.SchemaBitWriter
	if err := record.WriteTo(&w); err != nil {
		return nil, err
	}
	return w.Bytes(), nil
}

func writeSchemaValue(w *bitstream.SchemaBitWriter, handle uint32, value SchemaValue, count, depth int) error {
	if depth > 32 {
		return fmt.Errorf("schema nesting limit")
	}
	definition, ok := schemaDefinitions[handle]
	if !ok {
		return fmt.Errorf("unknown schema %08x", handle)
	}
	repetitions := 1
	if definition.Capacity > 0 {
		repetitions = definition.Capacity
		if count >= 0 {
			repetitions = count
		}
		if repetitions > definition.Capacity {
			return fmt.Errorf("schema %08x array exceeds capacity", handle)
		}
		if value.Array != nil {
			if value.Array.Count != repetitions {
				return fmt.Errorf("schema %08x array count %d, expected %d", handle, value.Array.Count, repetitions)
			}
			for index := range value.Array.Entries {
				if index < 0 || index >= repetitions {
					return fmt.Errorf("schema %08x array index %d outside count", handle, index)
				}
			}
		}
	} else if value.Array != nil {
		return fmt.Errorf("schema %08x is not an array", handle)
	}
	for index := 0; index < repetitions; index++ {
		fields := value.Fields
		if value.Array != nil {
			fields = value.Array.Default
			if entry, ok := value.Array.Entries[index]; ok {
				fields = entry
			}
		}
		for field := range fields {
			if field < 0 || field >= len(definition.Fields) {
				return fmt.Errorf("schema %08x unknown field %d", handle, field)
			}
		}
		last := -1
		for number, field := range definition.Fields {
			v, present := fields[number]
			if field.Presence {
				w.WriteBit(present)
				if !present {
					// A stateless writer cannot borrow a count from an earlier
					// scalar or from retained client memory. Array omission itself
					// still emits only its presence bit.
					last = -1
					continue
				}
			}
			if field.Dynamic {
				w.WriteBit(v.Dynamic != nil)
				if v.Dynamic != nil {
					w.WriteUint(uint64(v.Dynamic.Schema), 32)
					if err := writeSchemaValue(w, uint32(v.Dynamic.Schema), SchemaValue{Fields: v.Dynamic.Fields}, -1, depth+1); err != nil {
						return err
					}
				}
				last = -1
			} else if field.Nested != 0 {
				childCount := -1
				if field.Counted {
					if last < 0 {
						return fmt.Errorf("schema %08x field %d missing array count", handle, number)
					}
					childCount = last
				}
				if err := writeSchemaValue(w, field.Nested, v, childCount, depth+1); err != nil {
					return fmt.Errorf("schema %08x field %d: %w", handle, number, err)
				}
				last = -1
			} else {
				if v.Array != nil || v.Fields != nil {
					return fmt.Errorf("schema %08x field %d is scalar", handle, number)
				}
				if field.Width < 1 || field.Width > 64 || (field.Width < 64 && v.Scalar>>field.Width != 0) {
					return fmt.Errorf("schema %08x field %d scalar overflow", handle, number)
				}
				w.WriteUint(v.Scalar, field.Width)
				last = int(v.Scalar)
			}
		}
	}
	return nil
}

// WriteTo appends the fields without byte alignment, for nested protocol rows.
func (record SchemaRecord) WriteTo(w *bitstream.SchemaBitWriter) error {
	return writeSchemaValue(w, uint32(record.Schema), SchemaValue{Fields: record.Fields}, -1, 0)
}
