package game

import (
	_ "embed"
	"fmt"
)

//go:embed scripts/wolves_gambit.js
var wolvesGambitSource string

// WolvesOracleWindowDurationMillis is a finite guide reconstruction. The guide
// describes a time limit and retry, but does not establish the retail duration.
const WolvesOracleWindowDurationMillis = 60_000

func WolvesGambitDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "wolves-gambit",
		Source:   AuthoredStrikeScript(fmt.Sprintf("var WolvesOracleWindowDurationMillis = %d;\n", WolvesOracleWindowDurationMillis) + wolvesGambitSource),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"current"}},
			{Type: "encounter.activate", Names: []string{"presentation/landing_dialog", "presentation/warp_ruins_enter_dialog", "presentation/raid_bridge_enter_dialog", "presentation/fallen_kill_dialog", "presentation/mission_done_dialog", "current", "oracle-reset"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"wolves-gambit"}},
			{Type: "strike.quest.credit", Names: []string{"wolves-gambit.complete"}},
			{Type: "activity.results", Names: []string{"wolves-gambit"}},
		},
	})
}
