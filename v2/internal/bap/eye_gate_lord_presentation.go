package bap

import "github.com/kallsyms/ad-astra/v2/internal/game"

const gateLordNarrative uint32 = 0x3854b365

var gateLordPresentationTriggers = []struct {
	ID, Name string
	Maps     []int32
}{
	{"narrative-campus-approach", "pt_vn07_020_10", []int32{28, 21}},
	{"narrative-gates", "pt_vn07_020_20", []int32{21}},
	{"narrative-steps-approach", "pt_vn07_020_60", []int32{21, 13}},
	{"narrative-lower-steps", "pt_vn07_020_70", []int32{13}},
}

func gateLordPresentationTriggerCommands(state map[string]any) []storySensorCommand {
	phase, _ := state["phase"].(string)
	fresh := phase != "loading" && state["presentationFresh"] == true && state["interrupted"] != true && state["completed"] != true
	eligible := map[string]bool{
		"narrative-campus-approach": fresh && state["scanned"] == true && state["campusCleared"] != true,
		"narrative-gates":           fresh && phase == "clear-campus",
		"narrative-steps-approach":  fresh && state["campusCleared"] == true && state["summoned"] != true,
		"narrative-lower-steps":     fresh && state["campusCleared"] == true && state["summoned"] != true,
	}
	cues, _ := state["presentationCues"].(map[string]any)
	lines := map[string]string{
		"narrative-campus-approach": "md_vn07_020_10", "narrative-gates": "md_vn07_020_20",
		"narrative-steps-approach": "md_vn07_020_60", "narrative-lower-steps": "md_vn07_020_70",
	}
	var commands []storySensorCommand
	for _, trigger := range gateLordPresentationTriggers {
		for _, mapBubble := range trigger.Maps {
			if gateLordSceneMap(state) == mapBubble {
				_, alreadyOwned := cues["presentation/"+lines[trigger.ID]]
				commands = append(commands, primarySensorCommand(gateLordNarrative, trigger.Name, 29, TriggerInitialState{Enabled: eligible[trigger.ID] && !alreadyOwned}))
			}
		}
	}
	return commands
}

func gateLordAudioCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	intro := stopSequenceCommand(gateLordNarrative, "venus_m07_intro_music")
	campus := stopSequenceCommand(gateLordNarrative, "venus_m07_music_cue1")
	steps := stopSequenceCommand(gateLordNarrative, "venus_m07_music_cue2")
	switch command.Objective {
	case "presentation_triggers":
		return gateLordPresentationTriggerCommands(state), true
	case "music/intro":
		return []storySensorCommand{campus, steps, primarySequenceCommand(gateLordNarrative, "venus_m07_intro_music", 0)}, true
	case "music/campus":
		return []storySensorCommand{intro, steps, primarySequenceCommand(gateLordNarrative, "venus_m07_music_cue1", 0, 2)}, true
	case "music/ascent":
		// This declared choice reaches a source silent container. That fact
		// is independent of the weak recording fingerprints in this passage.
		return []storySensorCommand{intro, campus, primarySequenceCommand(gateLordNarrative, "venus_m07_music_cue2", 0, 2)}, true
	case "music/boss":
		return []storySensorCommand{intro, campus, primarySequenceCommand(gateLordNarrative, "venus_m07_music_cue2", 0, 4)}, true
	case "music/stop":
		// Each own secondary selects its authored ending branch and native
		// delayed Stop (Campus90s, Steps20s); no server timer imitates it.
		return []storySensorCommand{intro, campus, steps}, true
	default:
		return nil, false
	}
}
