package game

import "testing"

func caydeStashAVEffectCount(trial *caydeStashTrial, id string) int {
	count := 0
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == id {
			count++
		}
	}
	return count
}

func TestCaydeStashAVAdmissionsDoNotReplayFiniteIntroOrNarrative(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "blast"})
	if trial.runtime.Snapshot().State["musicStage"] != "approach" || caydeStashAVEffectCount(trial, "wave/blast-entry") != 1 {
		t.Fatal("fresh playable admission lost its source ground population/intro")
	}
	before := len(trial.runtime.Snapshot().Pending)
	trial.send("strike.observation.restarted", nil)
	if len(trial.runtime.Snapshot().Pending) != before {
		t.Fatal("transport replacement stopped music before fresh admission")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "blast"})
	trial.send("strike.scene.ready", map[string]any{"id": "route-0"})
	if trial.runtime.Snapshot().State["musicStage"] != "stopped" {
		t.Fatal("committed unrelated resident retained mission music")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "blast"})
	if trial.runtime.Snapshot().State["musicStage"] != "travel" || caydeStashAVEffectCount(trial, "presentation/taken-arrival") != 1 ||
		caydeStashAVEffectCount(trial, "wave/blast-entry") != 1 {
		t.Fatal("region return replayed finite entry intent")
	}
	trial.send("strike.trigger", map[string]any{"name": "goto-ship"})
	trial.send("strike.scene.ready", map[string]any{"id": "lair"})
	trial.phase("spire")
	trial.send("strike.trigger", map[string]any{"name": "lair-psions", "scene": "blast"})
	if caydeStashAVEffectCount(trial, "wave/lair-psions") != 0 {
		t.Fatal("foreign Lair trigger admitted a population")
	}
	trial.send("strike.trigger", map[string]any{"name": "lair-psions"})
	trial.send("strike.trigger", map[string]any{"name": "lair-psions"})
	if caydeStashAVEffectCount(trial, "wave/lair-entry") != 1 || caydeStashAVEffectCount(trial, "wave/lair-psions") != 1 {
		t.Fatal("intermediate room omitted or repeated a source cohort")
	}
}

func TestCaydeStashAVClimbWavesWaitForTheirOwnSourceInputs(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.scan()
	for _, name := range []string{"climb-ambush", "climb-midsection", "climb-ring", "climb-taken-ring", "climb-lift"} {
		trial.send("strike.trigger", map[string]any{"name": name})
		if caydeStashAVEffectCount(trial, "wave/"+name) != 0 {
			t.Fatal("future climb input bypassed the physical power scan", name)
		}
	}
	trial.ghost(1, 1)
	if caydeStashAVEffectCount(trial, "wave/climb-midsection") != 0 || trial.runtime.Snapshot().State["musicStage"] != "climb" {
		t.Fatal("scan completion allocated a later source-volume cohort")
	}
	for _, name := range []string{"climb-ambush", "climb-midsection", "climb-ring", "climb-taken-ring", "climb-lift"} {
		trial.send("strike.trigger", map[string]any{"name": name, "observationEpoch": 99})
		trial.send("strike.trigger", map[string]any{"name": name})
		trial.send("strike.trigger", map[string]any{"name": name})
		if caydeStashAVEffectCount(trial, "wave/"+name) != 1 {
			t.Fatal("stale or repeated source input changed admission", name)
		}
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	if caydeStashAVEffectCount(trial, "wave/climb-ambush") != 1 || caydeStashAVEffectCount(trial, "presentation/which-way") != 1 {
		t.Fatal("restoration replayed source admission or speech")
	}
	trial.send("strike.trigger", map[string]any{"name": "goto-boss"})
	trial.phase("boss") // Optional travel cohorts add no new kill gate.
}

func TestCaydeStashAVMusicCancellationRetryAndEarnedEnding(t *testing.T) {
	trial := newCaydeStashTrial(t)
	trial.scan()
	trial.ghost(1, 1)
	trial.send("strike.trigger", map[string]any{"name": "goto-boss"})
	trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
	if trial.runtime.Snapshot().State["musicStage"] != "boss" {
		t.Fatal("pending wipe released the current boss playlist")
	}
	trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
	if trial.runtime.Snapshot().State["musicStage"] != "boss" {
		t.Fatal("revive cancellation lost music")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
	state := trial.runtime.Snapshot().State
	mark := len(trial.runtime.Snapshot().Pending)
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	commands := trial.runtime.Snapshot().Pending[mark:]
	if len(commands) == 0 || commands[0].Objective != "music/stopped" || trial.runtime.Snapshot().State["musicStage"] != "boss" {
		t.Fatal("committed retry lacked ordered release and current-stage restore", commands)
	}
	trial.actor(0, true)
	if trial.runtime.Snapshot().State["musicStage"] != "boss" {
		t.Fatal("unwitnessed zero getter earned the finite ending")
	}
	trial.actor(9, false)
	trial.send("strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": 7, "killed": true,
		"requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.actor(0, true)
	if trial.runtime.Snapshot().State["musicStage"] != "ending" {
		t.Fatal("currently witnessed Echo death lost its authored ending choice")
	}
	trial.send("strike.interaction", map[string]any{"name": "cache"})
	if trial.runtime.Snapshot().State["musicStage"] != "stopped" || caydeStashAVEffectCount(trial, "presentation/drive-found") != 1 {
		t.Fatal("owned cache collection lost its speech/release")
	}
}
