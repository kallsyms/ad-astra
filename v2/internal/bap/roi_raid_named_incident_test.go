package bap

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func roiRaidNamedPlayerFixture(t *testing.T) []byte {
	t.Helper()
	// Explicit source widths from the independent native network descriptors:
	// header32 + subject3/64 + player64/6/64/64/1/3/2 =303 bits.
	w := SchemaBitWriter{}
	for _, field := range []struct {
		value uint64
		bits  int
	}{
		{71, 32}, {2, 3}, {0x1020304050607080, 64},
		{0x1020304050607080, 64}, {7, 6}, {0x1122334455667788, 64},
		{0x8877665544332211, 64}, {1, 1}, {3, 3}, {1, 2},
	} {
		w.WriteUint(field.value, field.bits)
	}
	return w.Bytes()
}

func TestROIRaidNamedPlayerNativeSourceJoinAndTranslation(t *testing.T) {
	file, err := os.Open("../../../progress_logs/ps4-port/roi-raid-named-incident-source-v2.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var source struct {
		Incidents map[string]struct {
			NativeEvent uint16 `json:"native_event"`
			Selector    int    `json:"selector"`
		}
		Wire struct {
			Schema string `json:"schema"`
			Bits   int    `json:"bits"`
			Bytes  int    `json:"bytes"`
		}
		Back struct {
			Component      string   `json:"component"`
			Pattern        string   `json:"accepted_pattern"`
			PlayerEvent    uint16   `json:"player_event"`
			CompanionEvent uint16   `json:"companion_event"`
			Criteria       []string `json:"criterion_identifiers"`
		} `json:"aksis_back"`
	}
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	if source.Wire.Schema != "80800854" || source.Wire.Bits != 303 || source.Wire.Bytes != 38 || len(source.Incidents) != 7 {
		t.Fatal("independent named-player native source changed")
	}
	if source.Back.Component != "8179e78e" || source.Back.Pattern != "8179e9a0" ||
		source.Back.PlayerEvent != ROIRaidNativeAksisBackUsed || source.Back.CompanionEvent != 2290 ||
		!reflect.DeepEqual(source.Back.Criteria, []string{"124ad08d", "1470a6cb"}) {
		t.Fatal("Aksis accepted-use component or independent native criteria changed")
	}
	for hash, native := range map[string]uint16{
		"06fbb745": ROIRaidNativeStationUsed, "52c95207": ROIRaidNativeSocketUsed,
		"e8b880cf": ROIRaidNativeSocketA, "e8b880cc": ROIRaidNativeSocketB, "e8b880cd": ROIRaidNativeSocketC,
		"8039f200": ROIRaidNativeAksisBackUsed,
	} {
		row, ok := source.Incidents[hash]
		if !ok || row.NativeEvent != native || row.Selector != 3 {
			t.Fatalf("source action %s lost its native identity", hash)
		}
		payload := roiRaidNamedPlayerFixture(t)
		body, err := (StoryIncident{Events: []uint16{native}, Payload: payload}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		canonical, err := fromOrbisIncident.translate(body)
		if err != nil {
			t.Fatal(err)
		}
		incident, err := DecodeStoryIncident(canonical)
		if err != nil {
			t.Fatal(err)
		}
		report, err := DecodeROIRaidNamedPlayerIncident(incident, native)
		if err != nil || report.Header.Serial != 71 || !report.ownedBy(0x1020304050607080) ||
			report.Player.Team != 4 || report.Player.Unknown10 != 0x1122334455667788 ||
			report.Player.Unknown18 != 0x8877665544332211 || !report.Player.Unknown20 ||
			report.Player.Unknown21 != 2 || report.Player.Unknown22 != 0 {
			t.Fatal("native named-player payload changed", report, err)
		}
		roundTrip, err := toOrbisIncident.translate(canonical)
		if err != nil || !bytes.Equal(roundTrip, body) || !bytes.Equal(payload, incident.Payload) {
			t.Fatal("normalization changed native events or player payload", err)
		}
	}
	companion := source.Incidents["95863f88"]
	if companion.NativeEvent != 2290 || companion.Selector != 0 {
		t.Fatal("Aksis companion lost its separate non-player selector")
	}
	incident := StoryIncident{Events: []uint16{fromOrbisIncident[2290]}, Payload: roiRaidNamedPlayerFixture(t)}
	if _, err := DecodeROIRaidNamedPlayerIncident(incident, 2290); err == nil {
		t.Fatal("non-player Aksis companion entered player decoder")
	}
}

func TestROIRaidNamedPlayerRejectsWrongShapeIdentityAndOwnership(t *testing.T) {
	base := StoryIncident{Events: []uint16{fromOrbisIncident[ROIRaidNativeStationUsed]}, Payload: roiRaidNamedPlayerFixture(t)}
	for _, test := range []struct {
		name   string
		change func(*StoryIncident)
	}{
		{"no-event", func(x *StoryIncident) { x.Events = nil }},
		{"wrong-event", func(x *StoryIncident) { x.Events[0] = fromOrbisIncident[ROIRaidNativeSocketUsed] }},
		{"raw-native-event", func(x *StoryIncident) { x.Events[0] = ROIRaidNativeStationUsed }},
		{"duplicate-event", func(x *StoryIncident) { x.Events = append(x.Events, x.Events[0]) }},
		{"arguments", func(x *StoryIncident) { x.Arguments = []uint32{1} }},
		{"short", func(x *StoryIncident) { x.Payload = x.Payload[:37] }},
		{"long", func(x *StoryIncident) { x.Payload = append(x.Payload, 0) }},
		{"nonzero-padding", func(x *StoryIncident) { x.Payload[37] |= 1 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := base
			input.Events = append([]uint16(nil), base.Events...)
			input.Payload = append([]byte(nil), base.Payload...)
			test.change(&input)
			if _, err := DecodeROIRaidNamedPlayerIncident(input, ROIRaidNativeStationUsed); err == nil {
				t.Fatal("invalid named player report accepted")
			}
		})
	}
	if _, err := DecodeROIRaidNamedPlayerIncident(base, 2665); err == nil {
		t.Fatal("unqualified incident entered scoped decoder")
	}
	input := base
	input.Events = []uint16{fromOrbisIncident[ROIRaidNativeSocketUsed], base.Events[0]}
	before := append([]uint16(nil), input.Events...)
	report, err := DecodeROIRaidNamedPlayerIncident(input, ROIRaidNativeStationUsed)
	if err != nil || !reflect.DeepEqual(before, input.Events) {
		t.Fatal("ordered companion was discarded", err)
	}
	if report.ownedBy(0) || report.ownedBy(9) {
		t.Fatal("foreign player authorized named report")
	}
	report.Header.Subject.Kind = 0
	if report.ownedBy(report.Player.CharacterKey) {
		t.Fatal("non-character subject authorized named report")
	}
	report.Header.Subject.Kind = 1
	report.Player.CharacterKey++
	if report.ownedBy(report.Header.Subject.Key) {
		t.Fatal("mismatched subject/player authorized named report")
	}
}
