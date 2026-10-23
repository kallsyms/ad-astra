package game_test

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// A retained music refresh is presentation authority, not population admission.
// Check the entire append so an unexpected gameplay effect cannot hide behind
// a music prefix or an encounter-only count.
func assertStrikeCheckpointEffectsAppend(t *testing.T, before, after []game.Command, objectives ...string) {
	t.Helper()
	if len(after) < len(before) || !slices.Equal(before, after[:len(before)]) {
		t.Fatal("checkpoint changed previously pending effects", before, after)
	}
	if len(after)-len(before) != len(objectives) {
		t.Fatal("checkpoint appended effects beyond the exact expected refreshes", after[len(before):], objectives)
	}
	for index, objective := range objectives {
		command := after[len(before)+index]
		command.ID, command.IssuedAtUnixMilli = "", 0
		if command != (game.Command{Type: "encounter.activate", Objective: objective}) {
			t.Fatal("checkpoint emitted an unexpected effect", command, objective)
		}
	}
}

// A truthful solo death is not necessarily a checkpoint wipe. Drive each
// production strike into a real first combat boundary, then distinguish normal
// respawn, a surviving party, and the runtime's explicitly qualified team wipe.
func TestStrikeDeathUsesQualifiedCheckpointWipe(t *testing.T) {
	type retiredPresentationField struct {
		name          string
		before, after any
	}
	presentation := map[string]struct {
		ordinaryRespawn []string
		cancellation    []string
		revive          []string
		retired         []retiredPresentationField
	}{
		"will-of-crota":        {ordinaryRespawn: []string{"music-state"}, cancellation: []string{"music-state"}, revive: []string{"music-state"}},
		"fallen-saber":         {cancellation: []string{"music-state"}, revive: []string{"strike.carry.changed", "music-state"}, retired: []retiredPresentationField{{"musicIntroActive", true, false}}},
		"fallen-saber-sleeper": {revive: []string{"strike.carry.changed"}},
		"blighted-chalice":     {revive: []string{"strike.carry.changed"}},
		"summoning-pits":       {cancellation: []string{"pits_music_gate"}, revive: []string{"pits_music_gate"}},
		"winters-run":          {cancellation: []string{"music"}, revive: []string{"music"}},
		"echo-chamber":         {cancellation: []string{"music"}, revive: []string{"strike.carry.changed", "music"}, retired: []retiredPresentationField{{"musicIntroRetired", nil, true}}},
		"undying":              {ordinaryRespawn: []string{"music-state"}, cancellation: []string{"music-state"}, revive: []string{"music-state"}},
		"sunless":              {retired: []retiredPresentationField{{"musicMode", "arrival", "stop"}}},
	}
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
			music := presentation[trial.name]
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
			afterOrdinaryRespawn := runtime.Snapshot()
			assertStrikeCheckpointEffectsAppend(t, ordinary.Pending, afterOrdinaryRespawn.Pending, music.ordinaryRespawn...)
			if !reflect.DeepEqual(ordinary.State, afterOrdinaryRespawn.State) {
				t.Fatal("ordinary respawn changed the surviving encounter", ordinary.State, afterOrdinaryRespawn.State)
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
			// Accepted interruption may retire a finite presentation passage.
			marked := runtime.Snapshot()
			markedState := marked.State
			for _, field := range music.retired {
				if !reflect.DeepEqual(beforeWipe[field.name], field.before) || !reflect.DeepEqual(markedState[field.name], field.after) {
					t.Fatal("wipe did not retire exactly the earned presentation passage", field.name, beforeWipe[field.name], markedState[field.name])
				}
				beforeWipe[field.name] = field.after
			}
			send("player.respawned", map[string]any{"scene": "foreign-scene", "epoch": markedState["sceneEpoch"], "checkpointCancelled": true})
			assertPhase(true)
			foreign := runtime.Snapshot()
			assertStrikeCheckpointEffectsAppend(t, marked.Pending, foreign.Pending)
			if !reflect.DeepEqual(marked.State, foreign.State) {
				t.Fatal("foreign cancellation changed interrupted encounter or presentation", marked.State, foreign.State)
			}
			send("player.respawned", map[string]any{"scene": markedState["scene"], "epoch": markedState["sceneEpoch"], "checkpointCancelled": true})
			assertPhase(false)
			cancelled := runtime.Snapshot()
			assertStrikeCheckpointEffectsAppend(t, foreign.Pending, cancelled.Pending, music.cancellation...)
			afterCancellation := cancelled.State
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
			beforeRevive := runtime.Snapshot()
			send("player.respawned", map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"]})
			assertPhase(false)
			assertStrikeCheckpointEffectsAppend(t, beforeRevive.Pending, runtime.Snapshot().Pending, music.revive...)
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
			assertStrikeCheckpointEffectsAppend(t, ordinaryDeath.Pending, ordinaryRespawn.Pending)
			if !reflect.DeepEqual(before, ordinaryRespawn.State) {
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
			var music []string
			switch name {
			case "saber-download", "saber-carry":
				music = []string{"music-state"}
			case "echo-walls-window":
				music = []string{"music"}
			}
			assertStrikeCheckpointEffectsAppend(t, pending.Pending, after.Pending, music...)
			if !reflect.DeepEqual(before, after.State) {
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
