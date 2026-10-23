package game

import (
	"testing"
)

func comingWarEffectCount(trial *comingWarTrial, name string) int {
	count := 0
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == name {
			count++
		}
	}
	return count
}

func comingWarEarnEscape(trial *comingWarTrial) {
	trial.arena()
	trial.actor(8, false)
	trial.kill()
	trial.actor(0, false)
	trial.clear("arena-psions-left")
	trial.clear("arena-psions-right")
	trial.phase("escape")
}

func TestComingWarOutdoorWavesRequireOwnedVolumesAndRetainAdmission(t *testing.T) {
	trial := newComingWarTrial(t)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "airfield"})
	for _, name := range []string{"upper", "elevator", "bridge", "exfil"} {
		trial.send("strike.trigger", map[string]any{"name": "airfield-" + name})
		if comingWarEffectCount(trial, "airfield-"+name) != 0 {
			t.Fatal("outdoor population was admitted before the earned arena escape", name)
		}
	}
	trial.send("strike.scene.ready", map[string]any{"id": "impactsite"})
	trial.send("strike.trigger", map[string]any{"name": "enter-base"})
	trial.send("strike.scene.ready", map[string]any{"id": "base"})
	trial.send("strike.trigger", map[string]any{"name": "investigate"})
	trial.send("strike.trigger", map[string]any{"name": "reveal"})
	trial.actor(8, false)
	trial.kill()
	trial.actor(0, false)
	trial.clear("arena-psions-left")
	trial.clear("arena-psions-right")
	trial.send("strike.scene.ready", map[string]any{"id": "airfield"})
	trial.send("strike.trigger", map[string]any{"name": "airfield-bridge"})
	if comingWarEffectCount(trial, "presentation/almost-there") != 0 {
		t.Fatal("misordered bridge report spoke before the earned ship objective")
	}
	trial.send("strike.trigger", map[string]any{"name": "airfield"})
	for _, name := range []string{"upper", "elevator", "bridge", "exfil"} {
		if name != "bridge" && comingWarEffectCount(trial, "airfield-"+name) != 0 {
			t.Fatal("scene admission preloaded a later outdoor volume", name)
		}
		trial.send("strike.trigger", map[string]any{"name": "airfield-" + name, "observationEpoch": -1})
		if name != "bridge" && comingWarEffectCount(trial, "airfield-"+name) != 0 {
			t.Fatal("stale volume observation admitted a wave", name)
		}
		trial.send("strike.trigger", map[string]any{"name": "airfield-" + name})
		trial.send("strike.trigger", map[string]any{"name": "airfield-" + name})
		if comingWarEffectCount(trial, "airfield-"+name) != 1 {
			t.Fatal("owned volume did not admit exactly one cohort", name)
		}
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "airfield"})
	trial.send("strike.trigger", map[string]any{"name": "airfield-bridge"})
	if comingWarEffectCount(trial, "airfield-bridge") != 1 || comingWarEffectCount(trial, "presentation/almost-there") != 1 {
		t.Fatal("replacement connection re-earned an outdoor wave or one-shot speech")
	}
}

