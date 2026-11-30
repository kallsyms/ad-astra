package game

import (
	_ "embed"
	"fmt"
)

//go:embed scripts/undying_mind.js
var undyingMindSource string

func UndyingMindDefinition() Definition {
	return undyingMindDefinition(false, false)
}

func UndyingMindTakenDefinition(requireMorgath bool) Definition {
	return undyingMindDefinition(true, requireMorgath)
}

func undyingMindDefinition(taken, requireMorgath bool) Definition {
	activity := "undying-mind"
	if taken {
		activity = "undying-mind-taken"
	}
	objectives := []string{"lower", "upper", "cyclops", "hypogeum", "boss"}
	encounters := []string{"lower-initial", "lower-finished", "upper-residents", "cyclops", "upper-finished", "boss-entry", "boss", "boss-adds-1", "boss-adds-2", "boss-finished"}
	if taken {
		objectives = append(objectives, "lower-polyps", "lower-taken-boss", "upper-polyps", "upper-necro")
		encounters = append(encounters, "lower-polyps", "lower-taken-boss", "upper-polyps", "upper-necro", "morgath")
	} else {
		encounters = append(encounters, "presentation/arrival", "presentation/complete", "music-state", "music-stop", "lower-wave-1", "lower-wave-2", "lower-wave-3")
	}
	source := fmt.Sprintf("var UndyingMindPolicy = {taken:%t, requireMorgath:%t, morgathCombatant:0x915f60d2, activity:%q};\n", taken, requireMorgath, activity)
	definition := Definition{Activity: activity, Source: AuthoredStrikeScript(source + MustLoadScript("undying_mind.js", undyingMindSource)), Commands: []CommandCapability{
		{Type: "objective.activate", Names: objectives},
		{Type: "encounter.activate", Names: encounters},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.complete", Names: []string{activity}},
		{Type: "activity.results", Names: []string{activity}},
	}}
	if requireMorgath {
		definition.Commands = append(definition.Commands, CommandCapability{Type: "strike.quest.credit", Names: []string{"undying.morgath"}})
	}
	return AuthoredStrikeDefinition(definition)
}
