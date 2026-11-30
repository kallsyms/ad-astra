package bap

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDreadPatrolCompletedRaceRestoresWithoutEnergyOrHaste(t *testing.T) {
	t.Parallel()
	trial := newEarnedCheckpointTrial(t, dreadPatrolDefinition(), dreadPatrolSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	beacon := func(name string) {
		trial.send("strike.object", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1,
			"hasLiveEntity": true, "authorityInteractionRevision": 1, "authorityInteractionActive": false,
			"interactionRevision": 1, "interactionActive": true})
	}
	beacon("beacon0")
	trial.send("dread-patrol.scout", map[string]any{"name": "scout", "count": 1, "revision": trial.runtime.Snapshot().State["scoutRevision"], "atUnixMilli": 100000})
	state := trial.runtime.Snapshot().State
	trial.send("dread-patrol.timer.elapsed", map[string]any{"revision": state["timerRevision"], "deadline": state["scoutDeadline"], "atUnixMilli": 100000 + game.DreadPatrolScoutDurationMillis})
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	beacon("beacon1")
	for index := 0; index < 4; index++ {
		trial.send("strike.trigger", map[string]any{"name": fmt.Sprintf("race-normal-%d", index), "atUnixMilli": 120000 + index*100})
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	state = trial.runtime.Snapshot().State
	if state["raceComplete"] != true || state["raceCharge"] != float64(100) || state["phase"] != "plant2" || len(state["raceCheckpoints"].(map[string]any)) != 4 {
		t.Fatal("completed race evidence did not survive normal restoration", state)
	}
	commands, err := dreadPatrolPopulation(state, true)
	if err != nil {
		t.Fatal(err)
	}
	objects, triggers, holders := 0, 0, 0
	for _, command := range commands {
		switch value := command.State.(type) {
		case ObjectInitialState:
			objects++
			if value.Enabled {
				t.Fatal("completed race respawned an energy object or beacon", command.Name)
			}
		case TriggerInitialState:
			triggers++
			if value.Enabled {
				t.Fatal("completed race reactivated a contact", command.Name)
			}
		case HolderSensorState:
			holders++
			if value.Targets != nil {
				t.Fatal("completed race restored haste targets")
			}
		}
	}
	if objects != 21 || triggers != 20 || holders != 1 {
		t.Fatal("restoration omitted the complete race retirement", objects, triggers, holders)
	}
}
