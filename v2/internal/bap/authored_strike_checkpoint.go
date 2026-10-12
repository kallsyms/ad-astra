package bap

import (
	"fmt"
	"time"
)

// checkpointPolicy reconstructs only the selected scene's owned controllers.
// The common checkpoint service supplies players, receipts and countdowns; the
// script chooses which encounter phases can wipe and what retry restarts.
func (spec authoredStrikeSpec) checkpointPolicy(selection DirectorSelection, encounters map[string]checkpointEncounter, countdown time.Duration, lifetime func(int32) ActivityLifetimeState) *missionCheckpointPolicy {
	definition := func(name string) (packageSceneDefinition, ActivityAdmissionLayout, checkpointScenePolicy, error) {
		encounter, ok := encounters[name]
		if !ok {
			return packageSceneDefinition{}, ActivityAdmissionLayout{}, checkpointScenePolicy{}, fmt.Errorf("unknown %s checkpoint %q", spec.Catalog, name)
		}
		scene, err := destinationPackageScene(spec.Catalog, encounter.Scene.Index)
		if err == nil && spec.SceneGlobals != nil {
			scene, err = spec.SceneGlobals(scene)
		}
		if err != nil {
			return scene, ActivityAdmissionLayout{}, encounter.Scene, err
		}
		layout, err := destinationAdmissionLayout(scene)
		return scene, layout, encounter.Scene, err
	}
	initialize := func(core *selectedAccountCore, scene packageSceneDefinition) error {
		if spec.Initialize == nil {
			return nil
		}
		annotations, commands, err := spec.Initialize(scene)
		if err != nil {
			return err
		}
		return core.initializeMissionScene(scene, annotations, commands)
	}
	return &missionCheckpointPolicy{
		Lifetime: lifetime, Roster: checkpointAdmittedRoster, RetryType: "strike.checkpoint.retry", Countdown: countdown, Scenes: encounters,
		Generate: func(name string) ([]byte, error) {
			scene, layout, policy, err := definition(name)
			if err != nil {
				return nil, err
			}
			core := selectedAccountCore{Catalog: spec.Catalog, Selection: selection, Role: SelectedAccountPrimaryStream,
				MissionAuthority: map[StorySensorKey]missionSensorState{}}
			if err := initialize(&core, scene); err != nil {
				return nil, err
			}
			life := lifetime(policy.EntryPhaseIndex)
			life.Phase = ActivityLifetimeInitial
			policy.applySpawnOverride(&life)
			core.MissionAuthority[StorySensorKey{layout.Registry, 16, layout.Lifetime}] = life
			wipe, err := scene.sensorNamed(fmt.Sprintf("%08x", layout.Registry), "hard_wipe_globals", 34)
			if err != nil {
				return nil, err
			}
			wipeKey, err := wipe.sensorKey()
			if err != nil {
				return nil, err
			}
			core.MissionAuthority[wipeKey] = idleHardWipeState(false)
			selected := scene
			selected.Sensors = nil
			retained := map[StorySensorKey]initialSensorRecord{}
			for _, controller := range scene.Sensors {
				if !core.ownsSensorResource(controller) {
					continue
				}
				key, err := controller.sensorKey()
				if err != nil {
					return nil, err
				}
				if checkpointReservedSensor(key, layout.Registry) {
					continue
				}
				selected.Sensors = append(selected.Sensors, controller)
				var record initialSensorRecord
				if state, present := core.MissionAuthority[key]; present {
					record, err = missionCommandRecord(state, true)
				} else {
					record.Data, record.Bits, err = encodeSensorInitial(controller, core.SensorAuthority[key])
				}
				if err != nil {
					return nil, err
				}
				retained[key] = record
			}
			return buildPackageSceneInitial(selected, nil, retained)
		},
		Reset: func(core *selectedAccountCore, name string) error {
			if core.Catalog != spec.Catalog || core.Role != SelectedAccountPrimaryStream {
				return fmt.Errorf("invalid %s checkpoint owner", spec.Catalog)
			}
			scene, _, _, err := definition(name)
			if err != nil {
				return err
			}
			if err := core.clearCheckpointScene(scene); err != nil {
				return err
			}
			return initialize(core, scene)
		},
	}
}
