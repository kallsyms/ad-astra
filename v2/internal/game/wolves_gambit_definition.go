package game

import (
	_ "embed"
	"fmt"
)

//go:embed scripts/wolves_gambit.js
var wolvesGambitSource string

// WolvesOracleWindowDurationMillis is a per-appearance reconstruction from the
// guide's approximate20-second limit. It is not an extracted retail constant;
// the complete six-Oracle sequence has no invented aggregate deadline.
const WolvesOracleWindowDurationMillis = 20_000

func WolvesGambitDefinition() Definition {
	return AuthoredStrikeDefinition(Definition{
		Activity: "wolves-gambit",
		Source:   AuthoredStrikeScript(fmt.Sprintf("var WolvesOracleWindowDurationMillis = %d;\n", WolvesOracleWindowDurationMillis) + MustLoadScript("wolves_gambit.js", wolvesGambitSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"current"}},
			{Type: "encounter.activate", Names: []string{
				"presentation/landing_dialog", "presentation/warp_ruins_enter_dialog", "presentation/raid_bridge_enter_dialog",
				"presentation/fallen_kill_dialog", "presentation/mission_done_dialog", "presentation/oracle_1_dialog",
				"presentation/oracle_2_dialog", "presentation/oracle_3_dialog", "presentation/oracle_last_dialog",
				"music/intro", "music/intro-stop", "music/vault", "music/finale", "music/vault-stop",
				"current", "oracle-reset", "oracle-advance", "finale-restore", "spear-restore",
			}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"wolves-gambit"}},
			{Type: "strike.quest.credit", Names: []string{"wolves-gambit.complete"}},
			{Type: "activity.results", Names: []string{"wolves-gambit"}},
		},
	})
}
