package bap

import (
	"slices"
	"testing"
)

func TestWillOfCrotaTerrestrialCheckpointRestoresEarnedTravel(t *testing.T) {
	t.Parallel()
	for _, checkpoint := range []string{"indoor", "outdoor", "completed"} {
		t.Run(checkpoint, func(t *testing.T) {
			activity := willOfCrotaDefinition()
			trial := newEarnedCheckpointTrial(t, activity, willOfCrotaSpec())
			trial.send("strike.scene.ready", map[string]any{"id": "terrestrial"})
			if checkpoint != "indoor" {
				trial.clear("sq_fallen_initial01", "sq_fallen_initial02", "sq_fallen_initial03", "sq_fallen_shanks")
				trial.clear("sq_hive_trash00", "sq_hive_trash01", "sq_hive_trash04", "sq_hive_trash05")
				trial.clear("sq_fallen_captain02", "sq_fallen_stealth", "sq_hive_trash06")
			}
			if checkpoint == "completed" {
				trial.clear("sq_phase02_initial01", "sq_phase02_initial02", "sq_fallen_sniper01", "sq_fallen_sniper02")
				trial.clear("sq_phase02_reinforce01", "sq_phase02_reinforce01_1", "sq_phase02_reinforce02", "sq_phase02_reinforce02_1")
				trial.clear("sq_objective_endsquad")
			}
			trial.death()
			core, commands := trial.resetRetry(72)
			state := trial.runtime.Snapshot().State
			completed := checkpoint == "completed"
			if state["terrestrialComplete"] != completed || state["stats"].(map[string]any)["deaths"] != float64(1) {
				t.Fatal("retry changed earned defense or death statistics", state)
			}
			if !completed {
				if state["phase"] != "indoor" || state["stage"] != "indoor_initial" ||
					!slices.Equal(earnedCheckpointObjectives(commands), []string{"encounter.activate/music-stop", "objective.activate/terrestrial", "encounter.activate/indoor_initial"}) {
					t.Fatal("active defense did not retain its full encounter reset", state)
				}
			} else {
				if state["phase"] != "reach_jovian" || state["stage"] != nil ||
					!slices.Equal(earnedCheckpointObjectives(commands), []string{"encounter.activate/music-stop", "objective.complete/terrestrial", "objective.complete/fallen", "objective.activate/jovian"}) {
					t.Fatal("completed terrestrial retry admitted old defense", state)
				}
			}
			for _, name := range []string{"o_fallen_laser01", "o_fallen_laser02", "o_fallen_laser03", "o_fallen_blockinggrid01", "o_fallen_blockinggrid02"} {
				key := earnedCheckpointSensor(t, activity.Catalog, willTerrestrial, name, 4)
				if core.MissionAuthority[key].(ObjectInitialState).Enabled == completed {
					t.Fatal("laser authority did not match earned completion", name)
				}
			}
			for _, door := range []struct {
				registry uint32
				name     string
			}{{willTerrestrial, "o_basement_door01"}, {willScenario, "phase02.o_auto_door02"}} {
				key := earnedCheckpointSensor(t, activity.Catalog, door.registry, door.name, 4)
				target := core.MissionAuthority[key].(ObjectInitialState).Arguments[0].Fields.Channel2Target
				if target != 0 && !completed || target != 1 && completed {
					t.Fatal("exit target did not match completion", door.name, target)
				}
			}
			if !completed {
				return
			}
			for _, populations := range willOfCrotaPopulations {
				for _, group := range populations {
					if group.MapBubble != 9 {
						continue
					}
					key := earnedCheckpointSensor(t, activity.Catalog, group.Registry, group.Name, 1)
					if squad, present := core.MissionAuthority[key].(SquadSensorState); present && squad.DesiredMemberCounts != nil &&
						slices.ContainsFunc(*squad.DesiredMemberCounts, func(value int16) bool { return value != 0 }) {
						t.Fatal("completed defense retained positive demand", group.Name)
					}
				}
			}
			trial.send("strike.scene.ready", map[string]any{"id": "jovian"})
			trial.death()
			state = trial.runtime.Snapshot().State
			definition, err := checkpointDefinitionFor(activity, state["scene"].(string), state["phase"].(string))
			if err != nil || definition.Scene.Index != 80 {
				t.Fatal("actual Jovian admission did not take checkpoint ownership", err)
			}
			trial.send("strike.checkpoint.retry", map[string]any{"scene": "terrestrial", "epoch": state["sceneEpoch"].(float64) + 1})
			if next := trial.runtime.Snapshot().State; next["scene"] != "jovian" || next["interrupted"] != true {
				t.Fatal("old terrestrial retry rewound the owned Jovian encounter", next)
			}
		})
	}
}
