package bap

import "fmt"

// First-entry diagnostic only. Keep the owned admission header and all global
// records intact; names and references are resolved within the Dock scenario.
func generatedRestorationDockInitial(source []byte, mode string) ([]byte, int, error) {
	scene, err := packageScene("restoration", "d3ee6535")
	if err != nil {
		return nil, 0, err
	}
	annotations, err := generatedRestorationDockInitialAnnotations(scene, mode)
	if err != nil {
		return nil, 0, err
	}
	return generateLocalSceneInitial(scene, source, annotations)
}

func generatedRestorationDockInitialAnnotations(scene packageSceneDefinition, mode string) ([]namedSensorInitialState, error) {
	var annotations []namedSensorInitialState
	switch mode {
	case "constructor":
	case "triggers", "bindings", "members":
		annotations = append(annotations, namedSensorInitialState{
			Registry: "7556a7bb", Name: "pt_final_fallback", Family: 29,
			State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}},
		})
	default:
		return nil, fmt.Errorf("unknown Restoration local initialization mode %q", mode)
	}
	if mode == "bindings" || mode == "members" {
		for _, binding := range []struct {
			registry, objective string
			ambient             bool
		}{
			{"7556a7bb", "obj_hangar_amb_fallen", true},
			{"b41e2f1d", "obj_hangar_m0_5_fallen", false},
		} {
			objective, err := scene.sensorNamed(binding.registry, binding.objective, 3)
			if err != nil {
				return nil, err
			}
			ref, err := objective.sensorKey()
			if err != nil {
				return nil, err
			}
			state := zeroAIObjectiveInitialState()
			if binding.ambient {
				// Explicit annotation from native Dock entry3640. These are
				// not inferred from the objective's human-readable name.
				for i := range 10 {
					state.Values[i] = resourcePointer(uint8(1))
				}
				state.Field1 = 1
			}
			annotations = append(annotations, namedSensorInitialState{
				Registry: binding.registry, Name: binding.objective, Family: 3,
				State: SensorInitialState{AIObjective: state},
			})
			for _, def := range scene.Sensors {
				if !def.Global && def.Key == binding.registry && def.Variant == 1 {
					squad := &SquadInitialState{AIObjective: ref}
					if mode == "members" && binding.ambient {
						// Native Dock3640 has positive desired population only
						// for these two ambient groups. The client compares this
						// vector with its existing members before allocating actors.
						// Keep field6's candidate-scoring seed at its legal zero
						// constructor value instead of copying the captured seed.
						switch def.Name {
						case "sq_amb_fallen_north_2":
							squad.DesiredMemberCounts = &[]int16{3, 2}
						case "sq_amb_fallen_south_1":
							squad.DesiredMemberCounts = &[]int16{2, 2}
						}
						if squad.DesiredMemberCounts != nil {
							resetValue := uint32(1)
							squad.Field5 = &resetValue
						}
					}
					annotations = append(annotations, namedSensorInitialState{
						Registry: def.Key, Name: def.Name, Family: def.Variant,
						State: SensorInitialState{Squad: squad},
					})
				}
			}
		}
	}
	return annotations, nil
}
