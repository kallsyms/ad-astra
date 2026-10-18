package game

import _ "embed"

//go:embed scripts/fist_of_crota.js
var fistOfCrotaSource string

// FistOfCrotaDefinition reconstructs the installed ordinary204 mission. The
// guide permits passing Omnigul; only an owned, corroborated Sardon terminal
// completes the mission. The native Blade Knight death creates its sword.
func FistOfCrotaDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "fist-of-crota", Source: AuthoredStrikeScript(fistOfCrotaSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"grotto", "approach", "fight"}},
			{Type: "encounter.activate", Names: []string{"blast", "ritual", "blade", "passage", "approach", "boss", "boss-thrall", "boss-acolytes", "finished"}},
			{Type: "encounter.activate", Names: []string{"presentation/landing", "presentation/refinery", "presentation/grotto", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"fist-of-crota"}},
			{Type: "activity.results", Names: []string{"fist-of-crota"}},
		},
	})
}
