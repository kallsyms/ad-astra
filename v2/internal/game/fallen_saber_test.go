package game_test

import (
	"encoding/json"
	"maps"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func saberCaptureReport(sequence, generation, revision, owner, at int) map[string]any {
	return map[string]any{
		"name": "warsat_ghost", "sequence": sequence,
		"generation": generation, "authorityGeneration": generation, "hasLiveEntity": true,
		"atUnixMilli": at, "resourceJoin": "0000000000000003",
		"capture": map[string]any{
			"revision": revision, "resetRevision": 2*revision + 1,
			"holdReset": false, "ownerResetRevision": 0, "ownerTeam": owner, "playerTeam": 0,
		},
	}
}

func earnSaberCapture(send func(string, map[string]any)) {
	baseline := saberCaptureReport(2, 2, 1, -1, 2000)
	baseline["capture"].(map[string]any)["fractionLowerBound"] = 1
	send("strike.object", baseline)
	send("strike.object", saberCaptureReport(3, 2, 1, 0, 181000))
}

func saberCaptureTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	send("strike.object", map[string]any{
		"name": "warsat_ghost", "sequence": 1, "atUnixMilli": 1000,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true,
	})
	send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
	return runtime, send
}

func saberCarryTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, send := saberCaptureTrial(t)
	earnSaberCapture(send)
	send("strike.ghost-link", map[string]any{
		"name": "shore_ghost", "sequence": 1,
		"restartRevision": 1, "authorityRevision": 1, "scanning": false, "normalizedProgress": 1,
	})
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	for _, name := range []string{"sq_mind_a_fodder", "sq_mind_a_fallen", "sq_mind_a_fallen_1", "sq_mind_a_fallen_anchor"} {
		send("strike.squad", map[string]any{
			"name": name, "sequence": 1, "generation": 2,
			"authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1},
		})
	}
	send("strike.object", map[string]any{
		"name": "coolant", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "hasLiveEntity": false, "boundDead": true,
	})
	if runtime.Snapshot().State["phase"] != "carry" {
		t.Fatal("coolant destruction did not enter carry phase")
	}
	return runtime, send
}

func saberRecoveryCount(runtime *game.Instance) int {
	count := 0
	for _, cmd := range runtime.Snapshot().Pending {
		if cmd.Type == "encounter.activate" && cmd.Objective == "strike.carry.recover" {
			count++
		}
	}
	return count
}

func saberShoreReport(sequence, revision int, scanning bool, progress float64) map[string]any {
	return map[string]any{
		"name": "shore_ghost", "sequence": sequence,
		"restartRevision": revision, "authorityRevision": revision,
		"scanning": scanning, "normalizedProgress": progress,
	}
}

func saberCarryObservation(generation, sequence int, live, dead bool) map[string]any {
	return map[string]any{
		"name": "seraph_carry", "generation": generation,
		"authorityGeneration": generation, "sequence": sequence,
		"hasLiveEntity": live, "boundDead": dead,
	}
}

func saberHeldCharge(sequence int, selected bool) map[string]any {
	event := saberCarryObservation(7, sequence, true, false)
	character, playerIndex := "2000000011f35ec8", 5
	if !selected {
		character, playerIndex = "2000000011f35ec9", 6
	}
	event["hasParent"], event["parentCharacterKey"], event["parentIsSelectedCharacter"] = true, character, selected
	event["parentPlayerSensor"] = map[string]any{"registry": 0x4786c0e0, "family": 12, "index": playerIndex}
	return event
}

func saberCarryBatch(generation, sequence int) map[string]any {
	return map[string]any{
		"resourceJoin": "0000000000000001",
		"boundDeaths": []map[string]any{{
			"name": "seraph_carry", "authorityGeneration": generation, "sequence": sequence,
		}},
	}
}

