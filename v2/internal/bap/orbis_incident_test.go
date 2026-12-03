package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestOrbisIncidentUnionPreservesInstalledIdentities(t *testing.T) {
	legacyCount := len(strings.Fields(orbisIncidentIndices))
	if legacyCount != 3083 || len(fromOrbisIncident) != 3902 {
		t.Fatal("installed catalogue counts changed")
	}
	for native := range uint16(3902) {
		canonical, ok := fromOrbisIncident[native]
		if !ok || toOrbisIncident[canonical] != native {
			t.Fatalf("native incident %d lost its independent identity", native)
		}
	}
	// These four native-only companions accompany both real King kill reports.
	// They must survive in order without aliasing an understood legacy event.
	in := StoryIncident{Events: []uint16{734, 2920, 1864, 3336, 970}, Arguments: []uint32{7}, Payload: []byte{1, 2, 3}}
	body, err := in.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := fromOrbisIncident.translate(body)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeStoryIncident(canonical)
	if err != nil || len(decoded.Events) != len(in.Events) || decoded.Events[0] != 606 {
		t.Fatal("compound event identity/order changed", err)
	}
	for _, event := range decoded.Events[1:] {
		if int(event) < legacyCount {
			t.Fatal("native-only companion was assigned a legacy meaning")
		}
	}
	roundTrip, err := toOrbisIncident.translate(canonical)
	if err != nil || !bytes.Equal(body, roundTrip) {
		t.Fatal("incident round trip changed arguments, payload or event order", err)
	}
	for _, event := range []uint16{3902, 4095} {
		invalid, err := (StoryIncident{Events: []uint16{734, event}}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fromOrbisIncident.translate(invalid); err == nil {
			t.Fatal("accepted incident outside installed native catalogue")
		}
	}
	if _, ok := toOrbisIncident[2114]; ok {
		t.Fatal("removed legacy incident acquired a new identity")
	}
}

func TestOrbisNativeCombatReportsRetainOwnedTerminalAndCompanions(t *testing.T) {
	raw, err := os.ReadFile("testdata/roi-native-combat-incidents.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Incidents []struct {
			Frame   int      `json:"frame"`
			Events  []uint16 `json:"native_events"`
			Payload string   `json:"payload_hex"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Incidents) != 2 {
		t.Fatal("missing independent native terminal reports", err)
	}
	for _, row := range fixture.Incidents {
		payload, err := hex.DecodeString(row.Payload)
		if err != nil {
			t.Fatal(err)
		}
		body, err := (StoryIncident{Events: row.Events, Payload: payload}).Marshal()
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
		report, err := DecodeCombatIncident(incident)
		if err != nil {
			t.Fatal(err)
		}
		if report.Context.Header.Subject.Key != 0x0102030405060708 ||
			report.Attacker.CharacterKey == nil || *report.Attacker.CharacterKey != 0x0102030405060708 ||
			(report.Victim.CharacterKey != nil && *report.Victim.CharacterKey == 0x0102030405060708) || report.Victim.Identity.CombatantNameHash == nil ||
			*report.Victim.Identity.CombatantNameHash != 0x3152fa45 || report.Victim.Unknown10 == nil ||
			*report.Victim.Unknown10 != 0x74bdfeeb {
			t.Fatalf("frame %d: native subject/attacker/victim changed", row.Frame)
		}
		kind, _, _ := classifyMissionCombat(incident)
		if kind != "kill" {
			t.Fatalf("frame %d: owned terminal became %q", row.Frame, kind)
		}
		back, err := toOrbisIncident.translate(canonical)
		if err != nil || !bytes.Equal(back, body) || len(incident.Events) != len(row.Events) {
			t.Fatal("native-only tags or payload were discarded", err)
		}
		// Wrong ownership must not become a kill merely because tags survived.
		changed := incident
		changed.Payload = append([]byte(nil), incident.Payload...)
		writeMSBUintBits(changed.Payload, 35, 64, 0x1112131415161718)
		if kind, _, _ := classifyMissionCombat(changed); kind != "" {
			t.Fatal("foreign subject earned a terminal")
		}
		if !reflect.DeepEqual(incident.Payload, payload) {
			t.Fatal("translation rewrote combat payload")
		}
	}
}
