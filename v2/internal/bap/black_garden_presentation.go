package bap

import "github.com/kallsyms/ad-astra/v2/internal/game"

func blackGardenSpireTrigger(snapshot map[string]any) storySensorCommand {
	cues, _ := snapshot["presentationCues"].(map[string]any)
	_, alreadyOwned := cues["presentation/seq_dialog_lowergarden_spire"]
	enabled := snapshot["scene"] == "lower" && snapshot["lowerReached"] == true &&
		(snapshot["westScanned"] == true || snapshot["eastScanned"] == true) && snapshot["confluxScanned"] != true &&
		snapshot["presentationFresh"] == true && snapshot["interrupted"] != true && snapshot["completed"] != true && !alreadyOwned
	return primarySensorCommand(blackGardenLower, "pt_center", 29, TriggerInitialState{Enabled: enabled})
}

func blackGardenAudioCommands(command game.Command) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	intro := stopSequenceCommand(blackGardenNarrative, "seq_music_intro")
	garden := stopSequenceCommand(blackGardenNarrative, "seq_music_garden")
	lower := stopSequenceCommand(blackGardenNarrative, "seq_music_lowergarden")
	switch command.Objective {
	case "music/intro":
		return []storySensorCommand{garden, lower, primarySequenceCommand(blackGardenNarrative, "seq_music_intro", 0)}, true
	case "music/garden":
		return []storySensorCommand{intro, lower, primarySequenceCommand(blackGardenNarrative, "seq_music_garden", 0, 15)}, true
	case "music/lower/1":
		return []storySensorCommand{intro, garden, primarySequenceCommand(blackGardenNarrative, "seq_music_lowergarden", 0, 1)}, true
	case "music/lower/2":
		return []storySensorCommand{intro, garden, primarySequenceCommand(blackGardenNarrative, "seq_music_lowergarden", 0, 2)}, true
	case "music/lower/4":
		return []storySensorCommand{intro, garden, primarySequenceCommand(blackGardenNarrative, "seq_music_lowergarden", 0, 4)}, true
	case "music/lower/8":
		return []storySensorCommand{intro, garden, primarySequenceCommand(blackGardenNarrative, "seq_music_lowergarden", 0, 8)}, true
	case "music/lower/16":
		return []storySensorCommand{intro, garden, primarySequenceCommand(blackGardenNarrative, "seq_music_lowergarden", 0, 16)}, true
	case "music/stop":
		// Each own secondary keeps its native transition/tail: intro70s,
		// Garden20s, Lower60s. The server does not imitate those timers.
		return []storySensorCommand{intro, garden, lower}, true
	default:
		return nil, false
	}
}
