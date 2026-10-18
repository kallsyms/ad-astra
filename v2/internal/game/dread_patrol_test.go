package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type dreadPatrolTrial struct {
	t        *testing.T
	run      *game.Instance
	sequence int
}

func newDreadPatrolTrial(t *testing.T) *dreadPatrolTrial {
	t.Helper()
	run, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.DreadPatrolDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &dreadPatrolTrial{t: t, run: run}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	return trial
}

func (trial *dreadPatrolTrial) send(kind string, data map[string]any) {
	trial.t.Helper()
	trial.sequence++
	if data == nil {
		data = map[string]any{}
	}
	state := trial.run.Snapshot().State
	for _, pair := range []struct{ event, state string }{
		{"scene", "scene"}, {"epoch", "sceneEpoch"}, {"observationEpoch", "observationEpoch"},
	} {
		if _, present := data[pair.event]; !present {
			data[pair.event] = state[pair.state]
		}
	}
	data["sequence"] = trial.sequence
	if err := trial.run.Dispatch(trial.t.Context(), game.Event{ID: fmt.Sprint(trial.sequence), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *dreadPatrolTrial) phase(expected string) {
	trial.t.Helper()
	if got := trial.run.Snapshot().State["phase"]; got != expected {
		trial.t.Fatalf("phase=%v, want %s", got, expected)
	}
}

func (trial *dreadPatrolTrial) beacon(index int) {
	trial.t.Helper()
	trial.send("strike.object", map[string]any{"name": fmt.Sprintf("beacon%d", index),
		"generation": 3, "authorityGeneration": 3, "hasLiveEntity": true,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
}

func (trial *dreadPatrolTrial) scout(count int, at int64) {
	trial.t.Helper()
	trial.send("dread-patrol.scout", map[string]any{"name": "scout", "count": count,
		"revision": trial.run.Snapshot().State["scoutRevision"], "atUnixMilli": at})
}

func (trial *dreadPatrolTrial) timer(at int64) {
	trial.t.Helper()
	state := trial.run.Snapshot().State
	key := "scoutDeadline"
	if state["phase"] == "race" {
		key = "raceDeadline"
	}
	trial.send("dread-patrol.timer.elapsed", map[string]any{"deadline": state[key],
		"revision": state["timerRevision"], "atUnixMilli": at})
}

func (trial *dreadPatrolTrial) reachRace() {
	trial.t.Helper()
	trial.beacon(0)
	trial.scout(1, 100000)
	trial.timer(100000 + game.DreadPatrolScoutDurationMillis)
	trial.phase("plant1")
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.beacon(1)
	trial.phase("race")
}

func (trial *dreadPatrolTrial) reachHunt() {
	trial.t.Helper()
	trial.reachRace()
	for index := 0; index < 11; index++ {
		trial.send("strike.trigger", map[string]any{"name": fmt.Sprintf("race-normal-%d", index), "atUnixMilli": 120000 + index*100})
	}
	trial.phase("plant2")
	trial.send("strike.scene.ready", map[string]any{"id": "souls"})
	trial.beacon(2)
	trial.send("strike.scene.ready", map[string]any{"id": "trench"})
	trial.phase("hunt")
}

func dreadPatrolHuntName(group, blight int) string {
	if group < 2 {
		return fmt.Sprintf("taken_hunt_shroud._blight_group[%d]._blight[%d]", group, blight)
	}
	return fmt.Sprintf("taken_hunt_shroud_ultra_group._blight[%d]", blight)
}

func (trial *dreadPatrolTrial) clearHuntGroup(group int) {
	trial.t.Helper()
	for blight := 0; blight < 3; blight++ {
		prefix := dreadPatrolHuntName(group, blight)
		trial.send("strike.object", map[string]any{"name": prefix + "._blight", "generation": 3,
			"authorityGeneration": 3, "boundDead": true, "hasLiveEntity": false})
		for squad := 0; squad < 2; squad++ {
			if group == 2 && blight == 0 && squad == 1 {
				continue
			}
			trial.send("strike.squad", map[string]any{"name": fmt.Sprintf("%s._sq_taken[%d]", prefix, squad),
				"generation": 4, "authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
}

func (trial *dreadPatrolTrial) count(kind string) int {
	count := 0
	for _, command := range trial.run.Snapshot().Pending {
		if command.Type == kind {
			count++
		}
	}
	return count
}

func TestDreadPatrolScoutRequiresCurrentContinuousPositiveOccupancy(t *testing.T) {
	trial := newDreadPatrolTrial(t)
	trial.scout(1, 100000)
	trial.timer(200000)
	trial.phase("plant0")
	trial.send("strike.object", map[string]any{"name": "beacon0", "generation": 3, "authorityGeneration": 3,
		"hasLiveEntity": true, "authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 2, "interactionActive": true})
	trial.phase("plant0")
	trial.beacon(0)
	trial.phase("scout")
	trial.scout(0, 100000)
	trial.timer(200000)
	trial.phase("scout")
	trial.scout(1, 200000)
	old := trial.run.Snapshot().State
	trial.timer(209999)
	trial.phase("scout")
	trial.scout(0, 205000)
	trial.send("dread-patrol.timer.elapsed", map[string]any{"deadline": old["scoutDeadline"], "revision": old["timerRevision"], "atUnixMilli": 210000})
	trial.phase("scout")
	trial.scout(1, 220000)
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	trial.send("dread-patrol.scout", map[string]any{"name": "scout", "count": 1,
		"revision": old["scoutRevision"], "atUnixMilli": 230000})
	trial.timer(240000)
	trial.phase("scout")
	trial.scout(1, 250000)
	trial.timer(260000)
	trial.phase("plant1")
}

func TestDreadPatrolRaceDistinctCheckpointsDecayAndRetry(t *testing.T) {
	trial := newDreadPatrolTrial(t)
	trial.reachRace()
	trial.send("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 120000})
	for index := 0; index < 20; index++ {
		trial.send("strike.trigger", map[string]any{"name": "race-normal-0", "atUnixMilli": 120000})
	}
	if charge := trial.run.Snapshot().State["raceCharge"]; charge != float64(game.DreadPatrolRaceNormalCharge) {
		t.Fatal("duplicate checkpoint recharged race", charge)
	}
	trial.send("strike.trigger", map[string]any{"name": "race-gold-3", "atUnixMilli": 120000})
	trial.timer(134000)
	trial.phase("plant1")
	trial.send("strike.trigger", map[string]any{"name": "race-gold-0", "atUnixMilli": 134000})
	trial.phase("plant1")
	trial.beacon(1)
	for index := 0; index < 3; index++ {
		trial.send("strike.trigger", map[string]any{"name": fmt.Sprintf("race-gold-%d", index), "atUnixMilli": 140000})
	}
	trial.phase("race")
	for index := 0; index < 3; index++ {
		trial.send("strike.trigger", map[string]any{"name": fmt.Sprintf("race-normal-%d", index), "atUnixMilli": 140000})
	}
	trial.phase("plant2")
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.send("player.respawned", nil)
	trial.phase("plant2")
	if trial.run.Snapshot().State["raceComplete"] != true {
		t.Fatal("earned race lost after death")
	}
	cues := map[string]int{}
	for _, command := range trial.run.Snapshot().Pending {
		if command.Type == "encounter.activate" {
			cues[command.Objective]++
		}
	}
	for _, id := range []string{"beacon-0", "scout-complete", "beacon-1", "race-complete"} {
		if cues["presentation/"+id] != 1 {
			t.Fatal("race retry, duplicate pickup or death replayed narrative intent", id, cues)
		}
	}
	if cues["presentation/beacon-2"] != 0 || cues["presentation/hunt-complete"] != 0 {
		t.Fatal("race completion invented a later patrol's narrative event", cues)
	}
}

func TestDreadPatrolHuntRequiresBlightsFiniteCohortsAndIndependentBossKill(t *testing.T) {
	for _, killFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("killFirst=%v", killFirst), func(t *testing.T) {
			trial := newDreadPatrolTrial(t)
			trial.reachHunt()
			trial.clearHuntGroup(1)
			if trial.run.Snapshot().State["huntGroup"] != float64(0) {
				t.Fatal("future hunt group advanced")
			}
			trial.clearHuntGroup(0)
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
			oldEpoch := trial.run.Snapshot().State["sceneEpoch"].(float64)
			trial.send("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch + 1})
			if trial.run.Snapshot().State["huntGroup"] != float64(1) {
				t.Fatal("earned hunt group lost on checkpoint retry")
			}
			trial.clearHuntGroup(1)
			boss := dreadPatrolHuntName(2, 0) + "._sq_taken[0]"
			kill := func(generation int) {
				trial.send("strike.quest.kill", map[string]any{"name": boss, "authorityGeneration": generation, "atUnixMilli": 300000})
			}
			if killFirst {
				kill(4)
			}
			trial.clearHuntGroup(2)
			if !killFirst {
				trial.phase("hunt")
				if trial.count("activity.complete") != 0 {
					t.Fatal("quota alone completed boss")
				}
				kill(5)
				trial.phase("hunt")
				kill(4)
			}
			trial.phase("mission_complete")
			kill(4)
			trial.clearHuntGroup(2)
			if trial.count("activity.complete") != 1 {
				t.Fatal("completion was repeated")
			}
			trial.send("mission.countdown.elapsed", nil)
			trial.send("mission.countdown.elapsed", nil)
			if trial.count("activity.results") != 1 {
				t.Fatal("results were repeated")
			}
		})
	}
}
