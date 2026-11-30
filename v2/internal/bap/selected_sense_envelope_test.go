package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type nativeSenseEnvelopeCase struct {
	Name          string         `json:"name"`
	UnknownHeader uint32         `json:"unknown_header"`
	SchemaHex     string         `json:"schema_hex"`
	FirstSensor   StorySensorKey `json:"first_sensor"`
	FirstPlayer   *struct {
		ContentOrdinal int32  `json:"content_ordinal"`
		Ready          bool   `json:"ready"`
		Started        bool   `json:"started"`
		Sequence       uint32 `json:"sequence"`
		CharacterKey   uint64 `json:"character_key"`
	} `json:"first_player"`
}

func nativeSenseEnvelopeCases(t *testing.T) []nativeSenseEnvelopeCase {
	t.Helper()
	data, err := os.ReadFile("../../../captures/rpcs3/analysis/20261016-fireteam-sense-envelope/sense-headers.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		FormatVersion int                       `json:"format_version"`
		Cases         []nativeSenseEnvelopeCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &file); err != nil || file.FormatVersion != 1 || len(file.Cases) != 4 {
		t.Fatal("missing native/hardware sense envelope fixtures", err)
	}
	return file.Cases
}

func TestSelectedSenseOpaqueEnvelopeMetadataKeepsNativeSchema(t *testing.T) {
	t.Parallel()
	for _, fixture := range nativeSenseEnvelopeCases(t) {
		t.Run(fixture.Name, func(t *testing.T) {
			body, err := hex.DecodeString(fixture.SchemaHex)
			if err != nil {
				t.Fatal(err)
			}
			request := NewSelectedAccountRequest([8]byte{7: 9}, SAKind06, body, fixture.UnknownHeader)
			parsed, err := ParseSelectedAccountRequest(request.Marshal())
			if err != nil || parsed.UnknownHeader != fixture.UnknownHeader {
				t.Fatal("opaque envelope metadata was lost", err)
			}
			update, err := decodeSelectedSense(parsed)
			if err != nil || len(update.Records) == 0 || update.Records[0].Sensor != fixture.FirstSensor {
				t.Fatal("native sensed-schema record rejected or shifted by envelope metadata", err)
			}
			direct, err := DecodeStorySense(body)
			if err != nil || !reflect.DeepEqual(update, direct) {
				t.Fatal("envelope metadata changed typed body decoding", err)
			}
			if expected := fixture.FirstPlayer; expected != nil {
				first := update.Records[0]
				if first.PlayerState == nil || first.PlayerState.Core.ContentOrdinal != expected.ContentOrdinal || first.PlayerState.Core.Ready() != expected.Ready || first.PlayerState.Core.Started() != expected.Started || first.Sequence != expected.Sequence || first.PlayerState.CharacterKey != expected.CharacterKey {
					t.Fatal("independent native player fields were not preserved")
				}
			}
		})
	}
}

func TestSelectedSenseNonzeroEnvelopeRetainsStructuralValidation(t *testing.T) {
	t.Parallel()
	fixture := nativeSenseEnvelopeCases(t)[0]
	body, err := hex.DecodeString(fixture.SchemaHex)
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest([8]byte{7: 9}, SAKind06, body, fixture.UnknownHeader)
	for length := 0; length < len(body); length++ {
		short := request
		short.Body = body[:length]
		if _, err := decodeSelectedSense(short); err == nil {
			t.Fatalf("nonzero envelope admitted truncated schema at %d/%d bytes", length, len(body))
		}
	}
	for _, tail := range []byte{0, 1} {
		invalid := request
		invalid.Body = append(append([]byte(nil), body...), tail)
		if _, err := decodeSelectedSense(invalid); err == nil {
			t.Fatal("nonzero envelope admitted extra schema bytes")
		}
	}
	invalid := request
	invalid.Body = append([]byte(nil), body...)
	invalid.Body[1] |= 0x40 // The tenth prefix bit is the required native zero marker.
	if _, err := decodeSelectedSense(invalid); err == nil {
		t.Fatal("nonzero envelope admitted unsupported sense prefix marker")
	}
	invalid = request
	invalid.Kind = SASendClientHeartbeat
	if _, err := decodeSelectedSense(invalid); err == nil {
		t.Fatal("non-sensor request accepted as sensed schema")
	}
}

func TestSelectedSenseNonzeroEnvelopeUsesAuthenticatedGuestSlot(t *testing.T) {
	t.Parallel()
	fixture := nativeSenseEnvelopeCases(t)[0]
	body, err := hex.DecodeString(fixture.SchemaHex)
	if err != nil {
		t.Fatal(err)
	}
	native, err := DecodeStorySense(body)
	if err != nil || len(native.Records) != 1 || native.Records[0].PlayerState == nil {
		t.Fatal("native campaign fixture does not contain one typed player record", err)
	}
	s, req := destinationGuestPlayerFixture(t, darkWithinActivity, 1)
	key := s.selectedCore.primaryPlayerSensorKey()
	guest := destinationPlayerObservation(t, req, key, *native.Records[0].PlayerState)
	guest.UnknownHeader = fixture.UnknownHeader
	if _, err := s.destinationCoreSensorFeedback(guest); err != nil {
		t.Fatal("valid native-shaped guest sense rejected", err)
	}
	if live := s.selectedCore.Senses[key]; live.PlayerState == nil || !live.PlayerState.Core.Ready() {
		t.Fatal("guest Ready did not reach its own admitted player sensor")
	}
	foreign := destinationPlayerObservation(t, req, StorySensorKey{key.Key, 12, key.Index - 1}, *native.Records[0].PlayerState)
	foreign.UnknownHeader = fixture.UnknownHeader
	if _, err := s.destinationCoreSensorFeedback(foreign); err == nil {
		t.Fatal("nonzero envelope bypassed authenticated player-slot validation")
	}
}
