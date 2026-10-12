package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestShadowThiefRequiresEveryIncarnationAndWalker(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.ShadowThiefDefinition())
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase %v, want %s", got, want)
		}
	}
	clear := func(name string) {
		t.Helper()
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	observe := func(name string, sequence, vitality int) {
		t.Helper()
		send("strike.actor", map[string]any{"name": name, "sequence": sequence, "generation": 7,
			"authorityGeneration": 7, "bodyVitality": vitality, "retired": false})
	}
	kill := func(name string) {
		t.Helper()
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7,
			"killed": true, "requiresDeathWitness": true})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "ketch"})
	kill("final-taniks")
	observe("final-taniks", 1, 0)
	if runtime.Snapshot().State["completed"] == true {
		t.Fatal("arrival skipped the Warrens and Walker")
	}
	send("strike.scene.ready", map[string]any{"id": "warrens"})
	for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left"} {
		clear(name)
	}
	phase("warrens")
	clear("sq_vandal_sword_right")
	phase("warrens-taniks")
	observe("warrens-taniks", 1, 14)
	observe("warrens-taniks", 2, 6) // Fast damage crosses several native responses.
	phase("board")
	if runtime.Snapshot().State["completed"] == true {
		t.Fatal("an early retreat completed the strike")
	}
	send("strike.scene.ready", map[string]any{"id": "ketch"})
	phase("eye")
	// Authored pre-damage may make the first getter already below the coarse
	// threshold. That sample cannot retire a newly admitted incarnation.
	observe("eye-taniks", 1, 6)
	phase("eye")
	observe("eye-taniks", 2, 5)
	phase("eye")
	for _, name := range []string{"sq_eye_capt_bouncer", "sq_eye_shock_vandals", "sq_eye_dagger_dregs"} {
		clear(name)
	}
	phase("walker")
	kill("walker")
	phase("walker")
	observe("walker", 1, 0)
	phase("chase")
	// One-shot introductions still need a real terminal report. They advance
	// a retreat, while final completion belongs to another controller.
	kill("chase-taniks")
	observe("chase-taniks", 1, 0)
	phase("chase")
	send("strike.trigger", map[string]any{"name": "final-room"})
	phase("final")
	kill("eye-taniks")
	observe("eye-taniks", 3, 0)
	phase("final")
	kill("final-taniks")
	send("strike.actor", map[string]any{"name": "final-taniks", "sequence": 1, "generation": 6,
		"authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	phase("final")
	observe("final-taniks", 2, 0)
	phase("mission_complete")
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("completion/results must be exactly once", counts)
	}
}

func TestShadowThiefSceneUnloadInvalidatesRetreatWitnesses(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.ShadowThiefDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warrens"})
	for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	oldEpoch := runtime.Snapshot().State["sceneEpoch"]
	send("strike.actor", map[string]any{"name": "warrens-taniks", "sequence": 1, "generation": 7,
		"authorityGeneration": 7, "bodyVitality": 14, "retired": false})
	send("strike.scene.ready", map[string]any{"id": "launch-tubes"})
	send("strike.actor", map[string]any{"name": "warrens-taniks", "scene": "warrens", "epoch": oldEpoch,
		"sequence": 2, "generation": 7, "authorityGeneration": 7, "bodyVitality": 4, "retired": false})
	send("strike.scene.ready", map[string]any{"id": "warrens"})
	state := runtime.Snapshot().State
	if state["boardingEarned"] == true || state["phase"] != "warrens" ||
		len(state["actors"].(map[string]any)) != 0 || len(state["baselines"].(map[string]any)) != 0 {
		t.Fatal("departed actor retained a retreat or new attempt skipped its cohort", state)
	}
}
