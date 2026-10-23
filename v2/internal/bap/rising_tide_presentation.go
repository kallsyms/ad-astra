package bap

import (
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Exact F29→F58 source joins and polygons are independently frozen in the
// per-mission AV fixture. These are existing native producers, not new volumes.
var risingTideAVTriggers = []struct {
	ID, Name string
	Registry uint32
	Map      int32
}{
	{"south-cloud", "pt_s_cloud_spawn", risingTideLobby, 12},
	{"south-mid", "pt_s_mid_spawn", risingTideLobby, 12},
	{"south-back", "pt_s_back_spawn", risingTideLobby, 12},
	{"north-platform", "pt_n_plat_spawn", risingTideLobby, 12},
	{"north-entered", "pt_n_plat_entered", risingTideLobby, 12},
	{"north-pit", "pt_n_pit_approach", risingTideLobby, 12},
	{"north-mid", "pt_n_pit_mid", risingTideLobby, 12},
	{"platform", "pt_entry", risingTideSubway, 22},
	{"tracks", "pt_tracks_slope_enter", risingTideSubway, 22},
	{"gate-two", "pt_warpgate2", risingTideSubway, 22},
	{"gate-resident", "pt_warpgate3and4and5resident", risingTideSubway, 22},
	{"gate-final", "pt_warpgate3and4and5", risingTideSubway, 22},
}

func risingTideStageEarned(snapshot map[string]any, id string) bool {
	stages, _ := snapshot["earnedStages"].(map[string]any)
	return stages[id] == true
}

func risingTideAVTriggerEnabled(id string, snapshot map[string]any) bool {
	if snapshot["completed"] == true || risingTideStageEarned(snapshot, id) {
		return false
	}
	if strings.HasPrefix(id, "south-") || strings.HasPrefix(id, "north-") {
		return snapshot["scene"] == "lobby" && snapshot["scanScanned"] == true && snapshot["southReached"] == true
	}
	return snapshot["scene"] == "subway" && snapshot["northCleared"] == true && snapshot["cyclopsDefeated"] == true
}

func risingTideGroupEnabled(name string, snapshot map[string]any) bool {
	if _, staged := snapshot["earnedStages"]; !staged {
		return true
	} // Retained pre-pass snapshots.
	stage := ""
	switch {
	case strings.HasPrefix(name, "sq_s_cloud1_"), strings.HasPrefix(name, "sq_s_cloud2_"):
		stage = "south-cloud"
	case strings.HasPrefix(name, "sq_s_back_"):
		stage = "south-back"
	case strings.HasPrefix(name, "sq_s_cloud3_"):
		stage = "south-mid"
	case name == "sq_n_plat_support1", name == "sq_n_mezz_support1":
		stage = "north-platform"
	case strings.HasPrefix(name, "sq_n_cloud1_"):
		stage = "north-entered"
	case strings.HasPrefix(name, "sq_n_cloud2_"):
		stage = "north-mid"
	case name == "sq_n_pit_turret_support1":
		stage = "north-pit"
	case strings.HasPrefix(name, "sq_plat_wide_"):
		stage = "platform"
	case strings.HasPrefix(name, "sq_plat_thin_"):
		stage = "tracks"
	case strings.HasPrefix(name, "sq_warpgate"):
		stage = "gate-final"
		if strings.Contains(name, "anchor1") {
			stage = "gate-resident"
		}
	default:
		return true
	}
	return risingTideStageEarned(snapshot, stage)
}

func risingTidePresentationCommands(command game.Command, snapshot map[string]any) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	if command.Objective == "monitors" {
		return risingTideMonitorCommands(snapshot), true
	}
	if command.Objective == "music" || command.Objective == "music-stop" {
		return risingTideMusicCommands(snapshot, command.Objective == "music-stop"), true
	}
	name, ok := strings.CutPrefix(command.Objective, "presentation/")
	if !ok {
		return nil, false
	}
	for _, allowed := range []string{"seq_d_bg_travel_s01", "seq_m_intro_s01", "seq_d_plains_lz_s01", "seq_d_lobby_to_subway_s01", "seq_d_subway_gate_s01", "seq_d_subway_clear_s01", "seq_d_subway_clear_s02"} {
		if name == allowed {
			return []storySensorCommand{primarySequenceCommand(risingTideNarrative, name, 0)}, true
		}
	}
	return nil, false
}

func risingTideMusicCommands(snapshot map[string]any, stop bool) []storySensorCommand {
	if !stop && (snapshot["scene"] == "" || snapshot["interrupted"] == true) {
		return nil
	}
	var commands []storySensorCommand
	if stop || snapshot["musicIntroRetired"] == true {
		commands = append(commands, stopSequenceCommand(risingTideNarrative, "seq_m_intro_s01"))
	}
	climax := stopSequenceCommand(risingTideNarrative, "seq_m_climax_s01")
	if !stop && snapshot["scene"] == "subway" && snapshot["subwayReached"] == true && !(snapshot["gatesCleared"] == true && snapshot["subwayCleared"] == true) && snapshot["completed"] != true {
		// The first-gate source volume is contained by native choice2's all-
		// gates volume. Choice4 requires the later final-hall volume. Masks are
		// allowed native choices, not ordinals; the second Wwise State remains
		// client-owned. Fingerprint file-zero is not a server activation time.
		mask := uint32(2)
		if risingTideStageEarned(snapshot, "gate-final") {
			mask = 4
		}
		climax = primarySequenceCommand(risingTideNarrative, "seq_m_climax_s01", 0, mask)
	}
	// Release invokes the authored ending Switch, Stop20s and State reset.
	// No synthetic fade timer or competing ascent stub is introduced.
	return append(commands, climax)
}
