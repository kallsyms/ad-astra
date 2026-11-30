package game

import _ "embed"

//go:embed scripts/winters_run_taken.js
var wintersRunTakenSource string

// WintersRunTakenDefinition owns Nixis and the installed Taken remix. Its
// observations and completion cannot advance the original Aksor mission.
func WintersRunTakenDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{Activity: "winters-run-taken", Source: AuthoredStrikeScript(MustLoadScript("winters_run_taken.js", wintersRunTakenSource)), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"approach", "dock_clear", "terminal", "defense", "travel", "arena_clear", "arena_taken", "summon", "nixis"}},
		{Type: "encounter.activate", Names: []string{"dock_clear", "terminal", "wave_1", "wave_2", "wave_3", "dock_open", "winters_lair", "ash_coves", "arena_clear", "arena_reinforcements", "nixis", "boss_adds_1", "boss_adds_2", "finished", "dock_resume", "arena_resume", "summon", "nixis_resume"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.complete", Names: []string{"winters-run-taken"}},
		{Type: "activity.results", Names: []string{"winters-run-taken"}},
	}})
}
