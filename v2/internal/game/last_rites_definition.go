package game

import _ "embed"

//go:embed scripts/last_rites.js
var lastRitesSource string

// LastRitesDefinition keeps the Husk, coffin scan and native extraction
// observation separate. Survival supply is finite and is not a kill quota.
func LastRitesDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "last-rites", Source: AuthoredStrikeScript(lastRitesSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"abyss", "husk", "deposit", "bridge", "hallway", "coffin", "survive", "extract"}},
			{Type: "encounter.activate", Names: []string{"restore", "finished", "presentation/exposed", "presentation/extracted"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"last-rites"}},
			{Type: "strike.quest.credit", Names: []string{"last-rites.complete"}},
			{Type: "activity.results", Names: []string{"last-rites"}},
		},
	})
}
