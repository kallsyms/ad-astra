package game

import _ "embed"

//go:embed scripts/will_of_crota.js
var willOfCrotaSource string

func WillOfCrotaDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{Activity: "will-of-crota", Source: AuthoredStrikeScript(MustLoadScript("will_of_crota.js", willOfCrotaSource)), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"track", "terrestrial", "fallen", "jovian", "pursuit", "omnigul"}},
		{Type: "objective.complete", Names: []string{"terrestrial", "fallen", "jovian", "pursuit", "pursuit_thralls", "omnigul"}},
		{Type: "encounter.activate", Names: []string{"music-state", "music-stop", "recover-final", "presentation/arrival", "presentation/fallen-warning", "presentation/boss", "presentation/complete", "indoor_initial", "indoor_hive", "indoor_final", "outdoor_initial", "outdoor_reinforcements", "outdoor_baron", "pursuit", "pursuit_hillside", "pursuit_thralls", "omnigul", "omnigul_adds_1", "omnigul_adds_2", "omnigul_adds_3"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.complete", Names: []string{"will-of-crota"}},
		{Type: "activity.results", Names: []string{"will-of-crota"}},
	}})
}
