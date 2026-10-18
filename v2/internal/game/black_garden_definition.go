package game

import _ "embed"

//go:embed scripts/black_garden.js
var blackGardenSource string

// BlackGardenDefinition reconstructs ordinary201. Two real cluster scans,
// the conflux, actual heart movie/return, worshippers and each Sol Progeny
// remain distinct requirements. Optional travel combat is not a story quota.
func BlackGardenDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "black-garden", Source: AuthoredStrikeScript(blackGardenSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"valley", "gate-guards", "gate", "catacombs", "upper", "hydra", "lower", "clusters", "conflux", "heart", "worshippers", "progeny-a", "progeny-b"}},
			{Type: "encounter.activate", Names: []string{"presentation/seq_dialog_valley_teleport", "presentation/seq_dialog_catacombs_wander", "presentation/seq_dialog_uppergarden_kill_complete", "presentation/seq_dialog_lowergarden_kiosk_complete", "travel", "refresh", "gate", "catacombs", "upper", "cyclops", "hydra", "clusters", "conflux", "heart", "worshippers", "progeny-a", "progeny-b", "progeny-c", "finished"}},
			{Type: "cinematic.activate", Names: []string{"heart"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"black-garden"}},
			{Type: "strike.quest.credit", Names: []string{"black-garden.complete"}},
			{Type: "activity.results", Names: []string{"black-garden"}},
		},
	})
}
