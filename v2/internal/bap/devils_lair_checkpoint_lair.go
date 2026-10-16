package bap

import "fmt"

// Reconstruct a Lair guard-entry checkpoint, not a captured retail checkpoint.
// Reuse the generated local roster and authored phase05/map21 controller;
// never retain phase06 boss demand, dead player senses or captured player state.
// The session adds its generated current players/stats/timer and waits for a
// fresh owned player admission before dispatching the new scene epoch.
func devilsLairCheckpointScene() ([]byte, error) {
	local, err := devilsSepiksScene()
	if err != nil {
		return nil, err
	}
	// A guard-entry retry must not restore the constructor-only closed door.
	// Replace exactly the existing local26 record, keeping the roster unchanged.
	scene, err := devilsLairSepiksSceneDefinition()
	if err != nil {
		return nil, err
	}
	doorDef, door, err := devilsLairHangarDoor(scene, true)
	if err != nil {
		return nil, err
	}
	doorKey, _ := doorDef.sensorKey()
	parsedLocal, err := parseSensorInitializationRecords(local)
	if err != nil {
		return nil, err
	}
	local, err = replaceInitialSensorRecords(local, parsedLocal, map[StorySensorKey]initialSensorRecord{doorKey: door})
	if err != nil {
		return nil, err
	}
	controller, ok, err := devilsLairLatePhaseController("objective.activate/devils_lair_sepiks_guards")
	if err != nil || !ok {
		return nil, fmt.Errorf("lair checkpoint controller unavailable: %w", err)
	}
	wipe := checkpointWipeIdleRecord(false)
	wipeBody, err := buildMissionRecordBody(StorySensorKey{storyCommonRegistry, 34, 1}, wipe.Data, wipe.Bits)
	if err != nil {
		return nil, err
	}
	// Objectives are global and survive a local reload. Retire the boss
	// objective from a prior phase6; startScene(lair) re-presents guard30.
	retire, ok, err := devilsLairLateObjective("objective.complete/devils_lair_sepiks")
	if err != nil || !ok {
		return nil, fmt.Errorf("lair checkpoint boss objective unavailable: %w", err)
	}
	var records []orderedInitialSensorRecord
	seen := map[StorySensorKey]bool{}
	for _, body := range [][]byte{local, controller, wipeBody, retire} {
		parsed, err := parseSensorInitializationRecords(body)
		if err != nil {
			return nil, err
		}
		for _, r := range parsed.Records {
			if seen[r.Key] {
				return nil, fmt.Errorf("duplicate lair checkpoint record %+v", r.Key)
			}
			seen[r.Key] = true
			records = append(records, r)
		}
	}
	stream, err := marshalOrderedSensorRecords(records, false)
	if err != nil {
		return nil, err
	}
	body, err := checkpointOwnedScene(stream, storyCommonRegistry)
	if err != nil {
		return nil, err
	}
	return devilsCheckpointSceneLifecycle(body, "lair", false)
}
