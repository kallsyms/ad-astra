package game

import _ "embed"

//go:embed scripts/black_garden.js
var blackGardenSource string

// BlackGardenDefinition reconstructs ordinary201. Two real cluster scans,
// the conflux, actual heart movie/return, worshippers and each Sol Progeny
// remain distinct requirements. Optional travel combat is not a story quota.
func BlackGardenDefinition() Definition {
	encounters := []string{
		"presentation/seq_dialog_plains_intro", "presentation/seq_dialog_checkpoint_valley_transition",
		"presentation/seq_dialog_valley_teleport", "presentation/seq_dialog_catacombs_wander",
		"presentation/seq_dialog_uppergarden_ledge", "presentation/seq_dialog_uppergarden_kill",
		"presentation/seq_dialog_uppergarden_kill_complete", "presentation/seq_dialog_lowergarden_arena",
		"presentation/seq_dialog_lowergarden_spire", "presentation/seq_dialog_lowergarden_kiosk_complete",
		"presentation/seq_dialog_lowergarden_door_open", "presentation/seq_dialog_lowergarden_kill",
		"presentation/seq_dialog_lowergarden_kill_progress",
		"music/intro", "music/garden", "music/lower/1", "music/lower/2", "music/lower/4", "music/lower/8", "music/lower/16", "music/stop",
		"travel", "refresh", "gate", "catacombs", "upper", "cyclops", "hydra", "clusters", "conflux", "heart", "worshippers",
		"progeny-a", "progeny-b", "progeny-c", "finished",
	}
	for _, cohort := range []string{"travel", "refresh", "gate", "catacombs", "upper", "cyclops", "hydra", "clusters", "conflux", "heart", "worshippers", "progeny-a", "progeny-b", "progeny-c"} {
		encounters = append(encounters, "resume/"+cohort, "restart/"+cohort)
	}
	for _, actor := range []string{"cyclops", "hydra", "progeny-a", "progeny-b", "progeny-c"} {
		encounters = append(encounters, "recover-actor/"+actor)
	}
	return AuthoredStrikeDefinition(Definition{
		Activity: "black-garden", Source: AuthoredStrikeScript(MustLoadScript("black_garden.js", blackGardenSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"valley", "gate-guards", "gate", "catacombs", "upper", "hydra", "lower", "clusters", "conflux", "heart", "worshippers", "progeny-a", "progeny-b"}},
			{Type: "encounter.activate", Names: encounters},
			{Type: "cinematic.activate", Names: []string{"heart"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"black-garden"}},
			{Type: "strike.quest.credit", Names: []string{"black-garden.complete"}},
			{Type: "activity.results", Names: []string{"black-garden"}},
		},
	})
}
