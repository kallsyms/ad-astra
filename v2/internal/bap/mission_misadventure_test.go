package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestMissionMisadventureLiveDeath(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../../progress_logs/devils-lair-20260918-evidence/refinery-j-misadventure.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Schema string `json:"schema_hex"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	wire, err := hex.DecodeString(fixture.Schema)
	if err != nil {
		t.Fatal(err)
	}
	in, err := DecodeStoryIncident(wire)
	if err != nil {
		t.Fatal(err)
	}
	if kind, _ := classifyPatrolBountyIncident(in); kind != "death" {
		t.Fatal("Patrol missed owned misadventure death")
	}
	kind, serial, precision := classifyMissionCombat(in)
	if kind != "death" || serial == "" || precision || missionPrimaryWeaponKill(in) {
		t.Fatalf("misadventure classified as %q/%q precision=%v", kind, serial, precision)
	}
	if got := readMSBUintBits(in.Payload, 35, 64); got != 0x200000000ef35ec8 {
		t.Fatalf("death owner %x", got)
	}
	for _, mutate := range []func(*StoryIncident){
		func(i *StoryIncident) { i.Payload = i.Payload[:164] },
		func(i *StoryIncident) { i.Payload = append(i.Payload, 0, 0, 0, 0) },
		func(i *StoryIncident) { i.Arguments = []uint32{1} },
		func(i *StoryIncident) { writeMSBUintBits(i.Payload, 32, 3, 1) },
		func(i *StoryIncident) { i.Events = []uint16{606, 1484, 1893} },
	} {
		copy := StoryIncident{Events: append([]uint16(nil), in.Events...), Payload: append([]byte(nil), in.Payload...)}
		mutate(&copy)
		if kind, _, _ := classifyMissionCombat(copy); kind != "" {
			t.Fatalf("accepted altered short death: %+v", copy)
		}
	}
}
