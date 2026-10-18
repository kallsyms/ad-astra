package game

import _ "embed"

//go:embed scripts/worlds_grave.js
var worldsGraveSource string

// WorldsGraveDefinition requires a native key report independently of Kranox's
// destruction, followed by an owned Ghost interaction and finite defense.
// Encounter quantities and scheduling are reconstructed mission policy.
func WorldsGraveDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "worlds-grave", Source: AuthoredStrikeScript(worldsGraveSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"wisdom", "kranox", "key", "grave", "console", "defend"}},
			{Type: "encounter.activate", Names: []string{"kranox", "key-earned", "grave-console", "defense-1", "defense-2", "defense-3", "cleanup"}},
			{Type: "encounter.activate", Names: []string{"presentation/key", "presentation/grave", "presentation/deploy", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"worlds-grave"}},
			{Type: "strike.quest.credit", Names: []string{"worlds-grave.complete"}},
			{Type: "activity.results", Names: []string{"worlds-grave"}},
		},
	})
}
