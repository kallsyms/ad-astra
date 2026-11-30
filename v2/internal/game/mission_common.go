package game

import (
	_ "embed"
	"strings"
)

//go:embed scripts/mission_common.js
var missionCommonSource string

// Register personal statistics separately from each mission's combat failure
// policy. Ambient services can observe a death without owning mission effects.
func missionCommonScript(source string) string {
	return missionCommonScriptWithDeathGuard(source, "null")
}

func missionCommonScriptWithDeathGuard(source, guard string) string {
	source = strings.TrimSuffix(strings.TrimSpace(source), ";")
	return MustLoadScript("mission_common.js", missionCommonSource) + `
(function(ctx) {
    MissionCommon.bindDeathStatistics(ctx, ` + guard + `);
    MissionCommon.bindStartupPresentation(ctx);
` + source + `
(ctx);
})`
}
