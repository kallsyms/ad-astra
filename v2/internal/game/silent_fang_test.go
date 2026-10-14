package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func silentFangTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.SilentFangDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "divide"})
	return run, send
}

func silentFangExterior(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := silentFangTrial(t)
	send("strike.scene.ready", map[string]any{"id": "breach"})
	send("strike.trigger", map[string]any{"name": "breach"})
	send("strike.scene.ready", map[string]any{"id": "highway"})
	send("strike.trigger", map[string]any{"name": "highway"})
	if run.Snapshot().State["phase"] != "captain" {
		t.Fatal("distinct source-scoped entry triggers did not reach the captain")
	}
	return run, send
}

func silentFangCaptain(send func(string, map[string]any)) {
	for _, name := range []string{"captain_squad", "dreg_squads[0]", "dreg_squads[1]"} {
		chamberNightQuota(send, name, 1, 1, []int{1})
	}
}

func silentFangWave(send func(string, map[string]any), wave int) {
	var names []string
	var counts [][]int
	switch wave {
	case 1:
		names = []string{"enc_fa_drop_a._squad[0]", "enc_fa_drop_a._squad[1]", "enc_fa_drop_a._squad[2]", "enc_fa_drop_a._squad[3]"}
		counts = [][]int{{1}, {1}, {1}, {1, 1}}
	case 2:
		names = []string{"enc_fa_drop_b._squad[0]", "enc_fa_drop_b._squad[1]", "enc_fa_drop_b._squad[2]"}
		counts = [][]int{{1, 1}, {1}, {1}}
	case 3:
		names = []string{"enc_fa_drop_c._squad[0]", "enc_fa_drop_c._squad[1]", "enc_fa_drop_c._squad[2]"}
		counts = [][]int{{1, 1}, {1}, {1}}
	}
	for i, name := range names {
		chamberNightQuota(send, name, 1, 1, counts[i])
	}
}

func TestSilentFangEntryRequiresDistinctCurrentSceneTriggers(t *testing.T) {
	run, send := silentFangTrial(t)
	send("strike.trigger", map[string]any{"name": "breach"})
	send("strike.scene.ready", map[string]any{"id": "highway"})
	send("strike.trigger", map[string]any{"name": "highway"})
	if run.Snapshot().State["highwayReached"] == true || run.Snapshot().State["breachReached"] == true {
		t.Fatal("future or wrong-scene trigger bypassed the Breach")
	}
	send("strike.scene.ready", map[string]any{"id": "breach"})
	send("strike.trigger", map[string]any{"name": "breach", "observationEpoch": -1})
	if run.Snapshot().State["breachReached"] == true {
		t.Fatal("stale trigger earned the Breach")
	}
	send("strike.trigger", map[string]any{"name": "breach"})
	send("strike.trigger", map[string]any{"name": "highway"})
	if run.Snapshot().State["highwayReached"] == true {
		t.Fatal("Breach trigger namespace borrowed the exterior boundary")
	}
	send("strike.scene.ready", map[string]any{"id": "highway"})
	send("strike.trigger", map[string]any{"name": "highway"})
	if run.Snapshot().State["phase"] != "captain" {
		t.Fatal("ordinary distinct entry did not activate the captain")
	}
}

