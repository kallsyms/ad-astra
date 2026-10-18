package game_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// A truthful solo death is not necessarily a checkpoint wipe. Drive each
// production strike into a real first combat boundary, then distinguish normal
// respawn, a surviving party, and the runtime's explicitly qualified team wipe.
func TestStrikeDeathUsesQualifiedCheckpointWipe(t *testing.T) {
	type step struct {
		kind string
		data map[string]any
	}
	scene := func(id string) step { return step{"strike.scene.ready", map[string]any{"id": id}} }
	interaction := func(name string) step { return step{"strike.interaction", map[string]any{"name": name}} }
	for _, trial := range []struct {
		name       string
		definition game.Definition
		steps      []step
		phase      string
	}{
		{"devils-lair", game.DevilsLairDefinition(), []step{{"strike.route.arrived", map[string]any{"id": "refinery", "epoch": 1}}}, "barrier"},
		{"will-of-crota", game.WillOfCrotaDefinition(), []step{scene("terrestrial")}, "indoor"},
		{"fallen-saber", game.FallenSaberDefinition(), []step{scene("warsat")}, "warsat_await_ghost"},
		{"fallen-saber-sleeper", game.FallenSaberSleeperQuestDefinition(), []step{scene("warsat")}, "warsat_await_ghost"},
		{"shadow-thief", game.ShadowThiefDefinition(), []step{scene("warrens")}, "warrens"},
		{"blighted-chalice", game.BlightedChaliceDefinition(), []step{scene("pits")}, "opening-taken"},
		{"nexus", game.NexusDefinition(), []step{scene("engineering")}, "servitors"},
		{"summoning-pits", game.SummoningPitsDefinition(), []step{scene("gatehouse"), interaction("gate-ghost")}, "gate-defense"},
		{"winters-run", game.WintersRunDefinition(), []step{scene("dock")}, "dock_clear"},
		{"winters-run-taken", game.WintersRunTakenDefinition(), []step{scene("dock")}, "dock_clear"},
		{"echo-chamber", game.EchoChamberDefinition(), []step{scene("campus")}, "guards"},
		{"dust-palace", game.DustPalaceDefinition(), []step{scene("palace")}, "deploy-ghost"},
		{"dust-palace-taken", game.DustPalaceTakenDefinition(), []step{scene("palace")}, "deploy-ghost"},
		{"cerberus", game.CerberusVaeIIIDefinition(), []step{scene("mesa"), interaction("garage"), scene("trenchworks")}, "guards"},
		{"cerberus-taken", game.CerberusVaeIIITakenDefinition(), []step{scene("mesa"), interaction("garage"), scene("trenchworks")}, "outpost-wave-1"},
		{"undying", game.UndyingMindDefinition(), []step{scene("lower")}, "lower-initial"},
		{"undying-taken", game.UndyingMindTakenDefinition(false), []step{scene("lower")}, "lower-initial"},
		{"undying-hunger-pangs", game.UndyingMindTakenDefinition(true), []step{scene("lower")}, "lower-initial"},
		{"sunless", game.SunlessCellDefinition(), []step{scene("founts")}, "founts"},
		{"sunless-sword", game.SunlessCellSwordQuestDefinition(), []step{scene("founts")}, "founts"},
		{"shield", game.ShieldBrothersDefinition(), []step{scene("hold")}, "tank"},
		{"shield-chaperone", game.ShieldBrothersShotgunQuestDefinition(), []step{scene("hold")}, "tank"},
	} {
		t.Run(trial.name, func(t *testing.T) {
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", trial.definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			serial := 0
			send := func(kind string, data map[string]any) game.Event {
				t.Helper()
				serial++
				values := map[string]any{}
				for key, value := range data {
					values[key] = value
				}
				state := runtime.Snapshot().State
				for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
					if _, exists := values[key]; !exists {
						values[key] = state[field]
					}
				}
				values["sequence"] = serial
				event := game.Event{ID: fmt.Sprint(serial), Type: kind, Data: values}
				if err := runtime.Dispatch(t.Context(), event); err != nil {
					t.Fatal(err)
				}
				return event
			}
			assertPhase := func(interrupted bool) {
				t.Helper()
				state := runtime.Snapshot().State
				if state["phase"] != trial.phase || state["interrupted"] != interrupted {
					t.Fatal("death changed encounter incorrectly", state)
				}
			}
			initial := runtime.Snapshot()
			send("activity.created", nil)
			send("activity.ready", nil)
			for _, next := range trial.steps {
				send(next.kind, next.data)
			}
			assertPhase(false)
			send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": false})
			assertPhase(false)
			send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": false})
			assertPhase(false)
			send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": false, "checkpointWipe": false})
			assertPhase(false)
			ordinary := runtime.Snapshot()
			send("player.respawned", map[string]any{"scene": ordinary.State["scene"], "epoch": ordinary.State["sceneEpoch"]})
			if after := runtime.Snapshot(); !reflect.DeepEqual(ordinary.State, after.State) || len(after.Pending) != len(ordinary.Pending) {
				t.Fatal("ordinary respawn changed the surviving encounter", ordinary.State, after.State)
			}
			beforeWipe := runtime.Snapshot().State
			wipe := send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": true})
			assertPhase(true)
			beforeDuplicate := runtime.Snapshot()
			if err := runtime.Dispatch(t.Context(), wipe); err != nil {
				t.Fatal(err)
			}
			if runtime.Snapshot().Revision != beforeDuplicate.Revision {
				t.Fatal("duplicate wipe advanced the durable runtime")
			}
			if runtime.Snapshot().Revision <= initial.Revision {
				t.Fatal("production activity did not execute")
			}
			// A precommit revive cancels only interruption. Native populations,
			// carry authorization and observation epochs remain the same attempt.
			markedState := runtime.Snapshot().State
			send("player.respawned", map[string]any{"scene": "foreign-scene", "epoch": markedState["sceneEpoch"], "checkpointCancelled": true})
			assertPhase(true)
			send("player.respawned", map[string]any{"scene": markedState["scene"], "epoch": markedState["sceneEpoch"], "checkpointCancelled": true})
			assertPhase(false)
			afterCancellation := runtime.Snapshot().State
			beforeWipe["stats"] = afterCancellation["stats"] // The real death still counts.
			if !reflect.DeepEqual(beforeWipe, afterCancellation) {
				t.Fatal("precommit cancellation changed live encounter state", beforeWipe, afterCancellation)
			}
			send("combat.report", map[string]any{"kind": "death", "teamWipe": true, "checkpointWipe": true})
			state := runtime.Snapshot().State
			send("player.respawned", map[string]any{"scene": "foreign-scene", "epoch": state["sceneEpoch"]})
			assertPhase(true)
			send("player.respawned", map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"].(float64) - 1})
			assertPhase(true)
			populationCommands := func() int {
				count := 0
				for _, command := range runtime.Snapshot().Pending {
					if command.Type == "encounter.activate" && command.Objective != "strike.carry.changed" {
						count++
					}
				}
				return count
			}
			beforeRevive := populationCommands()
			send("player.respawned", map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"]})
			assertPhase(false)
			if populationCommands() != beforeRevive {
				t.Fatal("qualified revive restarted a live population")
			}
		})
	}
}

func TestStrikeCancellationPreservesActiveMechanics(t *testing.T) {
	for _, name := range []string{"saber-download", "saber-carry", "chalice-husk", "echo-walls-window"} {
		t.Run(name, func(t *testing.T) {
			var runtime *game.Instance
			var send func(string, map[string]any)
			switch name {
			case "saber-download":
				runtime, send = saberCaptureTrial(t)
			case "saber-carry":
				runtime, send = saberCarryTrial(t)
			case "chalice-husk":
				runtime, send = chaliceHuskTrial(t, 2)
			case "echo-walls-window":
				trial := newEchoWallTrial(t)
				runtime, send = trial.instance, trial.send
				if state := runtime.Snapshot().State; state["bossWindowOpen"] != true || state["bossWallsAllocated"] != true {
					t.Fatal("cancellation trial lacks live walls and an earned damage window", state)
				}
			}
			before := runtime.Snapshot().State
			send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": false})
			ordinaryDeath := runtime.Snapshot()
			send("player.respawned", map[string]any{"scene": before["scene"], "epoch": before["sceneEpoch"]})
			ordinaryRespawn := runtime.Snapshot()
			before["stats"] = ordinaryRespawn.State["stats"]
			if !reflect.DeepEqual(before, ordinaryRespawn.State) || len(ordinaryRespawn.Pending) != len(ordinaryDeath.Pending) {
				t.Fatal("ordinary teammate respawn changed the surviving attempt", before, ordinaryRespawn.State)
			}
			send("combat.report", map[string]any{"kind": "death", "teamWipe": true, "checkpointWipe": true})
			pending := runtime.Snapshot()
			if pending.State["interrupted"] != true {
				t.Fatal("qualified all-dead event did not pause the current attempt")
			}
			for key, value := range before {
				if key != "stats" && key != "interrupted" && !reflect.DeepEqual(pending.State[key], value) {
					t.Fatal("pending reset destructively changed live mechanics", key, value, pending.State[key])
				}
			}
			send("player.respawned", map[string]any{"scene": before["scene"], "epoch": before["sceneEpoch"], "checkpointCancelled": true})
			after := runtime.Snapshot()
			before["stats"] = after.State["stats"]
			if !reflect.DeepEqual(before, after.State) || len(after.Pending) != len(pending.Pending) {
				t.Fatal("cancelled reset changed observations, timers, carries or native outbox", before, after.State)
			}
		})
	}
}

func TestDevilsLairCancellationPreservesRealPopulationWitnesses(t *testing.T) {
	for _, boss := range []bool{false, true} {
		t.Run(fmt.Sprint(boss), func(t *testing.T) {
			var h *strikeHarness
			if boss {
				h = reinforcementBoss(t, nil)
				h.state("sq_bossbattle_boss01", 4)
				vitality(h, 1, 11)
			} else {
				h = newStrike(t, nil)
				h.startRefinery()
				h.clear(strikeStages[0][0])
				h.state(strikeStages[0][1], 4)
			}
			before := h.i.Snapshot().State
			h.send("combat.report", map[string]any{"kind": "death", "teamWipe": true, "checkpointWipe": true})
			if boss {
				vitality(h, 2, 5)
				h.state("sq_bossbattle_boss01", 2)
			} else {
				h.state(strikeStages[0][1], 2)
			}
			pending := h.i.Snapshot()
			for _, field := range []string{"squads", "stage", "phase", "sepiksHealthSequence", "sepiksReinforcements"} {
				if !reflect.DeepEqual(before[field], pending.State[field]) {
					t.Fatal("precommit telemetry destroyed live Lair witness", field, before[field], pending.State[field])
				}
			}
			h.send("player.respawned", map[string]any{"scene": h.scene, "epoch": h.epoch, "checkpointCancelled": true})
			after := h.i.Snapshot()
			before["stats"] = after.State["stats"]
			if !reflect.DeepEqual(before, after.State) || len(after.Pending) != len(pending.Pending) {
				t.Fatal("Lair cancellation reconstructed live actors or lost earned observations", before, after.State)
			}
		})
	}
}
