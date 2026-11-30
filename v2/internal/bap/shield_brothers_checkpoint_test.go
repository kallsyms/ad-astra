package bap

import (
	"fmt"
	"slices"
	"testing"
)

func TestShieldBrothersHoldCheckpointRestoresEarnedTravel(t *testing.T) {
	t.Parallel()
	for _, quest := range []bool{false, true} {
		for _, completed := range []bool{false, true} {
			t.Run(fmt.Sprintf("quest=%t/completed=%t", quest, completed), func(t *testing.T) {
				activity := shieldBrothersDefinition()
				if quest {
					activity = shieldBrothersShotgunQuestDefinition()
				}
				trial := newEarnedCheckpointTrial(t, activity, shieldBrothersVariantSpec(quest))
				trial.send("strike.scene.ready", map[string]any{"id": "hold"})
				if completed {
					trial.killFixed(96, "tank")
				}
				trial.death()
				core, commands := trial.resetRetry(96)
				state := trial.runtime.Snapshot().State
				door := earnedCheckpointSensor(t, activity.Catalog, shieldHoldDoors, "deck_door_device", 22)
				actor := earnedCheckpointSensor(t, activity.Catalog, shieldHold, "sq_tank__tank", 2)
				tank, _ := core.MissionAuthority[actor].(ActorSensorState)
				if !completed {
					if state["phase"] != "tank" || state["tankComplete"] != false ||
						core.MissionAuthority[door].(DeviceControllerState).Channels[0].Target != 0 ||
						!tank.Enabled {
						t.Fatal("incomplete retry skipped the tank or opened its exit", state)
					}
					return
				}
				if state["phase"] != "travel" || state["tankComplete"] != true ||
					state["stats"].(map[string]any)["deaths"] != float64(1) ||
					core.MissionAuthority[door].(DeviceControllerState).Channels[0].Target != 1 ||
					tank.Enabled {
					t.Fatal("earned tank clear or open exit was lost during retry", state)
				}
				if !slices.Equal(earnedCheckpointObjectives(commands), []string{"objective.activate/deck", "encounter.activate/hold_open"}) {
					t.Fatal("completed Hold restarted combat", earnedCheckpointObjectives(commands))
				}
				for _, group := range shieldBrothersEncounters["tank_adds"].Groups {
					key := earnedCheckpointSensor(t, activity.Catalog, shieldHold, group.Name, 1)
					counts := core.MissionAuthority[key].(SquadSensorState).DesiredMemberCounts
					if counts == nil || slices.ContainsFunc(*counts, func(value int16) bool { return value != 0 }) {
						t.Fatal("completed tank adds retained demand", group.Name)
					}
				}
				trial.send("strike.scene.ready", map[string]any{"id": "deck"})
				trial.send("strike.scene.ready", map[string]any{"id": "narthex"})
				trial.death()
				state = trial.runtime.Snapshot().State
				definition, err := checkpointDefinitionFor(activity, state["scene"].(string), state["phase"].(string))
				if err != nil || definition.Scene.Index != 80 {
					t.Fatal("actual Narthex admission did not take checkpoint ownership", err)
				}
				trial.send("strike.checkpoint.retry", map[string]any{"scene": "hold", "epoch": state["sceneEpoch"].(float64) + 1})
				if next := trial.runtime.Snapshot().State; next["scene"] != "narthex" || next["interrupted"] != true {
					t.Fatal("old Hold retry rewound the current arena", next)
				}
			})
		}
	}
}
