package game

import _ "embed"

//go:embed scripts/blighted_chalice.js
var blightedChaliceSource string

func BlightedChaliceDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{Activity: "blighted-chalice", Source: AuthoredStrikeScript(blightedChaliceSource), Commands: []CommandCapability{
		{Type: "objective.activate", Names: []string{"chalice-exit", "chalice-hive", "chalice-husk", "chalice-hunt", "chalice-shrine", "chalice-blight", "chalice-acolytes", "chalice-malok"}},
		{Type: "encounter.activate", Names: []string{"presentation/runes", "presentation/shrine", "presentation/complete", "chalice-introduction", "chalice-introduction-retreat", "chalice-hive-1", "chalice-hive-2", "chalice-hive-3", "chalice-husk-1", "chalice-husk-2", "chalice-husk-3", "chalice-unlock-1", "chalice-unlock-2", "chalice-unlock-3", "chalice-pits-open", "chalice-wormway", "chalice-wisdom", "chalice-shrine-approach", "chalice-shrine-clear", "chalice-acolytes", "chalice-malok", "chalice-malok-phase-1", "chalice-malok-phase-2", "chalice-blights-refresh", "chalice-blight-left-clear", "chalice-blight-center-clear", "chalice-blight-right-clear", "chalice-blight-door-clear", "chalice-blight-reactor-clear", "chalice-blight-reactor-tunnel-clear", "chalice-blight-outer-tunnel-clear", "chalice-finished"}},
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "strike.quest.credit", Names: []string{"chalice.complete"}},
		{Type: "activity.complete", Names: []string{"blighted-chalice"}},
		{Type: "activity.results", Names: []string{"blighted-chalice"}},
	}})
}
