package game

import _ "embed"

//go:embed scripts/winters_run.js
var wintersRunSource string

// WintersRunDefinition owns the original Aksor strike. The Taken remix has
// different bosses and gates and must not share this mission definition.
func WintersRunDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{Activity: "winters-run", Source: AuthoredStrikeScript(MustLoadScript("winters_run.js", wintersRunSource)), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"approach", "dock_clear", "terminal", "defense", "travel", "arena_clear", "summon", "aksor"}},
		{Type: "encounter.activate", Names: []string{"presentation/arrival", "presentation/breach", "presentation/locked", "presentation/open", "presentation/comms", "presentation/cell", "presentation/summon", "presentation/complete", "music", "music_intro", "music_stop", "dock_clear", "terminal", "wave_1", "wave_2", "wave_3", "dock_open", "winters_lair", "ash_coves", "arena_clear", "arena_reinforcements", "aksor", "boss_adds_1", "boss_adds_2", "finished"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.complete", Names: []string{"winters-run"}},
		{Type: "activity.results", Names: []string{"winters-run"}},
	}})
}
