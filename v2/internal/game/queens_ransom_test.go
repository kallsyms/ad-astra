package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func queensRansomTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.QueensRansomDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "ruins"})
	return run, send
}

func queensRansomClear(send func(string, map[string]any), groups ...string) {
	for _, name := range groups {
		counts := []int{1}
		if name == "sq_vex_btm01" || name == "sq_top_front01" {
			counts = []int{1, 1}
		} else if name == "sq_vex_btm03" {
			counts = []int{1, 0}
		}
		chamberNightQuota(send, name, 1, 1, counts)
	}
}

func queensRansomReachLift(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := queensRansomTrial(t)
	send("strike.scene.ready", map[string]any{"id": "juncture"})
	send("strike.trigger", map[string]any{"name": "lower"})
	queensRansomClear(send, "sq_fallen_entrance", "sq_fallen_btm01", "sq_major_vandal_blade", "sq_vex_btm01", "sq_vex_btm03")
	if run.Snapshot().State["phase"] != "lift" {
		t.Fatal("separate lower quotas did not arm the lift")
	}
	return run, send
}

func queensRansomLiftAck(send func(string, map[string]any), sequence int) {
	send("strike.object", map[string]any{"name": "lift", "generation": 1, "authorityGeneration": 1,
		"sequence": sequence, "authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
}

func queensRansomReachSkolas(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := queensRansomReachLift(t)
	queensRansomLiftAck(send, 1)
	send("strike.scene.ready", map[string]any{"id": "terminus"})
	send("strike.trigger", map[string]any{"name": "ascend"})
	send("strike.trigger", map[string]any{"name": "chasm"})
	queensRansomClear(send, "sq_top_front01", "sq_captain")
	send("strike.trigger", map[string]any{"name": "boss"})
	queensRansomClear(send, "sq_servitor01", "sq_servitor02")
	if run.Snapshot().State["phase"] != "damage-skolas" {
		t.Fatal("lift/crossing/two distinct Servitors did not admit Skolas")
	}
	return run, send
}

func queensRansomSense(send func(string, map[string]any), fields map[string]any) {
	event := map[string]any{"name": "skolas", "authorityGeneration": 1, "sequence": 1, "generation": 1,
		"bodyVitality": 14, "retired": false}
	for name, value := range fields {
		event[name] = value
	}
	send("strike.actor", event)
}

func TestQueensRansomLiftRequiresExactInactiveRevisionAcknowledgement(t *testing.T) {
	for _, trial := range []struct {
		name   string
		fields map[string]any
	}{
		{"no-native-activation", map[string]any{"interactionActive": false}},
		{"old-arm", map[string]any{"interactionRevision": 0}},
		{"authority-active-echo", map[string]any{"authorityInteractionActive": true}},
		{"wrong-generation", map[string]any{"generation": 2}},
		{"replaced-observer", map[string]any{"observationEpoch": -1}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			run, send := queensRansomReachLift(t)
			data := map[string]any{"name": "lift", "generation": 1, "authorityGeneration": 1, "sequence": 1,
				"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true}
			for key, value := range trial.fields {
				data[key] = value
			}
			send("strike.object", data)
			if run.Snapshot().State["liftActivated"] == true {
				t.Fatal("unqualified acknowledgement enabled tower travel")
			}
			queensRansomLiftAck(send, 2)
			if run.Snapshot().State["liftActivated"] != true {
				t.Fatal("fresh exact acknowledgement did not enable tower travel")
			}
		})
	}
}

func TestQueensRansomFutureRouteAndQuotaCannotSkipLiftOrDistinctServitors(t *testing.T) {
	run, send := queensRansomTrial(t)
	send("strike.scene.ready", map[string]any{"id": "terminus"})
	for _, name := range []string{"ascend", "chasm", "boss"} {
		send("strike.trigger", map[string]any{"name": name})
	}
	queensRansomClear(send, "sq_servitor01", "sq_servitor02")
	queensRansomSense(send, map[string]any{"bodyVitality": 2})
	if run.Snapshot().State["completed"] == true || run.Snapshot().State["captureRequested"] == true {
		t.Fatal("future tower reports bypassed actual lower/lift progression")
	}
	run, send = queensRansomReachLift(t)
	queensRansomLiftAck(send, 1)
	send("strike.scene.ready", map[string]any{"id": "terminus"})
	send("strike.trigger", map[string]any{"name": "chasm"})
	if run.Snapshot().State["chasmCrossed"] == true {
		t.Fatal("chasm bypassed ascent")
	}
	send("strike.trigger", map[string]any{"name": "ascend"})
	send("strike.trigger", map[string]any{"name": "chasm"})
	queensRansomClear(send, "sq_top_front01", "sq_captain")
	send("strike.trigger", map[string]any{"name": "boss"})
	queensRansomClear(send, "sq_servitor01", "sq_servitor01")
	if run.Snapshot().State["servitorsCleared"] == true {
		t.Fatal("one repeated Servitor replaced its separate sibling")
	}
}

func TestQueensRansomCaptureNeedsPositiveDeclineInCurrentAuthority(t *testing.T) {
	for _, trial := range []struct {
		name   string
		fields map[string]any
	}{
		{"full-health", map[string]any{"bodyVitality": 15}},
		{"ordinary-death", map[string]any{"bodyVitality": 0}},
		{"first-low-getter", map[string]any{"bodyVitality": 2}},
		{"old-observer", map[string]any{"bodyVitality": 2, "observationEpoch": -1}},
		{"retired-default", map[string]any{"bodyVitality": 0, "retired": true}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			run, send := queensRansomReachSkolas(t)
			queensRansomSense(send, trial.fields)
			send("strike.actor.killed", map[string]any{"name": "skolas", "killed": true, "authorityGeneration": 1})
			if run.Snapshot().State["captureRequested"] == true || run.Snapshot().State["completed"] == true {
				t.Fatal("death, first low or stale report substituted for capture")
			}
			queensRansomSense(send, map[string]any{"sequence": 2, "bodyVitality": 6})
			queensRansomSense(send, map[string]any{"sequence": 3, "bodyVitality": 3})
			if run.Snapshot().State["phase"] != "capture" {
				t.Fatal("newer current positive decline failed to request capture")
			}
		})
	}
	// A previous generation's higher BODY cannot supply the decline baseline.
	run, send := queensRansomReachSkolas(t)
	queensRansomSense(send, nil)
	queensRansomSense(send, map[string]any{"sequence": 2, "generation": 2, "authorityGeneration": 2, "bodyVitality": 2})
	if run.Snapshot().State["captureRequested"] == true {
		t.Fatal("replacement generation inherited the old damage baseline")
	}
}

func TestQueensRansomSparseRetirementAfterCaptureCompletesOnce(t *testing.T) {
	run, send := queensRansomReachSkolas(t)
	queensRansomSense(send, map[string]any{"bodyVitality": 6})
	queensRansomSense(send, map[string]any{"sequence": 2, "bodyVitality": 3})
	queensRansomSense(send, map[string]any{"sequence": 2, "retired": true, "bodyVitality": 0})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("same-sequence retirement completed capture")
	}
	queensRansomSense(send, map[string]any{"sequence": 3, "generation": 2, "retired": true, "bodyVitality": 0})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("foreign generation retirement completed capture")
	}
	queensRansomSense(send, map[string]any{"sequence": 4, "bodyVitality": 3})
	send("strike.actor", map[string]any{"name": "skolas", "authorityGeneration": 1, "sequence": 5, "retired": true, "bodyVitality": 0})
	if run.Snapshot().State["completed"] != true {
		t.Fatal("newer sparse current-bound retirement did not finish capture")
	}
	send("strike.actor", map[string]any{"name": "skolas", "authorityGeneration": 1, "sequence": 6, "retired": true})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range run.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("capture/repeated countdown duplicated completion, credit or Results", counts)
	}
}

