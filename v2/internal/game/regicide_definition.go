package game

import _ "embed"

//go:embed scripts/regicide.js
var regicideSource string

// Regicide follows the authored approaches, the Asylum clear, three unique
// bosses and the final movie. Retail XP and loot quantities are unqualified.
func RegicideDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "regicide", Source: AuthoredStrikeScript(regicideSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"wall", "wall-portal", "tower", "asylum", "henchmen", "tower-portal", "shroud", "orb", "oryx"}},
			{Type: "encounter.activate", Names: []string{"restore", "finished", "presentation/henchmen-defeated"}},
			{Type: "cinematic.activate", Names: []string{"outro"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"regicide"}},
			{Type: "strike.quest.credit", Names: []string{"regicide.complete"}},
			{Type: "activity.results", Names: []string{"regicide"}},
		},
	})
}
