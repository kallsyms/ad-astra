package game

import _ "embed"

//go:embed scripts/scourge_of_winter.js
var scourgeOfWinterSource string

// ScourgeOfWinterDefinition requires all three Kell's Guard, local approach
// gates and a current fixed Draksis death. Finite supporting cohorts reconstruct
// the installed encounter; they do not recover retail wave quantities.
func ScourgeOfWinterDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "scourge-of-winter", Source: AuthoredStrikeScript(MustLoadScript("scourge_of_winter.js", scourgeOfWinterSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"hideout", "kell-guard", "find-draksis", "storm-ketch", "assault-throne", "kill-draksis"}},
			{Type: "encounter.activate", Names: []string{
				"presentation/md_vn06_010_10", "presentation/md_vn06_010_25", "presentation/md_vn06_010_30",
				"presentation/md_vn06_010_34", "presentation/md_vn06_010_36", "presentation/md_vn06_010_50",
				"presentation/md_vn06_020_20", "presentation/md_vn06_020_40", "presentation/md_vn06_020_60",
				"music/intro", "music/dock-low", "music/dock-lower", "music/dock-ramp",
				"music/ketch-silent", "music/ketch-hall", "music/ketch-throne", "music/stop", "presentation_triggers",
				"resume/kell-guard", "resume/lair-support", "resume/dock", "resume/boarding", "resume/interior", "resume/draksis",
				"restart/kell-guard", "restart/lair-support", "restart/dock", "restart/boarding", "restart/interior", "restart/draksis",
				"recover-actor/guard-rifle", "recover-actor/guard-blade-1", "recover-actor/guard-blade-2", "recover-actor/draksis",
				"kell-guard", "lair-support", "dock", "boarding", "interior", "draksis", "travel", "ketch-entry", "throne", "finished",
			}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"scourge-of-winter"}},
			{Type: "strike.quest.credit", Names: []string{"scourge-of-winter.complete"}},
			{Type: "activity.results", Names: []string{"scourge-of-winter"}},
		},
	})
}
