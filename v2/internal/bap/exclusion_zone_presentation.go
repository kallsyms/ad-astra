package bap

import (
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const exclusionZoneNarrative uint32 = 0x11b7a83e

var exclusionZoneAdditionalNarrative = []string{
	"seq_dialog_plains_dunes", "seq_dialog_plains_control", "seq_dialog_plains_control_near",
	"seq_dialog_plains_base_alert", "seq_dialog_plains_base_arrive",
	"seq_dialog_plains_battleground_transition", "seq_dialog_battleground",
	"seq_dialog_battleground_checkpoint_transition", "seq_dialog_checkpoint_console",
	"seq_dialog_valley_gate_near", "seq_dialog_valley_overlook",
}

func exclusionZonePresentationCommands(command game.Command) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	name, presentation := strings.CutPrefix(command.Objective, "presentation/")
	if !presentation {
		return nil, false
	}
	if name == "checkpoint/seq_cabal_announce" {
		out := primarySequenceCommand(exclusionZoneCheckpoint, "seq_cabal_announce", 0)
		state := out.State.(SequenceSensorState)
		state.Source = SensorReference{exclusionZoneCheckpoint, 44, 74}
		out.State = state
		return []storySensorCommand{out}, true
	}
	for _, allowed := range exclusionZoneAdditionalNarrative {
		if name == allowed {
			return []storySensorCommand{primarySequenceCommand(exclusionZoneNarrative, name, 0)}, true
		}
	}
	return nil, false
}

func exclusionZoneMusicCommands(snapshot map[string]any, stop bool) []storySensorCommand {
	if !stop && (snapshot["scene"] == "" || snapshot["interrupted"] == true) {
		return nil
	}
	base := stopSequenceCommand(exclusionZoneNarrative, "seq_music_cabal_intro")
	checkpoint := stopSequenceCommand(exclusionZoneNarrative, "seq_music_checkpoint")
	valley := stopSequenceCommand(exclusionZoneNarrative, "seq_music_valley")
	var active *storySensorCommand
	if !stop {
		switch {
		case snapshot["scene"] == "bunker" && snapshot["assaultComplete"] != true:
			mask := uint32(1)
			if snapshot["controlHacked"] == true {
				mask = 7
				if snapshot["musicRetried"] == true {
					mask = 4
				}
			} else if snapshot["ventOpened"] == true {
				mask = 3
			}
			base = primarySequenceCommand(exclusionZoneNarrative, "seq_music_cabal_intro", 0, mask)
			active = &base
		case snapshot["checkpointMusicArmed"] == true && snapshot["keyEarned"] != true:
			mask := uint32(1)
			if snapshot["checkpointReached"] == true {
				mask = 3
			}
			if snapshot["consoleScanned"] == true {
				mask = 7
			}
			checkpoint = primarySequenceCommand(exclusionZoneNarrative, "seq_music_checkpoint", 0, mask)
			active = &checkpoint
		case snapshot["scene"] == "valley" && snapshot["keyEarned"] == true && snapshot["completed"] != true:
			valley = primarySequenceCommand(exclusionZoneNarrative, "seq_music_valley", 0, 1)
			active = &valley
		}
	}
	var commands []storySensorCommand
	if stop || snapshot["musicIntroRetired"] == true {
		commands = append(commands, stopSequenceCommand(exclusionZoneNarrative, "seq_music_intro"))
	}
	// Both combat music secondary events own their ending Switch, native Stop
	// delay and shared State reset. Retire old controllers before new Play/State.
	for _, next := range []*storySensorCommand{&base, &checkpoint, &valley} {
		if next != active {
			commands = append(commands, *next)
		}
	}
	if active != nil {
		commands = append(commands, *active)
	}
	if snapshot["scene"] == "bunker" {
		alarm := primarySequenceCommand(exclusionZoneBunker, "seq_alarm", 255)
		state := alarm.State.(SequenceSensorState)
		state.Source = SensorReference{exclusionZoneBunker, 44, 62}
		if !stop && snapshot["controlHacked"] == true && snapshot["assaultComplete"] != true {
			state.Marker = 0
		}
		alarm.State = state
		commands = append(commands, alarm)
	}
	return commands
}

type exclusionZoneTrigger struct {
	ID, Name string
	Registry uint32
	Map      int32 // -1 is the authored global trigger, reported by the primary.
}

var exclusionZoneTriggers = []exclusionZoneTrigger{
	{"dunes", "phase_plains_intro.pt_dunes", exclusionZoneMission, 18},
	{"control-approach", "phase_plains_intro.pt_control", exclusionZoneMission, 18},
	{"control-near", "phase_plains_intro.pt_control_near", exclusionZoneMission, 18},
	{"assault-door", "pt_door", exclusionZoneBunker, 18},
	{"checkpoint-music", "pt_checkpoint_music_start", exclusionZoneMission, -1},
	{"checkpoint-road", "pt_road", exclusionZoneCheckpoint, 3},
	{"checkpoint-enter", "phase_checkpoint.sp_objective_goto._player_trigger", exclusionZoneMission, 3},
	{"checkpoint-bunker", "pt_bunker", exclusionZoneCheckpoint, 3},
}

func exclusionZoneTriggerCommands(sceneMap int32, state map[string]any) []storySensorCommand {
	var commands []storySensorCommand
	for _, trigger := range exclusionZoneTriggers {
		if trigger.Map >= 0 && trigger.Map != sceneMap {
			continue
		}
		enabled := state["completed"] != true
		switch trigger.ID {
		case "dunes":
			enabled = enabled && state["controlHacked"] != true
		case "control-approach", "control-near":
			enabled = enabled && state["ventOpened"] == true && state["controlHacked"] != true
		case "assault-door":
			enabled = enabled && state["controlHacked"] == true && state["assaultComplete"] != true
		default:
			enabled = enabled && state["assaultComplete"] == true && state["keyEarned"] != true
		}
		commands = append(commands, primarySensorCommand(trigger.Registry, trigger.Name, 29, TriggerInitialState{Enabled: enabled}))
	}
	return commands
}
