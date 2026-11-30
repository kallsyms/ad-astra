package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestDevilsLairZGuardExactSenseBatches(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../game/testdata/devils_lair_z_lair_presence.json")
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
			if s.Sensor != (StorySensorKey{0xfe8501fa, 1, 17}) || s.Sequence != r.Sequence {
				continue
			}
			found = true
			if !reflect.DeepEqual(s.NativeFields, r.Fields) {
				t.Fatalf("frame%d fields=%v want%v", r.Frame, s.NativeFields, r.Fields)
			}
			data := devilsSquadStateData("lair", 4, "sq_bossbattle_fallen02", s)
			_, present := data["memberCount"]
			_, want := r.Fields[3]
			if present != want {
				t.Fatalf("frame%d changed optional count presence", r.Frame)
			}
		}
		if !found {
			t.Fatalf("frame%d missing guard", r.Frame)
		}
	}
}
