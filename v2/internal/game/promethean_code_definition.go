package game

import _ "embed"

//go:embed scripts/promethean_code.js
var prometheanCodeSource string

// PrometheanCodeDefinition requires the current encounter quotas and the actual
// code-terminal scan. The separate monitor scan is observational, not a gate.
func PrometheanCodeDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "promethean-code", Source: AuthoredStrikeScript(MustLoadScript("promethean_code.js", prometheanCodeSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"approach", "bunker", "enter-mine", "entry", "hall", "depths", "codes"}},
			{Type: "encounter.activate", Names: []string{
				"bunker", "entry", "hall", "depths", "scans", "doors", "music", "av-triggers",
				"vault", "vault-thrall-2", "vault-thrall-3", "restore/vault", "restore/vault-thrall-2", "restore/vault-thrall-3",
				"restore/bunker", "restore/entry", "restore/hall", "restore/depths",
				"presentation/shore-arrival", "presentation/ras-approach", "presentation/vault-arrival", "presentation/bunker-exit",
				"presentation/code-analysis", "presentation/codes-ready", "presentation/codes-downloaded",
			}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"promethean-code"}},
			{Type: "strike.quest.credit", Names: []string{"promethean-code.complete"}},
			{Type: "activity.results", Names: []string{"promethean-code"}},
		},
	})
}
