package game_test

import (
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"testing"
)

func rulingHouseTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.RulingHouseDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "grottos"})
	return run, send
}

func rulingHouseReachBarons(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := rulingHouseTrial(t)
	send("strike.trigger", map[string]any{"name": "grottos"})
	chamberNightQuota(send, "servitor-a", 1, 1, []int{1})
	send("strike.scene.ready", map[string]any{"id": "refinery"})
	chamberNightQuota(send, "servitor-b", 1, 1, []int{1})
	send("strike.scene.ready", map[string]any{"id": "rocketyard"})
	send("strike.scene.ready", map[string]any{"id": "kings-watch"})
	send("strike.trigger", map[string]any{"name": "barons"})
	if run.Snapshot().State["phase"] != "barons" {
		t.Fatal("ordered source-scoped prerequisites failed", run.Snapshot().State)
	}
	return run, send
}

func TestRulingHouseBothServitorsAndDistinctSceneAdmissions(t *testing.T) {
	run, send := rulingHouseTrial(t)
	chamberNightQuota(send, "servitor-a", 1, 1, []int{1})
	send("strike.trigger", map[string]any{"name": "grottos", "observationEpoch": -1})
	send("strike.scene.ready", map[string]any{"id": "refinery"})
	chamberNightQuota(send, "servitor-b", 1, 1, []int{1})
	send("strike.scene.ready", map[string]any{"id": "kings-watch"})
	send("strike.trigger", map[string]any{"name": "barons"})
	state := run.Snapshot().State
	if state["grottosReached"] == true || state["refineryReached"] == true || state["baronsReached"] == true {
		t.Fatal("future/absent trigger borrowed encounter credit", state)
	}
	send("strike.scene.ready", map[string]any{"id": "grottos"})
	send("strike.trigger", map[string]any{"name": "grottos"})
	chamberNightQuota(send, "servitor-b", 1, 2, []int{1})
	if run.Snapshot().State["servitorACleared"] == true {
		t.Fatal("other Servitor identity cleared first")
	}
	chamberNightQuota(send, "servitor-a", 1, 2, []int{1})
	chamberNightQuota(send, "servitor-b", 1, 3, []int{1})
	if run.Snapshot().State["servitorBCleared"] == true {
		t.Fatal("Grottos borrowed Refinery quota")
	}
	send("strike.scene.ready", map[string]any{"id": "refinery"})
	send("strike.squad", map[string]any{"name": "servitor-b", "generation": 2, "authorityGeneration": 1, "sequence": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
	if run.Snapshot().State["servitorBCleared"] == true {
		t.Fatal("stale native generation cleared second Servitor")
	}
	chamberNightQuota(send, "servitor-b", 1, 5, []int{1})
	send("strike.trigger", map[string]any{"name": "barons"})
	if run.Snapshot().State["baronsReached"] == true {
		t.Fatal("Refinery borrowed Kings Watch trigger")
	}
	send("strike.scene.ready", map[string]any{"id": "kings-watch"})
	send("strike.trigger", map[string]any{"name": "barons"})
	if run.Snapshot().State["phase"] != "barons" {
		t.Fatal("fresh distinct approach failed")
	}
}

func TestRulingHouseAllThreeCurrentCaptainQuotasAndOnceOnlyCompletion(t *testing.T) {
	run, send := rulingHouseReachBarons(t)
	for _, name := range []string{"sq_fallen_servitor", "sq_fallen_2levels_upper01"} {
		chamberNightQuota(send, name, 1, 1, []int{1})
	}
	send("combat.report", map[string]any{"kind": "kill", "weapon": "primary", "precision": false})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("personal/optional kill finished final encounter")
	}
	chamberNightQuota(send, "sq_boss_devils", 1, 1, []int{1})
	chamberNightQuota(send, "sq_boss_devils", 1, 1, []int{1})
	chamberNightQuota(send, "sq_boss_wolves", 1, 1, []int{1})
	send("strike.squad", map[string]any{"name": "sq_boss_kings", "generation": 1, "authorityGeneration": 1, "sequence": 1, "quota": []int{1}, "consumedByTemplate": []int{0}})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("two captains plus live third completed")
	}
	chamberNightQuota(send, "sq_boss_kings", 1, 2, []int{1})
	if run.Snapshot().State["completed"] != true {
		t.Fatal("three current source groups did not complete")
	}
	chamberNightQuota(send, "sq_boss_kings", 1, 3, []int{1})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, c := range run.Snapshot().Pending {
		counts[c.Type]++
	}
	if counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("terminal repeated durable effects", counts)
	}
}

func TestRulingHouseResumeRetainsOnlyEarnedProgress(t *testing.T) {
	run, send := rulingHouseReachBarons(t)
	chamberNightQuota(send, "sq_boss_devils", 1, 1, []int{1})
	send("strike.observation.restarted", nil)
	chamberNightQuota(send, "sq_boss_wolves", 1, 2, []int{1})
	send("strike.scene.ready", map[string]any{"id": "rocketyard"})
	if run.Snapshot().State["phase"] != "barons" || run.Snapshot().State["completed"] == true {
		t.Fatal("reentry lost phase or credited preadmission cohort")
	}
	send("strike.scene.ready", map[string]any{"id": "kings-watch"})
	send("strike.squad", map[string]any{"name": "sq_boss_wolves", "generation": 1, "authorityGeneration": 1, "sequence": 3, "quota": []int{1}, "consumedByTemplate": []int{1}, "observationEpoch": 0})
	if run.Snapshot().State["clearedGroups"].(map[string]any)["sq_boss_wolves"] == true {
		t.Fatal("old observation survived resume")
	}
	chamberNightQuota(send, "sq_boss_wolves", 2, 1, []int{1})
	chamberNightQuota(send, "sq_boss_kings", 2, 1, []int{1})
	if run.Snapshot().State["completed"] != true || run.Snapshot().State["clearedGroups"].(map[string]any)["sq_boss_devils"] != true {
		t.Fatal("earned captain clear lost on reentry")
	}
}

func TestRulingHouseInterruptedRetryRetainsClearedServitor(t *testing.T) {
	run, send := rulingHouseTrial(t)
	send("strike.trigger", map[string]any{"name": "grottos"})
	chamberNightQuota(send, "servitor-a", 1, 1, []int{1})
	send("strike.scene.ready", map[string]any{"id": "refinery"})
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	chamberNightQuota(send, "servitor-b", 1, 1, []int{1})
	state := run.Snapshot().State
	send("strike.checkpoint.retry", map[string]any{"scene": "refinery", "epoch": state["sceneEpoch"].(float64) + 1})
	if run.Snapshot().State["servitorACleared"] != true || run.Snapshot().State["servitorBCleared"] == true || run.Snapshot().State["phase"] != "servitor-b" {
		t.Fatal("retry erased earned first or manufactured second")
	}
	chamberNightQuota(send, "servitor-b", 2, 1, []int{1})
	if run.Snapshot().State["phase"] != "reach-kings-watch" {
		t.Fatal("fresh resumed Servitor failed")
	}
}
