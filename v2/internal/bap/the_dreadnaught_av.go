package bap

import (
	"fmt"
	"strings"
)

const theDreadnaughtDialogue uint32 = 0x5476e5b1

// These complete masks are reconstructed earned-event policy. Bit16 is an
// eligible ending row whose active-State classification is false, not a disabled
// choice. The exit mask keeps its finite ending until the native F58 predicates
// admit32/64. Audio quantization, predicate latching and State remain client owned.
var theDreadnaughtMusicMasks = map[string]uint32{
	"stopped": 0, "arrival": 1, "infiltrate": 2, "core-1": 4, "core-2": 8,
	"core-exit": 16 | 32 | 64, "hull-travel": 32 | 64, "beacon": 128, "tank": 256, "ending": 512,
}

func theDreadnaughtMusicEffect(id string) ([]storySensorCommand, bool, error) {
	if !strings.HasPrefix(id, "music/") {
		return nil, false, nil
	}
	stage := strings.TrimPrefix(id, "music/")
	mask, found := theDreadnaughtMusicMasks[stage]
	if !found {
		return nil, true, fmt.Errorf("unknown Dreadnaught music stage %q", stage)
	}
	command, err := primaryMusicCommand(theDreadnaughtDialogue, "music", mask)
	return []storySensorCommand{command}, true, err
}

// The installed F29 configs join these exact F58 volumes. Registering a binding
// does not credit progress: live player/scene/publication admission remains in
// the common adapter, and each earned phase is checked by the script.
func theDreadnaughtAVBindings(scene string) []authoredStrikeBinding {
	switch scene {
	case "landing":
		return []authoredStrikeBinding{
			{ID: "near-platform", Registry: theDreadnaughtMission, Family: 29, Name: "phase_touchdown_infiltrate_shroud.near_platform_trigger"},
			{ID: "chasm", Registry: theDreadnaughtLanding, Family: 29, Name: "chasm_kickoff_trigger"},
			{ID: "cave1", Registry: theDreadnaughtMission, Family: 29, Name: "phase_touchdown_infiltrate_shroud.cave1_trigger"},
		}
	case "cores":
		return []authoredStrikeBinding{
			{ID: "core-view", Registry: theDreadnaughtMission, Family: 29, Name: "phase_touchdown_disable_core.view_trigger"},
			{ID: "defend", Registry: theDreadnaughtCores, Family: 29, Name: "defend_kickoff_trigger"},
			{ID: "capture:breech", Registry: theDreadnaughtMission, Family: 29, Name: "phase_touchdown_disable_core.breech_node_capture_trigger"},
			{ID: "capture:passage", Registry: theDreadnaughtMission, Family: 29, Name: "phase_touchdown_disable_core.passage_node_capture_trigger"},
			{ID: "capture:wall", Registry: theDreadnaughtMission, Family: 29, Name: "phase_touchdown_disable_core.wall_node_capture_trigger"},
			{ID: "core-exit", Registry: theDreadnaughtMission, Family: 29, Name: "phase_touchdown_disable_core.chasm_dialogue_trigger"},
		}
	case "hull":
		return []authoredStrikeBinding{
			{ID: "hull-view", Registry: theDreadnaughtMission, Family: 29, Name: "phase_touchdown_goto_breech.view_trigger"},
			{ID: "investigate-cabal", Registry: theDreadnaughtMission, Family: 29, Name: "phase_touchdown_goto_breech.investigate_cabal._player_trigger"},
		}
	}
	return nil
}

func theDreadnaughtRetainPopulation(commands []storySensorCommand) []storySensorCommand {
	for index := range commands {
		command := &commands[index]
		command.Restart = false
		switch state := command.State.(type) {
		case SquadSensorState:
			active := command.Name == "goliath_squad"
			if state.DesiredMemberCounts != nil {
				for _, count := range *state.DesiredMemberCounts {
					active = active || count > 0
				}
			}
			command.ResumeAllocation = active
		case ActorSensorState:
			command.ResumeAllocation = state.Enabled
		}
	}
	return commands
}

// These kind2 audio events are environmental effects, independent of narrated
// kind5 queues and the sole F11 music owner. Repeating the installed destruction
// sequence once per unique credited core is mechanical/source inference; the
// qualified recording positively identifies the third occurrence only.
func theDreadnaughtSoundEffect(id string, state map[string]any) ([]storySensorCommand, bool, error) {
	if !strings.HasPrefix(id, "sound/") {
		return nil, false, nil
	}
	switch id {
	case "sound/core-destroyed":
		dead, _ := state["coreDead"].(map[string]any)
		count := 0
		for _, name := range theDreadnaughtCoreNames {
			if dead[name] == true {
				count++
			}
		}
		if state["scene"] == "cores" && count > 0 {
			return []storySensorCommand{primarySequenceCommand(theDreadnaughtCores, "core_destroyed_sequence", uint8(count-1))}, true, nil
		}
	case "sound/beacon-alarm":
		if state["scene"] == "hull" && state["phase"] == "tank" && state["beaconPlaced"] == true && theDreadnaughtAllCoresDead(state) {
			return []storySensorCommand{primarySequenceCommand(theDreadnaughtHull, "cabal_alarm_sequence", 0)}, true, nil
		}
	}
	return nil, true, fmt.Errorf("unearned Dreadnaught environmental effect %q", id)
}
