package bap

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

const (
	// FNV-1 offset basis: the native empty string/definition hash.
	EmptyDefinitionHash            = 0x811c9dc5
	SchemaSelectedCharacter uint32 = 0x80801714
	SchemaAccountInvestment uint32 = 0x808018c7
	SchemaWorldCharacter    uint32 = 0x808017fd
	SchemaCharacterBuild    uint32 = 0x80801855
)

// Structural field widths/arrays exported from the retail 1.24 schema registry.
// This is protocol metadata, not replayed player state.
//
//go:embed selected_schema.json
var selectedSchemaJSON []byte

type selectedSchemaField struct {
	Presence bool   `json:"presence"`
	Width    int    `json:"width"`
	Nested   uint32 `json:"nested"`
	Counted  bool   `json:"counted"`
}
type selectedSchema struct {
	Capacity int                   `json:"capacity"`
	Fields   []selectedSchemaField `json:"fields"`
}

var selectedSchemas = func() map[uint32]selectedSchema {
	var m map[uint32]selectedSchema
	if err := json.Unmarshal(selectedSchemaJSON, &m); err != nil {
		panic(err)
	}
	return m
}()

type selectedFieldSpan struct {
	Start, End int
	Present    bool
}

// Scan without assuming a fixture byte length or that fields before XP are
// absent. Presence bits apply to every array element, including absent entries.
func scanSelectedSchema(r *bubbleReader, handle uint32, count, depth int) ([]selectedFieldSpan, error) {
	if depth > 32 {
		return nil, fmt.Errorf("selected schema nesting limit")
	}
	s, ok := selectedSchemas[handle]
	if !ok {
		return nil, fmt.Errorf("unknown selected schema %08x", handle)
	}
	repetitions := 1
	if s.Capacity > 0 {
		repetitions = s.Capacity
		if count >= 0 {
			if count > s.Capacity {
				return nil, fmt.Errorf("selected schema array overflow")
			}
			repetitions = count
		}
	}
	spans := make([]selectedFieldSpan, 0, repetitions*len(s.Fields))
	for range repetitions {
		last := -1
		for _, f := range s.Fields {
			span := selectedFieldSpan{Start: r.nbit, Present: true}
			if f.Presence {
				span.Present = r.bit()
			}
			if span.Present {
				if f.Nested != 0 {
					n := -1
					if f.Counted {
						n = last
					}
					if _, err := scanSelectedSchema(r, f.Nested, n, depth+1); err != nil {
						return nil, err
					}
					last = -1
				} else {
					last = int(r.u(f.Width))
				}
			}
			if r.err != nil {
				return nil, r.err
			}
			span.End = r.nbit
			spans = append(spans, span)
		}
	}
	return spans, nil
}
func selectedFieldSpans(body []byte) ([]selectedFieldSpan, error) {
	return schemaFieldSpans(body, SchemaSelectedCharacter)
}
func schemaFieldSpans(body []byte, handle uint32) ([]selectedFieldSpan, error) {
	r := newBubbleReader(body)
	spans, err := scanSelectedSchema(r, handle, -1, 0)
	if err != nil {
		return nil, err
	}
	if err := storyPadding(r, len(body)); err != nil {
		return spans, fmt.Errorf("selected field spans %v end=%d bytes=%d: %w", spans, r.nbit, len(body), err)
	}
	return spans, nil
}

func replaceSelectedField(body []byte, field int, replacement []byte) ([]byte, error) {
	return replaceSchemaField(body, field, replacement, SchemaSelectedCharacter)
}
func replaceSchemaField(body []byte, field int, replacement []byte, handle uint32) ([]byte, error) {
	spans, err := schemaFieldSpans(body, handle)
	if err != nil {
		return nil, err
	}
	if !spans[field].Present {
		return body, nil
	}
	desired, err := schemaFieldSpans(replacement, handle)
	if err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	for i, span := range spans {
		if i == field {
			copySchemaBits(&w, replacement, desired[i].Start, desired[i].End)
		} else {
			copySchemaBits(&w, body, span.Start, span.End)
		}
	}
	return w.Bytes(), nil
}

// Replace a present nested field using schema metadata. Arrays use their own
// complete builders; paths here identify fields, never guessed byte offsets.
func replaceSchemaPath(body, replacement []byte, handle uint32, path ...int) ([]byte, error) {
	return rewriteSchemaPath(body, replacement, handle, false, path...)
}

// Explicit state publication can also install an absent leaf. Its containing
// schemas must already exist; ordinary replay projection stays sparse.
func setSchemaPath(body, replacement []byte, handle uint32, path ...int) ([]byte, error) {
	return rewriteSchemaPath(body, replacement, handle, true, path...)
}

func rewriteSchemaPath(body, replacement []byte, handle uint32, insert bool, path ...int) ([]byte, error) {
	locate := func(data []byte) (selectedFieldSpan, bool, error) {
		r := newBubbleReader(data)
		h := handle
		for depth, index := range path {
			spans, err := scanSelectedSchema(r, h, -1, 0)
			if err != nil {
				return selectedFieldSpan{}, false, err
			}
			if index < 0 || index >= len(spans) {
				return selectedFieldSpan{}, false, fmt.Errorf("invalid schema path")
			}
			span := spans[index]
			if !span.Present || depth == len(path)-1 {
				return span, span.Present || insert && depth == len(path)-1, nil
			}
			f := selectedSchemas[h].Fields[index]
			if f.Nested == 0 {
				return selectedFieldSpan{}, false, fmt.Errorf("scalar in schema path")
			}
			r.nbit = span.Start
			if f.Presence {
				r.nbit++
			}
			h = f.Nested
		}
		return selectedFieldSpan{}, false, fmt.Errorf("empty schema path")
	}
	span, present, err := locate(body)
	if err != nil || !present {
		return body, err
	}
	wanted, _, err := locate(replacement)
	if err != nil {
		return nil, err
	}
	roots, err := schemaFieldSpans(body, handle)
	if err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	copySchemaBits(&w, body, 0, span.Start)
	copySchemaBits(&w, replacement, wanted.Start, wanted.End)
	copySchemaBits(&w, body, span.End, roots[len(roots)-1].End)
	return w.Bytes(), nil
}
