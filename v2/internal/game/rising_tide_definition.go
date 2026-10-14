package game

import _ "embed"

//go:embed scripts/rising_tide.js
var risingTideSource string

// RisingTideDefinition keeps both actual conflux interactions, legitimate
// lobby passages, a current-life Cyclops and the five source-owned warp gates.
// Heroic200 is unsupported; public respawning patrols are not mission gates.
func RisingTideDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "rising-tide", Source: AuthoredStrikeScript(risingTideSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"battleground", "scan", "lobby", "south", "north", "subway", "gates", "vex", "claim"}},
			{Type: "encounter.activate", Names: []string{"travel", "refresh", "battleground", "guards", "scan", "lobby", "south", "north", "subway", "claim", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"rising-tide"}},
			{Type: "activity.results", Names: []string{"rising-tide"}},
		},
	})
}
