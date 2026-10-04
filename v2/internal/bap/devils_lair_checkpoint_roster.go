package bap

import (
	"fmt"
	"reflect"
	"sort"
)

// Native primary9799/9839 reset the shared union, including globals declared
// by other maps. These are neutral reset records, not entry music starts or
// previous encounter demands. Players, stats and timer are generated separately.
func devilsCheckpointGlobals() (map[StorySensorKey]initialSensorRecord, error) {
	defs, err := devilsLairGlobalDefinitions()
	if err != nil {
		return nil, err
	}
	result := map[StorySensorKey]initialSensorRecord{}
	for key, def := range defs {
		if checkpointOwnedPlayerFamily(key.Variant) {
			continue
		}
		record, err := devilsLairNeutralGlobal(def)
		if err != nil {
			return nil, err
		}
		result[key] = record
	}
	return result, nil
}

func checkpointOwnedPlayerFamily(family int) bool {
	return family == 12 || family == 15 || family == 17
}

// The three authored strike encounter states declare the primary activity
// globals. Independent first-admission and checkpoint streams register this
// same roster before loading a local encounter.
func devilsLairGlobalDefinitions() (map[StorySensorKey]SensorInitialDefinition, error) {
	scenes, err := loadPackageScenes()
	if err != nil {
		return nil, err
	}
	result := map[StorySensorKey]SensorInitialDefinition{}
	for _, scene := range scenes["devils-lair"] {
		// The catalog also contains other Cosmodrome activities. Only the three
		// authored strike encounter states define this shared reset union.
		owned := false
		for _, identity := range devilsSceneIdentities {
			owned = owned || scene.StateHash == identity.state
		}
		if !owned {
			continue
		}
		for _, def := range scene.Sensors {
			if def.Global {
				key, err := def.sensorKey()
				if err != nil {
					return nil, err
				}
				if previous, exists := result[key]; exists && !reflect.DeepEqual(previous, def) {
					return nil, fmt.Errorf("conflicting Lair global definition %+v", key)
				}
				result[key] = def
			}
		}
	}
	return result, nil
}

// The primary registers these activity globals before its first Current, and
// they remain resident when its local scene changes. Admission and checkpoint
// share definitions; their constructors, live authority and reset policies stay
// with their respective callers.
func devilsLairSceneWithGlobals(scene packageSceneDefinition) (packageSceneDefinition, error) {
	globals, err := devilsLairGlobalDefinitions()
	if err != nil {
		return packageSceneDefinition{}, err
	}
	return sceneWithGlobalDefinitions(scene, globals)
}

// This is checkpoint-only. Ordinary first-entry/travel keeps its own projection.
// Refinery/Lair reset to encounter entry is an explicit reconstruction policy;
// the complete global initialization lifecycle is captured for Blast.
func devilsCheckpointCompleteScene(scene string) ([]byte, error) {
	var body []byte
	var err error
	identity, ok := devilsSceneIdentities[scene]
	if !ok {
		return nil, fmt.Errorf("unsupported checkpoint scene %q", scene)
	}
	switch scene {
	case "blast":
		body, err = devilsBlastScene()
	case "refinery":
		body, err = devilsRefineryCheckpointScene()
	case "lair":
		body, err = devilsLairCheckpointScene()
	default:
		return nil, fmt.Errorf("unsupported checkpoint scene %q", scene)
	}
	if err != nil {
		return nil, err
	}
	return devilsCheckpointCompleteRoster(identity.state, body)
}

func devilsCheckpointCompleteRoster(state string, body []byte) ([]byte, error) {
	// Reject captured player data before supplementing anything; ownership is not
	// repaired by silently filtering an arbitrary callback's player records.
	if _, err := checkpointOwnedScene(body); err != nil {
		return nil, err
	}
	scene, err := packageScene("devils-lair", state)
	if err != nil {
		return nil, err
	}
	globals, err := devilsCheckpointGlobals()
	if err != nil {
		return nil, err
	}
	locals := map[StorySensorKey]bool{}
	for _, def := range scene.Sensors {
		if !def.Global {
			key, err := def.sensorKey()
			if err != nil {
				return nil, err
			}
			locals[key] = true
		}
	}
	out := map[StorySensorKey]initialSensorRecord{}
	for key, r := range globals {
		out[key] = r
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return nil, err
	}
	seen := map[StorySensorKey]bool{}
	for _, r := range parsed.Records {
		if seen[r.Key] {
			return nil, fmt.Errorf("duplicate checkpoint source %+v", r.Key)
		}
		seen[r.Key] = true
		_, global := globals[r.Key]
		if !locals[r.Key] && !global {
			return nil, fmt.Errorf("unrelated checkpoint local %+v", r.Key)
		}
		// Current controller/wipe and generated populated filters are owned policy.
		// Sparse late objectives must not replace their complete reset baseline.
		if locals[r.Key] || r.Key.Key == 0x4786c0e0 || r.Key.Variant == 33 {
			data := append([]byte(nil), r.Data...)
			if r.Key == (StorySensorKey{0x4786c0e0, 16, 3}) {
				if !validDevilsLairController(r.initialSensorRecord) {
					return nil, fmt.Errorf("unsupported checkpoint controller initialization")
				}
				// Late Lair phase updates use reset=false; a full checkpoint
				// lifetime must initialize the validated complete controller.
				life, err := readActivityLifetimeRecord(r.initialSensorRecord)
				if err != nil {
					return nil, err
				}
				record, err := life.record(true)
				if err != nil {
					return nil, err
				}
				data = record.Data
				r.Bits = record.Bits
			}
			out[r.Key] = initialSensorRecord{data, r.Bits}
		}
	}

	for key := range locals {
		if !seen[key] {
			return nil, fmt.Errorf("missing checkpoint local %+v", key)
		}
	}
	for _, key := range []StorySensorKey{{0x4786c0e0, 16, 3}, {0x4786c0e0, 34, 1}} {
		if !seen[key] {
			return nil, fmt.Errorf("missing owned checkpoint lifecycle %+v", key)
		}
	}
	keys := make([]StorySensorKey, 0, len(out))
	for key := range out {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		if a.Variant != b.Variant {
			return a.Variant < b.Variant
		}
		return a.Index < b.Index
	})
	var records []orderedInitialSensorRecord
	for _, key := range keys {
		records = append(records, orderedInitialSensorRecord{Key: key, initialSensorRecord: out[key]})
	}
	stream, err := marshalSensorStream(parsed.Header, records)
	if err != nil {
		return nil, err
	}
	return checkpointOwnedScene(stream)
}
