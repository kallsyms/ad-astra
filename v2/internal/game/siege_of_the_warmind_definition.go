package game

import _ "embed"

//go:embed scripts/siege_of_the_warmind.js
var siegeOfTheWarmindSource string

// SiegeOfTheWarmindDefinition reconstructs ordinary206 from installed encounter
// identities and the three-wave guide. Approaching the console starts defense;
// only the unique Might's owned, current-life terminal ends the mission.
func SiegeOfTheWarmindDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "siege-warmind", Source: AuthoredStrikeScript(MustLoadScript("siege_of_the_warmind.js", siegeOfTheWarmindSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"bunker", "vault", "console", "defend", "might"}},
			{Type: "encounter.activate", Names: []string{"bunker", "bunker-open", "hall", "control", "console", "intro", "retreat", "wave-1", "wave-2", "wave-3", "boss", "finished", "music-state", "music-stop", "recover-omnigul", "recover-might"}},
			{Type: "encounter.activate", Names: []string{"presentation/landing", "presentation/bunker-music", "presentation/hive-entry", "presentation/bunker-open", "presentation/controls", "presentation/activate", "presentation/omnigul", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"siege-warmind"}},
			{Type: "activity.results", Names: []string{"siege-warmind"}},
		},
	})
}
