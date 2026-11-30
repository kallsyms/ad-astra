package bap

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

// Only normalized content identifiers/names/schema bindings are embedded.
// Raw package assets are not needed by the server.
//
//go:embed content/*_sensor_catalog.json.gz content/*_sensor_defaults.json.gz content/*_world_encounters.json.gz content/*_world_collectibles.json.gz content/public_ambient_policy.json.gz
var sensorCatalogFiles embed.FS

var loadTowerSensorDefaults = sync.OnceValues(func() (map[string]SensorInitialState, error) {
	return loadSensorDefaults("tower")
})

var loadReefSensorDefaults = sync.OnceValues(func() (map[string]SensorInitialState, error) {
	return loadSensorDefaults("reef")
})

func loadSensorDefaults(catalog string) (map[string]SensorInitialState, error) {
	blob, err := readEmbeddedContentJSON(sensorCatalogFiles, "content/"+catalog+"_sensor_defaults.json.gz")
	if err != nil {
		return nil, err
	}
	var data struct {
		Defaults map[string]SensorInitialState `json:"defaults"`
	}
	if err := json.Unmarshal(blob, &data); err != nil {
		return nil, err
	}
	scenes, err := loadPackageSceneCatalog(catalog)
	if err != nil {
		return nil, err
	}
	definitions := map[string]SensorInitialDefinition{}
	for _, scene := range scenes {
		for _, def := range scene.Sensors {
			definitions[def.Key+":"+def.Name] = def
		}
	}
	for name, state := range data.Defaults {
		def, ok := definitions[name]
		if !ok {
			return nil, fmt.Errorf("%s default has no package sensor: %s", catalog, name)
		}
		if _, _, err := encodeSensorInitial(def, state); err != nil {
			return nil, err
		}
	}
	return data.Defaults, nil
}

type packageSceneDefinition struct {
	PackageName string                    `json:"-"` // Authored parent scenario name, shared by its scene slices.
	EntryTag    string                    `json:"entry_tag"`
	StateHash   string                    `json:"state_hash"`
	StateIndex  int32                     `json:"state_index"`
	Public      *bool                     `json:"public"` // scenario state+0x0c; nil means metadata was not extracted.
	MapBubble   int32                     `json:"map_bubble"`
	Sensors     []SensorInitialDefinition `json:"sensors"`
}

func sceneWithGlobalDefinitions(scene packageSceneDefinition, globals map[StorySensorKey]SensorInitialDefinition) (packageSceneDefinition, error) {
	seen := make(map[StorySensorKey]bool, len(scene.Sensors))
	for _, definition := range scene.Sensors {
		key, err := definition.sensorKey()
		if err != nil {
			return packageSceneDefinition{}, err
		}
		seen[key] = true
	}
	if len(globals) != 0 {
		scene.Sensors = append([]SensorInitialDefinition(nil), scene.Sensors...)
	}
	for _, key := range sortedStorySensorKeys(globals) {
		if !seen[key] {
			scene.Sensors = append(scene.Sensors, globals[key])
		}
	}
	return scene, nil
}

// Global placements stay resident across the selected scenario's map slices.
// Keep their authored scope; callers decide which service owns each definition.
func globalSensorDefinitions(scenes []packageSceneDefinition) (map[StorySensorKey]SensorInitialDefinition, error) {
	definitions := map[StorySensorKey]SensorInitialDefinition{}
	for _, scene := range scenes {
		for _, definition := range scene.Sensors {
			if !definition.Global {
				continue
			}
			key, err := definition.sensorKey()
			if err != nil {
				return nil, err
			}
			if old, exists := definitions[key]; exists && !reflect.DeepEqual(old, definition) {
				return nil, fmt.Errorf("conflicting global sensor definition %+v", key)
			}
			definitions[key] = definition
		}
	}
	return definitions, nil
}

type cachedGlobalDefinitions struct {
	once sync.Once
	defs map[StorySensorKey]SensorInitialDefinition
	err  error
}

type packageSceneCatalogEntry struct {
	once   sync.Once
	scenes []packageSceneDefinition
	err    error
}

type packageSceneCatalogCache struct {
	files   fs.FS
	mu      sync.Mutex
	entries map[string]*packageSceneCatalogEntry
}

func newPackageSceneCatalogCache(files fs.FS) *packageSceneCatalogCache {
	return &packageSceneCatalogCache{
		files:   files,
		entries: make(map[string]*packageSceneCatalogEntry),
	}
}

func (c *packageSceneCatalogCache) load(name string) ([]packageSceneDefinition, error) {
	if name == "" || strings.ContainsAny(name, "/\\") {
		return nil, nil
	}
	path := "content/" + name + "_sensor_catalog.json.gz"
	c.mu.Lock()
	entry, ok := c.entries[name]
	if !ok {
		if !embeddedContentExists(c.files, path) {
			c.mu.Unlock()
			return nil, nil
		}
		entry = &packageSceneCatalogEntry{}
		c.entries[name] = entry
	}
	c.mu.Unlock()
	entry.once.Do(func() {
		entry.scenes, entry.err = readPackageSceneCatalog(c.files, name)
		if entry.err == nil {
			entry.err = validateLoadedCatalogSensedSchemas(entry.scenes)
		}
	})
	return entry.scenes, entry.err
}

