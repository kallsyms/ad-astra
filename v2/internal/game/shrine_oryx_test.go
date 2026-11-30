package game_test

import (
	"maps"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func shrineOryxTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.ShrineOryxDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	return run, send
}

func shrineOryxReachBoss(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := shrineOryxTrial(t)
	worldsGraveDestroy(send, "frigoris", false)
	send("strike.scene.ready", map[string]any{"id": "route-14"})
	send("strike.scene.ready", map[string]any{"id": "wisdom"})
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	send("strike.trigger", map[string]any{"name": "shrine-approach"})
	for _, name := range []string{"sq_chamber_trooper_a", "sq_chamber_trooper_b"} {
		chamberNightQuota(send, name, 1, 1, []int{1, 1, 1})
	}
	if run.Snapshot().State["phase"] != "weaken-shrine" {
		t.Fatal("chamber clear did not enable Ghost")
	}
	send("strike.interaction", map[string]any{"name": "ghost"})
	if run.Snapshot().State["phase"] != "kill-sardok" {
		t.Fatal("Ghost did not enable Sardok")
	}
	return run, send
}

func shrineOryxReinforcements(run *game.Instance) []string {
	var out []string
	for _, cmd := range run.Snapshot().Pending {
		if cmd.Type == "encounter.activate" && (cmd.Objective == "reinforcements-1" || cmd.Objective == "reinforcements-2") {
			out = append(out, cmd.Objective)
		}
	}
	return out
}

func shrineOryxBody(send func(string, map[string]any), seq, body int, changes map[string]any) {
	ev := map[string]any{"name": "sardok", "sequence": seq, "generation": 1, "authorityGeneration": 1, "bodyVitality": body, "retired": false}
	maps.Copy(ev, changes)
	send("strike.actor", ev)
}

func TestShrineOryxBaronGhostAndBossProgression(t *testing.T) {
	t.Run("baron-and-ghost-gates", func(t *testing.T) {
		run, send := shrineOryxTrial(t)
		send("strike.actor.killed", map[string]any{"name": "frigoris", "authorityGeneration": 1})
		send("strike.actor", map[string]any{"name": "frigoris", "generation": 1, "authorityGeneration": 1, "sequence": 1, "retired": true, "vitality": 0})
		send("strike.scene.ready", map[string]any{"id": "shrine"})
		send("strike.trigger", map[string]any{"name": "shrine-approach"})
		send("strike.interaction", map[string]any{"name": "ghost"})
		if run.Snapshot().State["frigorisDefeated"] == true || run.Snapshot().State["ghostDeployed"] == true {
			t.Fatal("unqualified Frigoris or early shrine bypassed Baron")
		}
		send("strike.scene.ready", map[string]any{"id": "gatehouse"})
		worldsGraveDestroy(send, "frigoris", false)
		if run.Snapshot().State["phase"] != "find-shrine" {
			t.Fatal("Frigoris kill did not advance to find-shrine")
		}
		send("strike.scene.ready", map[string]any{"id": "shrine"})
		send("strike.trigger", map[string]any{"name": "shrine-approach"})
		chamberNightQuota(send, "sq_chamber_trooper_a", 1, 1, []int{1, 1, 1})
		send("strike.interaction", map[string]any{"name": "ghost"})
		if run.Snapshot().State["ghostDeployed"] == true {
			t.Fatal("single chamber cohort enabled Ghost")
		}
		chamberNightQuota(send, "sq_chamber_trooper_b", 1, 1, []int{1, 1, 1})
		send("strike.interaction", map[string]any{"name": "ghost"})
		if run.Snapshot().State["phase"] != "kill-sardok" {
			t.Fatal("ordered prerequisites did not reach kill-sardok")
		}
	})

	t.Run("core-removal-alone-never-completes", func(t *testing.T) {
		run, send := shrineOryxReachBoss(t)
		worldsGraveDestroy(send, "sardok", false)
		send("strike.object", map[string]any{"name": "core", "generation": 1, "authorityGeneration": 1, "sequence": 1, "hasLiveEntity": true, "boundDead": false})
		send("strike.object", map[string]any{"name": "core", "generation": 1, "authorityGeneration": 1, "sequence": 2, "hasLiveEntity": false, "boundDead": true})
		if run.Snapshot().State["completed"] == true {
			t.Fatal("bare core removal completed mission")
		}
		// Resume invalidates prior core live proof.
		send("strike.observation.restarted", nil)
		send("strike.scene.ready", map[string]any{"id": "shrine"})
		if run.Snapshot().State["phase"] != "destroy-shrine" || run.Snapshot().State["completed"] == true {
			t.Fatal("resume lost destroy-shrine or completed early")
		}
	})
}

