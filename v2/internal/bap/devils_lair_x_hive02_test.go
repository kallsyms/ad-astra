package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestDevilsLairXHive02ExactSenseBatches(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../game/testdata/devils_lair_x_hive02.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Records []struct {
			Frame    int
			Sequence uint32
			Fields   map[int]uint64
			BodyHex  string `json:"body_hex"`
		}
	}
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, r := range fixture.Records {
		body, err := hex.DecodeString(r.BodyHex)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeStorySense(body)
		if err != nil {
			t.Fatalf("frame%d: %v", r.Frame, err)
		}
		found := false
		for _, s := range decoded.Records {
			if s.Sensor != (StorySensorKey{0x4c63792c, 1, 47}) || s.Sequence != r.Sequence {
				continue
			}
			found = true
			if !reflect.DeepEqual(s.NativeFields, r.Fields) {
				t.Fatalf("frame%d fields=%v want%v", r.Frame, s.NativeFields, r.Fields)
			}
			if _, present := devilsSquadStateData("refinery", 1, "sq_objective_hive02", s)["memberCount"]; present {
				t.Fatalf("frame%d fabricated count", r.Frame)
			}
		}
		if !found {
			t.Fatalf("frame%d missing expected record", r.Frame)
		}
	}
}
