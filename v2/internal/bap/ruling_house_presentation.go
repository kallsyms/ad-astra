package bap

import (
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These existing local F29 controllers bind the source F58 polygons retained
// in the independent AV fixture. They stage populations; they do not replace
// either Servitor quota or the final mission objective trigger.
var rulingHouseAVTriggers = []struct {
	ID, Name string
	Registry uint32
	Map      int32
}{
	{"road-mid", "pt_hive_road_mid01_spawn", rulingHouseGrottos, 15},
	{"entrance", "pt_entrance_activate", rulingHouseGrottos, 15},
	{"refinery-faction", "pt_hive_faction_spawn", rulingHouseRefinery, 19},
	{"refinery-approach", "pt_servitor_spawn", rulingHouseRefinery, 19},
	{"lunchroom", "pt_lunchroom_spawn", rulingHouseCommand, 4},
	{"lunchroom-ambush", "pt_lunchroom_ambush_spawn", rulingHouseCommand, 4},
	{"tightroom", "pt_tightroom_spawn", rulingHouseCommand, 4},
	{"lower", "pt_2levels_lower_spawn", rulingHouseCommand, 4},
	{"upper", "pt_2levels_upper_spawn", rulingHouseCommand, 4},
}

func rulingHouseStageEarned(snapshot map[string]any, id string) bool {
	stages, _ := snapshot["earnedStages"].(map[string]any)
	return stages[id] == true
}

func rulingHouseAVTriggerEnabled(id string, snapshot map[string]any) bool {
	if snapshot["completed"] == true || rulingHouseStageEarned(snapshot, id) {
		return false
	}
	if id == "road-mid" || id == "entrance" {
		return snapshot["scene"] == "grottos"
	}
	if strings.HasPrefix(id, "refinery-") {
		return snapshot["scene"] == "refinery" && snapshot["servitorACleared"] == true
	}
	return snapshot["scene"] == "kings-watch" && snapshot["servitorBCleared"] == true
}

func rulingHouseAVTriggerCommands(snapshot map[string]any) []storySensorCommand {
	var commands []storySensorCommand
	for _, trigger := range rulingHouseAVTriggers {
		if trigger.Map == rulingHouseSceneMap(snapshot) {
			commands = append(commands, storySensorCommand{Role: 1, Registry: trigger.Registry, Name: trigger.Name,
				Family: 29, State: TriggerInitialState{Enabled: rulingHouseAVTriggerEnabled(trigger.ID, snapshot)}})
		}
	}
	return commands
}

func rulingHouseGroupEnabled(name string, snapshot map[string]any) bool {
	if _, staged := snapshot["earnedStages"]; !staged {
		return true // Pre-pass retained snapshots keep their earned population.
	}
	stage := ""
	switch name {
	case "sq_hive_road_mid01":
		stage = "road-mid"
	case "sq_hive_entrance_front01", "sq_hive_entrance_shrieker01", "sq_fallen_entrance01", "sq_fallen_entrance02", "sq_fallen_entrance03":
		stage = "entrance"
	case "sq_fallen_lunchroom01":
		stage = "lunchroom"
	case "sq_fallen_lunchroom02":
		stage = "lunchroom-ambush"
	case "sq_fallen_lunchroom03", "sq_fallen_2levels_lower01", "sq_fallen_2levels_lower02":
		stage = "tightroom"
	case "sq_fallen_2levels_upper01", "sq_fallen_2levels_upper02", "sq_fallen_2levels_upper03":
		stage = "lower"
	case "sq_fallen_servitor":
		if snapshot["scene"] == "kings-watch" {
			stage = "upper"
		}
	}
	return stage == "" || rulingHouseStageEarned(snapshot, stage)
}

func rulingHousePresentationCommands(command game.Command, snapshot map[string]any) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	if command.Objective == "music" || command.Objective == "music-stop" {
		return rulingHouseMusicCommands(snapshot, command.Objective == "music-stop"), true
	}
	return nil, false
}

func rulingHouseMusicCommands(snapshot map[string]any, stop bool) []storySensorCommand {
	if !stop && (snapshot["scene"] == "" || snapshot["interrupted"] == true) {
		return nil
	}
	active := -1
	mask := uint32(3)
	if !stop && snapshot["completed"] != true {
		switch snapshot["scene"] {
		case "grottos":
			active = 0
		case "refinery":
			if snapshot["servitorACleared"] == true {
				active = 1
			}
		case "kings-watch":
			if snapshot["servitorBCleared"] == true {
				active, mask = 2, 1
				if snapshot["baronsReached"] == true {
					// All three choices use the same native volume. Mask6 would
					// prefer4, not mix2/4. Arrangement4 is a qualified best-effort
					// arena choice; the recordings do not recover a health switch.
					mask = 4
				}
			}
		}
	}
	names := []string{"seq_m_cue1", "seq_m_cue2", "seq_m_cue3"}
	var commands []storySensorCommand
	// Each secondary resets a shared music State. Release previous owners
	// before starting the next primary, leaving native endings/transitions alone.
	for index, name := range names {
		if index != active {
			commands = append(commands, stopSequenceCommand(rulingHouseMission, name))
		}
	}
	if active >= 0 {
		commands = append(commands, primarySequenceCommand(rulingHouseMission, names[active], 0, mask))
	}
	return commands
}
