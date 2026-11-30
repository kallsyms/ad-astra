package game

import _ "embed"

//go:embed scripts/summoning_pits.js
var summoningPitsSource string

func SummoningPitsDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{Activity: "summoning-pits", Source: AuthoredStrikeScript(MustLoadScript("summoning_pits.js", summoningPitsSource)), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"reach-gate", "deploy-ghost", "defend-gate", "reach-phogoth", "reach-pits", "phogoth"}},
		{Type: "encounter.activate", Names: []string{"presentation/landing", "presentation/arrival", "presentation/gate", "presentation/closer", "presentation/deploy", "presentation/wave-2", "presentation/wave-3", "presentation/gate-open", "presentation/chained", "presentation/complete", "pits_music_gate", "pits_music_boss", "pits_music_gate_stop", "pits_music_boss_stop", "gate-approach", "gate-wave-1", "gate-wave-2", "gate-wave-3", "gate-restore-1", "gate-restore-2", "gate-restore-3", "gate-open", "phogoth-chained", "phogoth-release", "phogoth-reinforcements-1", "phogoth-reinforcements-2", "phogoth-reinforcements-3", "phogoth-reinforcements-4", "phogoth-anti-camp", "phogoth-anti-camp-2", "phogoth-anti-camp-upper", "phogoth-anti-camp-retire", "phogoth-cleanup"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "activity.complete", Names: []string{"summoning-pits"}},
		{Type: "activity.results", Names: []string{"summoning-pits"}},
	}})
}