func TestSilentFangCaptainAndAllThreeWavesBeforeCompletion(t *testing.T) {
	run, send := silentFangExterior(t)
	// Named props, pilots, future cohorts and personal kills cannot stand in
	// for a required current squad's consumed quota.
	for _, name := range []string{"sq_skiffs", "enc_fa_drop_b._squad[3]", "enc_fa_drop_c._squad[2]"} {
		chamberNightQuota(send, name, 1, 1, []int{1})
	}
	if run.Snapshot().State["completed"] == true {
		t.Fatal("unrelated source registrations completed a wave")
	}
	silentFangCaptain(send)
	for wave := 1; wave <= 3; wave++ {
		if run.Snapshot().State["completed"] == true {
			t.Fatal("captain or earlier wave ended the mission", wave)
		}
		silentFangWave(send, wave)
	}
	state := run.Snapshot().State
	if state["completed"] != true || state["wavesCleared"] != float64(3) || state["phase"] != "mission_complete" {
		t.Fatal("the final distinct cohort did not complete the mission", state)
	}
	if state["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("quota feedback synthesized personal kills")
	}
	complete, credit := 0, 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.complete" {
			complete++
		}
		if command.Type == "strike.quest.credit" {
			credit++
		}
	}
	silentFangWave(send, 3)
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	results := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.results" {
			results++
		}
	}
	if complete != 1 || credit != 1 || results != 1 {
		t.Fatal("completed mission repeated completion/credit/Results", complete, credit, results)
	}
}

func TestSilentFangStaleSparseQuotaCannotSkipFreshWave(t *testing.T) {
	run, send := silentFangExterior(t)
	send("strike.squad", map[string]any{"name": "captain_squad", "generation": 2, "authorityGeneration": 1,
		"sequence": 10, "quota": []int{1}, "consumedByTemplate": []int{1}})
	for _, name := range []string{"dreg_squads[0]", "dreg_squads[1]"} {
		chamberNightQuota(send, name, 1, 1, []int{1})
	}
	if run.Snapshot().State["captainCleared"] == true {
		t.Fatal("wrong generation cleared the captain")
	}
	chamberNightQuota(send, "captain_squad", 1, 11, []int{1})
	if run.Snapshot().State["phase"] != "wave-1" {
		t.Fatal("current captain feedback was refused")
	}
	send("strike.squad", map[string]any{"name": "enc_fa_drop_a._squad[0]", "generation": 1,
		"authorityGeneration": 1, "sequence": 1, "quota": []int{1}, "consumedByTemplate": []int{1}, "observationEpoch": -1})
	for _, name := range []string{"enc_fa_drop_a._squad[1]", "enc_fa_drop_a._squad[2]"} {
		chamberNightQuota(send, name, 1, 1, []int{1})
	}
	chamberNightQuota(send, "enc_fa_drop_a._squad[3]", 1, 1, []int{1, 1})
	if run.Snapshot().State["wavesCleared"] != float64(0) {
		t.Fatal("stale observation filled a required fresh category")
	}
	chamberNightQuota(send, "enc_fa_drop_a._squad[0]", 1, 2, []int{1})
	if run.Snapshot().State["wavesCleared"] != float64(1) {
		t.Fatal("fresh terminal failed to close the wave")
	}
}

func TestSilentFangResumePreservesEarnedBoundaryAndRemainingWave(t *testing.T) {
	run, send := silentFangExterior(t)
	silentFangCaptain(send)
	silentFangWave(send, 1)
	chamberNightQuota(send, "enc_fa_drop_b._squad[0]", 1, 1, []int{1, 1})
	send("strike.observation.restarted", nil)
	chamberNightQuota(send, "enc_fa_drop_b._squad[1]", 1, 2, []int{1})
	send("strike.scene.ready", map[string]any{"id": "highway"})
	state := run.Snapshot().State
	if state["phase"] != "wave-2" || state["wavesCleared"] != float64(1) || state["captainCleared"] != true ||
		state["clearedGroups"].(map[string]any)["enc_fa_drop_b._squad[0]"] != true {
		t.Fatal("ordinary Resume lost earned progress or borrowed a preadmission report")
	}
	chamberNightQuota(send, "enc_fa_drop_b._squad[1]", 2, 1, []int{1})
	chamberNightQuota(send, "enc_fa_drop_b._squad[2]", 2, 1, []int{1})
	if run.Snapshot().State["phase"] != "wave-3" || run.Snapshot().State["completed"] == true {
		t.Fatal("remaining current categories did not earn only the next wave")
	}
}
