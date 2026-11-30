package bap

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestSquadQuotaFeedbackWithoutAlertTransition(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath("captures/rpcs3/analysis/20261007-crota-review/wizard-quota-feedback.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Observations []struct {
			Frame  int
			Record StorySenseRecord
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Observations) != 4 {
		t.Fatalf("observations=%d", len(fixture.Observations))
	}
	for _, observation := range fixture.Observations {
		state, ok := observation.Record.SquadState()
		if !ok || state.AlertState != 0 {
			t.Fatalf("frame %d: unalerted Wizard feedback lost: %+v", observation.Frame, state)
		}
		switch observation.Frame {
		case 203:
			if state.Generation != nil || state.ReferenceMatchedMemberCount != nil || !reflect.DeepEqual(state.ConsumedByTemplate, []int32{0}) {
				t.Fatalf("initial state: %+v", state)
			}
		case 947:
			if state.Generation == nil || *state.Generation != 1 || state.ReferenceMatchedMemberCount != nil || state.ConsumedByTemplate != nil {
				t.Fatalf("generation-only delta: %+v", state)
			}
		case 999:
			if state.ReferenceMatchedMemberCount == nil || *state.ReferenceMatchedMemberCount != 1 || state.Generation != nil || state.ConsumedByTemplate != nil {
				t.Fatalf("population delta: %+v", state)
			}
		case 1081:
			if state.ReferenceMatchedMemberCount == nil || *state.ReferenceMatchedMemberCount != 0 || state.Generation != nil || !reflect.DeepEqual(state.ConsumedByTemplate, []int32{1}) {
				t.Fatalf("depleted quota: %+v", state)
			}
		default:
			t.Fatalf("unexpected frame %d", observation.Frame)
		}
	}
}

func TestSquadQuotaFeedbackRejectsIncompleteVector(t *testing.T) {
	t.Parallel()
	for _, fields := range []map[int]SenseSchemaField{
		{},
		{0: {Value: 9}},
		{0: {Value: 1}},
		{0: {Value: 1}, 1: {Children: map[int]SenseSchemaField{0: {Value: 0x7fffffff}}}},
	} {
		record := StorySenseRecord{Sensor: StorySensorKey{Variant: 1}, SchemaFields: map[int]SenseSchemaField{10: {Children: fields}}}
		if _, ok := record.SquadState(); ok {
			t.Fatalf("invalid quota vector accepted: %+v", fields)
		}
	}
	if _, ok := (StorySenseRecord{Sensor: StorySensorKey{Variant: 4}}).SquadState(); ok {
		t.Fatal("object interpreted as squad")
	}
}