func (c *packageSceneCatalogCache) loadedCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

var defaultPackageSceneCache = newPackageSceneCatalogCache(sensorCatalogFiles)

func loadPackageSceneCatalog(name string) ([]packageSceneDefinition, error) {
	return defaultPackageSceneCache.load(name)
}

var (
	patrolGlobalDefinitionsMu sync.Mutex
	patrolGlobalDefinitions   = make(map[string]*cachedGlobalDefinitions)
)

func loadPatrolGlobalDefinitionsFor(catalog string) (map[StorySensorKey]SensorInitialDefinition, error) {
	if catalog == "" {
		return nil, nil
	}
	patrolGlobalDefinitionsMu.Lock()
	entry, ok := patrolGlobalDefinitions[catalog]
	if !ok {
		entry = &cachedGlobalDefinitions{}
		patrolGlobalDefinitions[catalog] = entry
	}
	patrolGlobalDefinitionsMu.Unlock()
	entry.once.Do(func() {
		scenes, err := loadPackageSceneCatalog(catalog)
		if err != nil {
			entry.err = err
			return
		}
		entry.defs, entry.err = globalSensorDefinitions(scenes)
	})
	return entry.defs, entry.err
}

var loadPatrolGlobalDefinitions = sync.OnceValues(func() (map[string]map[StorySensorKey]SensorInitialDefinition, error) {
	result := map[string]map[StorySensorKey]SensorInitialDefinition{}
	for selection, definition := range activityDefinitions {
		if selection.ActivityType != directorActivityTypePatrol {
			continue
		}
		defs, err := loadPatrolGlobalDefinitionsFor(definition.Catalog)
		if err != nil {
			return nil, err
		}
		result[definition.Catalog] = defs
	}
	return result, nil
})

var loadPackageScenes = sync.OnceValues(func() (map[string][]packageSceneDefinition, error) {
	paths, err := fs.Glob(sensorCatalogFiles, "content/*_sensor_catalog.json.gz")
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no package scene catalogs")
	}
	all := make(map[string][]packageSceneDefinition, len(paths))
	for _, path := range paths {
		name := strings.TrimSuffix(strings.TrimPrefix(path, "content/"), "_sensor_catalog.json.gz")
		scenes, err := loadPackageSceneCatalog(name)
		if err != nil {
			return nil, err
		}
		all[name] = scenes
	}
	if _, err := catalogSensedSchemas(all); err != nil {
		return nil, err
	}
	return all, nil
})

// Embedded package descriptors bind each native sensor family to its
// observation schema. Keeping this lightweight index avoids unmarshaling all
// embedded scene catalogs (~89 MB JSON) on the first C06 packet; every lazily
// loaded catalog validates its own sensed schemas against this table, and unit
// tests verify exact equivalence across all embedded catalogs.
var packageSensedSchemaIndex = map[int]uint32{
	1:  0x80800357,
	2:  0x808005d9,
	3:  0x80800830,
	4:  0x80800387,
	8:  0x80802068,
	12: 0x80802c30,
	22: 0x80803167,
	24: 0x8080048a,
	26: 0x808029a9,
	27: 0x8080077e,
	28: 0x808005c3,
	37: 0x8080228d,
	39: 0x80802b18,
	63: 0x8080315e,
}

// Package descriptors bind each native sensor family to its observation
// schema. Share those bindings with C06 decoding instead of maintaining a
// mission-specific subset. This selects a layout, not permission to report:
// the selected scene and stream owner still validate every decoded key.
var loadSensedSchemas = sync.OnceValues(func() (map[int]uint32, error) {
	schemas := make(map[int]uint32, len(packageSensedSchemaIndex))
	for family, handle := range packageSensedSchemaIndex {
		if _, known := selectedSchemas[handle]; !known && !(family == 4 && handle == 0x80800387) {
			return nil, fmt.Errorf("unknown sensed schema %08x for family %d", handle, family)
		}
		schemas[family] = handle
	}
	return schemas, nil
})

func validateLoadedCatalogSensedSchemas(scenes []packageSceneDefinition) error {
	schemas, err := catalogSensedSchemas(map[string][]packageSceneDefinition{"": scenes})
	if err != nil {
		return err
	}
	for family, handle := range schemas {
		expected, ok := packageSensedSchemaIndex[family]
		if !ok || expected != handle {
			return fmt.Errorf("sensed schema %08x for family %d diverges from package index", handle, family)
		}
	}
	return nil
}

