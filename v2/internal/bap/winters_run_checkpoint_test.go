package bap

import (
	"slices"
	"testing"
)

func TestWintersRunDockCheckpointRestoresEarnedTravel(t *testing.T) {
	t.Parallel()
	for _, checkpoint := range []string{"opening", "defense", "completed"} {
		t.Run(checkpoint, func(t *testing.T) {
			activity, spec := wintersRunDefinition(), wintersRunSpec()
			trial := newEarnedCheckpointTrial(t, activity, spec)
			trial.send("strike.scene.ready", map[string]any{"id": "dock"})
			if checkpoint != "opening" {
				trial.clear("dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_vex01", "dock:sq_vex02")
				trial.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
				trial.clear("dock:sq_wave01_minotaur", "dock:sq_wave01_goblins01", "dock:sq_wave01_goblins02")
			}
			if checkpoint == "completed" {
				trial.clear("dock:sq_wave02_goblins01", "dock:sq_wave02_goblins02", "dock:sq_wave02_hobgoblins", "dock:sq_wave02_snipers")
				trial.clear("dock:sq_wave03_hydra", "dock:sq_wave03_harpies01", "dock:sq_wave03_harpies02")
			}
			trial.death()
			core, commands := trial.resetRetry(48)
			state := trial.runtime.Snapshot().State
			completed := checkpoint == "completed"
			if state["dockComplete"] != completed || state["stats"].(map[string]any)["deaths"] != float64(1) {
				t.Fatal("retry changed earned defense or death statistics", state)
			}
			// Use the actual door and terminal projection joins, including the
			// motion channel on its object/device authority.
			doorCommand, terminalCommand := wintersRunDoor(true), wintersRunTerminal(false)
			door := earnedCheckpointSensor(t, activity.Catalog, doorCommand.Registry, doorCommand.Name, doorCommand.Family)
			terminal := earnedCheckpointSensor(t, activity.Catalog, terminalCommand.Registry, terminalCommand.Name, terminalCommand.Family)
			if core.MissionAuthority[terminal].(ObjectInitialState).Enabled {
				t.Fatal("retry rearmed the Ghost before the opening gate or after completion")
			}
			if !completed {
				if state["phase"] != "dock_clear" || state["wave"] != float64(0) ||
					!slices.Equal(earnedCheckpointObjectives(commands), []string{"encounter.activate/music_stop", "objective.activate/dock_clear", "encounter.activate/music", "encounter.activate/dock_clear"}) {
					t.Fatal("incomplete dock did not reset its opening", state)
				}
				if core.MissionAuthority[door].(ObjectInitialState).Arguments[0].Fields.Channel2Target != 0 {
					t.Fatal("incomplete defense opened the exit")
				}
				return
			}
			if state["phase"] != "travel" || state["wave"] != float64(3) ||
				!slices.Equal(earnedCheckpointObjectives(commands), []string{"encounter.activate/music_stop", "objective.activate/travel", "encounter.activate/music", "encounter.activate/dock_open"}) {
				t.Fatal("completed retry replayed the Ghost defense", state)
			}
			if core.MissionAuthority[door].(ObjectInitialState).Arguments[0].Fields.Channel2Target != 1 {
				t.Fatal("earned exit remained closed after constructor reset")
			}
			for _, effect := range []string{"dock_clear", "wave_1", "wave_2", "wave_3"} {
				for _, group := range wintersRunEncounters[effect].Groups {
					key := earnedCheckpointSensor(t, activity.Catalog, wintersDock, group.Name, 1)
					if squad, present := core.MissionAuthority[key].(SquadSensorState); present && squad.DesiredMemberCounts != nil &&
						slices.ContainsFunc(*squad.DesiredMemberCounts, func(value int16) bool { return value != 0 }) {
						t.Fatal("completed cohort acquired fresh demand", group.Name)
					}
				}
			}
			trial.send("strike.scene.ready", map[string]any{"id": "ash_coves"})
			trial.send("strike.scene.ready", map[string]any{"id": "arena"})
			trial.death()
			state = trial.runtime.Snapshot().State
			definition, err := checkpointDefinitionFor(activity, state["scene"].(string), state["phase"].(string))
			if err != nil || definition.Scene.Index != 176 {
				t.Fatal("actual arena admission did not take checkpoint ownership", err)
			}
			trial.send("strike.checkpoint.retry", map[string]any{"scene": "dock", "epoch": state["sceneEpoch"].(float64) + 1})
			if next := trial.runtime.Snapshot().State; next["scene"] != "arena" || next["interrupted"] != true {
				t.Fatal("late dock retry reset the owned arena", next)
			}
		})
	}
}
