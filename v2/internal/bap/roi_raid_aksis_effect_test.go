package bap

import (
	"strconv"
	"testing"
)

func TestROIRaidAksisAttachedEffectPredicateMatchesNativeWire(t *testing.T) {
	var source struct {
		Predicate struct {
			Schema roiRaidNativeSchema `json:"wire_schema"`
		} `json:"attached_effect_predicate"`
		Charge struct {
			Effects []struct{ Identifier string } `json:"effects"`
		} `json:"charge"`
	}
	loadROIRaidAksisArtifact(t, "roi-raid-aksis-carry-source-v2.json.gz", &source)
	fields := source.Predicate.Schema.Fields
	if len(fields) != 2 || fields[0].Kind != 3 || fields[1].Kind != 9 || len(source.Charge.Effects) != 2 {
		t.Fatal("source attached-effect predicate or carried-charge definitions changed")
	}
	parsed, err := strconv.ParseUint(source.Charge.Effects[0].Identifier, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	identifier := uint32(parsed)
	for _, operation := range []ObjectFilterOperation{ObjectFilterInclude, ObjectFilterExclude} {
		predicate := PlayerEffectFilterPredicate{Operation: operation, Identifier: identifier}
		var writer SchemaBitWriter
		if err := predicate.writeFilter(&writer); err != nil {
			t.Fatal(err)
		}
		reader := newBubbleReader(writer.Bytes())
		if reader.u(32) != 0x80800623 {
			t.Fatal("attached-effect predicate changed its native union identity")
		}
		decodedOperation := int(reader.u(fields[0].Width)) - int(fields[0].Parameter)
		decodedIdentifier := uint32(reader.u(fields[1].Width))
		if decodedOperation != int(operation) || decodedIdentifier != identifier || reader.Position != writer.BitLen() {
			t.Fatal("native descriptor did not recover the actual operation and source effect")
		}
		gates := loadROIRaidAksisSource(t)
		gates.Schemas["80800623"] = source.Predicate.Schema
		record, err := (ObjectFilterState{Predicates: []ObjectFilterPredicate{predicate}}).record(false)
		if err != nil {
			t.Fatal(err)
		}
		reader = newBubbleReader(record.Data)
		if reader.bit() || !reader.bit() {
			t.Fatal("effect filter changed the native authority wrapper")
		}
		readROIRaidAksisGate(t, reader, gates.Schemas, 0x80800750, -1)
		if reader.err != nil || reader.Position != record.Bits {
			t.Fatal("full F33 effect publication diverged from native descriptors", reader.err)
		}
	}
}