func catalogSensedSchemas(scenes map[string][]packageSceneDefinition) (map[int]uint32, error) {
	schemas := make(map[int]uint32)
	for _, catalog := range scenes {
		for _, scene := range catalog {
			for _, def := range scene.Sensors {
				if def.SenseSchema == nil {
					continue
				}
				handle, err := strconv.ParseUint(*def.SenseSchema, 16, 32)
				if err != nil {
					return nil, err
				}
				// Family 4 has a typed dynamic-value decoder rather than a
				// generic schema descriptor in selectedSchemas.
				if _, known := selectedSchemas[uint32(handle)]; !known && !(def.Variant == 4 && handle == 0x80800387) {
					return nil, fmt.Errorf("unknown sensed schema %08x for family %d", handle, def.Variant)
				}
				if previous, ok := schemas[def.Variant]; ok && previous != uint32(handle) {
					return nil, fmt.Errorf("conflicting sensed schemas for family %d", def.Variant)
				}
				schemas[def.Variant] = uint32(handle)
			}
		}
	}
	return schemas, nil
}

func readPackageSceneCatalog(files fs.FS, name string) ([]packageSceneDefinition, error) {
	path := "content/" + name + "_sensor_catalog.json.gz"
	blob, err := readEmbeddedContentJSON(files, path)
	if err != nil {
		return nil, err
	}
	var catalog struct {
		FormatVersion int `json:"format_version"`
		Scenario      struct {
			Name   string                   `json:"name"`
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
	for index := range catalog.Scenario.Scenes {
		catalog.Scenario.Scenes[index].PackageName = catalog.Scenario.Name
		scene := catalog.Scenario.Scenes[index]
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
	return catalog.Scenario.Scenes, nil
}

func readPackageScenes(files fs.FS) (map[string][]packageSceneDefinition, error) {
	all := make(map[string][]packageSceneDefinition)
	paths, err := globEmbeddedContentJSON(files, "content/*_sensor_catalog.json")
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no package scene catalogs")
	}
	for _, path := range paths {
		name := trimEmbeddedContentSuffix(strings.TrimPrefix(path, "content/"), "_sensor_catalog.json")
		scenes, err := readPackageSceneCatalog(files, name)
		if err != nil {
			return nil, err
		}
		all[name] = scenes
	}
	if _, err := catalogSensedSchemas(all); err != nil {
		return nil, err
	}
	return all, nil
}

// Resolve within the selected activity's scenario state. Registry keys and
// authored names can recur in other states; neither is a global identifier.
func (scene packageSceneDefinition) sensorNamed(registry, name string, family int) (SensorInitialDefinition, error) {
	var found SensorInitialDefinition
	count := 0
	for _, def := range scene.Sensors {
		if def.Key == registry && def.Name == name && def.Variant == family {
			found = def
			count++
		}
	}
	if name == "" || count != 1 {
		return SensorInitialDefinition{}, fmt.Errorf("scene %s sensor %s:%d:%s has %d matches", scene.StateHash, registry, family, name, count)
	}
	if _, err := found.sensorKey(); err != nil {
		return SensorInitialDefinition{}, err
	}
	return found, nil
}

type namedSensorInitialState struct {
	Registry string
	Name     string
	Family   int
	State    SensorInitialState
}

// Typed annotations must bind exactly once in this scene. Retained instance
// records win over first-visit defaults. This produces initialization only;
// runtime commands must use their own delta codecs, not reset a live sensor.
func buildNamedPackageSceneInitial(scene packageSceneDefinition, annotations []namedSensorInitialState, retained map[StorySensorKey]initialSensorRecord) ([]byte, error) {
	records := make(map[StorySensorKey]initialSensorRecord)
	for _, annotation := range annotations {
		def, err := scene.sensorNamed(annotation.Registry, annotation.Name, annotation.Family)
		if err != nil {
			return nil, err
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		if _, exists := records[key]; exists {
			return nil, fmt.Errorf("duplicate scene annotation for %v", key)
		}
		data, bits, err := encodeSensorInitial(def, annotation.State)
		if err != nil {
			return nil, err
		}
		records[key] = initialSensorRecord{Data: data, Bits: bits}
	}
	for key, record := range retained {
		records[key] = record
	}
	return buildPackageSceneInitial(scene, nil, records)
}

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
	scenes, err := loadPackageSceneCatalog(activity)
	if err != nil {
		return packageSceneDefinition{}, err
	}
	for _, scene := range scenes {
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
	towerScenes, err := loadPackageSceneCatalog("tower")
	if err != nil {
		return packageSceneDefinition{}, err
	}
	for _, source := range towerScenes {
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
		for _, neighbor := range towerScenes {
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
	var records []orderedInitialSensorRecord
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
		records = append(records, orderedInitialSensorRecord{Key: key, initialSensorRecord: record})
	}
	return marshalOrderedSensorRecords(records, true)
}
