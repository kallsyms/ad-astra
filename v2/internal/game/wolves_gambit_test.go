package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var wolvesOpeningQuotas = map[string][]int{
	"sq_intro_cap": {1}, "sq_intro_cap_a": {1}, "enc_intro_wave._squad[0]": {1, 1},
	"enc_intro_wave._squad[1]": {1}, "enc_intro_wave._squad[2]": {1}, "enc_intro_wave._squad[3]": {1},
	"enc_intro_wave._squad[4]": {1}, "enc_intro_wave._squad[5]": {1},
	"enc_intro_snipe._squad[0]": {1}, "enc_intro_snipe._squad[1]": {1},
}

func wolvesClear(send func(string, map[string]any), name string, quota []int, changes map[string]any) {
	data := map[string]any{"name": name, "sequence": 1, "authorityGeneration": 1, "generation": 1,
		"quota": quota, "consumedByTemplate": quota, "atUnixMilli": 1_000_000}
	for key, value := range changes {
		data[key] = value
	}
	send("strike.squad", data)
}

func wolvesOracleTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.WolvesGambitDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "ruins"})
	send("strike.trigger", map[string]any{"name": "ruins-arrival"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "vault-arrival"})
	send("strike.trigger", map[string]any{"name": "oracle-arrival"})
	for name, quota := range wolvesOpeningQuotas {
		wolvesClear(send, name, quota, nil)
	}
	if run.Snapshot().State["phase"] != "oracles" {
		t.Fatal("finite opening failed", run.Snapshot().State)
	}
	return run, send
}

func wolvesObject(send func(string, map[string]any), name string, sequence int, changes map[string]any) {
	data := map[string]any{"name": name, "sequence": sequence, "authorityGeneration": 1, "generation": 1,
		"hasLiveEntity": false, "boundDead": true, "atUnixMilli": 1_000_100}
	for key, value := range changes {
		data[key] = value
	}
	send("strike.object", data)
}

var wolvesOracleNames = []string{"oracle-do", "oracle-ti", "oracle-fa", "oracle-re", "oracle-mi", "oracle-so"}

func TestWolvesGambitApproachesAndQuotasCannotBankFutureProgress(t *testing.T) {
	run, send := authoredMissionTrial(t, game.WolvesGambitDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "vault-arrival"})
	send("strike.trigger", map[string]any{"name": "oracle-arrival"})
	for name, quota := range wolvesOpeningQuotas {
		wolvesClear(send, name, quota, nil)
	}
	if run.Snapshot().State["openingCleared"] == true || run.Snapshot().State["vaultReached"] == true {
		t.Fatal("future arrival or quotas banked")
	}
	send("strike.scene.ready", map[string]any{"id": "ruins"})
	send("strike.trigger", map[string]any{"name": "ruins-arrival", "epoch": -1})
	if run.Snapshot().State["ruinsReached"] == true {
		t.Fatal("stale approach earned")
	}
	send("strike.trigger", map[string]any{"name": "ruins-arrival"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "vault-arrival"})
	if run.Snapshot().State["phase"] != "opening-approach" {
		t.Fatal("upper entry did not arm the lower approach")
	}
	send("strike.trigger", map[string]any{"name": "oracle-arrival"})
	for name, quota := range wolvesOpeningQuotas {
		if name != "sq_intro_cap" {
			wolvesClear(send, name, quota, nil)
		}
	}
	wolvesClear(send, "sq_intro_cap", []int{1}, map[string]any{"consumedByTemplate": []int{0}})
	if run.Snapshot().State["openingCleared"] == true {
		t.Fatal("unfinished captain quota")
	}
	wolvesClear(send, "sq_intro_cap", []int{1}, map[string]any{"sequence": 2})
	if state := run.Snapshot().State; state["phase"] != "oracles" || state["oracleWindowDeadline"] != float64(1_000_000+game.WolvesOracleWindowDurationMillis) || state["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("actual quota failed or fabricated personal kills")
	}
}

