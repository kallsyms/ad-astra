package game

import _ "embed"

//go:embed scripts/silent_fang.js
var silentFangSource string

// SilentFangDefinition keeps the Breach and exterior entry triggers distinct
// from the captain and three subsequent finite encounter cohorts.
func SilentFangDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "the-silent-fang", Source: AuthoredStrikeScript(silentFangSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"breach", "highway", "captain", "final-wave"}},
			{Type: "encounter.activate", Names: []string{"presentation/landing_dialog", "presentation/traps_dialog", "presentation/highway_enter_dialog", "presentation/mission_done_dialog", "travel", "breach", "highway-approach", "captain", "wave-1", "wave-2", "wave-3", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"the-silent-fang"}},
			{Type: "strike.quest.credit", Names: []string{"the-silent-fang.complete"}},
			{Type: "activity.results", Names: []string{"the-silent-fang"}},
		},
	})
}
