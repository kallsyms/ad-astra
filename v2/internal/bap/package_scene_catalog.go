package bap

import (
	"embed"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
)

// Only normalized content identifiers/names/schema bindings are embedded.
// Raw package assets are not needed by the server.
//
//go:embed content/*_sensor_catalog.json content/tower_sensor_defaults.json
var sensorCatalogFiles embed.FS

var loadTowerSensorDefaults = sync.OnceValues(func() (map[string]SensorInitialState, error) {
	blob, err := sensorCatalogFiles.ReadFile("content/tower_sensor_defaults.json")
	if err != nil {
		return nil, err
	}
	var data struct {
		Defaults map[string]SensorInitialState `json:"defaults"`
	}
	if err := json.Unmarshal(blob, &data); err != nil {
		return nil, err
	}
	scenes, err := loadPackageScenes()
	if err != nil {
		return nil, err
	}
	definitions := map[string]SensorInitialDefinition{}
	for _, scene := range scenes["tower"] {
		for _, def := range scene.Sensors {
			definitions[def.Key+":"+def.Name] = def
		}
	}
	for name, state := range data.Defaults {
		def, ok := definitions[name]
		if !ok {
			return nil, fmt.Errorf("tower default has no package sensor: %s", name)
		}
		if _, _, err := encodeSensorInitial(def, state); err != nil {
			return nil, err
		}
	}
	return data.Defaults, nil
})

type packageSceneDefinition struct {
	EntryTag  string                    `json:"entry_tag"`
	StateHash string                    `json:"state_hash"`
	MapBubble int32                     `json:"map_bubble"`
	Sensors   []SensorInitialDefinition `json:"sensors"`
}

var loadPackageScenes = sync.OnceValues(func() (map[string][]packageSceneDefinition, error) {
	all := make(map[string][]packageSceneDefinition)
	for _, name := range []string{"tower", "guardian"} {
		blob, err := sensorCatalogFiles.ReadFile("content/" + name + "_sensor_catalog.json")
		if err != nil {
			return nil, err
		}
		var catalog struct {
			FormatVersion int `json:"format_version"`
			Scenario      struct {
				Scenes []packageSceneDefinition `json:"scenes"`
			} `json:"scenario"`
		}
		if err := json.Unmarshal(blob, &catalog); err != nil {
			return nil, err
		}
		if catalog.FormatVersion != 1 {
			return nil, fmt.Errorf("unsupported %s scene catalog", name)
		}
		seenStates := map[string]bool{}
		for _, scene := range catalog.Scenario.Scenes {
			if scene.MapBubble < 0 || scene.MapBubble >= 64 || seenStates[scene.StateHash] {
				return nil, fmt.Errorf("invalid/duplicate %s scene %s", name, scene.StateHash)
			}
			seenStates[scene.StateHash] = true
			seen := map[StorySensorKey]bool{}
			for _, def := range scene.Sensors {
				key, err := def.sensorKey()
				if err != nil {
					return nil, err
				}
				if seen[key] {
					return nil, fmt.Errorf("duplicate sensor %v", key)
				}
				seen[key] = true
				if _, _, err := encodeSensorInitial(def, SensorInitialState{}); err != nil {
					return nil, err
				}
			}
		}
		all[name] = catalog.Scenario.Scenes
	}
	return all, nil
})

func (d SensorInitialDefinition) sensorKey() (StorySensorKey, error) {
	key, err := strconv.ParseUint(d.Key, 16, 32)
	if err != nil || len(d.Key) != 8 || d.Variant < 0 || d.Variant > 125 || d.Index < 0 || d.Index > 32767 {
		return StorySensorKey{}, fmt.Errorf("invalid package sensor %s:%d:%d", d.Key, d.Variant, d.Index)
	}
	for _, schema := range []*string{d.AuthSchema, d.SenseSchema} {
		if schema != nil {
			value, err := strconv.ParseUint(*schema, 16, 32)
			if err != nil || len(*schema) != 8 || value>>16 != 0x8080 {
				return StorySensorKey{}, fmt.Errorf("invalid sensor schema for %s", d.Name)
			}
		}
	}
	return StorySensorKey{uint32(key), d.Variant, d.Index}, nil
}

