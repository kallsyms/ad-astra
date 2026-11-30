package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func caydeStashBossCheckpointTrial(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, caydeStashDefinition(), caydeStashSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "blast"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ship"})
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ball"})
	trial.send("strike.squad", map[string]any{"name": "optional:elevator_squad", "authorityGeneration": 1, "generation": 1,
		"quota": []int{1, 1, 1, 1, 1, 1, 1}, "consumedByTemplate": []int{1, 1, 1, 1, 1, 1, 1}})
	lift := trial.runtime.Snapshot().State["liftRevision"]
	trial.send("cayde.lift.monitor", map[string]any{"name": "b:bottom", "revision": lift, "count": 1})
	trial.send("cayde.lift.monitor", map[string]any{"name": "b:top", "revision": lift, "count": 1})
	trial.send("strike.trigger", map[string]any{"name": "goto-bridge"})
	revision := trial.runtime.Snapshot().State["scanRevision"]
	trial.send("strike.ghost-link", map[string]any{"name": "gantry-ghost", "authorityRevision": revision,
		"restartRevision": revision, "scanning": false, "normalizedProgress": 1})
	trial.send("strike.trigger", map[string]any{"name": "checkpoint"})
	trial.send("strike.trigger", map[string]any{"name": "goto-boss"})
	if state := trial.runtime.Snapshot().State; state["phase"] != "boss" || state["bridgePowered"] != true ||
		state["climbCheckpoint"] != true || state["bossDead"] != false {
		t.Fatal("fixture did not earn the actual Echo boundary", state)
	}
	return trial
}

func TestCaydeStashBossCheckpointUsesInstalledSpawnAndColdAuthority(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/cayde-stash-spawn-groups.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Current int32 `json:"resident_current"`
		Groups  []struct {
			Name string `json:"name"`
			Raw  string `json:"raw_hex"`
		} `json:"spawn_groups"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	var spawn uint32
	for _, group := range fixture.Groups {
		if group.Name != "boss" {
			continue
		}
		row, err := hex.DecodeString(group.Raw)
		if err != nil || len(row) != 48 {
			t.Fatal("invalid independent installed boss spawn", err)
		}
		spawn = binary.BigEndian.Uint32(row[32:36])
	}
	definition := caydeStashDefinition()
	checkpoint, err := checkpointDefinitionFor(definition, "spire", "boss")
	if err != nil || spawn == 0 || checkpoint.Scene.Index != fixture.Current ||
		checkpoint.Scene.SpawnGroupName != spawn || checkpoint.Scene.EntryPhaseIndex != 3 {
		t.Fatal("Echo recovery borrowed a lower/future spawn or lacked a policy", checkpoint, err)
	}
	for _, phase := range []string{"spire", "elevator", "bridge", "scan", "climb", "cache", "mission_complete"} {
		if _, err := checkpointDefinitionFor(definition, "spire", phase); err == nil {
			t.Fatal("boss reset acquired ordinary travel/completed phase", phase)
		}
	}
	body, err := definition.Checkpoints.Generate("spire")
	if err != nil {
		t.Fatal(err)
	}
	stream, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range stream.Records {
		if record.Key.Variant != 16 {
			continue
		}
		life, err := readActivityLifetimeRecord(record.initialSensorRecord)
		if err != nil || life.Phase != ActivityLifetimeInitial || life.MapBubble != 1 ||
			life.SpawnOverrideSlice != fixture.Current || life.SpawnGroupName != spawn {
			t.Fatal("cold checkpoint borrowed readiness or wrong spawn", life, err)
		}
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Role: SelectedAccountPrimaryStream}
	if err := definition.Checkpoints.Reset(core, "spire"); err != nil {
		t.Fatal(err)
	}
	boss := earnedCheckpointSensor(t, definition.Catalog, caydeStashBall, "boss_squad__boss", 2)
	cache := earnedCheckpointSensor(t, definition.Catalog, caydeStashMission, "get_item_ball_phase.pf_placement_button_loot._object", 4)
	if core.MissionAuthority[boss].(ActorSensorState).Enabled || core.MissionAuthority[cache].(ObjectInitialState).Enabled {
		t.Fatal("cold reset allocated Echo or authorized unearned cache before script/readiness")
	}
}

func TestCaydeStashBossCheckpointRestoresEarnedAscentAndRejectsOldTerminals(t *testing.T) {
	t.Parallel()
	trial := caydeStashBossCheckpointTrial(t)
	ttkRestriction(t, trial, 8, true)
	ttkCancelledWipe(t, trial)
	before := trial.runtime.Snapshot().State
	oldEpoch, oldObservation := before["sceneEpoch"], before["observationEpoch"]
	trial.death() // Independently decoded native player death, not an enemy terminal.
	core, _ := trial.resetRetry(8)
	state := trial.runtime.Snapshot().State
	if state["phase"] != "boss" || state["bridgePowered"] != true || state["climbCheckpoint"] != true || state["bossDead"] != false {
		t.Fatal("reset lost the earned bridge/ascent or skipped Echo", state)
	}
	boss := earnedCheckpointSensor(t, "cayde-stash", caydeStashBall, "boss_squad__boss", 2)
	cache := earnedCheckpointSensor(t, "cayde-stash", caydeStashMission, "get_item_ball_phase.pf_placement_button_loot._object", 4)
	if !core.MissionAuthority[boss].(ActorSensorState).Enabled || core.MissionAuthority[cache].(ObjectInitialState).Enabled {
		t.Fatal("owned retry did not rearm only the unfinished Echo")
	}
	life := core.MissionAuthority[StorySensorKey{storyCommonRegistry, 16, 3}].(ActivityLifetimeState)
	if life.PhaseIndex != 3 || life.MapBubble != 1 || life.SpawnOverrideSlice != 8 || life.SpawnGroupName != 0xf2714b62 {
		t.Fatal("restored objective lifetime lost the qualified boss spawn", life)
	}
	for _, kind := range []string{"strike.actor.killed", "strike.actor"} {
		trial.send(kind, map[string]any{"name": "echo", "epoch": oldEpoch, "observationEpoch": oldObservation,
			"authorityGeneration": 4, "generation": 4, "killed": true, "requiresDeathWitness": true, "bodyVitality": 0, "retired": false})
	}
	if trial.runtime.Snapshot().State["phase"] != "boss" {
		t.Fatal("old-scene terminal completed replacement Echo")
	}
	trial.killFixed(8, "echo")
	ttkRestriction(t, trial, 8, false)
	if trial.runtime.Snapshot().State["phase"] != "cache" {
		t.Fatal("new legitimate Echo terminal could not earn cache")
	}
}
