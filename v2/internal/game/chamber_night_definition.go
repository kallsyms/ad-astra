package game

import _ "embed"

//go:embed scripts/chamber_night.js
var chamberNightSource string

// ChamberNightDefinition uses two owned crack scans, the authored later movie,
// three distinct Witch destructions, finite Hive cohorts and a final Ghost scan.
// Encounter quantities and timing are reconstructed, not decoded retail counts.
func ChamberNightDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "chamber-night", Source: AuthoredStrikeScript(chamberNightSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"cracks", "temple", "gate", "grave", "ritual", "witches", "hive", "shard"}},
			{Type: "encounter.activate", Names: []string{"cracks", "cracks-finished", "gate", "temple-open", "ritual-approach", "witches", "wave-1", "wave-2", "wave-3", "shard", "cleanup"}},
			{Type: "cinematic.activate", Names: []string{"chamber-night-gate"}},
			{Type: "encounter.activate", Names: []string{"presentation/first-scan", "presentation/scans-complete", "presentation/shard", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"chamber-night"}},
			{Type: "strike.quest.credit", Names: []string{"chamber-night.complete"}},
			{Type: "activity.results", Names: []string{"chamber-night"}},
		},
	})
}
