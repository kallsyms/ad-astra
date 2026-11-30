package game

import _ "embed"

//go:embed scripts/last_rites.js
var lastRitesSource string

// LastRitesDefinition keeps the Husk, coffin scan and native extraction
// observation separate. Survival supply is finite and is not a kill quota.
func LastRitesDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "last-rites", Source: AuthoredStrikeScript(MustLoadScript("last_rites.js", lastRitesSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"abyss", "husk", "deposit", "bridge", "hallway", "coffin", "survive", "extract"}},
			{Type: "encounter.activate", Names: []string{"restore", "finished", "music/0", "music/1", "music/4", "music/16", "music/32",
				"presentation/stills-arrival", "presentation/cloaking", "presentation/husk-found", "presentation/husk-delivered",
				"presentation/bridge-door", "presentation/deathsingers", "presentation/tombs", "presentation/essence-scanning",
				"presentation/exposed", "presentation/extracted"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"last-rites"}},
			{Type: "strike.quest.credit", Names: []string{"last-rites.complete"}},
			{Type: "activity.results", Names: []string{"last-rites"}},
		},
	})
}
