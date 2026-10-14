package game

import _ "embed"

//go:embed scripts/exclusion_zone.js
var exclusionZoneSource string

// ExclusionZoneDefinition requires actual Ghost interactions, both assault
// cohorts, Bracus's current lifetime and the private key producer callback.
// Finite populations reconstruct normal193; heroic194 is outside this policy.
func ExclusionZoneDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "exclusion-zone", Source: AuthoredStrikeScript(exclusionZoneSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"vent", "control", "assault", "checkpoint", "console", "key", "monitor"}},
			{Type: "encounter.activate", Names: []string{"vent", "control", "assault-1", "assault-2", "console", "bracus", "key-earned", "monitor", "travel", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"exclusion-zone"}},
			{Type: "activity.results", Names: []string{"exclusion-zone"}},
		},
	})
}
