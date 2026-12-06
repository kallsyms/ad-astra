package bap

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

const (
	// FNV-1 offset basis: the native empty string/definition hash.
	EmptyDefinitionHash = 0x811c9dc5
	// Story registry shared by every activity: lifetime, first player and the
	// other primary activity sensors (notes/crotas-end.md "story registry").
	storyCommonRegistry uint32 = 0x4786c0e0
	// Common registry of several authored strikes (Fallen S.A.B.E.R., Nexus,
	// Shadow Thief, Shield Brothers, Sunless Cell, Undying Mind).
	strikeCommonRegistry    uint32 = 0xf29221f5
	SchemaSelectedCharacter uint32 = 0x80801714
	SchemaAccountInvestment uint32 = 0x808018c7
	SchemaWorldCharacter    uint32 = 0x808017fd
	SchemaCharacterBuild    uint32 = 0x80801855
)

// Shared structural metadata exported from the retail 1.24 schema registry.
var selectedSchemas = bapwire.SchemaDefinitions()

// Extracted differences in the participation and heartbeat graphs. The native
// optional report at 80800d06 selects 80802f50 dynamically.
//
//go:embed orbis56578_schema.json
var orbisSchemaJSON []byte

var orbisReportSchemas = func() map[uint32]bapwire.SchemaDefinition {
	var definitions map[uint32]bapwire.SchemaDefinition
	if err := json.Unmarshal(orbisSchemaJSON, &definitions); err != nil {
		panic(err)
	}
	return definitions
}()

type selectedFieldSpan struct {
	Start, End int
	Present    bool
	Value      uint64
	Children   []selectedFieldSpan
}

func selectedSchemaDefinition(handle uint32, build bapwire.ClientBuild) (bapwire.SchemaDefinition, bool) {
	if build == bapwire.ClientBuildOrbis56578 {
		if native, found := orbisReportSchemas[handle]; found {
			return native, true
		}
	}
	definition, found := selectedSchemas[handle]
	return definition, found
}

// Scan without assuming a fixture byte length or that fields before XP are
// absent. Presence bits apply to every array element, including absent entries.
func scanSelectedSchema(r *bubbleReader, handle uint32, count, depth int) ([]selectedFieldSpan, error) {
	return scanSelectedSchemaState(r, handle, count, depth, false)
}

func scanSelectedSchemaState(r *bubbleReader, handle uint32, count, depth int, retainValues bool) ([]selectedFieldSpan, error) {
	if depth > 32 {
		return nil, fmt.Errorf("selected schema nesting limit")
	}
	s, ok := selectedSchemaDefinition(handle, r.build)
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
			span := selectedFieldSpan{Start: r.Position, Present: true}
			if f.Presence {
				span.Present = r.bit()
			}
			if span.Present {
				if f.Dynamic {
					if r.bit() {
						span.Value = r.u(32)
						if r.err != nil {
							return nil, r.err
						}
						children, err := scanSelectedSchemaState(r, uint32(span.Value), -1, depth+1, retainValues)
						if err != nil {
							return nil, err
						}
						if retainValues {
							span.Children = children
						}
					}
					last = -1
				} else if f.Nested != 0 {
					n := -1
					if f.Counted {
						n = last
					}
					children, err := scanSelectedSchemaState(r, f.Nested, n, depth+1, retainValues)
					if err != nil {
						return nil, err
					}
					if retainValues {
						span.Children = children
					}
					last = -1
				} else {
					span.Value = r.u(f.Width)
					last = int(span.Value)
				}
			}
			if r.err != nil {
				return nil, r.err
			}
			span.End = r.Position
			spans = append(spans, span)
		}
	}
	return spans, nil
}
func selectedFieldSpans(body []byte) ([]selectedFieldSpan, error) {
	return schemaFieldSpans(body, SchemaSelectedCharacter)
}
func schemaFieldSpans(body []byte, handle uint32) ([]selectedFieldSpan, error) {
	return schemaFieldSpansForBuild(body, handle, bapwire.ClientBuildPS3)
}
func schemaFieldSpansForBuild(body []byte, handle uint32, build bapwire.ClientBuild) ([]selectedFieldSpan, error) {
	r := newBubbleReader(body)
	r.build = build
	spans, err := scanSelectedSchema(r, handle, -1, 0)
	if err != nil {
		return nil, err
	}
	if err := storyPadding(r, len(body)); err != nil {
		return spans, fmt.Errorf("selected field spans %v end=%d bytes=%d: %w", spans, r.Position, len(body), err)
	}
	return spans, nil
}

// Replace a present nested field using schema metadata. Arrays use their own
// complete builders; paths here identify fields, never guessed byte offsets.
func replaceSchemaPath(body, replacement []byte, handle uint32, path ...int) ([]byte, error) {
	return rewriteSchemaPath(body, replacement, handle, false, path...)
}

// Explicit state publication can also install an absent leaf. Its containing
// schemas must already exist; ordinary resource updates stay sparse.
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
			r.Position = span.Start
			if f.Presence {
				r.Position++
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