func TestQueensRansomResumePreservesEarnedLiftAndClearsCaptureWitness(t *testing.T) {
	run, send := queensRansomReachSkolas(t)
	queensRansomSense(send, map[string]any{"bodyVitality": 6})
	queensRansomSense(send, map[string]any{"sequence": 2, "bodyVitality": 3})
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "terminus"})
	if run.Snapshot().State["phase"] != "capture" || run.Snapshot().State["liftActivated"] != true {
		t.Fatal("ordinary restored admission lost earned progress")
	}
	queensRansomSense(send, map[string]any{"sequence": 3, "retired": true, "bodyVitality": 0})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("old observation lifetime supplied capture acknowledgement")
	}
	queensRansomSense(send, map[string]any{"sequence": 4, "bodyVitality": 3})
	send("strike.actor", map[string]any{"name": "skolas", "authorityGeneration": 1, "sequence": 5, "retired": true, "bodyVitality": 0})
	if run.Snapshot().State["completed"] != true {
		t.Fatal("fresh bound actor did not acknowledge restored capture")
	}
}

func TestQueensRansomLowerRestoreKeepsFourClearsAndRequiresHydra(t *testing.T) {
	run, send := queensRansomTrial(t)
	send("strike.scene.ready", map[string]any{"id": "juncture"})
	send("strike.trigger", map[string]any{"name": "lower"})
	prior := []string{"sq_fallen_entrance", "sq_fallen_btm01", "sq_major_vandal_blade", "sq_vex_btm01"}
	queensRansomClear(send, prior...)
	// A cloud report cannot replace a kill of the independently authored
	// Hydra category, including after ordinary observation restoration.
	queensRansomClear(send, "sq_cloud")
	if run.Snapshot().State["phase"] != "lower-clear" || run.Snapshot().State["lowerCleared"] == true {
		t.Fatal("cloud completion substituted for the required Hydra")
	}
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "juncture"})
	state := run.Snapshot().State
	cleared := state["clearedGroups"].(map[string]any)
	for _, group := range prior {
		if cleared[group] != true {
			t.Fatal("restoration lost an earned lower clear", group)
		}
	}
	if cleared["sq_vex_btm03"] == true || cleared["sq_cloud"] == true || state["liftActivated"] == true {
		t.Fatal("restoration invented Hydra credit or lift interaction")
	}
	queensRansomClear(send, "sq_vex_btm03")
	if run.Snapshot().State["phase"] != "lift" || run.Snapshot().State["lowerCleared"] != true ||
		run.Snapshot().State["liftActivated"] == true || run.Snapshot().State["completed"] == true {
		t.Fatal("new Hydra quota did not arm only the real lift interaction")
	}
}
