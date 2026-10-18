package game

import _ "embed"

//go:embed scripts/eye_gate_lord.js
var eyeGateLordSource string

// EyeGateLordDefinition keeps the public conflux, six authored gates, current
// pillar occupancy and fixed Zydron terminal as distinct earned boundaries.
func EyeGateLordDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "eye-of-a-gate-lord", Source: AuthoredStrikeScript(eyeGateLordSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"scan-node", "find-steps", "ascend-steps", "summon", "kill-gate-lord"}},
			{Type: "encounter.activate", Names: []string{"presentation/md_vn07_010_40", "presentation/md_vn07_020_80", "travel", "citadel", "campus", "steps", "steps-mid", "steps-top", "summon", "boss", "finished"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"eye-of-a-gate-lord"}},
			{Type: "strike.quest.credit", Names: []string{"eye-of-a-gate-lord.complete"}},
			{Type: "activity.results", Names: []string{"eye-of-a-gate-lord"}},
		},
	})
}
