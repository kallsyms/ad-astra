package game

import _ "embed"

//go:embed scripts/silent_fang.js
var silentFangSource string

// SilentFangDefinition keeps the Breach and exterior entry triggers distinct
// from the captain and three subsequent finite encounter cohorts.
func SilentFangDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "the-silent-fang", Source: AuthoredStrikeScript(MustLoadScript("silent_fang.js", silentFangSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"breach", "highway", "captain", "final-wave"}},
			{Type: "encounter.activate", Names: []string{"presentation/landing_dialog", "presentation/escape_dialog", "presentation/highway_enter_dialog", "presentation/fang_dialog", "presentation/mission_done_dialog", "music/highway", "music/highway-stop", "travel", "breach", "breach-restore", "highway-approach", "captain", "captain-restore", "wave-1", "wave-1-restore", "wave-2", "wave-2-restore", "wave-3", "wave-3-restore", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"the-silent-fang"}},
			{Type: "strike.quest.credit", Names: []string{"the-silent-fang.complete"}},
			{Type: "activity.results", Names: []string{"the-silent-fang"}},
		},
	})
}
