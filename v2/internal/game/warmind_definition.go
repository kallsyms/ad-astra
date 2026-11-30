package game

import _ "embed"

//go:embed scripts/warmind.js
var warmindSource string

var WarmindScript = missionCommonScript(warmindSource)

func WarmindDefinition() Definition {
	return Definition{Activity: "warmind", Source: missionCommonScript(MustLoadScript("warmind.js", warmindSource)), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"warmind_link_sparrow", "warmind_reach_shore", "warmind_scan_amplifiers", "warmind_amplifier_ship", "warmind_amplifier_coast", "warmind_infiltrate_skywatch", "warmind_defend_ghost", "warmind_destroy_array", "warmind_amplifier_ship_release_9", "warmind_amplifier_ship_release_10", "warmind_amplifier_ship_release_11", "warmind_amplifier_coast_release_9", "warmind_amplifier_coast_release_10", "warmind_amplifier_coast_release_11"}},
		{Type: "encounter.activate", Names: []string{"warmind_checkpoint_entry", "warmind_guards_entrance", "warmind_guards_room", "warmind_pipe_room_door", "warmind_pipe_room02", "warmind_pipe_reinforcement", "warmind_wave_1", "warmind_wave_2", "warmind_wave_3", "presentation/startup-landing"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.xp", Names: []string{"combat"}, MinAmount: 1, MaxAmount: 55},
		{Type: "objective.complete", Names: []string{"warmind_array"}},
		{Type: "activity.complete", Names: []string{"warmind"}},
		{Type: "activity.results", Names: []string{"warmind"}},
	}}
}