func packageScene(activity, state string) (packageSceneDefinition, error) {
	all, err := loadPackageScenes()
	if err != nil {
		return packageSceneDefinition{}, err
	}
	for _, scene := range all[activity] {
		if scene.StateHash == state {
			return scene, nil
		}
	}
	return packageSceneDefinition{}, fmt.Errorf("unknown %s scene state %s", activity, state)
}

type initialSensorRecord struct {
	Data []byte
	Bits int
}

func readInitialSensorRecords(body []byte) (map[StorySensorKey]initialSensorRecord, error) {
	r := newBubbleReader(body)
	r.u(8)
	if r.bit() {
		return nil, fmt.Errorf("initial scene requires a separate ownership header")
	}
	r.u(32)
	r.bit()
	result := map[StorySensorKey]initialSensorRecord{}
	for r.bit() && r.err == nil {
		key := StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}
		n := r.u(32)
		if r.err != nil || n == 0 || n > uint64(len(body)*8-r.BitOffset()) {
			return nil, fmt.Errorf("invalid initial sensor extent")
		}
		if _, ok := result[key]; ok {
			return nil, fmt.Errorf("duplicate initial sensor %v", key)
		}
		result[key] = initialSensorRecord{readOpaqueBits(r, int(n)), int(n)}
	}
	if !r.padding() {
		return nil, fmt.Errorf("invalid initial scene padding")
	}
	return result, nil
}

func towerPackageScene(index int32) (packageSceneDefinition, error) {
	all, err := loadPackageScenes()
	if err != nil {
		return packageSceneDefinition{}, err
	}
	for _, source := range all["tower"] {
		// The low three wire-index bits select a slice of the map bubble.
		// The ordinary Tower states use slice zero (24 = map 3, 16 = map 2).
		if source.MapBubble*8 != index {
			continue
		}
		scene := source
		scene.Sensors = append([]SensorInitialDefinition(nil), source.Sensors...)
		seen := map[StorySensorKey]bool{}
		for _, def := range scene.Sensors {
			k, _ := def.sensorKey()
			seen[k] = true
		}
		// Destination resources can be preloaded: preserve the global
		// Hangar actor set on a Plaza return. Unloaded keys are skipped by
		// the client; never include another area's local placements.
		for _, neighbor := range all["tower"] {
			for _, def := range neighbor.Sensors {
				k, _ := def.sensorKey()
				if def.Global && !seen[k] {
					scene.Sensors = append(scene.Sensors, def)
					seen[k] = true
				}
			}
		}
		return scene, nil
	}
	return packageSceneDefinition{}, fmt.Errorf("no Tower package scene for wire index %d", index)
}

// Callers supply current instance/admission state by key. Those records take
// precedence over authored defaults; never reset completed mission encounters
// merely because a player reloads a bubble. Membership and ownership headers
// are deliberately separate from this content initialization stream.
func buildPackageSceneInitial(scene packageSceneDefinition, defaults map[string]SensorInitialState, retained map[StorySensorKey]initialSensorRecord) ([]byte, error) {
	var w SchemaBitWriter
	w.WriteUint(0, 8) // caller supplies the live epoch/sequence
	w.WriteBit(false)
	w.WriteUint(0, 32)
	w.WriteBit(true)
	seen := map[StorySensorKey]bool{}
	for _, def := range scene.Sensors {
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		if seen[key] {
			return nil, fmt.Errorf("duplicate scene sensor %v", key)
		}
		seen[key] = true
		record, ok := retained[key]
		if !ok {
			data, bits, err := encodeSensorInitial(def, defaults[def.Key+":"+def.Name])
			if err != nil {
				return nil, err
			}
			record = initialSensorRecord{data, bits}
		}
		if record.Bits <= 0 || record.Bits > len(record.Data)*8 {
			return nil, fmt.Errorf("invalid retained state for %v", key)
		}
		w.WriteBit(true)
		w.WriteUint(uint64(key.Key), 32)
		w.WriteUint(uint64(key.Variant+1), 7)
		w.WriteUint(uint64(key.Index+32768), 16)
		w.WriteUint(uint64(record.Bits), 32)
		writeOpaqueBits(&w, record.Data, record.Bits)
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
