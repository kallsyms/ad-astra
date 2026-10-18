package game

import _ "embed"

//go:embed scripts/shrine_oryx.js
var shrineOryxSource string

// ShrineOryxDefinition reconstructs the Baron, Shrine approach, Ghost and Sardok
// sequence. Completion requires the qualified bare-object death incident and
// newer removal of the same current core; allocation removal alone is diagnostic.
func ShrineOryxDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "shrine-oryx", Source: AuthoredStrikeScript(shrineOryxSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"hellmouth", "baron", "wisdom", "shrine", "hive", "ghost", "sardok", "core"}},
			{Type: "encounter.activate", Names: []string{"baron", "baron-retired", "wisdom", "shrine-approach", "chamber", "ghost", "sardok", "reinforcements-1", "reinforcements-2", "core"}},
			{Type: "encounter.activate", Names: []string{"presentation/baron", "presentation/shrine", "presentation/ghost", "presentation/deploy", "presentation/core", "presentation/finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"shrine-oryx"}},
			{Type: "activity.results", Names: []string{"shrine-oryx"}},
		},
	})
}
