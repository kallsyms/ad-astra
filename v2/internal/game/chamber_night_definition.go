package game

import _ "embed"

//go:embed scripts/chamber_night.js
var chamberNightSource string

// ChamberNightDefinition uses two owned crack scans, the authored later movie,
// three distinct Witch destructions, finite Hive cohorts and a final Ghost scan.
// Encounter quantities and timing are reconstructed, not decoded retail counts.
func ChamberNightDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "chamber-night", Source: AuthoredStrikeScript(MustLoadScript("chamber_night.js", chamberNightSource)),
		Commands: []CommandCapability{
			{Type: "encounter.activate", Names: []string{"witch-progress"}},
			{Type: "encounter.activate", Names: []string{"recover-actor/witch-a", "recover-actor/witch-b", "recover-actor/witch-c"}},
			{Type: "objective.activate", Names: []string{"cracks", "temple", "gate", "grave", "ritual", "witches", "hive", "shard"}},
			{Type: "encounter.activate", Names: []string{"cracks", "cracks-finished", "gate", "temple-open", "ritual-approach", "witches", "wave-1", "wave-2", "wave-3", "shard", "cleanup", "checkpoint-reset", "recover-telthor", "restore-shard", "restore-witches", "restore-wave-1", "restore-wave-2", "restore-wave-3", "routes-temple", "routes-grave", "temple-gate", "temple-court", "temple-tube", "temple-exit", "grave-cave", "grave-tower", "grave-guard", "restore-temple-gate", "restore-temple-court", "restore-temple-tube", "restore-temple-exit", "restore-grave-cave", "restore-grave-tower", "restore-grave-guard", "music/2", "music/32", "music/stop"}},
			{Type: "cinematic.activate", Names: []string{"chamber-night-gate"}},
			{Type: "encounter.activate", Names: []string{"presentation/startup-landing", "presentation/landing", "presentation/contact", "presentation/signal-noise", "presentation/signal-lost", "presentation/seeder", "presentation/ritual-near", "presentation/first-scan", "presentation/scans-complete", "presentation/shard", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"chamber-night"}},
			{Type: "strike.quest.credit", Names: []string{"chamber-night.complete"}},
			{Type: "activity.results", Names: []string{"chamber-night"}},
		},
	})
}
