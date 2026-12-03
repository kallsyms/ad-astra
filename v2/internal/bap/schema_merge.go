package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// mergeSparseSchema applies native presence semantics recursively. Absent fields
// retain their previous values, present zeroes overwrite, counted arrays shrink
// to the new count, and changing a dynamic schema replaces that subobject.
func mergeSparseSchema(previous, update []byte, handle uint32) ([]byte, error) {
	return mergeSparseSchemaForBuild(previous, update, handle, bapwire.ClientBuildPS3)
}

func mergeSparseSchemaForBuild(previous, update []byte, handle uint32, build bapwire.ClientBuild) ([]byte, error) {
	read := func(data []byte) ([]selectedFieldSpan, error) {
		r := newBubbleReader(data)
		r.build = build
		spans, err := scanSelectedSchemaState(r, handle, -1, 0, true)
		if err != nil {
			return nil, err
		}
		return spans, storyPadding(r, len(data))
	}
	old, err := read(previous)
	if err != nil {
		return nil, err
	}
	next, err := read(update)
	if err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	var merge func(uint32, []selectedFieldSpan, []selectedFieldSpan) error
	merge = func(schema uint32, before, after []selectedFieldSpan) error {
		definition, ok := selectedSchemaDefinition(schema, build)
		if !ok || len(definition.Fields) == 0 {
			return fmt.Errorf("unknown merge schema %08x", schema)
		}
		for i, span := range after {
			if i >= len(before) {
				copySchemaBits(&w, update, span.Start, span.End)
				continue
			}
			prior := before[i]
			field := definition.Fields[i%len(definition.Fields)]
			switch {
			case !span.Present:
				copySchemaBits(&w, previous, prior.Start, prior.End)
			case prior.Present && field.Nested != 0:
				if field.Presence {
					w.WriteBit(true)
				}
				if err := merge(field.Nested, prior.Children, span.Children); err != nil {
					return err
				}
			case prior.Present && field.Dynamic && span.Value != 0 && span.Value == prior.Value:
				if field.Presence {
					w.WriteBit(true)
				}
				w.WriteBit(true)
				w.WriteUint(span.Value, 32)
				if err := merge(uint32(span.Value), prior.Children, span.Children); err != nil {
					return err
				}
			default:
				copySchemaBits(&w, update, span.Start, span.End)
			}
		}
		return nil
	}
	if err := merge(handle, old, next); err != nil {
		return nil, err
	}
	return w.Bytes(), nil
}
