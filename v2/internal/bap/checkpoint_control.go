package bap

import (
	"fmt"
)

func checkpointWipeIdleRecord(ready bool) initialSensorRecord {
	record, err := idleHardWipeState(ready).record(true)
	if err != nil {
		panic(err)
	} // Fixed native initializer has no invalid inputs.
	return record
}

func checkpointSceneLifecycleFor(body []byte, policy checkpointScenePolicy, controller, wipe StorySensorKey, resume bool) ([]byte, error) {
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	changes := map[StorySensorKey]initialSensorRecord{}
	local := false
	for _, r := range parsed.Records {
		local = local || r.Key.Key == policy.Registry
		switch r.Key {
		case controller:
			life, err := readActivityLifetimeRecord(r.initialSensorRecord)
			if err != nil || life.PhaseIndex != policy.EntryPhaseIndex {
				return nil, fmt.Errorf("unsupported checkpoint controller for slice%d: %v", policy.Index, err)
			}
			policy.applySpawnOverride(&life)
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
			changes[r.Key] = checkpointWipeIdleRecord(resume)
		}
	}
	if len(changes) != 2 || !resume && !local {
		return nil, fmt.Errorf("checkpoint lifecycle globals missing")
	}
	if resume {
		parsed.Header.StreamStart = false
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
	}
	return out, nil
}

// Checkpoint scene reconstruction retains the same scoreboard world. Its
// generated statistics supplement must carry that world's cumulative time,
// not a fresh zero-valued admission reference. The shared stage binds Initial
// pause and Playing resume after the final world sequence is reserved.
func checkpointGameplayStageFor(body []byte, clock gameplayClockState, scoreboard StorySensorKey) (missionPublicationStage, error) {
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return missionPublicationStage{}, err
	}
	stage := missionPublicationStage{body: body, commands: 1, records: parsed.Records}
	if !clock.started {
		return stage, nil
	}
	for index, record := range stage.records {
		if record.Key != scoreboard {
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
	if err := stage.includeGameplayClock(clock, scoreboard); err != nil {
		return missionPublicationStage{}, err
	}
	return stage, nil
}
