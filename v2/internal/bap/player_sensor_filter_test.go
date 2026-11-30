package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestPlayerSensorFilterNativeDescriptorVector(t *testing.T) {
	t.Parallel()
	// Constructed independently from the PS3 1.24 ELF descriptors; this is
	// deliberately not described as a captured interaction or carry proof.
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-strike-inventory/player-sensor-filter-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Bits int
		Hex  string
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	want, err := hex.DecodeString(fixture.Hex)
	if err != nil {
		t.Fatal(err)
	}
	state := ObjectFilterState{Predicates: []ObjectFilterPredicate{
		PlayerSensorReferenceFilterPredicate{Player: SensorReference{0x4786c0e0, 12, 2}},
	}}
	record, err := state.record(true)
	if err != nil || record.Bits != fixture.Bits || !bytes.Equal(record.Data, want) {
		t.Fatalf("native player reference: %x/%d, error %v", record.Data, record.Bits, err)
	}
}

func TestPlayerSensorFilterRejectsUnboundAndNonPlayerReferences(t *testing.T) {
	t.Parallel()
	for _, ref := range []SensorReference{
		nullSensorReference(),
		{0x4786c0e0, 2, 2},
		{0x4786c0e0, 12, -1},
		{EmptyDefinitionHash, 12, 2},
	} {
		var writer SchemaBitWriter
		if err := (PlayerSensorReferenceFilterPredicate{Player: ref}).writeFilter(&writer); err == nil {
			t.Fatalf("accepted unresolved/nonplayer reference %+v", ref)
		}
	}
}
