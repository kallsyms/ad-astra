package bap

import "fmt"

func generatedWarmindTerrestrialInitialAnnotations(scene packageSceneDefinition) ([]namedSensorInitialState, error) {
	var annotations []namedSensorInitialState
	for _, name := range []string{"pt_fallen_guards_spawn01", "pt_fallen_guards_spawn02"} {
		annotations = append(annotations, namedSensorInitialState{Registry: "85639451", Name: name, Family: 29, State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}})
	}

	// These named bindings are explicit annotations from native58400.
	// Package names alone do not establish squad/objective relationships.
	for _, binding := range []struct {
		objective string
		squads    []string
	}{
		{"obj_fallen_dome_c_m2_piperoom", []string{
			"sq_fallen_piperoom01a", "sq_fallen_piperoom01b", "sq_fallen_piperoom02a",
			"sq_t2_fallen_piperoom02a", "sq_fallen_piperoom02b", "sq_fallen_piperoom_reinf01",
			"sq_t2_fallen_piperoom_reinf01", "sq_t2_fallen_stairs_ambush01",
		}},
		{"obj_fallen_dome_c_m2_guards", []string{
			"sq_fallen_guards01", "sq_t2_fallen_guards01", "sq_fallen_guards02a",
			"sq_fallen_guards02b", "sq_fallen_guards02c", "sq_fallen_guards02d",
			"sq_fallen_wave01a", "sq_fallen_wave01b", "sq_fallen_wave01c",
			"sq_fallen_wave02a", "sq_t2_fallen_wave02a", "sq_fallen_wave02b", "sq_t2_fallen_wave02b",
			"sq_fallen_wave02c", "sq_fallen_wave02d", "sq_fallen_wave02e",
			"sq_fallen_wave03a", "sq_fallen_wave03b", "sq_fallen_wave03c",
		}},
	} {
		objective, err := scene.sensorNamed("85639451", binding.objective, 3)
		if err != nil {
			return nil, err
		}
		ref, err := objective.sensorKey()
		if err != nil {
			return nil, err
		}
		annotations = append(annotations, namedSensorInitialState{
			Registry: "85639451", Name: binding.objective, Family: 3,
			State: SensorInitialState{AIObjective: zeroAIObjectiveInitialState()},
		})
		for _, name := range binding.squads {
			state := &SquadInitialState{AIObjective: ref}

			// First-entry demand. Seed and routing retain constructor
			// values; later encounters and interaction objects are separate.
			switch name {
			case "sq_fallen_piperoom01a":
				state.DesiredMemberCounts = &[]int16{2}
			case "sq_fallen_piperoom01b":
				state.DesiredMemberCounts = &[]int16{1}
			}
			if state.DesiredMemberCounts != nil {
				field5 := uint32(1)
				state.Generation = &field5
			}

			annotations = append(annotations, namedSensorInitialState{
				Registry: "85639451", Name: name, Family: 1,
				State: SensorInitialState{Squad: state},
			})
		}
	}

	// Native58400's authoritative defaults, resolved in this scene by
	// package names. The filter is global and remains in the preserved
	// portion of the snapshot; no sensed interaction state is replayed.
	filter, err := scene.sensorNamed("85639451", "obj_placement_m2_o3a._object_filter", 33)
	if err != nil {
		return nil, err
	}
	if !filter.Global {
		return nil, fmt.Errorf("warmind terminal filter is not a retained global")
	}
	filterKey, err := filter.sensorKey()
	if err != nil {
		return nil, err
	}
	for _, object := range []struct {
		name      string
		arguments []ObjectInitialArgument
	}{
		{"obj_placement_m2_o3a._object", []ObjectInitialArgument{
			{Filter: &ObjectFilterArgument{Field0: 1, Reference: &filterKey}},
			{Fields: &ObjectArgumentFields{Channel0Target: 1}},
		}},
		{"o_basement_door01", []ObjectInitialArgument{
			{Fields: &ObjectArgumentFields{Channel0Target: 1}},
		}},
		{"obj_placement_m2_o4b._object", []ObjectInitialArgument{
			{Fields: &ObjectArgumentFields{Channel0Target: 1, Channel2Revision: 1}},
			{Fields14E4: &ObjectArgument14E4{Field0: 0, Field1: 1}},
		}},
	} {
		annotations = append(annotations, namedSensorInitialState{
			Registry: "85639451", Name: object.name, Family: 4,
			State: SensorInitialState{Object: &ObjectInitialState{Generation: 1, Enabled: true, Arguments: object.arguments}},
		})
	}

	return annotations, nil
}
