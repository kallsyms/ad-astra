package bap

import (
	"encoding/hex"
	"math"
	"testing"
)

// July27 primary8731 C12 schema body (one2665 event, no args,49 payload bytes).
const nativeDevilsBlastApproach = "0d348627a3df99a8800000003bcd7b20800000003bcd7b2030000f137070907412cb4c3670af4012324f0fb1ca0f4017c08e4ee280"

func TestDevilsBlastApproachNativeOwnershipAndScope(t *testing.T) {
	t.Parallel()
	raw, _ := hex.DecodeString(nativeDevilsBlastApproach)
	in, err := DecodeStoryIncident(raw)
	if err != nil {
		t.Fatal(err)
	}
	owner, key, err := DecodeSensorIncident2665(in)
	if err != nil || owner != 0x200000000ef35ec8 || key != (StorySensorKey{0x3c3ec728, 29, 47}) {
		t.Fatalf("native binding %x %+v: %v", owner, key, err)
	}
	event, ok, err := devilsBlastApproachEvent(1, "refinery", "reach_blast", 1, owner, in)
	if err != nil || !ok || event.Type != "strike.sensor.signal" || event.ID != "strike/trigger/1/blast_approach" || event.Data["name"] != "blast_approach" {
		t.Fatalf("event %+v %v %v", event, ok, err)
	}
	for _, tc := range []struct {
		name         string
		role         int
		scene, phase string
		epoch        float64
		owner        uint64
	}{
		{"secondary", 2, "refinery", "reach_blast", 1, owner},
		{"foreign-owner", 1, "refinery", "reach_blast", 1, owner + 1},
		{"zero-owner", 1, "refinery", "reach_blast", 1, 0},
		{"wrong-scene", 1, "blast", "reach_blast", 1, owner},
		{"early-phase", 1, "refinery", "refinery_wave_3", 1, owner},
		{"late-phase", 1, "refinery", "walker", 1, owner},
		{"zero-epoch", 1, "refinery", "reach_blast", 0, owner},
		{"fraction-epoch", 1, "refinery", "reach_blast", 1.5, owner},
		{"nan-epoch", 1, "refinery", "reach_blast", math.NaN(), owner},
		{"infinite-epoch", 1, "refinery", "reach_blast", math.Inf(1), owner},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok, err := devilsBlastApproachEvent(tc.role, tc.scene, tc.phase, tc.epoch, tc.owner, in); err != nil || ok {
				t.Fatalf("accepted=%v err=%v", ok, err)
			}
		})
	}
	for _, mutate := range []func(*StoryIncident){
		func(i *StoryIncident) {
			i.Payload = append([]byte(nil), i.Payload...)
			writeMSBUintBits(i.Payload, 342, 16, 32768+46)
		},
		func(i *StoryIncident) { i.Events = []uint16{2805} },
		func(i *StoryIncident) { i.Arguments = []uint32{1} },
		func(i *StoryIncident) { i.Payload = i.Payload[:48] },
	} {
		bad := in
		mutate(&bad)
		if _, ok, err := devilsBlastApproachEvent(1, "refinery", "reach_blast", 1, owner, bad); err != nil || ok {
			t.Fatalf("malformed/foreign accepted=%v err=%v", ok, err)
		}
	}
}