func TestFallenSaberCompletionAndSleeperQuest(t *testing.T) {
	for _, tc := range []struct {
		name         string
		def          game.Definition
		sleeperQuest bool
	}{
		{"standard", game.FallenSaberDefinition(), false},
		{"sleeper-quest", game.FallenSaberSleeperQuestDefinition(), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := openMission(t, tc.def)
			h.dispatch("activity.created", nil)
			h.dispatch("activity.ready", nil)
			// Premature boss kill in arena does not bypass Warsat.
			h.dispatch("strike.scene.ready", map[string]any{"id": "arena"})
			h.dispatch("strike.actor.killed", map[string]any{"name": "saber", "authorityGeneration": 2, "killed": true})
			h.requirePhase("reach_warsat")

			h.dispatch("strike.scene.ready", map[string]any{"id": "warsat"})
			h.requirePhase("warsat_await_ghost")
			h.dispatch("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
			h.dispatch("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 206000})
			h.requirePhase("warsat_await_ghost")

			h.dispatch("strike.object", map[string]any{
				"name": "warsat_ghost", "atUnixMilli": 1000, "sequence": 1,
				"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
				"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true,
			})
			h.requirePhase("warsat")
			earnSaberCapture(func(kind string, data map[string]any) { h.dispatch(kind, data) })
			h.requirePhase("shore_scan")

			// Bunker is blocked until shore scan completes.
			h.dispatch("strike.scene.ready", map[string]any{"id": "bunker"})
			h.requirePhase("shore_scan")
			h.dispatch("strike.ghost-link", saberShoreReport(1, 1, true, 0.5))
			h.requirePhase("shore_scan")
			h.dispatch("strike.ghost-link", saberShoreReport(2, 1, false, 1.05))
			h.requirePhase("reach_bunker")

			h.dispatch("strike.scene.ready", map[string]any{"id": "bunker"})
			strikeClearSquads(h, 2, "sq_mind_a_fodder", "sq_mind_a_fallen", "sq_mind_a_fallen_1", "sq_mind_a_fallen_anchor")
			h.requirePhase("coolant")
			h.dispatch("strike.object", map[string]any{"name": "coolant", "sequence": 1, "generation": 2, "authorityGeneration": 2, "hasLiveEntity": false})
			h.requirePhase("coolant")
			h.dispatch("strike.object", map[string]any{"name": "coolant", "sequence": 2, "generation": 2, "authorityGeneration": 2, "hasLiveEntity": false, "boundDead": true})
			h.requirePhase("carry")

			h.dispatch("strike.object", map[string]any{
				"name": "deposit", "sequence": 1, "generation": 2, "authorityGeneration": 2,
				"authorityInteractionRevision": 1, "authorityInteractionActive": false,
				"interactionRevision": 0, "interactionActive": true,
			})
			h.requirePhase("carry")
			h.dispatch("strike.object", map[string]any{
				"name": "deposit", "sequence": 2, "generation": 2, "authorityGeneration": 2,
				"authorityInteractionRevision": 1, "authorityInteractionActive": false,
				"interactionRevision": 1, "interactionActive": true,
			})
			h.requirePhase("reach_arena")

			h.dispatch("strike.scene.ready", map[string]any{"id": "arena"})
			strikeClearSquads(h, 2, "sq_intro_servitor_1")
			h.requirePhase("arena_guards")
			strikeClearSquads(h, 2, "sq_intro_servitor_2")
			h.requirePhase("boss")

			h.dispatch("strike.actor", map[string]any{"name": "saber", "sequence": 1, "generation": 2, "authorityGeneration": 2, "bodyVitality": 4, "retired": false})
			h.dispatch("strike.actor.killed", map[string]any{"name": "saber", "authorityGeneration": 2, "killed": true, "requiresDeathWitness": true})
			// Stale generation zero must not complete or grant quest credit.
			h.dispatch("strike.actor", map[string]any{"name": "saber", "sequence": 2, "generation": 1, "authorityGeneration": 2, "bodyVitality": 0, "shieldVitality": 0, "retired": false})
			h.requirePhase("boss")
			if h.hasCommand("strike.quest.credit", "") {
				t.Fatal("quest credit preceded matching final boss death")
			}
			h.dispatch("strike.actor", map[string]any{"name": "saber", "sequence": 3, "generation": 2, "authorityGeneration": 2, "bodyVitality": 0, "shieldVitality": 0, "retired": false})
			h.requirePhase("mission_complete")
			h.dispatch("mission.countdown.elapsed", nil)
			h.dispatch("mission.countdown.elapsed", nil)
			h.requirePhase("postgame")

			if h.commandCount("activity.complete", "") != 1 || h.commandCount("activity.results", "") != 1 || h.commandCount("strike.quest.credit", "saber.complete") != 1 {
				t.Fatal("completion, results, or saber.complete credit missing or duplicated")
			}
			wantSleeper := 0
			if tc.sleeperQuest {
				wantSleeper = 1
			}
			if got := h.commandCount("strike.quest.credit", "saber.sleeper"); got != wantSleeper {
				t.Fatalf("saber.sleeper credit=%d, want %d", got, wantSleeper)
			}
		})
	}
}

func TestFallenSaberWarsatCaptureOccupancyAndHUD(t *testing.T) {
	t.Run("pre-ack-capture-fixture", func(t *testing.T) {
		var fixture struct {
			Events []struct {
				Type string         `json:"type"`
				Data map[string]any `json:"data"`
			} `json:"events"`
		}
		raw, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261009-saber-ghost-filter-build/pre-ack-occupancy-order.json")
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &fixture); err != nil {
			t.Fatal(err)
		}
		runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "warsat"})
		for idx, event := range fixture.Events {
			delete(event.Data, "epoch")
			delete(event.Data, "observationEpoch")
			send(event.Type, event.Data)
			if idx < 2 && runtime.Snapshot().State["phase"] != "warsat_await_ghost" {
				t.Fatal("occupancy bypassed Ghost ACK")
			}
		}
		ackTime := fixture.Events[2].Data["atUnixMilli"].(float64)
		send("strike.download.elapsed", map[string]any{"deadline": ackTime + 1000, "atUnixMilli": ackTime + 1000})
		if got := runtime.Snapshot().State["downloadMilliseconds"]; got != float64(1000) {
			t.Fatalf("downloadMilliseconds=%v, want 1000", got)
		}
	})

	t.Run("hud-pause-resume-and-reconnect", func(t *testing.T) {
		h := openMission(t, game.FallenSaberDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "warsat"})
		h.dispatch("strike.object", map[string]any{
			"name": "warsat_ghost", "atUnixMilli": 1000, "sequence": 1,
			"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
			"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true,
		})
		h.drain()
		h.dispatch("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
		if len(h.drain()) == 0 {
			t.Fatal("entering ring did not publish HUD objective update")
		}
		h.dispatch("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 2, "count": 0, "atUnixMilli": 21_000})
		h.drain()
		// Stale sequence does not republish; leaving pauses accumulation.
		h.dispatch("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 22_000})
		if len(h.drain()) != 0 {
			t.Fatal("stale occupancy sequence republished HUD")
		}
		h.dispatch("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 300_000})
		if got := h.snapshot().State["downloadMilliseconds"]; got != float64(20_000) {
			t.Fatalf("unoccupied Warsat accrued progress: %v", got)
		}
		h.dispatch("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 3, "count": 1, "atUnixMilli": 300_000})
		h.dispatch("strike.observation.restarted", nil)
		h.dispatch("strike.download.elapsed", map[string]any{"deadline": 301_000, "atUnixMilli": 500_000})
		if got := h.snapshot().State["downloadMilliseconds"]; got != float64(20_000) {
			t.Fatalf("disconnected observer accrued progress: %v", got)
		}
		h.dispatch("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 500_000})
		h.dispatch("strike.download.elapsed", map[string]any{"deadline": 501_000, "atUnixMilli": 501_000})
		if got := h.snapshot().State["downloadMilliseconds"]; got != float64(21_000) {
			t.Fatalf("resumed occupancy progress=%v, want 21000", got)
		}
	})

	t.Run("capture-terminal-max-expiry-and-guards", func(t *testing.T) {
		// Owner transfer after nonlocal baseline completes once; fraction alone does not.
		runtime, send := saberCaptureTrial(t)
		endpoint := saberCaptureReport(2, 2, 1, -1, 2000)
		endpoint["capture"].(map[string]any)["fractionLowerBound"] = 1
		endpoint["capture"].(map[string]any)["fractionCode"] = 15
		send("strike.object", endpoint)
		if runtime.Snapshot().State["warsatComplete"] != false {
			t.Fatal("fraction endpoint granted capture")
		}
		terminal := saberCaptureReport(3, 2, 1, 0, 181000)
		terminal["capture"].(map[string]any)["fractionCode"] = 0
		send("strike.object", terminal)
		send("strike.object", terminal)
		if runtime.Snapshot().State["phase"] != "shore_scan" {
			t.Fatal("owner transfer did not advance to shore_scan")
		}

		// Max expiry retries without granting capture; fresh revision recovers.
		expRun, expSend := saberCaptureTrial(t)
		expSend("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 206000})
		if expRun.Snapshot().State["phase"] != "warsat_await_ghost" {
			t.Fatal("max expiry did not return to warsat_await_ghost")
		}
		expSend("strike.object", saberCaptureReport(2, 2, 1, 0, 206001))
		if expRun.Snapshot().State["phase"] != "warsat_await_ghost" {
			t.Fatal("old revision crossed retry")
		}
		expSend("strike.object", map[string]any{
			"name": "warsat_ghost", "sequence": 3, "atUnixMilli": 207000,
			"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 2,
			"authorityInteractionActive": false, "interactionRevision": 2, "interactionActive": true,
		})
		expSend("strike.object", saberCaptureReport(4, 2, 2, -1, 208000))
		expSend("strike.object", saberCaptureReport(5, 2, 2, 0, 209000))
		if expRun.Snapshot().State["phase"] != "shore_scan" {
			t.Fatal("fresh retry attempt failed to complete")
		}

		// Negative guards: missing baseline, holdReset, wrong revision, wrong generation, reconnect.
		for _, bad := range []string{"first-local", "held", "wrong-revision", "wrong-generation", "reconnect", "missing-capture"} {
			r, s := saberCaptureTrial(t)
			if bad != "first-local" {
				s("strike.object", saberCaptureReport(2, 2, 1, -1, 2000))
			}
			rep := saberCaptureReport(3, 2, 1, 0, 5000)
			cap := rep["capture"].(map[string]any)
			switch bad {
			case "held":
				cap["holdReset"] = true
			case "wrong-revision":
				cap["revision"] = 2
			case "wrong-generation":
				rep["generation"], rep["authorityGeneration"] = 3, 3
			case "reconnect":
				s("strike.observation.restarted", nil)
			case "missing-capture":
				delete(rep, "capture")
			}
			s("strike.object", maps.Clone(rep))
			if r.Snapshot().State["warsatComplete"] != false {
				t.Fatalf("unqualified capture %s granted success", bad)
			}
		}
	})

	t.Run("ghost-retry-requires-fresh-inactive-authority", func(t *testing.T) {
		h := openMission(t, game.FallenSaberDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "warsat"})
		h.dispatch("strike.checkpoint.retry", map[string]any{"scene": "warsat", "epoch": 2})
		h.dispatch("strike.object", map[string]any{
			"name": "warsat_ghost", "atUnixMilli": 1000, "epoch": 2, "sequence": 1,
			"generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 1,
			"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true,
		})
		h.requirePhase("warsat_await_ghost")
		h.dispatch("strike.object", map[string]any{
			"name": "warsat_ghost", "atUnixMilli": 1000, "epoch": 2, "sequence": 2,
			"generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 2,
			"authorityInteractionActive": true, "interactionRevision": 2, "interactionActive": true,
		})
		h.requirePhase("warsat_await_ghost")
		h.dispatch("strike.object", map[string]any{
			"name": "warsat_ghost", "atUnixMilli": 1000, "epoch": 2, "sequence": 3,
			"generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 2,
			"authorityInteractionActive": false, "interactionRevision": 2, "interactionActive": true,
		})
		h.requirePhase("warsat")
		if h.commandCount("encounter.activate", "warsat_wave_1") != 1 {
			t.Fatal("fresh deployment did not activate warsat_wave_1 once")
		}
	})
}

func TestFallenSaberShoreScanGuardsAndLifetimes(t *testing.T) {
	setupScan := func(t *testing.T) (*game.Instance, func(string, map[string]any)) {
		t.Helper()
		r, s := saberCaptureTrial(t)
		earnSaberCapture(s)
		return r, s
	}

	for _, tc := range []struct {
		name  string
		patch map[string]any
		omit  string
	}{
		{"incomplete", map[string]any{"normalizedProgress": 0.5}, ""},
		{"wrong-revision", map[string]any{"restartRevision": 2}, ""},
		{"foreign-scene", map[string]any{"scene": "bunker"}, ""},
		{"old-epoch", map[string]any{"epoch": 0}, ""},
		{"nonfinite", map[string]any{"normalizedProgress": "NaN"}, ""},
		{"absent-progress", nil, "normalizedProgress"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, s := setupScan(t)
			rep := saberShoreReport(1, 1, false, 1.05)
			maps.Copy(rep, tc.patch)
			delete(rep, tc.omit)
			s("strike.ghost-link", rep)
			s("strike.scene.ready", map[string]any{"id": "bunker"})
			if r.Snapshot().State["phase"] != "shore_scan" {
				t.Fatalf("invalid shore scan %s advanced phase", tc.name)
			}
		})
	}

	t.Run("retry-reentry-and-retention", func(t *testing.T) {
		r, s := setupScan(t)
		s("strike.ghost-link", saberShoreReport(1, 1, true, 0.8))
		s("strike.scene.ready", map[string]any{"id": "route-11"})
		s("strike.scene.ready", map[string]any{"id": "warsat"})
		// Reentry bumps revision; old revision rejected, new revision completes.
		s("strike.ghost-link", saberShoreReport(2, 1, false, 1.05))
		if r.Snapshot().State["phase"] != "shore_scan" {
			t.Fatal("stale shore scan completed after reentry")
		}
		s("strike.ghost-link", saberShoreReport(1, 2, false, 1.05))
		if r.Snapshot().State["phase"] != "reach_bunker" {
			t.Fatal("fresh shore scan did not complete")
		}
		// Earned shore scan survives checkpoint retry.
		s("combat.report", map[string]any{"kind": "death", "solo": true})
		epoch := r.Snapshot().State["sceneEpoch"].(float64)
		s("strike.checkpoint.retry", map[string]any{"scene": "warsat", "epoch": epoch + 1})
		if r.Snapshot().State["phase"] != "reach_bunker" {
			t.Fatal("checkpoint retry lost earned shore scan")
		}
	})
}

func TestFallenSaberCarryRecoveryAndArcHall(t *testing.T) {
	t.Run("carry-recovery-batch-and-deposit-precedence", func(t *testing.T) {
		r, s := saberCarryTrial(t)
		s("strike.object", saberCarryObservation(7, 1, false, true))
		s("strike.carry.batch-complete", saberCarryBatch(7, 1))
		s("strike.object", saberCarryObservation(7, 2, true, false))
		s("strike.object", saberCarryObservation(7, 3, false, true))
		s("strike.carry.batch-complete", saberCarryBatch(7, 2))
		if saberRecoveryCount(r) != 0 {
			t.Fatal("unbound death or stale batch sequence triggered recovery")
		}
		s("strike.carry.batch-complete", saberCarryBatch(7, 3))
		s("strike.carry.batch-complete", saberCarryBatch(7, 3))
		if saberRecoveryCount(r) != 1 {
			t.Fatal("expected single carry recovery command")
		}
		// Same-batch deposit wins over carry destruction in either order.
		for _, deathFirst := range []bool{true, false} {
			dr, ds := saberCarryTrial(t)
			ds("strike.object", saberCarryObservation(7, 1, true, false))
			death := func() { ds("strike.object", saberCarryObservation(7, 2, false, true)) }
			deposit := func() {
				ds("strike.object", map[string]any{
					"name": "deposit", "sequence": 1, "generation": 7, "authorityGeneration": 7,
					"authorityInteractionRevision": 1, "authorityInteractionActive": false,
					"interactionRevision": 1, "interactionActive": true,
				})
			}
			if deathFirst {
				death()
				deposit()
			} else {
				deposit()
				death()
			}
			ds("strike.carry.batch-complete", saberCarryBatch(7, 2))
			if dr.Snapshot().State["phase"] != "reach_arena" || saberRecoveryCount(dr) != 0 {
				t.Fatal("same-batch deposit lost to carry destruction")
			}
		}
	})

	t.Run("arc-hall-waits-for-pickup-and-cancels-on-deposit", func(t *testing.T) {
		arcCount := func(r *game.Instance) int {
			n := 0
			for _, cmd := range r.Snapshot().Pending {
				if cmd.Type == "encounter.activate" && cmd.Objective == "arc_hall" {
					n++
				}
			}
			return n
		}
		r, s := saberCarryTrial(t)
		if arcCount(r) != 0 {
			t.Fatal("coolant destruction started arc_hall before pickup")
		}
		foreign := saberHeldCharge(1, false)
		delete(foreign, "parentPlayerSensor")
		s("strike.object", foreign)
		if arcCount(r) != 0 {
			t.Fatal("unadmitted charge pickup started arc_hall")
		}
		s("strike.object", saberHeldCharge(2, true))
		s("strike.object", saberHeldCharge(3, true))
		s("strike.observation.restarted", nil)
		s("strike.object", saberHeldCharge(1, true))
		if arcCount(r) != 1 {
			t.Fatal("pickup/reconnect did not emit arc_hall exactly once")
		}
		// Deposit cancels unpicked arc_hall.
		r2, s2 := saberCarryTrial(t)
		s2("strike.object", map[string]any{
			"name": "deposit", "sequence": 1, "generation": 7, "authorityGeneration": 7,
			"authorityInteractionRevision": 1, "authorityInteractionActive": false,
			"interactionRevision": 1, "interactionActive": true,
		})
		s2("strike.object", saberHeldCharge(1, true))
		if r2.Snapshot().State["phase"] != "reach_arena" || arcCount(r2) != 0 {
			t.Fatal("late pickup activated arc_hall after deposit")
		}
	})
}
