package game

import _ "embed"

//go:embed scripts/cayde_stash.js
var caydeStashSource string

// Cayde's Stash requires the physical gantry scan, the current Echo terminal,
// and the owned cache interaction. Installed quest credit does not imply loot.
func CaydeStashDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "cayde-stash", Source: AuthoredStrikeScript(MustLoadScript("cayde_stash.js", caydeStashSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"approach", "spire", "elevator", "bridge", "scan", "climb", "boss", "cache"}},
			{Type: "encounter.activate", Names: []string{
				"elevator", "elevator-restore", "lift", "scan", "bridge", "climb", "boss", "boss-restore", "echo-recover", "cache", "population-restore",
				"wave/blast-entry", "wave/lair-entry", "wave/lair-psions", "wave/climb-ambush", "wave/climb-midsection", "wave/climb-ring", "wave/climb-taken-ring", "wave/climb-lift",
				"presentation/lift-started", "presentation/bridge-powered", "presentation/echo-defeated",
				"presentation/taken-arrival", "presentation/taken-spread", "presentation/vault-entered", "presentation/elevator-ready",
				"presentation/lift-arrived", "presentation/bridge-controls", "presentation/dont-look-down", "presentation/which-way", "presentation/drive-found",
				"music/stopped", "music/approach", "music/travel", "music/lower", "music/top", "music/climb", "music/boss", "music/ending",
			}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"cayde-stash"}},
			{Type: "strike.quest.credit", Names: []string{"cayde-stash.complete"}},
			{Type: "activity.results", Names: []string{"cayde-stash"}},
		},
	})
}
