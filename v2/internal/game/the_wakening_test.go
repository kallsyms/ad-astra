package game_test

import (
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"testing"
)

func wakeningTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.TheWakeningDefinition())
	send("activity.ready", nil)
	return run, send
}
func wakeningClearShrieker(send func(string, map[string]any), name string, changes map[string]any) {
	data := map[string]any{"name": name, "sequence": 1, "authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{1}}
	for k, v := range changes {
		data[k] = v
	}
	send("strike.squad", data)
}
func wakeningEarnGrave(send func(string, map[string]any)) {
	send("strike.scene.ready", map[string]any{"id": "temple"})
	send("strike.trigger", map[string]any{"name": "temple_arrival"})
	send("strike.scene.ready", map[string]any{"id": "grave"})
	for _, name := range []string{"sq_m7_shrieker1", "sq_m7_shrieker2", "sq_m7_shrieker3"} {
		wakeningClearShrieker(send, name, nil)
	}
}
func wakeningEarnWakers(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := wakeningTrial(t)
	wakeningEarnGrave(send)
	send("strike.scene.ready", map[string]any{"id": "chamber"})
	for _, name := range []string{"cave_approach", "hall_approach", "deck_approach"} {
		send("strike.trigger", map[string]any{"name": name})
	}
	fistCrotaActor(send, "ogre", 1, 14, false, nil)
	fistCrotaKill(send, "ogre", 1)
	fistCrotaActor(send, "ogre", 2, 0, true, nil)
	if run.Snapshot().State["phase"] != "wakers" {
		t.Fatal("earned Ogre did not enable Wakers")
	}
	return run, send
}
func wakeningCompletions(run *game.Instance) int {
	count := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.complete" {
			count++
		}
	}
	return count
}
func TestWakeningRequiresCurrentTempleAndThreeGraveShriekers(t *testing.T) {
	run, send := wakeningTrial(t)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	for _, name := range []string{"sq_m7_shrieker1", "sq_m7_shrieker2", "sq_m7_shrieker3"} {
		wakeningClearShrieker(send, name, nil)
	}
	if run.Snapshot().State["graveCleared"] == true {
		t.Fatal("unearned out-of-order room")
	}
	send("strike.scene.ready", map[string]any{"id": "temple"})
	send("strike.trigger", map[string]any{"name": "temple_arrival", "epoch": -1})
	if run.Snapshot().State["templeReached"] == true {
		t.Fatal("stale arrival")
	}
	send("strike.trigger", map[string]any{"name": "temple_arrival"})
	send("strike.scene.ready", map[string]any{"id": "grave"})
	wakeningClearShrieker(send, "sq_m7_shrieker1", nil)
	wakeningClearShrieker(send, "sq_m7_shrieker2", nil)
	for _, negative := range []map[string]any{{"epoch": -1}, {"observationEpoch": -1}, {"generation": 0}, {"consumedByTemplate": []int{0}}, {"name": "sq_m7_exploder3"}} {
		wakeningClearShrieker(send, "sq_m7_shrieker3", negative)
		if run.Snapshot().State["graveCleared"] == true {
			t.Fatal("incomplete/stale quota", negative)
		}
	}
	wakeningClearShrieker(send, "sq_m7_shrieker3", map[string]any{"sequence": 2})
	state := run.Snapshot().State
	if state["phase"] != "grave-open" || state["graveCleared"] != true || state["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("finite quota did not open onward route or fabricated personal kills")
	}
}
func TestWakeningFutureApproachesCannotBankAndOgreNeedsTerminal(t *testing.T) {
	run, send := wakeningTrial(t)
	wakeningEarnGrave(send)
	send("strike.scene.ready", map[string]any{"id": "chamber"})
	send("strike.trigger", map[string]any{"name": "deck_approach"})
	if run.Snapshot().State["phase"] != "twist" {
		t.Fatal("future deck occurrence banked")
	}
	send("strike.trigger", map[string]any{"name": "cave_approach"})
	send("strike.trigger", map[string]any{"name": "deck_approach"})
	if run.Snapshot().State["phase"] != "cave" {
		t.Fatal("cave skipped hall")
	}
	send("strike.trigger", map[string]any{"name": "hall_approach"})
	send("strike.trigger", map[string]any{"name": "deck_approach"})
	fistCrotaActor(send, "ogre", 1, 0, true, nil)
	if run.Snapshot().State["ogreCleared"] == true {
		t.Fatal("cleanup zero")
	}
	fistCrotaActor(send, "ogre", 2, 14, false, nil)
	fistCrotaActor(send, "ogre", 3, 0, true, nil)
	if run.Snapshot().State["ogreCleared"] == true {
		t.Fatal("vitality alone became terminal")
	}
	fistCrotaActor(send, "ogre", 4, 14, false, nil)
	fistCrotaKill(send, "ogre", 4)
	fistCrotaActor(send, "ogre", 5, 0, true, nil)
	if run.Snapshot().State["phase"] != "wakers" {
		t.Fatal("qualified unique terminal failed")
	}
}
func TestWakeningOnlyTrustedFiniteCohortReleasesSoul(t *testing.T) {
	run, send := wakeningEarnWakers(t)
	for _, name := range []string{"waker-a", "waker-b", "waker-c", "waker-d"} {
		fistCrotaActor(send, name, 1, 14, false, nil)
		fistCrotaKill(send, name, 1)
		fistCrotaActor(send, name, 2, 0, true, nil)
	}
	if run.Snapshot().State["phase"] != "wakers" {
		t.Fatal("invented individual Waker terminal credit")
	}
	for _, negative := range []map[string]any{{"id": "other", "trusted": true}, {"id": "wakers", "trusted": false}, {"id": "wakers", "trusted": true, "epoch": -1}, {"id": "wakers", "trusted": true, "observationEpoch": -1}} {
		send("strike.actor.cohort.dead", negative)
		if run.Snapshot().State["wakersCleared"] == true {
			t.Fatal("untrusted/stale group accepted", negative)
		}
	}
	send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
	if run.Snapshot().State["phase"] != "soul" || run.Snapshot().State["completed"] == true {
		t.Fatal("finite group did not release unique Soul")
	}
	send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
	if run.Snapshot().State["phase"] != "soul" {
		t.Fatal("duplicate cohort changed phase")
	}
}
func TestWakeningSoulNativeDeathCompletesOnceWithoutSecondSquare(t *testing.T) {
	run, send := wakeningEarnWakers(t)
	send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
	fistCrotaActor(send, "soul", 1, 0, true, nil)
	if wakeningCompletions(run) != 0 {
		t.Fatal("unbound Soul zero completed")
	}
	fistCrotaActor(send, "soul", 2, 14, false, nil)
	send("strike.interaction", map[string]any{"name": "finish"})
	if wakeningCompletions(run) != 0 {
		t.Fatal("invented final interaction")
	}
	fistCrotaKill(send, "soul", 2)
	fistCrotaActor(send, "soul", 3, 0, true, nil)
	if run.Snapshot().State["completed"] != true || wakeningCompletions(run) != 1 {
		t.Fatal("qualified Soul death did not end mission")
	}
	fistCrotaActor(send, "soul", 4, 0, true, nil)
	send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	results := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "activity.results" {
			results++
		}
	}
	if wakeningCompletions(run) != 1 || results != 1 || run.Snapshot().State["phase"] != "postgame" {
		t.Fatal("duplicate completion/results")
	}
}
func TestWakeningInterruptionKeepsEarnedStageAndRequiresFreshCohort(t *testing.T) {
	run, send := wakeningEarnWakers(t)
	old := run.Snapshot().State
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
	if run.Snapshot().State["wakersCleared"] == true {
		t.Fatal("interrupted group")
	}
	send("strike.checkpoint.retry", map[string]any{"epoch": old["sceneEpoch"].(float64) + 1})
	state := run.Snapshot().State
	if state["phase"] != "wakers" || state["ogreCleared"] != true || state["graveCleared"] != true || state["templeReached"] != true {
		t.Fatal("retry replayed earned prior objectives")
	}
	send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true, "epoch": old["sceneEpoch"]})
	if run.Snapshot().State["wakersCleared"] == true {
		t.Fatal("old-life proof survived retry")
	}
	send("strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
	if run.Snapshot().State["phase"] != "soul" {
		t.Fatal("fresh group failed after retry")
	}
}