func TestWolvesGambitSixCurrentBoundDeathsPermitOneShotWithoutMissingRemovalCredit(t *testing.T) {
	run, send := wolvesOracleTrial(t)
	for _, name := range wolvesOracleNames[:5] {
		wolvesObject(send, name, 1, nil)
	}
	for _, bad := range []map[string]any{
		{"boundDead": false}, {"boundDead": true, "hasLiveEntity": true}, {"generation": 0},
		{"authorityGeneration": 0}, {"epoch": -1}, {"observationEpoch": -1}, {"name": "hop-on"},
		{"atUnixMilli": 999_999},
	} {
		wolvesObject(send, "oracle-so", 2, bad)
		if run.Snapshot().State["oraclesCleared"] == true {
			t.Fatal("missing/removed/foreign Oracle counted", bad)
		}
	}
	wolvesObject(send, "oracle-so", 3, nil)
	if state := run.Snapshot().State; state["phase"] != "finale" || state["oraclesCleared"] != true || state["completed"] == true {
		t.Fatal("six first-observed current bound-dead objects did not release finale")
	}
}

func TestWolvesGambitOracleDeadlineRetriesPartialWindowAndRejectsOldReceipt(t *testing.T) {
	run, send := wolvesOracleTrial(t)
	wolvesObject(send, "oracle-do", 1, nil)
	before := run.Snapshot().State
	deadline := before["oracleWindowDeadline"].(float64)
	if deadline-1_000_100 != game.WolvesOracleWindowDurationMillis {
		t.Fatal("shared window duration mismatch")
	}
	send("strike.oracle.window.elapsed", map[string]any{"deadline": deadline, "revision": before["oracleWindowRevision"], "atUnixMilli": deadline - 1})
	if run.Snapshot().State["phase"] != "oracles" {
		t.Fatal("early deadline expired")
	}
	send("strike.oracle.window.elapsed", map[string]any{"deadline": deadline, "revision": before["oracleWindowRevision"], "atUnixMilli": deadline})
	if state := run.Snapshot().State; state["phase"] != "oracle-approach" || len(state["oracleDead"].(map[string]any)) != 0 || state["openingCleared"] != true {
		t.Fatal("timeout lost earned checkpoint or kept partial Oracle")
	}
	send("strike.trigger", map[string]any{"name": "oracle-arrival", "atUnixMilli": 2_000_000})
	send("strike.oracle.window.elapsed", map[string]any{"deadline": deadline, "revision": before["oracleWindowRevision"], "atUnixMilli": 2_000_001})
	if run.Snapshot().State["phase"] != "oracles" {
		t.Fatal("old round deadline affected retry")
	}
	for _, name := range wolvesOracleNames {
		wolvesObject(send, name, 1, map[string]any{"authorityGeneration": 2, "generation": 2, "atUnixMilli": 2_000_100})
	}
	if run.Snapshot().State["phase"] != "finale" {
		t.Fatal("fresh retry deadlocked")
	}
}

func TestWolvesGambitObservationRetainsEarnedOraclesAndDeathDiscardsAttempt(t *testing.T) {
	for _, kind := range []string{"strike.observation.restarted", "combat.report"} {
		t.Run(kind, func(t *testing.T) {
			run, send := wolvesOracleTrial(t)
			wolvesObject(send, "oracle-do", 1, nil)
			old := run.Snapshot().State
			if kind == "combat.report" {
				send(kind, map[string]any{"kind": "death", "solo": true})
				send("strike.checkpoint.retry", map[string]any{"epoch": old["sceneEpoch"].(float64) + 1})
			} else {
				send(kind, nil)
				send("strike.scene.ready", map[string]any{"id": "vault"})
			}
			state := run.Snapshot().State
			if kind == "strike.observation.restarted" {
				if state["phase"] != "oracles" || state["oracleWindowDeadline"] != old["oracleWindowDeadline"] ||
					state["oracleDead"].(map[string]any)["oracle-do"] != true || len(state["oracleDead"].(map[string]any)) != 1 {
					t.Fatal("observer lost earned single-object proof or changed its deadline", state)
				}
			} else if state["phase"] != "oracle-approach" || state["openingCleared"] != true || len(state["oracleDead"].(map[string]any)) != 0 {
				t.Fatal("committed retry borrowed partial Oracles or replayed earned opening")
			}
			send("strike.trigger", map[string]any{"name": "oracle-arrival", "atUnixMilli": 2_000_000})
			wolvesObject(send, "oracle-so", 2, map[string]any{"epoch": old["sceneEpoch"], "observationEpoch": old["observationEpoch"], "atUnixMilli": 2_000_100})
			if run.Snapshot().State["oraclesCleared"] == true {
				t.Fatal("prior observer completed retry")
			}
		})
	}
}

