package game

import _ "embed"

//go:embed scripts/shadow_thief.js
var shadowThiefSource string

func ShadowThiefDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "shadow-thief", Source: AuthoredStrikeScript(MustLoadScript("shadow_thief.js", shadowThiefSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"approach", "warrens", "board", "eye", "pretank", "walker", "chase", "taniks"}},
			{Type: "encounter.activate", Names: []string{"presentation/arrival", "presentation/lift-field", "presentation/challenge", "presentation/boarding", "presentation/complete",
				"recover/warrens-taniks", "recover/eye-taniks", "recover/walker", "recover/chase-taniks", "recover/final-taniks",
				"music/intro", "music/intro-stop", "music/warrens", "music/first-taniks", "music/ketch", "music/final", "music/stop",
				"launch-tubes", "warrens", "warrens-boss", "warrens-retreat", "lift-open",
				"eye", "eye-retreat", "walker", "walker-cleared", "chase", "chase-retreat",
				"final", "final-reinforcements-1", "final-reinforcements-2", "finished",
			}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"shadow-thief"}},
			{Type: "activity.results", Names: []string{"shadow-thief"}},
		},
	})
}
