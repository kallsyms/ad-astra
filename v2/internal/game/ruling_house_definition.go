package game

import _ "embed"

//go:embed scripts/ruling_house.js
var rulingHouseSource string

// RulingHouseDefinition separates both source Servitor cohorts from the three
// final captain cohorts. Travel requires fresh admitted scenes and the two
// authored player triggers; a future or unobserved cohort cannot finish it.
func RulingHouseDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "ruling-house", Source: AuthoredStrikeScript(MustLoadScript("ruling_house.js", rulingHouseSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"grottos", "servitor-a", "refinery", "servitor-b", "kings-watch", "barons-approach", "barons"}},
			{Type: "encounter.activate", Names: []string{"presentation/landing_dialog", "presentation/grotto_enter_dialog", "presentation/servitor_a_done_dialog", "presentation/refinery_enter_dialog", "presentation/servitor_b_done_dialog", "presentation/command_enter_dialog", "presentation/mission_done_dialog",
				"presentation/refinery_mid_dialog", "presentation/servitor_b_approach_dialog", "presentation/refinery_exit_dialog", "presentation/rocketyard_enter_dialog",
				"music", "music-stop", "monitors", "population", "retry-population", "travel", "grottos", "servitor-a", "refinery", "servitor-b", "kings-watch", "barons", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"ruling-house"}},
			{Type: "strike.quest.credit", Names: []string{"ruling-house.complete"}},
			{Type: "activity.results", Names: []string{"ruling-house"}},
		},
	})
}
