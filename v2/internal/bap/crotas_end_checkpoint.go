package bap

import "fmt"

// A wipe reconstructs the native map, including its authored lamp entities.
// Ordinary scene refresh must never reset these objects. This generator is
// used only by the owned checkpoint unload/rejoin handshake.
func crotasEndCheckpointScene(name string) ([]byte, error) {
	policy, ok := missionCheckpointScene("crotas-end", name)
	if !ok {
		return nil, fmt.Errorf("unsupported raid checkpoint %q", name)
	}
	scene, err := crotasEndCheckpointDefinition(name)
	if err != nil {
		return nil, err
	}
	core := selectedAccountCore{Catalog: "crotas-end", Role: SelectedAccountPrimaryStream, Story: &storyMissionState{Kind: "crotas-end"}}
	if err := core.initializeStoryScene(scene); err != nil {
		return nil, err
	}
	life := crotasEndPhaseLifetime(int(policy.EntryPhaseIndex))
	life.Phase = ActivityLifetimeInitial
	core.MissionAuthority[StorySensorKey{crotasEndCommonRegistry, 16, 3}] = life
	core.MissionAuthority[StorySensorKey{crotasEndCommonRegistry, 34, 1}] = idleHardWipeState(false)
	retained := make(map[StorySensorKey]initialSensorRecord)
	selected := scene
	selected.Sensors = nil
	for _, def := range scene.Sensors {
		if !core.ownsSensorResource(def) {
			continue
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		if checkpointReservedSensor(key, crotasEndCommonRegistry) {
			continue
		}
		selected.Sensors = append(selected.Sensors, def)
		var record initialSensorRecord
		if state, present := core.MissionAuthority[key]; present {
			record, err = missionCommandRecord(state, true)
		} else {
			var data []byte
			var bits int
			data, bits, err = encodeSensorInitial(def, core.SensorAuthority[key])
			record = initialSensorRecord{data, bits}
		}
		if err != nil {
			return nil, err
		}
		retained[key] = record
	}
	return buildPackageSceneInitial(selected, nil, retained)
}

func (core *selectedAccountCore) resetCrotasEndScene(name string) error {
	if core.Catalog != "crotas-end" || core.Role != SelectedAccountPrimaryStream {
		return fmt.Errorf("invalid raid checkpoint scene owner")
	}
	scene, err := crotasEndCheckpointDefinition(name)
	if err != nil {
		return err
	}
	if err := core.clearCheckpointScene(scene); err != nil {
		return err
	}
	return core.initializeStoryScene(scene)
}

func crotasEndCheckpointDefinition(name string) (packageSceneDefinition, error) {
	policy, ok := missionCheckpointScene("crotas-end", name)
	if !ok {
		return packageSceneDefinition{}, fmt.Errorf("unsupported raid checkpoint %q", name)
	}
	scene, err := destinationPackageScene("crotas-end", policy.Index)
	if err != nil {
		return scene, err
	}
	globals, err := loadStoryPrivateGlobalsFor("crotas-end")
	if err != nil {
		return scene, err
	}
	return sceneWithGlobalDefinitions(scene, globals)
}
