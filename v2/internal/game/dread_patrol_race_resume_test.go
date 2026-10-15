package game_test

import (
	"fmt"
	"reflect"
	"testing"
)

func TestDreadPatrolCompletedRaceSurvivesSceneAndObservationRestart(t *testing.T) {
	trial := newDreadPatrolTrial(t)
	trial.reachRace()
	for index := 0; index < 4; index++ {
		trial.send("strike.trigger", map[string]any{"name": fmt.Sprintf("race-normal-%d", index), "atUnixMilli": 120000 + index*100})
	}
	trial.phase("plant2")
	completed := trial.run.Snapshot().State
	if completed["raceComplete"] != true || completed["raceCharge"] != float64(100) || len(completed["raceCheckpoints"].(map[string]any)) != 4 {
		t.Fatal("real race contacts did not earn completion", completed)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "souls"})
	trial.send("strike.observation.restarted", nil)
	restarted := trial.run.Snapshot().State
	for _, key := range []string{"beacons", "scoutComplete", "raceComplete", "raceCharge", "raceCheckpoints", "stats"} {
		if !reflect.DeepEqual(restarted[key], completed[key]) {
			t.Fatal("restart discarded completed progress", key, completed[key], restarted[key])
		}
	}
	if restarted["raceArmed"] != false || restarted["raceDeadline"] != float64(0) || restarted["raceUpdatedAt"] != float64(0) || len(restarted["objects"].(map[string]any)) != 0 || restarted["needsRestore"] != true {
		t.Fatal("restart retained stale race work or native observations", restarted)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "souls"})
	trial.phase("plant2")
	if trial.run.Snapshot().State["beacons"].([]any)[2] != false || trial.count("activity.complete") != 0 {
		t.Fatal("restoration completed the remaining beacon or hunt")
	}
	t.Logf("script=%s", trial.run.Snapshot().ScriptHash)
}

func TestDreadPatrolUnfinishedRaceResetsAndNeedsFreshBeacon(t *testing.T) {
	trial := newDreadPatrolTrial(t)
	trial.reachRace()
	trial.send("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 120000})
	if trial.run.Snapshot().State["raceCharge"] != float64(30) {
		t.Fatal("race contact did not earn partial charge")
	}
	trial.send("strike.observation.restarted", nil)
	restarted := trial.run.Snapshot().State
	if restarted["raceComplete"] != false || restarted["raceCharge"] != float64(0) || len(restarted["raceCheckpoints"].(map[string]any)) != 0 || restarted["raceArmed"] != false {
		t.Fatal("unfinished race was retained across a native restart", restarted)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.phase("plant1")
	trial.send("strike.trigger", map[string]any{"name": "race-normal-1", "atUnixMilli": 120001})
	if trial.run.Snapshot().State["raceCharge"] != float64(0) {
		t.Fatal("unarmed race accepted a contact")
	}
	trial.beacon(1)
	trial.phase("race")
	trial.send("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 120002})
	if trial.run.Snapshot().State["raceCharge"] != float64(30) || trial.run.Snapshot().State["raceComplete"] != false {
		t.Fatal("fresh beacon did not rearm an unfinished race normally")
	}
}
