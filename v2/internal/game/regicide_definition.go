package game

import _ "embed"

//go:embed scripts/regicide.js
var regicideSource string

// Regicide follows the authored approaches, the Asylum clear, three unique
// bosses and the final movie. Retail XP and loot quantities are unqualified.
func RegicideDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "regicide", Source: AuthoredStrikeScript(MustLoadScript("regicide.js", regicideSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"wall", "wall-portal", "tower", "asylum", "henchmen", "tower-portal", "shroud", "orb", "oryx"}},
			{Type: "encounter.activate", Names: []string{
				"restore", "finished", "presentation/henchmen-defeated",
				"presentation/landing-briefing", "presentation/mausoleum-arrival", "presentation/rupture-entered",
				"presentation/founts-arrival", "presentation/asylum-arrival", "presentation/henchmen-introduction",
				"presentation/trenchway-arrival", "presentation/oryx-introduction",
				"music/0", "music/1", "music/4", "music/64", "music/256", "music/512", "music/8192", "music/65536",
			}},
			{Type: "cinematic.activate", Names: []string{"outro"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"regicide"}},
			{Type: "strike.quest.credit", Names: []string{"regicide.complete"}},
			{Type: "activity.results", Names: []string{"regicide"}},
		},
	})
}
