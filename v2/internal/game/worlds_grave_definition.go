package game

import _ "embed"

//go:embed scripts/worlds_grave.js
var worldsGraveSource string

// WorldsGraveDefinition requires a native key report independently of Kranox's
// destruction, followed by an owned Ghost interaction and finite defense.
// Encounter quantities and scheduling are reconstructed mission policy.
func WorldsGraveDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "worlds-grave", Source: AuthoredStrikeScript(MustLoadScript("worlds_grave.js", worldsGraveSource)),
		Commands: []CommandCapability{
			{Type: "encounter.activate", Names: []string{"recover-actor/pool-thrall-a", "recover-actor/pool-thrall-b", "recover-actor/pool-thrall-c", "recover-actor/pool-thrall-d", "recover-actor/late-cleaver-1", "recover-actor/late-cleaver-2"}},
			{Type: "objective.activate", Names: []string{"wisdom", "kranox", "key", "grave", "console", "defend"}},
			{Type: "encounter.activate", Names: []string{"kranox", "key-earned", "grave-console", "defense-rear", "restore-rear", "defense-1", "defense-2", "defense-3", "grave-entry", "hall-landing", "hall-bridge", "restore-entry", "restore-hall-landing", "restore-hall-bridge", "restore-console", "restore-defense-1", "restore-defense-2", "restore-defense-3", "music/15", "music/31", "music/stop", "checkpoint-reset", "cleanup"}},
			{Type: "encounter.activate", Names: []string{"presentation/startup-landing", "presentation/landing", "presentation/descent", "presentation/necropolis", "presentation/knight-near", "presentation/grave-route", "presentation/bekenstein", "presentation/key", "presentation/grave", "presentation/deploy", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"worlds-grave"}},
			{Type: "strike.quest.credit", Names: []string{"worlds-grave.complete"}},
			{Type: "activity.results", Names: []string{"worlds-grave"}},
		},
	})
}
