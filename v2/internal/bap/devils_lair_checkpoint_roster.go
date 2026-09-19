package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
)

const devilsCheckpointGlobalsSource = "captures/ps3/analysis/20260918-devils-lair/checkpoint-globals.json"

// Native primary9799/9839 reset the shared union, including globals declared
// by other maps. These are neutral reset records, not entry music starts or
// previous encounter demands. Players, stats and timer are generated separately.
var devilsCheckpointGlobals = sync.OnceValues(func() (map[StorySensorKey]initialSensorRecord, error) {
	defs, err := devilsCheckpointGlobalDefinitions()
	if err != nil {
		return nil, err
	}
	path, err := resolveRepoRelativePath(devilsCheckpointGlobalsSource)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var fixture struct {
		Conn      int `json:"conn_index"`
		Frame     int `json:"frame_order"`
		Identical int `json:"identical_frame_order"`
		Records   []struct {
			Key                  string
			Variant, Index, Bits int
			Hex                  string
		}
	}
	if err = json.Unmarshal(raw, &fixture); err != nil {
		return nil, err
	}
	if fixture.Conn != 1 || fixture.Frame != 9799 || fixture.Identical != 9839 {
		return nil, fmt.Errorf("invalid checkpoint global provenance")
	}
	result := map[StorySensorKey]initialSensorRecord{}
	for _, r := range fixture.Records {
		key, err := (SensorInitialDefinition{Key: r.Key, Variant: r.Variant, Index: r.Index}).sensorKey()
		if err != nil {
			return nil, err
		}
		data, err := hex.DecodeString(r.Hex)
		if err != nil {
			return nil, err
		}
		if _, ok := defs[key]; !ok || checkpointOwnedPlayerFamily(key.Variant) || r.Bits < 2 || len(data) != (r.Bits+7)/8 || data[0]&0x80 == 0 {
			return nil, fmt.Errorf("invalid checkpoint global record %+v", key)
		}
		if _, ok := result[key]; ok {
			return nil, fmt.Errorf("duplicate checkpoint global %+v", key)
		}
		result[key] = initialSensorRecord{data, r.Bits}
	}
	for key := range defs {
		if !checkpointOwnedPlayerFamily(key.Variant) {
			if _, ok := result[key]; !ok {
				return nil, fmt.Errorf("missing checkpoint global %+v", key)
			}
		}
	}
	return result, nil
})

func checkpointOwnedPlayerFamily(family int) bool {
	return family == 12 || family == 15 || family == 17
}

func devilsCheckpointGlobalDefinitions() (map[StorySensorKey]SensorInitialDefinition, error) {
	scenes, err := loadPackageScenes()
	if err != nil {
		return nil, err
	}
	result := map[StorySensorKey]SensorInitialDefinition{}
	for _, scene := range scenes["devils-lair"] {
		// The catalog also contains other Cosmodrome activities. Only the three
		// authored strike encounter states define this shared reset union.
		if scene.StateHash != "aa58dac2" && scene.StateHash != "e54193d4" && scene.StateHash != "9c04bad4" {
			continue
		}
		for _, def := range scene.Sensors {
			if def.Global {
				key, err := def.sensorKey()
				if err != nil {
					return nil, err
				}
				result[key] = def
			}
		}
	}
	if len(result) != 106 {
		return nil, fmt.Errorf("unsupported checkpoint global roster: %d", len(result))
	}
	return result, nil
}

// This is checkpoint-only. Ordinary first-entry/travel keeps its own projection.
// Refinery/Lair reset to encounter entry is an explicit reconstruction policy;
// the complete global initialization lifecycle is captured for Blast.
func devilsCheckpointCompleteScene(scene string) ([]byte, error) {
	var body []byte
	var err error
	var state string
	switch scene {
	case "blast":
		state = "e54193d4"
		body, err = devilsBlastScene()
	case "refinery":
		state = "aa58dac2"
		body, err = devilsRefineryCheckpointScene()
	case "lair":
		state = "9c04bad4"
		body, err = devilsLairCheckpointScene()
	default:
		return nil, fmt.Errorf("unsupported checkpoint scene %q", scene)
	}
	if err != nil {
		return nil, err
	}
	return devilsCheckpointCompleteRoster(state, body)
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
				data[0] |= 0x80
			}
			out[r.Key] = initialSensorRecord{data, r.Bits}
		}
	}
	// The old Refinery registry filter omitted six map-local scenario triggers.
	// Restore only these authored local keys from the native entry snapshot.
	if state == "aa58dac2" {
		fixture, err := loadSelectedAccountBurstFixture(selectedAccountBurstDef{name: "checkpoint-refinery-local-dependencies", source: "captures/ps3/analysis/20260918-devils-lair/refinery-transition.jsonl", conn: 2, frameOrder: 2384, context: 73, responseFrameOrder: 2396})
		if err != nil {
			return nil, err
		}
		for _, row := range fixture.Responses {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			p, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				return nil, err
			}
			for _, r := range p.Records {
				if locals[r.Key] && !seen[r.Key] {
					out[r.Key] = initialSensorRecord{r.Data, r.Bits}
					seen[r.Key] = true
				}
			}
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
	var w SchemaBitWriter
	copySchemaBits(&w, body, 0, parsed.HeaderBits)
	for _, key := range keys {
		r := out[key]
		w.WriteBit(true)
		w.WriteUint(uint64(key.Key), 32)
		w.WriteUint(uint64(key.Variant+1), 7)
		w.WriteUint(uint64(key.Index+32768), 16)
		w.WriteUint(uint64(r.Bits), 32)
		writeOpaqueBits(&w, r.Data, r.Bits)
	}
	w.WriteBit(false)
	return checkpointOwnedScene(w.Bytes())
}
