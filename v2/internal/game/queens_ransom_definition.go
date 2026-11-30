package game

import _ "embed"

//go:embed scripts/queens_ransom.js
var queensRansomSource string

// QueensRansomDefinition reconstructs the tower encounters and nonlethal
// capture. Source registrations are independent of the selected finite policy.
func QueensRansomDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "queens-ransom", Source: AuthoredStrikeScript(MustLoadScript("queens_ransom.js", queensRansomSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"lower", "clear", "lift", "ascend", "chasm", "boss", "capture"}},
			{Type: "encounter.activate", Names: []string{
				"presentation/landing_dialog", "presentation/grav_view_dialog", "presentation/grav_enter_dialog",
				"presentation/jump_enter_dialog", "presentation/jump_mid_dialog", "presentation/jump_end_dialog",
				"presentation/clouds_dialog", "presentation/skolas_spawn_dialog", "presentation/tower_done_dialog", "presentation/mission_done_dialog",
				"approach", "lower-clear", "lift", "ascend", "chasm", "upper-clear", "boss-approach", "servitors", "skolas", "capture",
				"music/intro", "music/tower/2", "music/tower/4", "music/tower/8", "music/stop", "av/refresh", "av/retry",
				"retry/approach", "retry/lower-clear", "retry/lift", "retry/ascend", "retry/chasm", "retry/upper-clear",
				"retry/boss-approach", "retry/servitors", "retry/capture",
			}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"queens-ransom"}},
			{Type: "strike.quest.credit", Names: []string{"queens-ransom.complete"}},
			{Type: "activity.results", Names: []string{"queens-ransom"}},
		},
	})
}
