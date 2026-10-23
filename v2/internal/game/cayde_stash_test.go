package game

import (
	"fmt"
	"testing"
)

type caydeStashTrial struct {
	t        *testing.T
	runtime  *Instance
	sequence int
}

func newCaydeStashTrial(t *testing.T) *caydeStashTrial {
	t.Helper()
	runtime, err := OpenDefinition(t.Context(), t.Name(), "guardian", CaydeStashDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &caydeStashTrial{t: t, runtime: runtime}
	trial.send("activity.created", nil)
	return trial
}

func (trial *caydeStashTrial) send(kind string, fields map[string]any) {
	trial.t.Helper()
	trial.sequence++
	state := trial.runtime.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.sequence}
	for k, v := range fields {
		data[k] = v
	}
	if err := trial.runtime.Dispatch(trial.t.Context(), Event{ID: fmt.Sprint(trial.sequence), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *caydeStashTrial) phase(want string) {
	trial.t.Helper()
	if got := trial.runtime.Snapshot().State["phase"]; got != want {
		trial.t.Fatalf("phase=%v, want %s", got, want)
	}
}

func (trial *caydeStashTrial) scan() {
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "blast"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ship"})
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ball"})
	trial.send("strike.squad", map[string]any{"name": "optional:elevator_squad", "authorityGeneration": 1, "generation": 1,
		"quota": []int{1, 1, 1, 1, 1, 1, 1}, "consumedByTemplate": []int{1, 1, 1, 1, 1, 1, 1}})
	revision := trial.runtime.Snapshot().State["liftRevision"]
	trial.send("cayde.lift.monitor", map[string]any{"name": "a:bottom", "revision": revision, "count": 1})
	trial.send("cayde.lift.monitor", map[string]any{"name": "a:top", "revision": revision, "count": 1})
	trial.send("strike.trigger", map[string]any{"name": "goto-bridge"})
	trial.phase("scan")
}

func (trial *caydeStashTrial) ghost(revision int, progress float64) {
	trial.send("strike.ghost-link", map[string]any{"name": "gantry-ghost", "authorityRevision": revision, "restartRevision": revision, "scanning": false, "normalizedProgress": progress})
}

func (trial *caydeStashTrial) actor(body int, retired bool) {
	trial.send("strike.actor", map[string]any{"name": "echo", "authorityGeneration": 7, "generation": 7, "bodyVitality": body, "retired": retired})
}

func TestCaydeStashRequiresCurrentScanEchoAndCache(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.scan()
	trial.send("strike.trigger", map[string]any{"name": "goto-boss"})
	trial.send("strike.interaction", map[string]any{"name": "cache"})
	trial.phase("scan")
	trial.ghost(2, 1)
	trial.ghost(1, .9)
	trial.phase("scan")
	trial.ghost(1, 1.02)
	trial.phase("climb")
	trial.send("strike.trigger", map[string]any{"name": "goto-boss"})
	trial.phase("boss")
	trial.actor(0, true)
	trial.phase("boss")
	trial.actor(9, false)
	trial.send("strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.phase("boss")
	trial.actor(0, true)
	trial.phase("cache")
	trial.send("strike.interaction", map[string]any{"name": "cache", "observationEpoch": 99})
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("cache")
	trial.send("strike.interaction", map[string]any{"name": "cache"})
	trial.phase("mission_complete")
	trial.send("strike.interaction", map[string]any{"name": "cache"})
	counts := map[string]int{}
	for _, c := range trial.runtime.Snapshot().Pending {
		counts[c.Type]++
	}
	if counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 || counts["activity.xp"] != 0 || counts["inventory.grant"] != 0 {
		trial.t.Fatalf("unexpected earned award commands %v", counts)
	}
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("postgame")
}

func TestCaydeStashReconnectRearmsScanOnlyAfterFreshScene(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.scan()
	before := trial.runtime.Snapshot()
	trial.send("strike.observation.restarted", nil)
	trial.send("activity.ready", nil)
	trial.ghost(1, 1)
	if len(trial.runtime.Snapshot().Pending) != len(before.Pending) || trial.runtime.Snapshot().State["scene"] != "" {
		t.Fatal("replacement projected before actual scene admission")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	trial.ghost(1, 1)
	trial.phase("scan")
	trial.ghost(2, 1)
	trial.phase("climb")
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	trial.phase("climb")
	if trial.runtime.Snapshot().State["bridgePowered"] != true {
		t.Fatal("reconnection lost the earned physical scan")
	}
}

func TestCaydeStashRejectsForeignApproachAndUnwitnessedEcho(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "blast"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ship", "scene": "spire"})
	trial.phase("approach")
	trial = newCaydeStashTrial(t)
	trial.scan()
	trial.ghost(1, 1)
	trial.send("strike.trigger", map[string]any{"name": "goto-boss"})
	trial.send("strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.actor(0, true)
	trial.phase("boss")
	trial.send("strike.actor", map[string]any{"name": "echo", "authorityGeneration": 7, "generation": 6, "bodyVitality": 9, "retired": false})
	trial.actor(0, true)
	trial.phase("boss")
}

func TestCaydeStashRecoveryRepublishesEarnedObjectiveAfterActualScene(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "blast"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ship"})
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ball"})
	trial.phase("elevator")
	before := trial.runtime.Snapshot()
	trial.send("strike.observation.restarted", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.trigger", map[string]any{"name": "goto-boss"})
	if len(trial.runtime.Snapshot().Pending) != len(before.Pending) {
		t.Fatal("recovery projected before actual scene admission")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	trial.phase("elevator")
	count := 0
	for _, command := range trial.runtime.Snapshot().Pending[len(before.Pending):] {
		if command.Type == "objective.activate" {
			if command.Objective != "elevator" {
				t.Fatal("recovery advanced to an unearned objective", command.Objective)
			}
			count++
		}
	}
	if count != 1 {
		t.Fatal("fresh scene lost the earned objective/lifetime", count)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	if trial.runtime.Snapshot().State["bridgePowered"] != false {
		t.Fatal("recovery invented the physical scan")
	}
}

func TestCaydeStashClimbSpawnAdvancesOnlyOnceAfterRealCheckpoint(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.scan()
	trial.send("strike.trigger", map[string]any{"name": "checkpoint"})
	if trial.runtime.Snapshot().State["climbCheckpoint"] == true {
		t.Fatal("checkpoint advanced before the physical scan")
	}
	trial.ghost(1, 1)
	before := trial.runtime.Snapshot()
	trial.send("strike.trigger", map[string]any{"name": "checkpoint"})
	trial.send("strike.trigger", map[string]any{"name": "checkpoint"})
	if trial.runtime.Snapshot().State["climbCheckpoint"] != true {
		t.Fatal("actual climb checkpoint was lost")
	}
	commands := trial.runtime.Snapshot().Pending[len(before.Pending):]
	if len(commands) != 2 || commands[0].Type != "encounter.activate" || commands[0].Objective != "presentation/dont-look-down" ||
		commands[1].Type != "objective.activate" || commands[1].Objective != "climb" {
		t.Fatal("checkpoint did not publish its once-only speech and exactly one earned recovery lifetime", commands)
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	if trial.runtime.Snapshot().State["climbCheckpoint"] != true || trial.runtime.Snapshot().State["bridgePowered"] != true {
		t.Fatal("replacement lost earned climb recovery")
	}
}

func TestCaydeStashBossRecoveryRequiresCheckpointWipeClassification(t *testing.T) {
	for _, solo := range []bool{false, true} {
		t.Run(fmt.Sprintf("solo=%v", solo), func(t *testing.T) {
			trial := newCaydeStashTrial(t)
			trial.scan()
			trial.ghost(1, 1)
			trial.send("strike.trigger", map[string]any{"name": "checkpoint"})
			trial.send("strike.trigger", map[string]any{"name": "goto-boss"})
			trial.phase("boss")
			before := trial.runtime.Snapshot().State
			oldEpoch, oldObservation := before["sceneEpoch"], before["observationEpoch"]
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "teamWipe": false, "checkpointWipe": false})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("ordinary solo death overrode explicit checkpointWipe=false")
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": solo, "teamWipe": !solo, "checkpointWipe": true})
			if trial.runtime.Snapshot().State["interrupted"] != true {
				t.Fatal("qualified wipe did not interrupt the Echo encounter")
			}
			trial.send("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch})
			if trial.runtime.Snapshot().State["interrupted"] != true {
				t.Fatal("same-epoch retry bypassed reset")
			}
			trial.send("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch.(float64) + 1})
			state := trial.runtime.Snapshot().State
			if state["interrupted"] != false || state["phase"] != "boss" || state["bridgePowered"] != true ||
				state["climbCheckpoint"] != true || state["bossDead"] != false {
				t.Fatal("retry lost earned ascent or invented an Echo death", state)
			}
			trial.send("strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": 7,
				"killed": true, "requiresDeathWitness": true, "epoch": oldEpoch, "observationEpoch": oldObservation})
			trial.send("strike.actor", map[string]any{"name": "echo", "authorityGeneration": 7, "generation": 7,
				"bodyVitality": 0, "retired": false, "epoch": oldEpoch, "observationEpoch": oldObservation})
			trial.send("strike.interaction", map[string]any{"name": "cache"})
			trial.phase("boss")
			trial.actor(9, false)
			trial.send("strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": 7,
				"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
			trial.actor(0, true)
			trial.phase("cache")
			trial.send("strike.interaction", map[string]any{"name": "cache"})
			trial.phase("mission_complete")
		})
	}
}
