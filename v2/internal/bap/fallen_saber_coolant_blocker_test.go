package bap

import (
	"encoding/hex"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestFallenSaberCoolantOpensOnlyTheQualifiedGrenadeBlocker(t *testing.T) {
	t.Parallel()
	const name = "device_mind_a_strikeroom_grenade_blocker"
	key := StorySensorKey{saberBunker, 22, 100}
	scene, err := destinationPackageScene("fallen-saber", 128)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := scene.sensorNamed("31978f1d", name, 22)
	if err != nil || controller.Index != key.Index {
		t.Fatal("installed blocker identity differs", controller, err)
	}
	_, initial, err := fallenSaberInitial(scene)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range initial {
		if command.Name == name && len(command.DeviceTargets) != 0 {
			t.Fatal("fresh Mine constructor opened the coolant blocker")
		}
	}
	core := selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: DeviceControllerState{}}}
	for _, objective := range []string{"reach_bunker", "bunker", "coolant", "carry", "arena"} {
		commands, err := fallenSaberObjective(objective, nil)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, command := range commands {
			if command.Name != name {
				continue
			}
			found++
			if objective != "coolant" || command.Role != 1 || command.Registry != saberBunker ||
				command.Family != 22 || len(command.DeviceTargets) != 1 ||
				command.DeviceTargets[0] != (DeviceChannelTarget{Channel: 0, Target: 1}) {
				t.Fatal("blocker motion escaped the qualified coolant phase", objective, command)
			}
			state, err := core.deviceControllerTargetState(key, command.DeviceTargets)
			if err != nil {
				t.Fatal(err)
			}
			if state.Channels[0] != (DeviceControllerChannel{Target: 1, Revision: 1}) ||
				state.Channels[1] != (DeviceControllerChannel{}) || state.Channels[2] != (DeviceControllerChannel{}) {
				t.Fatal("ordinary target publication lost revision1 or changed another channel", state)
			}
			record, err := state.record(false)
			if err != nil || record.Bits != 150 || hex.EncodeToString(record.Data) != "4fe00000200040000000100000000000080000" {
				t.Fatal("blocker command differs from independent normal typed golden", record, err)
			}
			core.MissionAuthority[key] = state
		}
		if (objective == "coolant" && found != 1) || (objective != "coolant" && found != 0) {
			t.Fatal("coolant phase omitted or repeated its blocker command", objective, found)
		}
	}
	commands, err := fallenSaberEffects(game.Command{Type: "objective.complete", Objective: "coolant"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, command := range commands {
		if command.Name != name {
			continue
		}
		found++
		state, err := core.deviceControllerTargetState(key, command.DeviceTargets)
		if err != nil || state != core.MissionAuthority[key] {
			t.Fatal("earned reentry changed the existing open revision", state, err)
		}
	}
	if found != 1 {
		t.Fatal("earned coolant completion did not restore the open blocker", found)
	}
}
