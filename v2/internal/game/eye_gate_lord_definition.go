package game

import _ "embed"

//go:embed scripts/eye_gate_lord.js
var eyeGateLordSource string

// EyeGateLordDefinition keeps the public conflux, six authored gates, current
// pillar occupancy and fixed Zydron terminal as distinct earned boundaries.
func EyeGateLordDefinition() Definition {
	encounters := []string{
		"recover-zydron", "travel", "citadel", "campus", "steps", "steps-mid", "steps-top", "summon", "boss", "finished",
		"presentation_triggers", "music/intro", "music/campus", "music/ascent", "music/boss", "music/stop",
		"presentation/md_vn07_010_10", "presentation/md_vn07_010_30", "presentation/md_vn07_010_40",
		"presentation/md_vn07_020_10", "presentation/md_vn07_020_20", "presentation/md_vn07_020_50", "presentation/md_vn07_020_60",
		"presentation/md_vn07_020_70", "presentation/md_vn07_020_80", "presentation/md_vn07_020_100", "presentation/md_vn07_020_120",
	}
	for _, cohort := range []string{"travel", "citadel", "campus", "steps", "steps-mid", "steps-top", "summon", "boss"} {
		encounters = append(encounters, "resume/"+cohort, "restart/"+cohort)
	}
	encounters = append(encounters, "resume/campus-gate-recovery")
	return AuthoredStrikeDefinition(Definition{
		Activity: "eye-of-a-gate-lord", Source: AuthoredStrikeScript(MustLoadScript("eye_gate_lord.js", eyeGateLordSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"scan-node", "find-steps", "ascend-steps", "summon", "kill-gate-lord"}},
			{Type: "encounter.activate", Names: encounters},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"eye-of-a-gate-lord"}},
			{Type: "strike.quest.credit", Names: []string{"eye-of-a-gate-lord.complete"}},
			{Type: "activity.results", Names: []string{"eye-of-a-gate-lord"}},
		},
	})
}
