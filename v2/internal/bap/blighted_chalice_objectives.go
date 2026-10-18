package bap

import "fmt"

type blightedChaliceObjective struct {
	ID, Name string
	Phase    int32
	Point    int16
	Position [3]float32
}

// Scenario80d54fdb and config80d58070 supply the scoped objective names and
// activity points. Positions are navigation markers, not safe teleport poses.
var blightedChaliceObjectives = []blightedChaliceObjective{
	{"chalice-exit", "locked_wormway_phase.pf_obj_goto_wormway_exit._player_objective", 0, 80, [3]float32{-20.938, 85.346, -53.553}},
	{"chalice-hunt", "goto_lowercitadel_phase.pf_obj_goto_lowercitadel._player_objective", 2, 63, [3]float32{-33.233, -27.054, -49.850}},
	{"chalice-shrine", "goto_reactor_phase.pf_obj_goto_reactor._player_objective", 4, 58, [3]float32{-244.818, 168.464, -38.704}},
	{"chalice-blight", "outer_reactor_phase.pf_obj_goto_boss._player_objective", 5, 65, [3]float32{-244.512, 168.544, -40.578}},
	{"chalice-malok", "boss_reactor_phase.pf_kill_boss._player_objective", 6, 65, [3]float32{-244.512, 168.544, -40.578}},
}

func blightedChaliceObjectiveState(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	// The opening's authored objective remains escape from the Wormway; its
	// three wave/key substeps do not have separate native objective controllers.
	if id == "chalice-hive" || id == "chalice-husk" {
		id = "chalice-exit"
	} else if id == "chalice-acolytes" {
		id = "chalice-blight"
	}
	var selected *blightedChaliceObjective
	for i := range blightedChaliceObjectives {
		if blightedChaliceObjectives[i].ID == id {
			selected = &blightedChaliceObjectives[i]
			break
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Blighted Chalice objective %q", id)
	}
	life := blightedChaliceLifetime(selected.Phase)
	waypointMap := life.MapBubble
	if id == "chalice-hunt" && snapshot["scene"] == "pits" && snapshot["gateComplete"] == true {
		// The ordinary footage keeps the shield skull with Enter the Circle
		// of Bones at the opened Pits door, before the next room admission.
		life.MapBubble = 14
	} else if id == "chalice-shrine" && snapshot["scene"] == "wisdom" && snapshot["gateComplete"] == true {
		// Retail explicitly presents Hall of Wisdom as a Darkness Zone while
		// the objective already points onward to the Shrine. MapBubble feeds
		// restriction/last-standing, independently of the spawn selectors.
		life.MapBubble = 13
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life}}
	for _, objective := range blightedChaliceObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(),
				Target: SensorReference{blightedChaliceMission, 44, objective.Point}, MapBubble: waypointMap, Position: objective.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: blightedChaliceMission, Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}
