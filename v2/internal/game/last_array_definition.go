package game

import _ "embed"

//go:embed scripts/last_array.js
var lastArraySource string

// LastArrayDefinition advances recovery only from admitted owned drop pickups.
func LastArrayDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "last-array", Source: AuthoredStrikeScript(MustLoadScript("last_array.js", lastArraySource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"reach_ghosts", "recover_ghosts", "station", "defense", "defense_end", "finish"}},
			{Type: "encounter.activate", Names: []string{"lunar-skirmish", "reach_ghosts", "recover_ghosts", "recover_ghosts_retry", "recovery_exhausted", "ghosts_recovered", "route", "fixed-actors", "monitors", "music-state", "music-stop", "station", "terminal", "wave_1", "wave_2", "wave_3", "defense-extra", "assault-pressure", "finish", "finished"}},
			{Type: "encounter.activate", Names: []string{"presentation/startup-landing", "presentation/landing", "presentation/lunar", "presentation/skywatch-route", "presentation/ghost-search", "presentation/pickup-1", "presentation/pickup-2", "presentation/pickup-3", "presentation/station", "presentation/terminal", "presentation/deploy", "presentation/assault", "presentation/defense-clear", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"last-array"}},
			{Type: "activity.results", Names: []string{"last-array"}},
		},
	})
}
