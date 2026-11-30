package bap

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func comingWarEarnedAirfieldState() map[string]any {
	return map[string]any{
		"scene": "airfield", "phase": "escape", "syrokDead": true,
		"arenaClears": map[string]any{"arena-psions-left": true, "arena-psions-right": true},
	}
}

func comingWarDoorCommands(t *testing.T, state map[string]any) []storySensorCommand {
	t.Helper()
	commands, err := comingWarEffects(game.Command{Type: "encounter.activate", Objective: "airfield"}, state)
	if err != nil {
		t.Fatal(err)
	}
	var doors []storySensorCommand
	for _, command := range commands {
		if command.Family == 22 {
			doors = append(doors, command)
		}
	}
	return doors
}

func TestComingWarAirfieldDoorUsesIndependentPlacedPhysicalBinding(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/coming-war-airfield-door-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture comingWarSourceFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	config := fixture.span(t, "812a6078", 0)
	placement := fixture.span(t, "812c2b9b", 0)
	if !reflect.DeepEqual(config[520:528], placement[144:152]) ||
		binary.BigEndian.Uint32(placement[32:36]) != 0x812c2ba7 {
		t.Fatal("logical controller lost the unique actual panel placement")
	}
	doors := comingWarDoorCommands(t, comingWarEarnedAirfieldState())
	if len(doors) != 1 {
		t.Fatalf("earned resident escape has %d door commands", len(doors))
	}
	key, err := doors[0].sensorKey("coming-war")
	if err != nil {
		t.Fatal(err)
	}
	packed := binary.BigEndian.Uint32(config[488:492])
	if key.Key != binary.BigEndian.Uint32(config[484:488]) ||
		key.Variant != int(packed>>24) || key.Index != int(packed&0xffffff) ||
		key != (StorySensorKey{comingWarAirfield, 22, 22}) {
		t.Fatal("escape projection does not address the installed F22 controller")
	}
	if doors[0].State != nil || doors[0].Restart || len(doors[0].DeviceTargets) != 1 ||
		doors[0].DeviceTargets[0] != (DeviceChannelTarget{Channel: deviceControllerMotionChannel, Target: 1}) {
		t.Fatal("escape replaced authority, sensed a door or changed an unrelated channel")
	}
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{
		key: DeviceControllerState{Channels: [3]DeviceControllerChannel{{}, {Target: .75, Revision: 4}, {Target: .25, Revision: 2}}},
	}}
	before := core.MissionAuthority[key].(DeviceControllerState)
	opened, err := core.deviceControllerTargetState(key, doors[0].DeviceTargets)
	if err != nil {
		t.Fatal(err)
	}
	if opened.Channels[0] != (DeviceControllerChannel{Target: 1, Revision: 1}) ||
		opened.Channels[1] != before.Channels[1] || opened.Channels[2] != before.Channels[2] {
		t.Fatal("motion publication changed power or another channel")
	}
	core.MissionAuthority[key] = opened
	retried, err := core.deviceControllerTargetState(key, doors[0].DeviceTargets)
	if err != nil || retried != opened {
		t.Fatal("retry restarted motion or changed its revision", err)
	}
}

func TestComingWarAirfieldDoorRequiresEarnedEscapeAndResidentAdmission(t *testing.T) {
	t.Parallel()
	for _, missing := range []string{"scene", "syrokDead", "arena-psions-left", "arena-psions-right", "phase"} {
		t.Run(missing, func(t *testing.T) {
			state := comingWarEarnedAirfieldState()
			switch missing {
			case "arena-psions-left", "arena-psions-right":
				state["arenaClears"].(map[string]any)[missing] = false
			default:
				delete(state, missing)
			}
			if len(comingWarDoorCommands(t, state)) != 0 {
				t.Fatal("unearned or unadmitted scene opened the panel")
			}
		})
	}
	for _, phase := range []string{"loading", "infiltrate", "investigate", "survive"} {
		state := comingWarEarnedAirfieldState()
		state["phase"] = phase
		if len(comingWarDoorCommands(t, state)) != 0 {
			t.Fatalf("phase %s opened the escape panel", phase)
		}
	}
	for _, phase := range []string{"escape", "ship", "outro", "mission_complete", "postgame"} {
		state := comingWarEarnedAirfieldState()
		state["phase"] = phase
		if len(comingWarDoorCommands(t, state)) != 1 {
			t.Fatalf("later earned phase %s lost a retained command", phase)
		}
	}
}