func TestComingWarMusicAndOutdoorCheckpointCancellationRetry(t *testing.T) {
	trial := newComingWarTrial(t)
	comingWarEarnEscape(trial)
	trial.send("strike.scene.ready", map[string]any{"id": "airfield"})
	trial.send("strike.trigger", map[string]any{"name": "airfield"})
	trial.send("strike.trigger", map[string]any{"name": "airfield-upper"})
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": false})
	if trial.runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("explicitly unqualified death interrupted the outdoor encounter")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
	if trial.runtime.Snapshot().State["musicStage"] != "escape" {
		t.Fatal("pending shared wipe prematurely released retained music")
	}
	trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
	if trial.runtime.Snapshot().State["musicStage"] != "escape" || comingWarEffectCount(trial, "airfield-upper") != 1 {
		t.Fatal("cancelled wipe lost music or restarted an earned outdoor wave")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
	state := trial.runtime.Snapshot().State
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	if trial.runtime.Snapshot().State["musicStage"] != "escape" || comingWarEffectCount(trial, "airfield-reset") != 1 {
		t.Fatal("committed outdoor retry did not reset cohorts and restore music")
	}
	trial.send("strike.trigger", map[string]any{"name": "airfield-upper"})
	if comingWarEffectCount(trial, "airfield-upper") != 2 || comingWarEffectCount(trial, "presentation/ship-across-airfield") != 1 {
		t.Fatal("fresh retry failed to rearm a volume or replayed one-shot narrative")
	}
	trial.send("strike.trigger", map[string]any{"name": "exfil"})
	commands := trial.runtime.Snapshot().Pending
	if commands[len(commands)-1].Type != "cinematic.activate" || commands[len(commands)-2].Objective != "music/silent" {
		t.Fatal("outro film was not preceded by explicit music release")
	}
}

func TestComingWarRetainedAndLegacyMusicDoesNotGainFreshIntro(t *testing.T) {
	trial := newComingWarTrial(t)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "impactsite"})
	if trial.runtime.Snapshot().State["musicStage"] != "approach" {
		t.Fatal("first real playable admission did not arm approach music")
	}
	before := comingWarEffectCount(trial, "music/approach")
	trial.send("strike.observation.restarted", nil)
	if comingWarEffectCount(trial, "music/approach") != before {
		t.Fatal("transport replacement emitted before new player admission")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "impactsite"})
	trial.send("strike.scene.ready", map[string]any{"id": "route-2"})
	trial.send("strike.scene.ready", map[string]any{"id": "impactsite"})
	if comingWarEffectCount(trial, "music/approach") != before+1 || trial.runtime.Snapshot().State["musicStage"] != "silent" {
		t.Fatal("region return gained another finite arrival passage")
	}
}

func TestComingWarNarrativeVolumesRejectMisorderingAndDoNotReplayOnReturn(t *testing.T) {
	trial := newComingWarTrial(t)
	trial.send("strike.trigger", map[string]any{"name": "evacuation-bridge"})
	if comingWarEffectCount(trial, "presentation/cabal-evacuation") != 0 {
		t.Fatal("movie/loading state gained first-person Ghost speech")
	}
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "impactsite"})
	trial.send("strike.trigger", map[string]any{"name": "evacuation-bridge"})
	trial.send("strike.trigger", map[string]any{"name": "enter-base"})
	trial.send("strike.scene.ready", map[string]any{"id": "base"})
	trial.send("strike.trigger", map[string]any{"name": "base-ceiling"})
	if comingWarEffectCount(trial, "presentation/louder-whispers") != 0 {
		t.Fatal("future upper-room input spoke before its lower-room reaction")
	}
	trial.send("strike.trigger", map[string]any{"name": "base-elevator", "epoch": -1})
	if comingWarEffectCount(trial, "presentation/base-reaction") != 0 {
		t.Fatal("stale lower-room input armed speech")
	}
	trial.send("strike.trigger", map[string]any{"name": "base-elevator"})
	if comingWarEffectCount(trial, "presentation/louder-whispers") != 0 {
		t.Fatal("an earlier future input gained a retroactive cue")
	}
	trial.send("strike.trigger", map[string]any{"name": "base-ceiling"})
	trial.send("strike.trigger", map[string]any{"name": "investigate"})
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "base"})
	for _, name := range []string{"base-elevator", "base-ceiling", "investigate"} {
		trial.send("strike.trigger", map[string]any{"name": name})
	}
	for _, cue := range []string{"cabal-evacuation", "base-reaction", "louder-whispers", "taken-name"} {
		if comingWarEffectCount(trial, "presentation/"+cue) != 1 {
			t.Fatal("reentry lost or repeated a current-earned narrative cue", cue)
		}
	}
}
