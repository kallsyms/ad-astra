package bap

import (
	"math"
	"testing"
)

func TestDeviceControllerReopeningPreservesOtherChannelsAndRetry(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0x31978f1d, 22, 100}
	core := selectedAccountCore{}
	initial := DeviceControllerState{Channels: [3]DeviceControllerChannel{
		{Target: 1, Revision: 2, Immediate: true},
		{Target: 0.5, Revision: 4},
	}}
	if _, _, err := core.applyMissionSensorCommand(key, initial, false, 1); err != nil {
		t.Fatal(err)
	}
	for step, trial := range []struct {
		target   float32
		revision int16
	}{{1, 1}, {0, 2}, {1, 3}, {1, 3}} {
		next, err := core.deviceControllerTargetState(key, []DeviceChannelTarget{{Channel: 2, Target: trial.target}})
		if err != nil {
			t.Fatal(err)
		}
		if next.Channels[0] != initial.Channels[0] || next.Channels[1] != initial.Channels[1] ||
			next.Channels[2].Target != trial.target || next.Channels[2].Revision != trial.revision {
			t.Fatalf("reopen/retry %d changed unrelated channels or lost revision: %+v", step, next)
		}
		if _, _, err := core.applyMissionSensorCommand(key, next, false, uint32(step+2)); err != nil {
			t.Fatal(err)
		}
		encoded, err := missionCommandRecord(next, false)
		if err != nil {
			t.Fatal(err)
		}
		// The independent native descriptor has mandatory float/short/bool
		// triples. Verify its framing reaches the absent sensed-state suffix.
		r := newBubbleReader(encoded.Data)
		resetAuthority := r.bit()
		hasAuthority := r.bit()
		if !resetAuthority || !hasAuthority {
			t.Fatal("complete device authority lacks initialization flags")
		}
		fields, err := scanSelectedSchemaState(r, 0x80803217, -1, 0, true)
		if err != nil || len(fields) != 9 || r.bit() || r.Position != encoded.Bits {
			t.Fatal("device authority violates native framing", err, r.Position, encoded.Bits)
		}
	}
}

func TestDeviceControllerRejectsInvalidChannelsAndRevisionWrap(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{1, 22, 2}
	core := selectedAccountCore{}
	for _, targets := range [][]DeviceChannelTarget{
		nil, {{Channel: -1}}, {{Channel: 3}}, {{Channel: 0}, {Channel: 0}},
		{{Channel: 1, Target: -1}}, {{Channel: 1, Target: 2}},
		{{Channel: 1, Target: float32(math.NaN())}}, {{Channel: 1, Target: float32(math.Inf(1))}},
	} {
		if _, err := core.deviceControllerTargetState(key, targets); err == nil {
			t.Fatal("accepted invalid target update", targets)
		}
	}
	state := DeviceControllerState{Channels: [3]DeviceControllerChannel{{Revision: math.MaxInt16}}}
	if _, _, err := core.applyMissionSensorCommand(key, state, false, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := core.deviceControllerTargetState(key, []DeviceChannelTarget{{Channel: 0, Target: 1}}); err == nil {
		t.Fatal("device revision wrapped instead of rejecting exhaustion")
	}
	if got := core.MissionAuthority[key].(DeviceControllerState); got != state {
		t.Fatal("failed update mutated retained authority")
	}
}
