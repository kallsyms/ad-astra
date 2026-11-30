package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"
)

func TestDevilsLairSepiksVitalityAA(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("testdata/devils_lair_aa_sepiks_vitality.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Frame    int
		Sequence uint32
		Raw8     uint64
		BodyHex  string `json:"body_hex"`
	}
	if err = json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatal("AA fixture scope")
	}
	for _, r := range rows {
		raw, err := hex.DecodeString(r.BodyHex)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeStorySense(raw)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, rec := range decoded.Records {
			if rec.Sensor != (StorySensorKey{0xfe8501fa, 2, 4}) {
				continue
			}
			if rec.Sequence != r.Sequence || rec.NativeFields[8] != r.Raw8 {
				t.Fatal("AA vitality record changed", r.Frame, rec)
			}
			e, ok := devilsSepiksVitalityEvent(1, "lair", 6, rec)
			if !ok || e.Type != "strike.sepiks.vitality" || e.Data["raw"] != r.Raw8 {
				t.Fatal("fixed actor health not admitted")
			}
			found = true
			for _, role := range []int{0, 2, 3} {
				if _, ok := devilsSepiksVitalityEvent(role, "lair", 6, rec); ok {
					t.Fatal("foreign role accepted")
				}
			}
			for _, epoch := range []float64{0, -1, 0.5, math.NaN(), math.Inf(1)} {
				if _, ok := devilsSepiksVitalityEvent(1, "lair", epoch, rec); ok {
					t.Fatal("invalid epoch accepted")
				}
			}
			if _, ok := devilsSepiksVitalityEvent(1, "blast", 6, rec); ok {
				t.Fatal("foreign scene")
			}
			copy := rec
			copy.Sensor.Index = 8
			if _, ok := devilsSepiksVitalityEvent(1, "lair", 6, copy); ok {
				t.Fatal("different actor")
			}
			copy = rec
			copy.Sequence = 0
			if _, ok := devilsSepiksVitalityEvent(1, "lair", 6, copy); ok {
				t.Fatal("zero sequence")
			}
			copy = rec
			copy.NativeFields = map[int]uint64{}
			if _, ok := devilsSepiksVitalityEvent(1, "lair", 6, copy); ok {
				t.Fatal("missing fraction became zero")
			}
			copy.NativeFields[8] = 16
			if _, ok := devilsSepiksVitalityEvent(1, "lair", 6, copy); ok {
				t.Fatal("invalid quantized value")
			}
		}
		if !found {
			t.Fatal("missing fixed actor", r.Frame)
		}
	}
}
func TestDevilsLairSepiksReinforcementAuthority(t *testing.T) {
	t.Parallel()
	core := &selectedAccountCore{Catalog: "devils-lair", MissionSeed: 77}
	for round := 1; round <= 2; round++ {
		records := devilsLatePolicyRecords(t, core, fmt.Sprintf("encounter.activate/devils_lair_sepiks_reinforcements_%d", round))
		if len(records) != 2 {
			t.Fatal("reinforcement scope", len(records))
		}
		for _, index := range []int{5, 6} {
			key := StorySensorKey{0xfe8501fa, 1, index}
			if _, ok := records[key]; !ok {
				t.Fatal("wrong reinforcement key")
			}
			state := core.MissionAuthority[key].(SquadSensorState)
			if state.AIObjective == nil || *state.AIObjective != (SensorReference{0xfe8501fa, 3, 1}) || state.DesiredMemberCounts == nil || !reflect.DeepEqual(*state.DesiredMemberCounts, []int16{1, 1}) {
				t.Fatal("wrong authored reinforcement demand", state)
			}
			if state.Generation == nil || *state.Generation != uint32(round) || state.Unknown68 == nil || *state.Unknown68 != int32(index+7) || state.ObjectiveAttachment == nil || *state.ObjectiveAttachment != int32(index+3) {
				t.Fatal("round did not restart owned squad/routing", state)
			}
		}
	}
}
