package game

import _ "embed"

//go:embed scripts/scourge_of_winter.js
var scourgeOfWinterSource string

// ScourgeOfWinterDefinition requires all three Kell's Guard, local approach
// gates and a current fixed Draksis death. Finite supporting cohorts reconstruct
// the installed encounter; they do not recover retail wave quantities.
func ScourgeOfWinterDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "scourge-of-winter", Source: AuthoredStrikeScript(scourgeOfWinterSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"hideout", "kell-guard", "find-draksis", "storm-ketch", "assault-throne", "kill-draksis"}},
			{Type: "encounter.activate", Names: []string{"presentation/md_vn06_010_50", "presentation/md_vn06_020_20", "kell-guard", "lair-support", "dock", "boarding", "interior", "draksis", "travel", "ketch-entry", "throne", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"scourge-of-winter"}},
			{Type: "strike.quest.credit", Names: []string{"scourge-of-winter.complete"}},
			{Type: "activity.results", Names: []string{"scourge-of-winter"}},
		},
	})
}
