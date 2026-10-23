package game

import "testing"

func dreadnaughtAVCount(trial *dreadnaughtTrial, objective string) int {
	count := 0
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == objective {
			count++
		}
	}
	return count
}

func TestTheDreadnaughtAVWavesWaitForTheirOwnEarnedInputs(t *testing.T) {
	trial := newDreadnaughtTrial(t)
	if dreadnaughtAVCount(trial, "wave/caves") != 0 {
		t.Fatal("first playable allocated later cave cohorts")
	}
	trial.send("strike.trigger", map[string]any{"name": "cave1", "epoch": 99})
	if dreadnaughtAVCount(trial, "wave/caves") != 0 {
		t.Fatal("foreign epoch allocated caves")
	}
	trial.send("strike.trigger", map[string]any{"name": "cave1"})
	trial.send("strike.trigger", map[string]any{"name": "cave1"})
	if dreadnaughtAVCount(trial, "wave/caves") != 1 {
		t.Fatal("owned cave input omitted or repeated its cohort")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	if dreadnaughtAVCount(trial, "wave/taken-cores") != 0 {
		t.Fatal("Hall entry allocated post-core Taken")
	}
	trial.send("strike.trigger", map[string]any{"name": "defend"})
	trial.send("strike.trigger", map[string]any{"name": "capture:breech"})
	if dreadnaughtAVCount(trial, "wave/hall-intro") != 1 || dreadnaughtAVCount(trial, "wave/taken-cores") != 0 {
		t.Fatal("arena approach substituted for physical core death")
	}
	trial.scan("breech", nil)
	trial.object("breech", false, true, 3)
	if dreadnaughtAVCount(trial, "wave/taken-cores") != 0 {
		t.Fatal("cold core death allocated Taken")
	}
	trial.object("breech", true, false, 3)
	trial.object("breech", false, true, 3)
	trial.object("breech", false, true, 3)
	if dreadnaughtAVCount(trial, "wave/taken-cores") != 1 {
		t.Fatal("first current physical core death omitted or repeated Taken")
	}
}

func TestTheDreadnaughtAVCoreOrderDoesNotFitOneRecording(t *testing.T) {
	for _, order := range [][]string{{"breech", "passage", "wall"}, {"breech", "wall", "passage"}} {
		t.Run(order[1], func(t *testing.T) {
			trial := newDreadnaughtTrial(t)
			trial.send("strike.scene.ready", map[string]any{"id": "cores"})
			for index, name := range order {
				trial.send("strike.trigger", map[string]any{"name": "capture:" + name})
				trial.object(name, true, false, 3)
				trial.scan(name, nil)
				trial.object(name, false, true, 3)
				want := []string{"core-1", "core-2", "core-exit"}[index]
				if trial.runtime.Snapshot().State["musicStage"] != want {
					t.Fatal("music follows a particular core identity rather than earned count")
				}
			}
			trial.send("strike.trigger", map[string]any{"name": "core-exit"})
			trial.send("strike.trigger", map[string]any{"name": "core-exit"})
			if dreadnaughtAVCount(trial, "presentation/weapon-shield") != 1 || dreadnaughtAVCount(trial, "presentation/hull-directions") != 1 {
				t.Fatal("first core or earned exit speech repeated")
			}
		})
	}
}

func TestTheDreadnaughtAVResumeAndDepartureDoNotReplayArrivalSpeech(t *testing.T) {
	trial := newDreadnaughtTrial(t)
	if dreadnaughtAVCount(trial, "presentation/landing-briefing") != 1 {
		t.Fatal("fresh playable lacks briefing")
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "landing"})
	trial.send("strike.scene.ready", map[string]any{"id": "route-0"})
	if trial.runtime.Snapshot().State["musicStage"] != "stopped" {
		t.Fatal("committed departure kept music")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "landing"})
	if dreadnaughtAVCount(trial, "presentation/landing-briefing") != 1 || trial.runtime.Snapshot().State["musicStage"] != "infiltrate" {
		t.Fatal("return replayed finite introduction")
	}
	delete(trial.runtime.snapshot.State, "landingAdmitted")
	delete(trial.runtime.snapshot.State, "musicStage")
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "landing"})
	if dreadnaughtAVCount(trial, "presentation/landing-briefing") != 1 || trial.runtime.Snapshot().State["musicStage"] != "infiltrate" {
		t.Fatal("legacy restore newly earned historical intro")
	}
}
