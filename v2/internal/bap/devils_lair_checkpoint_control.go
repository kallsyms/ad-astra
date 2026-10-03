package bap

import (
	"fmt"
)

func buildDevilsLairWipeIdle(ready bool) initialSensorRecord {
	record, err := devilsLairIdleWipe(ready).record(true)
	if err != nil {
		panic(err)
	} // Fixed native initializer has no invalid inputs.
	return record
}

// Native reset9799/9839 -> resume9866 changes only controller root0 raw1 ->4
// (decoded0 ->3). Keep the callback's own strike variables, scene root3 and opaque
// tail; do not import another activity's controller or captured player records.
func checkpointSceneLifecycle(body []byte, scene string, resume bool) ([]byte, error) {
	policy, supported := devilsCheckpointPolicy(scene)
	if !supported {
		return nil, fmt.Errorf("unsupported checkpoint scene %q", scene)
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	changes := map[StorySensorKey]initialSensorRecord{}
	local := false
	controller := StorySensorKey{0x4786c0e0, 16, 3}
	wipe := StorySensorKey{0x4786c0e0, 34, 1}
	for _, r := range parsed.Records {
		local = local || r.Key.Key == policy.Registry
		switch r.Key {
		case controller:
			life, err := readActivityLifetimeRecord(r.initialSensorRecord)
			if err != nil || life.PhaseIndex != policy.EntryPhaseIndex {
				return nil, fmt.Errorf("unsupported %s checkpoint controller: %v", scene, err)
			}
			life.Phase = ActivityLifetimeInitial
			if resume {
				life.Phase = ActivityLifetimePlaying
			}
			record, err := life.record(true)
			if err != nil {
				return nil, err
			}
			changes[r.Key] = record
		case wipe:
			if r.Bits != 199 {
				return nil, fmt.Errorf("unsupported checkpoint wipe authority")
			}
			changes[r.Key] = buildDevilsLairWipeIdle(resume)
		}
	}
	if len(changes) != 2 || !resume && !local {
		return nil, fmt.Errorf("checkpoint lifecycle globals missing")
	}
	out, err := replaceInitialSensorRecords(body, parsed, changes)
	if err != nil {
		return nil, err
	}
	if resume {
		out, _, err = filterSensorRecords(out, func(k StorySensorKey) bool { return k == controller || k == wipe })
		if err != nil {
			return nil, err
		}
		writeMSBUintBits(out, 41, 1, 0)
	}
	return out, nil
}

// Checkpoint scene reconstruction retains the same scoreboard world. Its
// generated statistics supplement must carry that world's cumulative time,
// not a fresh zero-valued admission reference. The shared stage binds Initial
// pause and Playing resume after the final world sequence is reserved.
func checkpointGameplayStage(body []byte, clock gameplayClockState) (missionPublicationStage, error) {
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return missionPublicationStage{}, err
	}
	stage := missionPublicationStage{body: body, commands: 1, records: parsed.Records}
	if !clock.started {
		return stage, nil
	}
	for index, record := range stage.records {
		if record.Key != activityScoreboardKey {
			continue
		}
		board, reset, err := parseActivityScoreboard(record.initialSensorRecord)
		if err != nil {
			return missionPublicationStage{}, err
		}
		board.ClockReference = &ActivityClockReference{WorldID: resourcePointer(clock.worldID), Ticks: clock.ticks}
		stage.records[index].initialSensorRecord, err = board.marshal(reset)
		if err != nil {
			return missionPublicationStage{}, err
		}
	}
	if err := stage.includeGameplayClock(clock); err != nil {
		return missionPublicationStage{}, err
	}
	return stage, nil
}
