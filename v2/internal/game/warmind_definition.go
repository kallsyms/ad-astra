package game

import _ "embed"

//go:embed scripts/warmind.js
var WarmindScript string

func WarmindDefinition() Definition {
	return Definition{Activity: "warmind", Source: WarmindScript, Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"warmind_link_sparrow", "warmind_reach_shore", "warmind_scan_amplifiers", "warmind_amplifier_ship", "warmind_amplifier_coast", "warmind_infiltrate_skywatch", "warmind_defend_ghost", "warmind_destroy_array"}},
		{Type: "encounter.activate", Names: []string{"warmind_guards_entrance", "warmind_guards_room", "warmind_wave_1", "warmind_wave_2", "warmind_wave_3"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.xp", Names: []string{"combat"}, MinAmount: 1, MaxAmount: 55},
		{Type: "objective.complete", Names: []string{"warmind_array"}},
		{Type: "activity.complete", Names: []string{"warmind"}},
		{Type: "activity.results", Names: []string{"warmind"}},
	}}
}
