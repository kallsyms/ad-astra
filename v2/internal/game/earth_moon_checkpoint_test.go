package game_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func earthMoonRetry(t *testing.T, run *game.Instance, send func(string, map[string]any), cancellationRefreshes ...string) map[string]any {
	t.Helper()
	before := run.Snapshot().State
	phase := before["phase"]
	// None of this helper's eight new retry handlers existed in old journals.
	// An old factual solo death must not acquire a newly introduced reset.
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	if state := run.Snapshot().State; state["interrupted"] == true || state["phase"] != phase {
		t.Fatal("historical solo death acquired a new checkpoint interruption", state)
	}
	for _, data := range []map[string]any{
		{"kind": "death", "solo": true, "checkpointWipe": false},
		{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": false},
		{"kind": "death", "solo": false, "teamWipe": false, "checkpointWipe": false},
	} {
		send("combat.report", data)
		if state := run.Snapshot().State; state["interrupted"] == true || state["phase"] != phase {
			t.Fatal("ordinary respawn or surviving teammate restarted the mission", state)
		}
	}
	// A surviving/ revived participant cancels the four-second pre-reset wipe.
	// Only this admitted scene/epoch can release the script's interruption.
	send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": true})
	reviveHeld := run.Snapshot()
	for _, data := range []map[string]any{
		{"scene": "foreign", "epoch": reviveHeld.State["sceneEpoch"], "checkpointCancelled": true},
		{"scene": reviveHeld.State["scene"], "epoch": reviveHeld.State["sceneEpoch"].(float64) - 1, "checkpointCancelled": true},
	} {
		send("player.respawned", data)
		if state := run.Snapshot().State; state["interrupted"] != true || state["phase"] != phase {
			t.Fatal("foreign or old revive canceled an owned pending wipe", state)
		}
	}
	pending := run.Snapshot().Pending
	send("player.respawned", map[string]any{"checkpointCancelled": true})
	if state := run.Snapshot().State; state["interrupted"] != false || state["phase"] != phase ||
		state["sceneEpoch"] != reviveHeld.State["sceneEpoch"] || state["observationEpoch"] != reviveHeld.State["observationEpoch"] {
		t.Fatal("same-attempt revive reset encounter or left interruption orphaned", state)
	}
	assertStrikeCheckpointEffectsAppend(t, pending, run.Snapshot().Pending, cancellationRefreshes...)
	send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": true})
	held := run.Snapshot()
	if held.State["interrupted"] != true {
		t.Fatal("qualified full-party wipe did not hold encounter")
	}
	epoch := held.State["sceneEpoch"].(float64)
	for _, data := range []map[string]any{
		{"scene": held.State["scene"], "epoch": epoch},
		{"scene": "foreign", "epoch": epoch + 1},
		{"scene": held.State["scene"], "epoch": epoch + 2},
	} {
		send("strike.checkpoint.retry", data)
		if next := run.Snapshot(); !reflect.DeepEqual(next.State, held.State) || len(next.Pending) != len(held.Pending) {
			t.Fatal("old, foreign or skipped retry changed the checkpoint", data)
		}
	}
	event := game.Event{ID: "checkpoint-owned-retry", Type: "strike.checkpoint.retry",
		Data: map[string]any{"scene": held.State["scene"], "epoch": epoch + 1}}
	if err := run.Dispatch(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	next := run.Snapshot()
	if next.State["interrupted"] != false || next.State["sceneEpoch"] != epoch+1 || next.State["completed"] == true {
		t.Fatal("consecutive owned retry did not resume unfinished encounter", next.State)
	}
	if err := run.Dispatch(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(next, run.Snapshot()) {
		t.Fatal("duplicate retry changed state or emitted another allocation")
	}
	return before
}

func TestEarthLegacyCheckpointClearsFailedAttemptAndPreservesPublicFacts(t *testing.T) {
	for _, kind := range []string{"restoration", "dark-within", "warmind"} {
		t.Run(kind, func(t *testing.T) {
			var definition game.Definition
			switch kind {
			case "restoration":
				definition = game.RestorationDefinition()
			case "dark-within":
				definition, _ = game.BuiltinDefinition("dark-within")
			case "warmind":
				definition = game.WarmindDefinition()
			}
			trial := newOfflinePrimaryTrial(t, definition)
			trial.send("activity.created", nil)
			trial.send("activity.ready", nil)
			interact := func(sensor any) {
				for _, data := range []map[string]any{{"sensor": sensor}, {"incident": 2934}, {"incident": 2805}} {
					trial.send("interaction.evidence", data)
				}
			}
			var scene, entryPhase, entryEffect string
			switch kind {
			case "restoration":
				interact(true)
				trial.send("restoration.scan.elapsed", map[string]any{"stage": "return", "atUnixMilli": 28000})
				trial.send("restoration.scan.elapsed", map[string]any{"stage": "network", "atUnixMilli": 30000})
				interact(true)
				trial.send("sensor.signal", map[string]any{"sensor": "dock_entry"})
				for _, name := range []string{"dock_5", "dock_6"} {
					trial.send("encounter.state", map[string]any{"group": name, "state": 4})
					trial.send("encounter.state", map[string]any{"group": name, "state": 2})
				}
				scene, entryPhase, entryEffect = "dock13", "dock_combat", "restoration_checkpoint_entry"
			case "dark-within":
				trial.send("sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
				interact(true)
				trial.send("sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:14"})
				scene, entryPhase, entryEffect = "lunar", "deploy_ghost", "dark_checkpoint_entry"
			case "warmind":
				interact("sparrow_link")
				trial.send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
				interact("amplifier_ship")
				interact("amplifier_coast")
				interact("skywatch_terminal")
				trial.send("warmind.squad.state", map[string]any{"index": 30, "state": 4})
				trial.send("warmind.squad.state", map[string]any{"index": 30, "state": 2})
				scene, entryPhase, entryEffect = "terrestrial", "infiltrate_skywatch", "warmind_checkpoint_entry"
			}
			trial.send("strike.scene.ready", map[string]any{"id": scene})
			before := earthMoonRetry(t, trial.run, trial.send)
			trial.phase(entryPhase)
			state := trial.run.Snapshot().State
			if state["observationEpoch"] != before["observationEpoch"].(float64)+1 {
				t.Fatal("legacy reset retained the old observation scope")
			}
			if kind == "restoration" && (state["crashSiteInteracted"] != true || len(state["groups"].(map[string]any)) != 0 || state["archonSupports"] != nil) {
				t.Fatal("Restoration lost public scan or retained failed support facts", state)
			}
			if kind == "warmind" && (!reflect.DeepEqual(state["amplifiers"], before["amplifiers"]) || len(state["squads"].(map[string]any)) != 0 || state["pipeRoom"] != nil) {
				t.Fatal("Warmind lost public scans or retained failed pipe/defense facts", state)
			}
			found := 0
			for _, command := range trial.run.Snapshot().Pending {
				if command.Type == "encounter.activate" && command.Objective == entryEffect {
					found++
				}
			}
			if found != 1 {
				t.Fatal("owned reset did not emit exactly one cold entry", found)
			}
			if kind == "dark-within" {
				trial.send("combat.report", map[string]any{"kind": "kill", "encounter": "dark_wizard"})
				trial.phase("deploy_ghost")
				interact(true)
				trial.send("sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:14"})
				trial.phase("combat")
			} else if kind == "restoration" {
				for _, name := range []string{"dock_5", "dock_6"} {
					trial.send("encounter.state", map[string]any{"group": name, "state": 2})
				}
				trial.phase("dock_combat")
				for _, name := range []string{"dock_5", "dock_6"} {
					trial.send("encounter.state", map[string]any{"group": name, "state": 4})
					trial.send("encounter.state", map[string]any{"group": name, "state": 2})
				}
				trial.phase("archon_combat")
			} else {
				interact("skywatch_terminal")
				for _, index := range []int{30, 31, 32} {
					trial.send("warmind.squad.state", map[string]any{"index": index, "state": 2})
				}
				trial.phase("defend_wave_1")
				for _, index := range []int{30, 31, 32} {
					trial.send("warmind.squad.state", map[string]any{"index": index, "state": 4})
					trial.send("warmind.squad.state", map[string]any{"index": index, "state": 2})
				}
				trial.phase("defend_wave_2")
			}
		})
	}
}

func TestMoonWholeZoneRetryKeepsEarlierGatesAndReearnsLocalProgress(t *testing.T) {
	t.Run("worlds-grave", func(t *testing.T) {
		run, send := worldsGraveKeyTrial(t)
		worldsGraveDestroy(send, "kranox", false)
		worldsGravePickup(send, 17, nil)
		send("strike.scene.ready", map[string]any{"id": "grave"})
		send("strike.interaction", map[string]any{"name": "console"})
		chamberNightQuota(send, "sq_m3_thrall_intro", 1, 1, []int{2})
		before := earthMoonRetry(t, run, send)
		state := run.Snapshot().State
		if state["keyEarned"] != true || state["phase"] != "console" || state["ghostDeployed"] != false || state["defenseWave"] != float64(0) {
			t.Fatal("Grave retry lost earlier key or retained defense attempt", state)
		}
		chamberNightQuota(send, "sq_m3_push_a_c", 1, 99, []int{2})
		if run.Snapshot().State["phase"] != "console" {
			t.Fatal("old wave bypassed a fresh Ghost interaction")
		}
		send("strike.interaction", map[string]any{"name": "console", "epoch": before["sceneEpoch"]})
		if run.Snapshot().State["ghostDeployed"] == true {
			t.Fatal("old interaction restarted current defense")
		}
		send("strike.interaction", map[string]any{"name": "console"})
		if run.Snapshot().State["defenseWave"] != float64(1) {
			t.Fatal("fresh interaction did not restart first defense")
		}
	})
	t.Run("sword-crota", func(t *testing.T) {
		run, send := swordCrotaIntro(t)
		swordCrotaHeld(send, nil)
		before := earthMoonRetry(t, run, send)
		state := run.Snapshot().State
		if state["banukDefeated"] != true || state["phase"] != "clear-gatehouse" || state["introCleared"] != false || state["swordClaimed"] != false {
			t.Fatal("Gatehouse retry lost Banuk or retained relic/Prince progress", state)
		}
		swordCrotaHeld(send, map[string]any{"epoch": before["sceneEpoch"]})
		if run.Snapshot().State["swordClaimed"] == true {
			t.Fatal("old relic attachment bypassed fresh Gatehouse")
		}
	})
	t.Run("chamber-night", func(t *testing.T) {
		run, send := chamberNightReachTelthor(t)
		earthMoonRetry(t, run, send)
		state := run.Snapshot().State
		if state["movieRetired"] != true || state["phase"] != "find-ritual" || state["ritualReached"] != false || state["witchesCleared"] != false || state["wave"] != float64(0) || state["telthorDefeated"] != false {
			t.Fatal("Grave retry replayed the movie or retained Witches/Telthor", state)
		}
		send("strike.trigger", map[string]any{"name": "ritual-approach"})
		if run.Snapshot().State["phase"] != "kill-witches" {
			t.Fatal("reconstructed ritual approach cannot restart local combat")
		}
	})
	t.Run("shrine-oryx", func(t *testing.T) {
		run, send := shrineOryxReachBoss(t)
		send("strike.actor", map[string]any{"name": "sardok", "sequence": 1, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
		send("strike.actor", map[string]any{"name": "sardok", "sequence": 2, "generation": 1, "authorityGeneration": 1, "bodyVitality": 6, "retired": false})
		earthMoonRetry(t, run, send)
		state := run.Snapshot().State
		if state["frigorisDefeated"] != true || state["phase"] != "find-shrine" || state["ghostDeployed"] != false || state["reinforcements"] != float64(0) || state["coreLive"] != nil {
			t.Fatal("Shrine retry lost Baron or retained boss/core attempt", state)
		}
		send("strike.interaction", map[string]any{"name": "ghost"})
		if run.Snapshot().State["ghostDeployed"] == true {
			t.Fatal("fresh Ghost bypassed required chamber approach and combat")
		}
	})
	t.Run("dark-beyond", func(t *testing.T) {
		run, send := authoredMissionTrial(t, game.DarkBeyondDefinition())
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "accelerator"})
		send("strike.interaction", map[string]any{"name": "accelerator-scan"})
		for index, group := range []string{"sq_drop_initial", "sq_drop_d"} {
			chamberNightQuota(send, group, 1, index+1, []int{3, 1, 1, 1})
		}
		send("strike.scene.ready", map[string]any{"id": "anchor"})
		send("strike.interaction", map[string]any{"name": "anchor-scan"})
		send("strike.scene.ready", map[string]any{"id": "temple"})
		send("strike.interaction", map[string]any{"name": "dead-guardian"})
		send("dark-beyond.guardian-cinematic-retired", nil)
		for _, name := range darkBeyondHive {
			darkBeyondKill(send, name, 1)
		}
		earthMoonRetry(t, run, send)
		state := run.Snapshot().State
		if state["phase"] != "temple-hive" || state["acceleratorComplete"] != true || state["guardianMovieRetired"] != true || state["hiveCleared"] != false || state["wizardCleared"] != false {
			t.Fatal("Temple retry replayed earlier scans/movie or retained Hive clears", state)
		}
		for _, name := range darkBeyondHive {
			darkBeyondKill(send, name, 2)
		}
		if run.Snapshot().State["phase"] != "temple-court" {
			t.Fatal("fresh rebuilt Hive cannot advance court")
		}
	})
}

func TestLegacyReplacementObservationDoesNotResetEncounter(t *testing.T) {
	trial := restorationPopulationTrial(t)
	trial.send("activity.created", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "dock13"})
	before := trial.run.Snapshot().State
	trial.send("legacy.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "dock13"})
	state := trial.run.Snapshot().State
	groups := state["groups"].(map[string]any)
	if state["phase"] != before["phase"] || groups["dock_5"].(map[string]any)["cleared"] != true ||
		groups["dock_6"].(map[string]any)["cleared"] != true || state["crashSiteInteracted"] != true || state["observationEpoch"] != float64(1) {
		t.Fatal("transport replacement performed a checkpoint rollback", fmt.Sprint(state))
	}
}

func TestNewFistApproachAndArrayTerminalRequireExplicitWipe(t *testing.T) {
	t.Run("fist-approach", func(t *testing.T) {
		run, send := fistCrotaTrial(t)
		fistCrotaEarnBlade(send)
		send("strike.scene.ready", map[string]any{"id": "grotto"})
		if run.Snapshot().State["phase"] != "approach" {
			t.Fatal("earned Grotto entry did not expose approach")
		}
		earthMoonRetry(t, run, send)
		if state := run.Snapshot().State; state["phase"] != "approach" || state["bladeDefeated"] != true || state["bossStarted"] != false {
			t.Fatal("entry retry lost Blade or started unearned boss", state)
		}
	})
	t.Run("array-terminal", func(t *testing.T) {
		trial := newLastArrayPickupTrial(t)
		for serial := 1; serial <= 3; serial++ {
			trial.pickup(serial, nil)
		}
		trial.send("strike.scene.ready", map[string]any{"id": "array"})
		trial.send("last-array.monitor", map[string]any{"name": "station", "count": 1,
			"revision": trial.run.Snapshot().State["arrayMonitorRevision"]})
		for _, group := range []struct {
			name  string
			quota []int
		}{
			{"sq_fallen_controlentrance01", []int{3, 2}},
			{"sq_fallen_controlentrance_guards", []int{1, 1}},
		} {
			trial.send("strike.squad", map[string]any{"name": group.name, "authorityGeneration": 1,
				"generation": 1, "quota": group.quota, "consumedByTemplate": group.quota})
		}
		if trial.run.Snapshot().State["phase"] != "terminal" {
			t.Fatal("earned station clear did not expose terminal")
		}
		earthMoonRetry(t, trial.run, trial.send, "music-state")
		if state := trial.run.Snapshot().State; state["phase"] != "terminal" || state["recoveredGhosts"] != float64(3) || state["wave"] != float64(0) {
			t.Fatal("terminal retry lost public pickups or started unearned defense", state)
		}
	})
}

func earthMoonPendingWipeCancellation(t *testing.T, run *game.Instance, send func(string, map[string]any), heldInput func(), cancellationRefreshes ...string) {
	t.Helper()
	before := run.Snapshot().State
	send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": true})
	held := run.Snapshot()
	if held.State["interrupted"] != true {
		t.Fatal("qualified wipe did not hold encounter", held.State)
	}
	if heldInput != nil {
		heldInput()
	}
	for _, data := range []map[string]any{
		{"checkpointCancelled": true, "scene": "foreign", "epoch": held.State["sceneEpoch"]},
		{"checkpointCancelled": true, "scene": held.State["scene"], "epoch": held.State["sceneEpoch"].(float64) - 1},
	} {
		send("player.respawned", data)
		if run.Snapshot().State["interrupted"] != true {
			t.Fatal("foreign cancellation released pending wipe")
		}
	}
	pending := run.Snapshot().Pending
	send("player.respawned", map[string]any{"checkpointCancelled": true})
	after := run.Snapshot()
	for _, key := range []string{"phase", "scene", "sceneEpoch", "observationEpoch", "groups", "squads", "actors", "objects", "archonSupports", "pipeRoom", "pipeEncounters", "encounterInterrupted", "infiltrationInterrupted", "defenseInterrupted"} {
		if !reflect.DeepEqual(before[key], after.State[key]) {
			t.Fatalf("canceled wipe changed live %s: before=%v after=%v", key, before[key], after.State[key])
		}
	}
	if after.State["interrupted"] != false {
		t.Fatal("cancellation left the encounter interrupted", after.State)
	}
	assertStrikeCheckpointEffectsAppend(t, pending, after.Pending, cancellationRefreshes...)
}

func earthMoonWarmindInfiltration(t *testing.T) *offlinePrimaryTrial {
	t.Helper()
	trial := newOfflinePrimaryTrial(t, game.WarmindDefinition())
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	interact := func(sensor string) {
		for _, data := range []map[string]any{{"sensor": sensor}, {"incident": 2934}, {"incident": 2805}} {
			trial.send("interaction.evidence", data)
		}
	}
	interact("sparrow_link")
	trial.send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
	interact("amplifier_ship")
	interact("amplifier_coast")
	trial.send("strike.scene.ready", map[string]any{"id": "terrestrial"})
	trial.phase("infiltrate_skywatch")
	return trial
}

func TestEarthLegacySurvivorFinalClearAndCanceledWipeKeepLiveWitnesses(t *testing.T) {
	for _, refill := range []bool{false, true} {
		t.Run(fmt.Sprintf("restoration/refill=%v", refill), func(t *testing.T) {
			trial := restorationPopulationTrial(t)
			trial.send("activity.created", nil)
			trial.send("strike.scene.ready", map[string]any{"id": "dock13"})
			generation := 0
			if refill {
				restorationPopulationClearSupports(trial, 0)
				restorationPopulationBody(trial, 1, 6, nil)
				generation = 1
			} else {
				restorationPopulationGroup(trial, "archon_2", 2, 1)
			}
			for _, name := range restorationSupportNames {
				restorationPopulationGroup(trial, name, 4, generation)
			}
			for _, name := range restorationSupportNames[:2] {
				restorationPopulationGroup(trial, name, 2, generation)
			}
			earthMoonPendingWipeCancellation(t, trial.run, trial.send, func() {
				restorationPopulationGroup(trial, "archon_8", 2, generation)
			})
			trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": false, "checkpointWipe": false})
			// The last support's terminal is emitted once while its peer is dead.
			restorationPopulationGroup(trial, "archon_8", 2, generation)
			if refill {
				if len(restorationPopulationRefills(trial)) != 2 {
					t.Fatal("survivor's final refill clear was discarded")
				}
			} else {
				trial.phase("fallen_cleared")
			}
		})
	}
	t.Run("warmind/pipes", func(t *testing.T) {
		trial := earthMoonWarmindInfiltration(t)
		trial.send("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "state": 4})
		trial.send("warmind.pipe.monitor", map[string]any{"sensor": "pipe_spawn02", "present": true})
		trial.send("warmind.pipe.squad", map[string]any{"sensor": "pipe_room02a", "state": 4})
		trial.send("warmind.pipe.squad", map[string]any{"sensor": "pipe_room02a", "state": 2})
		trial.send("warmind.pipe.squad", map[string]any{"sensor": "pipe_room02b", "state": 3})
		earthMoonPendingWipeCancellation(t, trial.run, trial.send, func() {
			trial.send("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "state": 2})
			trial.send("warmind.pipe.squad", map[string]any{"sensor": "pipe_room02b", "state": 2})
		})
		trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": false, "checkpointWipe": false})
		trial.send("warmind.piperoom.state", map[string]any{"squad": "pipe_room", "state": 2})
		trial.send("warmind.pipe.squad", map[string]any{"sensor": "pipe_room02b", "state": 2})
		state := trial.run.Snapshot().State
		if state["pipeRoom"].(map[string]any)["opened"] != true || state["pipeEncounters"].(map[string]any)["reinforced"] != true {
			t.Fatal("survivor's final pipe clears were discarded", state)
		}
	})
	t.Run("warmind/defense", func(t *testing.T) {
		trial := earthMoonWarmindInfiltration(t)
		for _, data := range []map[string]any{{"sensor": "skywatch_terminal"}, {"incident": 2934}, {"incident": 2805}} {
			trial.send("interaction.evidence", data)
		}
		for _, index := range []int{30, 31, 32} {
			trial.send("warmind.squad.state", map[string]any{"index": index, "state": 4})
		}
		for _, index := range []int{30, 31} {
			trial.send("warmind.squad.state", map[string]any{"index": index, "state": 2})
		}
		earthMoonPendingWipeCancellation(t, trial.run, trial.send, func() {
			trial.send("warmind.squad.state", map[string]any{"index": 32, "state": 2})
		})
		trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": false, "checkpointWipe": false})
		trial.send("warmind.squad.state", map[string]any{"index": 32, "state": 2})
		trial.phase("defend_wave_2")
	})
}

func TestEarthMoonOlderHandlersCancelWithoutObservationRestart(t *testing.T) {
	t.Run("fist/boss", func(t *testing.T) {
		run, send := fistCrotaBossTrial(t)
		fistCrotaActor(send, "sardon", 1, 14, false, nil)
		earthMoonPendingWipeCancellation(t, run, send, nil)
	})
	t.Run("array/defense", func(t *testing.T) {
		trial := newLastArrayPickupTrial(t)
		for serial := 1; serial <= 3; serial++ {
			trial.pickup(serial, nil)
		}
		trial.send("strike.scene.ready", map[string]any{"id": "array"})
		trial.send("last-array.monitor", map[string]any{"name": "station", "count": 1,
			"revision": trial.run.Snapshot().State["arrayMonitorRevision"]})
		for _, group := range []struct {
			name  string
			quota []int
		}{
			{"sq_fallen_controlentrance01", []int{3, 2}},
			{"sq_fallen_controlentrance_guards", []int{1, 1}},
		} {
			trial.send("strike.squad", map[string]any{"name": group.name, "authorityGeneration": 1,
				"generation": 1, "quota": group.quota, "consumedByTemplate": group.quota})
		}
		trial.send("strike.interaction", map[string]any{"name": "terminal"})
		if state := trial.run.Snapshot().State; state["phase"] != "defense" || state["wave"] != float64(0) {
			t.Fatal("owned terminal did not wait for the outdoor assault monitor", state)
		}
		trial.send("last-array.monitor", map[string]any{"name": "assault", "count": 1,
			"revision": trial.run.Snapshot().State["arrayMonitorRevision"]})
		if state := trial.run.Snapshot().State; state["phase"] != "defense" || state["wave"] != float64(1) {
			t.Fatal("owned assault monitor did not begin defense wave one", state)
		}
		earthMoonPendingWipeCancellation(t, trial.run, trial.send, nil, "music-state")
	})
	t.Run("siege/vault", func(t *testing.T) {
		run, send := siegeWarmindBossTrial(t)
		earthMoonPendingWipeCancellation(t, run, send, nil)
	})
	t.Run("wakening/chamber", func(t *testing.T) {
		run, send := wakeningEarnWakers(t)
		earthMoonPendingWipeCancellation(t, run, send, nil)
	})
}
