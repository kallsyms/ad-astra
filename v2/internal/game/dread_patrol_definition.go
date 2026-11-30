package game

import (
	_ "embed"
	"fmt"
)

//go:embed scripts/dread_patrol.js
var dreadPatrolSource string

// Blue charge and decay are calibrated from the retail HUD observations in
// captures/ps3/analysis/20261015-dread-patrol-race-policy-review. HUD smoothing
// and integer rounding do not establish exact retail server values. Scout
// duration and gold charge remain preservation defaults, separate from the
// installed controller identities.
const (
	DreadPatrolScoutDurationMillis = 10_000
	DreadPatrolRaceTarget          = 100
	DreadPatrolRaceNormalCharge    = 30
	DreadPatrolRaceGoldCharge      = 25
	DreadPatrolRaceDecayPerSecond  = 2.25
)

func DreadPatrolDefinition() Definition {
	policy := fmt.Sprintf("var DreadPatrolPolicy = {scoutDuration:%d, raceTarget:%d, normalCharge:%d, goldCharge:%d, decayPerSecond:%g};\n",
		DreadPatrolScoutDurationMillis, DreadPatrolRaceTarget, DreadPatrolRaceNormalCharge, DreadPatrolRaceGoldCharge, DreadPatrolRaceDecayPerSecond)
	return AuthoredStrikeDefinition(Definition{
		Activity: "dread-patrol", Source: AuthoredStrikeScript(policy + MustLoadScript("dread_patrol.js", dreadPatrolSource)),
		Commands: []CommandCapability{
			{Type: "objective.activate", Names: []string{"current"}},
			{Type: "encounter.activate", Names: []string{"current", "retry", "committed-retry", "presentation/beacon-0", "presentation/beacon-1",
				"presentation/beacon-2", "presentation/scout-complete", "presentation/race-complete", "presentation/hunt-complete",
				"presentation/arrival", "scout-survey", "music/stop", "music/intro", "music/race", "music/hunt"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "activity.complete", Names: []string{"dread-patrol"}},
			{Type: "activity.results", Names: []string{"dread-patrol"}},
		},
	})
}
