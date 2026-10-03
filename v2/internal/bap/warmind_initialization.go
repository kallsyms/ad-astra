package bap

import "fmt"

// Diagnostic first-visit experiment, not retained mission-state reconstruction.
// Public-area primary snapshots do not own all local sensors. Require complete
// local coverage before replacing anything, preserving every other record.
func generateLocalSceneInitial(scene packageSceneDefinition, source []byte, annotations []namedSensorInitialState) ([]byte, int, error) {
	original, err := parseSensorInitializationRecords(source)
	if err != nil {
		return nil, 0, err
	}
	owned := make(map[StorySensorKey]bool, len(original.Records))
	for _, record := range original.Records {
		owned[record.Key] = true
	}
	local := scene
	local.Sensors = nil
	for _, def := range scene.Sensors {
		if def.Global {
			continue
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, 0, err
		}
		if !owned[key] {
			return nil, 0, fmt.Errorf("scene %s local sensor %+v is not owned by this snapshot", scene.StateHash, key)
		}
		local.Sensors = append(local.Sensors, def)
	}
	if len(local.Sensors) == 0 {
		return nil, 0, fmt.Errorf("scene %s has no local sensors", scene.StateHash)
	}
	generated, err := buildNamedPackageSceneInitial(local, annotations, nil)
	if err != nil {
		return nil, 0, err
	}
	replacements, err := readInitialSensorRecords(generated)
	if err != nil {
		return nil, 0, err
	}
	body, err := replaceInitialSensorRecords(source, original, replacements)
	return body, len(local.Sensors), err
}

func generatedWarmindTerrestrialInitial(source []byte, mode string) ([]byte, int, error) {
	scene, err := packageScene("warmind", "bec55037")
	if err != nil {
		return nil, 0, err
	}
	annotations, err := generatedWarmindTerrestrialInitialAnnotations(scene, mode)
	if err != nil {
		return nil, 0, err
	}
	return generateLocalSceneInitial(scene, source, annotations)
}

func generatedWarmindTerrestrialInitialAnnotations(scene packageSceneDefinition, mode string) ([]namedSensorInitialState, error) {
	var annotations []namedSensorInitialState
	switch mode {
	case "constructor":
	case "triggers", "bindings", "members", "objects":
		for _, name := range []string{"pt_fallen_guards_spawn01", "pt_fallen_guards_spawn02"} {
			annotations = append(annotations, namedSensorInitialState{Registry: "85639451", Name: name, Family: 29, State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}})
		}
	default:
		return nil, fmt.Errorf("unknown Warmind local initialization mode %q", mode)
	}
	if mode == "bindings" || mode == "members" || mode == "objects" {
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
				if mode == "members" || mode == "objects" {
					// First-room probe only. Seed and routing retain constructor
					// values; later encounters and interaction objects are separate.
					switch name {
					case "sq_fallen_piperoom01a":
						state.DesiredMemberCounts = &[]int16{2}
					case "sq_fallen_piperoom01b":
						state.DesiredMemberCounts = &[]int16{1}
					}
					if state.DesiredMemberCounts != nil {
						field5 := uint32(1)
						state.Field5 = &field5
					}
				}
				annotations = append(annotations, namedSensorInitialState{
					Registry: "85639451", Name: name, Family: 1,
					State: SensorInitialState{Squad: state},
				})
			}
		}
	}
	if mode == "objects" {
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
				{Fields: &ObjectArgumentFields{Field2: 1}},
			}},
			{"o_basement_door01", []ObjectInitialArgument{
				{Fields: &ObjectArgumentFields{Field2: 1}},
			}},
			{"obj_placement_m2_o4b._object", []ObjectInitialArgument{
				{Fields: &ObjectArgumentFields{Field2: 1, Field6: 1}},
				{Fields14E4: &ObjectArgument14E4{Field0: 0, Field1: 1}},
			}},
		} {
			annotations = append(annotations, namedSensorInitialState{
				Registry: "85639451", Name: object.name, Family: 4,
				State: SensorInitialState{Object: &ObjectInitialState{Generation: 1, Enabled: true, Arguments: object.arguments}},
			})
		}
	}
	return annotations, nil
}