func TestWolvesGambitFinalCohortUniqueSpearAndQuotaCompleteExactlyOnce(t *testing.T) {
	run, send := wolvesOracleTrial(t)
	send("strike.actor.cohort.dead", map[string]any{"id": "captains", "trusted": true})
	for _, name := range wolvesOracleNames {
		wolvesObject(send, name, 1, nil)
	}
	if run.Snapshot().State["captainsCleared"] == true {
		t.Fatal("future cohort banked")
	}
	for _, name := range []string{"sq_cap_add_1_a", "sq_cap_add_1_b", "sq_cap_add_2_a", "sq_cap_add_2_b", "sq_cap_add_3_a", "sq_cap_add_3_b"} {
		wolvesClear(send, name, []int{1, 1}, nil)
	}
	for _, name := range []string{"sq_cap_add_1_rush", "sq_cap_add_2_rush", "sq_cap_add_3_rush"} {
		wolvesClear(send, name, []int{1}, nil)
	}
	fistCrotaActor(send, "captain-spear", 1, 0, true, nil)
	send("strike.actor.cohort.dead", map[string]any{"id": "captains", "trusted": false})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("cleanup or untrusted tuple completed")
	}
	fistCrotaActor(send, "captain-spear", 2, 15, false, nil)
	fistCrotaKill(send, "captain-spear", 2)
	fistCrotaActor(send, "captain-spear", 3, 0, true, nil)
	if run.Snapshot().State["completed"] == true {
		t.Fatal("unique spear substituted for repeated pair")
	}
	send("strike.actor.cohort.dead", map[string]any{"id": "captains", "trusted": true})
	send("strike.actor.cohort.dead", map[string]any{"id": "captains", "trusted": true})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	complete, results, credit := 0, 0, 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.complete" {
			complete++
		}
		if command.Type == "activity.results" {
			results++
		}
		if command.Type == "strike.quest.credit" && command.Objective == "wolves-gambit.complete" {
			credit++
		}
	}
	if complete != 1 || results != 1 || credit != 1 || run.Snapshot().State["phase"] != "postgame" {
		t.Fatal("finale omitted or duplicated completion/quest/results")
	}
}

func TestWolvesGambitHUDPublishesOnlyNewQualifiedOracleProgress(t *testing.T) {
	run, send := wolvesOracleTrial(t)
	drain := func() {
		t.Helper()
		if err := run.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	drain()
	wolvesObject(send, "oracle-do", 1, map[string]any{"boundDead": false, "hasLiveEntity": true})
	if len(run.Snapshot().Pending) != 0 {
		t.Fatal("ordinary live sample republished the heading")
	}
	wolvesObject(send, "oracle-do", 2, nil)
	state := run.Snapshot()
	if len(state.Pending) != 4 || state.Pending[1].Objective != "oracle-advance" || state.Pending[2].Type != "objective.activate" {
		t.Fatal("first genuine terminal did not publish Oracle progress", state.Pending)
	}
	drain()
	wolvesObject(send, "oracle-do", 2, nil)
	wolvesObject(send, "oracle-ti", 1, map[string]any{"generation": 0})
	if len(run.Snapshot().Pending) != 0 {
		t.Fatal("duplicate or stale terminal repeated the heading")
	}
	before := run.Snapshot().State
	deadline := before["oracleWindowDeadline"].(float64)
	send("strike.oracle.window.elapsed", map[string]any{"deadline": deadline,
		"revision": before["oracleWindowRevision"], "atUnixMilli": deadline})
	if run.Snapshot().State["phase"] != "oracle-approach" {
		t.Fatal("expired round did not reset to oracle-approach")
	}
	drain()
	send("strike.trigger", map[string]any{"name": "oracle-arrival", "atUnixMilli": 2_000_000})
	drain()
	wolvesObject(send, "oracle-do", 1, map[string]any{"generation": 2, "authorityGeneration": 2, "atUnixMilli": 2_000_100})
	if pending := run.Snapshot().Pending; len(pending) != 3 || pending[0].Objective != "oracle-advance" {
		t.Fatal("fresh round did not publish its own first current-generation terminal", pending)
	}
}
