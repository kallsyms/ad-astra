//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestActivityIncidentsHardwareLayouts(t *testing.T) {
	data, err := os.ReadFile("testdata/activity-incidents.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Rows []struct {
			Frame int    `json:"frame"`
			Body  string `json:"body_hex"`
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Rows) != 3 {
		t.Fatal("missing independent event layouts")
	}
	for _, row := range fixture.Rows {
		body, err := hex.DecodeString(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		event, err := DecodeStoryIncident(body)
		if err != nil {
			t.Fatal(err)
		}
		var payload []byte
		var decode func([]byte) error
		switch row.Frame {
		case 3546:
			x, decodeErr := DecodeActivityPlayerIncident(event.Payload)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			// Earlier C03 supplies these identities; the Director supplies the
			// activity hash. They are not per-event opaque byte constants.
			if x.Header.Subject.Key != 0xf1346a30ca11 || x.Player.Unknown10 != x.Header.Subject.Key || x.Player.Unknown18 != 0x7b6044fa8f275ee || x.Player.CharacterKey != 0x200000000ef35ec8 || x.ActivityHash != cityArrivalActivity.ActivityHash {
				t.Fatalf("setup identity differs: %+v", x)
			}
			payload, err = x.Marshal()
			decode = func(data []byte) error { _, err := DecodeActivityPlayerIncident(data); return err }
		case 3625:
			x, decodeErr := DecodeActivityPhaseIncident(event.Payload)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			if x.ActivityIndex != 162 || x.PhaseHash != authoredPhaseHash("cine_107_twr_phase") || x.Unknown18 != x.Header.Subject.Key || x.Unknown28 {
				t.Fatalf("phase does not match authored next-phase catalog: %+v", x)
			}
			payload, err = x.Marshal()
			decode = func(data []byte) error { _, err := DecodeActivityPhaseIncident(data); return err }
		case 3683:
			x, decodeErr := DecodeActivityResultIncident(event.Payload)
			if decodeErr != nil {
				t.Fatal(decodeErr)
			}
			if x.ActivityHash != cityArrivalActivity.ActivityHash || x.Player.Unknown21 != 1 || x.Unknown68 != -1 || x.Unknown6C != -1 {
				t.Fatalf("cinematic result layout differs: %+v", x)
			}
			payload, err = x.Marshal()
			decode = func(data []byte) error { _, err := DecodeActivityResultIncident(data); return err }
		default:
			t.Fatalf("unexpected fixture frame%d", row.Frame)
		}
		if err != nil || !bytes.Equal(payload, event.Payload) {
			t.Fatalf("frame%d payload mismatch: %v", row.Frame, err)
		}
		event.Payload = payload
		encoded, err := event.Marshal()
		if err != nil || !bytes.Equal(encoded, body) {
			t.Fatalf("frame%d complete incident envelope mismatch: %v", row.Frame, err)
		}
		for _, invalid := range [][]byte{payload[:len(payload)-1], append(bytes.Clone(payload), 0)} {
			if decode(invalid) == nil {
				t.Fatalf("frame%d accepted an invalid payload length", row.Frame)
			}
		}
		invalid := bytes.Clone(payload)
		invalid[len(invalid)-1] |= 1 // Each independently decoded schema has padding.
		if decode(invalid) == nil {
			t.Fatalf("frame%d accepted nonzero padding", row.Frame)
		}
	}
}
