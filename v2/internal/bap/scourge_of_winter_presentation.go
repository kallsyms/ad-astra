package bap

import "github.com/kallsyms/ad-astra/v2/internal/game"

const scourgeNarrative uint32 = 0x9ed3bc2b

type scourgePresentationTrigger struct {
	ID, Name string
	Maps     []int32
}

var scourgePresentationTriggerSources = []scourgePresentationTrigger{
	{"narrative-lair-approach", "pt_vn06_010_25", []int32{9, 23}},
	{"narrative-lair-entry", "pt_vn06_010_30", []int32{9, 23}},
	{"narrative-guards", "pt_vn06_010_34", []int32{23}},
	{"music-dock-start", "pt_venus_m06_cue1_start", []int32{23, 6}},
	{"music-dock-lower", "pt_venus_m06_cue1_alt2", []int32{6}},
	{"music-dock-ramp", "pt_venus_m06_cue1_alt3", []int32{6}},
	{"music-ketch-start", "pt_venus_m06_cue2_start", []int32{11}},
	{"music-ketch-hall", "pt_venus_m06_cue2_alt", []int32{11}},
	{"music-ketch-throne", "pt_venus_m06_cue2_alt2", []int32{11}},
}

func scourgePresentationTriggerCommands(state map[string]any) []storySensorCommand {
	current := scourgeSceneMap(state)
	phase, _ := state["phase"].(string)
	serving := phase != "loading" && state["interrupted"] != true && state["completed"] != true
	fresh := serving && state["presentationFresh"] == true && state["guardsCleared"] != true
	dock := serving && state["guardsCleared"] == true && state["boardingCleared"] != true
	ketch := serving && state["boardingCleared"] == true && state["ketchEntered"] == true
	eligible := map[string]bool{
		"narrative-lair-approach": fresh && state["presentationApproachDone"] != true,
		"narrative-lair-entry":    fresh && state["presentationLairDone"] != true,
		"narrative-guards":        fresh && phase == "kell-guard" && state["presentationGuardDone"] != true,
		"music-dock-start":        dock,
		"music-dock-lower":        dock,
		"music-dock-ramp":         dock,
		"music-ketch-start":       ketch,
		"music-ketch-hall":        ketch,
		"music-ketch-throne":      ketch,
	}
	var commands []storySensorCommand
	for _, trigger := range scourgePresentationTriggerSources {
		for _, mapBubble := range trigger.Maps {
			if mapBubble == current {
				commands = append(commands, primarySensorCommand(scourgeNarrative, trigger.Name, 29,
					TriggerInitialState{Enabled: eligible[trigger.ID]}))
			}
		}
	}
	return commands
}

func scourgeAudioCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	intro := stopSequenceCommand(scourgeNarrative, "venus_m06_intro_music")
	dock := stopSequenceCommand(scourgeNarrative, "venus_m06_music_cue1")
	ketch := stopSequenceCommand(scourgeNarrative, "venus_m06_music_cue2")
	switch command.Objective {
	case "presentation_triggers":
		return scourgePresentationTriggerCommands(state), true
	case "music/intro":
		return []storySensorCommand{dock, ketch, primarySequenceCommand(scourgeNarrative, "venus_m06_intro_music", 0)}, true
	case "music/dock-low":
		return []storySensorCommand{intro, ketch, primarySequenceCommand(scourgeNarrative, "venus_m06_music_cue1", 0, 2)}, true
	case "music/dock-lower":
		return []storySensorCommand{intro, ketch, primarySequenceCommand(scourgeNarrative, "venus_m06_music_cue1", 0, 4)}, true
	case "music/dock-ramp":
		return []storySensorCommand{intro, ketch, primarySequenceCommand(scourgeNarrative, "venus_m06_music_cue1", 0, 8)}, true
	case "music/ketch-silent":
		return []storySensorCommand{intro, dock, primarySequenceCommand(scourgeNarrative, "venus_m06_music_cue2", 0, 1)}, true
	case "music/ketch-hall":
		return []storySensorCommand{intro, dock, primarySequenceCommand(scourgeNarrative, "venus_m06_music_cue2", 0, 2)}, true
	case "music/ketch-throne":
		return []storySensorCommand{intro, dock, primarySequenceCommand(scourgeNarrative, "venus_m06_music_cue2", 0, 4)}, true
	case "music/stop":
		// Own secondary events select their ending and native delayed Stop.
		// The Ketch bank owns20s; no server timer imitates that tail.
		return []storySensorCommand{intro, dock, ketch}, true
	default:
		return nil, false
	}
}
