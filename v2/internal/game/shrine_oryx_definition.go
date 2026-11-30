package game

import _ "embed"

//go:embed scripts/shrine_oryx.js
var shrineOryxSource string

// ShrineOryxDefinition reconstructs the Baron, Shrine approach, Ghost and Sardok
// sequence. Completion requires the qualified bare-object death incident and
// newer removal of the same current core; allocation removal alone is diagnostic.
func ShrineOryxDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "shrine-oryx", Source: AuthoredStrikeScript(MustLoadScript("shrine_oryx.js", shrineOryxSource)),
		Commands: []CommandCapability{
			{Type: "encounter.activate", Names: []string{"recover-actor/frigoris", "recover-actor/sardok"}},
			{Type: "objective.activate", Names: []string{"hellmouth", "baron", "wisdom", "shrine", "hive", "ghost", "sardok", "core"}},
			{Type: "encounter.activate", Names: []string{"baron", "baron-retired", "wisdom", "shrine-approach", "chamber", "ghost", "sardok", "reinforcements-1", "reinforcements-2", "core"}},
			{Type: "encounter.activate", Names: []string{"presentation/baron", "presentation/shrine", "presentation/ghost", "presentation/deploy", "presentation/core", "presentation/finished"}},
			{Type: "encounter.activate", Names: []string{
				"restore-baron", "restore-baron-retired", "restore-wisdom", "restore-shrine-approach", "restore-chamber",
				"restore-ghost", "restore-sardok", "restore-core", "restore-gate-entry", "restore-gate-ledge",
				"restore-gate-temple", "restore-gate-hall", "restore-wisdom-fallen", "restore-wisdom-neck", "restore-wisdom-reactor",
				"restore-reactor-entry", "restore-reactor-storage", "restore-reactor-foyer", "gate-entry", "gate-ledge",
				"gate-temple", "gate-hall", "wisdom-fallen", "wisdom-neck", "wisdom-reactor",
				"reactor-entry", "reactor-storage", "reactor-foyer", "music/intro", "music/intro-stop",
				"music/2", "music/4", "music/stop", "checkpoint-reset", "cleanup",
				"routes-gatehouse", "routes-wisdom", "routes-shrine", "routes-hellmouth", "routes-route-1",
				"routes-route-3", "routes-route-5", "routes-route-6", "routes-route-7", "routes-route-8",
				"routes-route-10", "routes-route-11", "routes-route-14", "presentation/landing", "presentation/fallen-near",
				"presentation/baron-near", "presentation/tunnels", "presentation/wisdom-fallen",
			}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"shrine-oryx"}},
			{Type: "activity.results", Names: []string{"shrine-oryx"}},
		},
	})
}
