package bap

import "github.com/kallsyms/ad-astra/v2/internal/game"

// These commands select source-declared choices. They do not establish native
// State eligibility or audible timing. C1's own secondary selects2f056c5d and
// retains its45000ms delayed Stop; no server finishing timer is added.
func queensRansomMusicCommands(command game.Command) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	intro := stopSequenceCommand(queensRansomMission, "music_intro")
	tower := stopSequenceCommand(queensRansomMission, "music_cue1")
	switch command.Objective {
	case "music/intro":
		return []storySensorCommand{tower, primarySequenceCommand(queensRansomMission, "music_intro", 0)}, true
	case "music/tower/2":
		return []storySensorCommand{intro, primarySequenceCommand(queensRansomMission, "music_cue1", 0, 2)}, true
	case "music/tower/4":
		return []storySensorCommand{intro, primarySequenceCommand(queensRansomMission, "music_cue1", 0, 4)}, true
	case "music/tower/8":
		return []storySensorCommand{intro, primarySequenceCommand(queensRansomMission, "music_cue1", 0, 8)}, true
	case "music/stop":
		return []storySensorCommand{intro, tower}, true
	default:
		return nil, false
	}
}

// Source volumes, not their suggestive names, justify these additional inputs.
// Using pt_skiff01 here does not enable its native skiff actor or deployment.
var queensRansomAVTriggers = []struct {
	ID       string
	Registry uint32
	Name     string
	Map      int32
}{
	{"lower-advance", queensRansomLower, "pt_goblins_advance", 12},
	{"lower-view", queensRansomLower, "pt_cloud", 12},
	{"jump-mid", queensRansomMission, "pt_venus_m09_cue1_alt2", 24},
	{"jump-end", queensRansomTop, "pt_skiff01", 24},
	{"upper-side", queensRansomTop, "pt_skiff02", 24},
	{"upper-reinforcements", queensRansomTop, "pt_spawn03", 24},
}

func queensRansomAVTriggerCommands(snapshot map[string]any) []storySensorCommand {
	var commands []storySensorCommand
	for _, trigger := range queensRansomAVTriggers {
		enabled := snapshot["interrupted"] != true && snapshot["completed"] != true
		if trigger.Map == 12 {
			enabled = enabled && snapshot["scene"] == "juncture" && snapshot["lowerReached"] == true && snapshot["liftActivated"] != true
		} else {
			enabled = enabled && snapshot["scene"] == "terminus" && snapshot["liftActivated"] == true && snapshot["ascended"] == true
			if trigger.ID == "upper-reinforcements" {
				enabled = enabled && snapshot["chasmCrossed"] == true
			}
		}
		commands = append(commands, primarySensorCommand(trigger.Registry, trigger.Name, 29, TriggerInitialState{Enabled: enabled}))
	}
	return commands
}
