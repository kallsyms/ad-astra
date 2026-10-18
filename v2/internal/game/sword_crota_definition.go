package game

import _ "embed"

//go:embed scripts/sword_crota.js
var swordCrotaSource string

// SwordCrotaDefinition separates a native relic attachment from encounter
// destruction. Population counts and release timing are reconstructed policy.
func SwordCrotaDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "sword-crota", Source: AuthoredStrikeScript(swordCrotaSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"hellmouth", "banuk", "gatehouse", "clear", "sword", "princes"}},
			{Type: "encounter.activate", Names: []string{"banuk", "banuk-cleared", "intro", "sword", "princes", "cleanup"}},
			{Type: "encounter.activate", Names: []string{"presentation/banuk", "presentation/claim", "presentation/equip", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"sword-crota"}},
			{Type: "strike.quest.credit", Names: []string{"sword-crota.complete"}},
			{Type: "activity.results", Names: []string{"sword-crota"}},
		},
	})
}
