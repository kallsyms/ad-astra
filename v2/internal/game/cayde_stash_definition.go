package game

import _ "embed"

//go:embed scripts/cayde_stash.js
var caydeStashSource string

// Cayde's Stash requires the physical gantry scan, the current Echo terminal,
// and the owned cache interaction. Installed quest credit does not imply loot.
func CaydeStashDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "cayde-stash", Source: AuthoredStrikeScript(caydeStashSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"approach", "spire", "elevator", "bridge", "scan", "climb", "boss", "cache"}},
			{Type: "encounter.activate", Names: []string{"elevator", "lift", "scan", "bridge", "climb", "boss", "cache", "presentation/lift-started", "presentation/bridge-powered", "presentation/echo-defeated"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"cayde-stash"}},
			{Type: "strike.quest.credit", Names: []string{"cayde-stash.complete"}},
			{Type: "activity.results", Names: []string{"cayde-stash"}},
		},
	})
}