func TestShrineOryxCoreTerminalAndCompletion(t *testing.T) {
	for _, scenario := range []string{"qualified", "removal-alone", "terminal-alone", "expired", "wrong-join", "wrong-gen", "old-obs", "old-seq", "resume", "premature"} {
		t.Run(scenario, func(t *testing.T) {
			run, send := shrineOryxReachBoss(t)
			send("strike.object", map[string]any{"name": "core", "generation": 1, "authorityGeneration": 1, "sequence": 1, "hasLiveEntity": true})
			terminal := map[string]any{
				"serial": "38a57de9", "qualified": true, "generation": 1,
				"resourceJoin": "0000000000000001", "atUnixMilli": 1000, "expiresAtUnixMilli": 6000,
			}
			if scenario == "premature" {
				send("shrine-oryx.core-terminal", terminal)
			}
			worldsGraveDestroy(send, "sardok", false)
			if scenario != "removal-alone" && scenario != "premature" {
				send("shrine-oryx.core-terminal", terminal)
			}
			if scenario == "resume" {
				send("strike.observation.restarted", nil)
				send("strike.scene.ready", map[string]any{"id": "shrine"})
			}
			obs := map[string]any{"name": "core", "generation": 1, "sequence": 2, "removed": true, "resourceJoin": "0000000000000001", "atUnixMilli": 1001}
			switch scenario {
			case "expired":
				obs["atUnixMilli"] = 6001
			case "wrong-join":
				obs["resourceJoin"] = "0000000000000002"
			case "wrong-gen":
				obs["generation"] = 2
			case "old-obs":
				obs["observationEpoch"] = -1
			case "old-seq":
				obs["sequence"] = 1
			}
			if scenario != "terminal-alone" {
				send("strike.object", map[string]any{"name": "core", "generation": 1, "authorityGeneration": 1, "sequence": 2, "hasLiveEntity": false, "boundDead": true})
				send("shrine-oryx.core-observation", obs)
			}
			want := scenario == "qualified"
			if (run.Snapshot().State["completed"] == true) != want {
				t.Fatalf("completed=%v, want %v", run.Snapshot().State["completed"], want)
			}
			if want {
				send("mission.countdown.elapsed", nil)
				send("mission.countdown.elapsed", nil)
				if run.Snapshot().State["phase"] != "postgame" {
					t.Fatal("qualified completion did not enter postgame")
				}
			}
		})
	}
}

func TestShrineOryxBossReinforcements(t *testing.T) {
	t.Run("rejects-unqualified-damage", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			body    int
			changes map[string]any
		}{
			{"above-70pct", 11, nil},
			{"zero", 0, nil},
			{"retired", 6, map[string]any{"retired": true}},
			{"foreign-gen", 6, map[string]any{"generation": 2}},
			{"old-obs", 6, map[string]any{"observationEpoch": -1}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				run, send := shrineOryxReachBoss(t)
				shrineOryxBody(send, 1, tc.body, tc.changes)
				if len(shrineOryxReinforcements(run)) != 0 {
					t.Fatal("unqualified damage released reinforcements")
				}
			})
		}
	})

	t.Run("ordered-crossings-and-reentry", func(t *testing.T) {
		run, send := shrineOryxReachBoss(t)
		shrineOryxBody(send, 1, 10, nil)
		if got := shrineOryxReinforcements(run); len(got) != 1 || got[0] != "reinforcements-1" {
			t.Fatalf("first crossing=%v", got)
		}
		chamberNightQuota(send, "sq_minions_b_trooper_a", 1, 1, []int{2})
		send("strike.observation.restarted", nil)
		shrineOryxBody(send, 2, 6, nil)
		send("strike.scene.ready", map[string]any{"id": "shrine"})
		if len(shrineOryxReinforcements(run)) != 1 {
			t.Fatal("stale observation released second round")
		}
		shrineOryxBody(send, 1, 6, map[string]any{"generation": 2, "authorityGeneration": 2})
		if got := shrineOryxReinforcements(run); len(got) != 2 || got[1] != "reinforcements-2" {
			t.Fatalf("second crossing=%v", got)
		}
	})
}
