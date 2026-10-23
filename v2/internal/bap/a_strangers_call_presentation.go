package bap

import "github.com/kallsyms/ad-astra/v2/internal/game"

const strangerNarrative uint32 = 0x529d4bdc

func aStrangersCallPresentationTriggers(state map[string]any) []storySensorCommand {
	phase, _ := state["phase"].(string)
	scene, _ := state["scene"].(string)
	eligible := state["ready"] == true && state["completed"] != true && state["interrupted"] != true
	return []storySensorCommand{
		primarySensorCommand(strangerNarrative, "pt_vn01_010_70", 29, TriggerInitialState{Enabled: eligible && scene == "coast" && phase == "sensor_2" && state["presentationSensorApproachEligible"] == true}),
		primarySensorCommand(strangerNarrative, "pt_vn01_020_30", 29, TriggerInitialState{Enabled: eligible && scene == "academy" && phase == "conflux" && state["presentationAcademyEligible"] == true}),
		primarySensorCommand(strangerNarrative, "pt_venus_m01_cue1_start", 29, TriggerInitialState{Enabled: eligible && scene == "coast" && phase == "academy" && state["sensor1Complete"] == true && state["sensor2Complete"] == true}),
	}
}

func aStrangersCallAudioCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	introStop := stopSequenceCommand(strangerNarrative, "venus_m01_intro_music")
	musicStop := stopSequenceCommand(strangerNarrative, "venus_m01_music_cue1")
	switch command.Objective {
	case "presentation_triggers":
		return aStrangersCallPresentationTriggers(state), true
	case "music/intro":
		return []storySensorCommand{musicStop, primarySequenceCommand(strangerNarrative, "venus_m01_intro_music", 0)}, true
	case "music/approach":
		// Both precise approach volumes remain native eligibility predicates.
		// Bit1 is the authored silent branch; bit2 owns the quiet playlist.
		return []storySensorCommand{introStop, primarySequenceCommand(strangerNarrative, "venus_m01_music_cue1", 0, 3)}, true
	case "music/defense":
		return []storySensorCommand{introStop, primarySequenceCommand(strangerNarrative, "venus_m01_music_cue1", 0, 4)}, true
	case "music/final":
		return []storySensorCommand{introStop, primarySequenceCommand(strangerNarrative, "venus_m01_music_cue1", 0, 8)}, true
	case "music/stop":
		// Its own secondary event selects the ending and owns delayed Stop20s.
		return []storySensorCommand{introStop, musicStop}, true
	default:
		return nil, false
	}
}
