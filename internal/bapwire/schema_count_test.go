package bapwire

import (
	"bytes"
	"testing"
)

func TestCountedSchemaRequiresImmediateAvailableCount(t *testing.T) {
	// Synthetic descriptor exercises a future optional count without changing
	// shipped retail descriptors. An earlier unrelated scalar must not size it.
	// This test is intentionally not parallel: it temporarily registers two
	// otherwise unknown handles, which no retail fixture uses.
	const parent, element = uint32(1), uint32(2)
	if _, exists := schemaDefinitions[parent]; exists {
		t.Fatal("synthetic parent handle occupied")
	}
	if _, exists := schemaDefinitions[element]; exists {
		t.Fatal("synthetic element handle occupied")
	}
	schemaDefinitions[parent] = SchemaDefinition{Fields: []SchemaField{
		{Width: 3},
		{Presence: true, Width: 3},
		{Presence: true, Nested: element, Counted: true},
	}}
	schemaDefinitions[element] = SchemaDefinition{Capacity: 7, Fields: []SchemaField{{Width: 4}}}
	t.Cleanup(func() {
		delete(schemaDefinitions, parent)
		delete(schemaDefinitions, element)
	})
	elements := SchemaArray{Count: 2, Default: SchemaFields{0: {Scalar: 9}}}
	record := SchemaRecord{Schema: SchemaID(parent), Fields: SchemaFields{
		0: {Scalar: 2},
		2: {Array: &elements},
	}}
	if _, err := record.Marshal(); err == nil {
		t.Fatal("array borrowed unrelated earlier scalar as count")
	}
	// Omitting the whole array remains a sparse update, not a zero-length reset.
	delete(record.Fields, 2)
	omitted, err := record.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(omitted, []byte{0x40}) {
		t.Fatalf("omitted array encoded data: %x", omitted)
	}
	record.Fields[1] = SchemaValue{Scalar: 0}
	record.Fields[2] = SchemaValue{Array: &SchemaArray{Count: 0}}
	empty, err := record.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(empty, omitted) {
		t.Fatal("present empty array collapsed into omission")
	}
	record.Fields[1] = SchemaValue{Scalar: 1}
	record.Fields[2] = SchemaValue{Array: &SchemaArray{Count: 1, Entries: map[int]SchemaFields{0: {0: {Scalar: 9}}}}}
	if _, err := record.Marshal(); err != nil {
		t.Fatal("explicit count rejected", err)
	}
}
