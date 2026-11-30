package game

import _ "embed"

//go:embed scripts/sword_crota.js
var swordCrotaSource string

// SwordCrotaDefinition separates a native relic attachment from encounter
// destruction. Population counts and release timing are reconstructed policy.
func SwordCrotaDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "sword-crota", Source: AuthoredStrikeScript(MustLoadScript("sword_crota.js", swordCrotaSource)),
		Commands: []CommandCapability{
			{Type: "encounter.activate", Names: []string{"recover-actor/prince-1", "recover-actor/prince-2", "recover-actor/prince-3"}},
			{Type: "objective.activate", Names: []string{"hellmouth", "banuk", "gatehouse", "clear", "sword", "princes"}},
			{Type: "encounter.activate", Names: []string{"banuk", "banuk-cleared", "intro", "sword", "practice", "prince-1", "prince-2", "prince-3", "restore-princes", "restore-legacy-practice", "checkpoint-reset", "cleanup"}},
			{Type: "encounter.activate", Names: []string{"music/2", "music/4", "music/8", "music/16", "music/stop"}},
			{Type: "encounter.activate", Names: []string{"presentation/landing", "presentation/ritual", "presentation/tracking", "presentation/sword-close", "presentation/princes-coming", "presentation/banuk", "presentation/claim", "presentation/equip", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"sword-crota"}},
			{Type: "strike.quest.credit", Names: []string{"sword-crota.complete"}},
			{Type: "activity.results", Names: []string{"sword-crota"}},
		},
	})
}
