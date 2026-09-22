package bap

import (
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestDevilsLairSepiksVitalityAA(t *testing.T) {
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
	for _, round := range []uint32{1, 2} {
		body, err := devilsLairSepiksReinforcementEffect(round)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil || len(records) != 2 {
			t.Fatal("reinforcement scope", len(records), err)
		}
		for _, index := range []int{5, 6} {
			record, ok := records[StorySensorKey{0xfe8501fa, 1, index}]
			if !ok {
				t.Fatal("wrong add key")
			}
			r := newBubbleReader(record.Data)
			if r.bit() || !r.bit() || !r.bit() || r.u(32) != 0xfe8501fa || r.u(7) != 4 || r.u(16) != 0x8001 || r.u(2) != 0 || !r.bit() || r.u(4) != 2 || r.u(16) != 0x8001 || r.u(16) != 0x8001 || r.bit() || !r.bit() || r.u(31) != uint64(round) {
				t.Fatal("demand/reset/operation mismatch")
			}
			if r.u(6) != 0 || !r.bit() || r.u(6) != uint64(index+8) || !r.bit() || r.u(5) != uint64(index+4) || r.bit() || r.u(2) != 1 || r.u(3) != 1 || r.bit() || r.bit() || r.err != nil || r.Position != record.Bits {
				t.Fatal("routing/tail mismatch")
			}
		}
	}
	for _, round := range []uint32{0, 3, 0x80000000} {
		if _, err := devilsLairSepiksReinforcementEffect(round); err == nil {
			t.Fatal("unbounded operation")
		}
	}
}
