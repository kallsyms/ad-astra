package game

import _ "embed"

//go:embed scripts/the_dreadnaught.js
var theDreadnaughtSource string

// The Dreadnaught requires three physical scans and current bound-core deaths,
// an owned beacon interaction, and the current Goliath terminal before outro.
func TheDreadnaughtDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "the-dreadnaught", Source: AuthoredStrikeScript(theDreadnaughtSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"infiltrate", "cores", "beacon", "tank"}},
			{Type: "encounter.activate", Names: []string{"infiltrate", "cores", "core-state", "beacon", "tank", "traversal", "presentation/core-1", "presentation/core-2", "presentation/core-3"}},
			{Type: "cinematic.activate", Names: []string{"dustoff"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"the-dreadnaught"}},
			{Type: "strike.quest.credit", Names: []string{"the-dreadnaught.complete"}},
			{Type: "activity.results", Names: []string{"the-dreadnaught"}},
		},
	})
}
