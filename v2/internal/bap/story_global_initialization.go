package bap

import (
	"fmt"
	"reflect"
	"strconv"
	"sync"
)

// See captures/ps3/analysis/authored-initialization-20261002/evidence.json.
const blastTransitionInitialRespawnTicks int32 = 300

// These authored activities host resident private-area globals on the primary
// simulation. Reef uses the same ownership split (July30 frame37247); its
// social residents are in resource group1 despite having no ambient host.
// Public areas have a separately hosted ambient service.
// Keep this explicit activity policy separate from the original resource groups.
func storyPrivateGlobalCatalog(catalog string) bool {
	for _, definition := range activityDefinitions {
		if definition.Catalog == catalog && definition.PrimaryHostsPrivateGlobals {
			return true
		}
	}
	return false
}

var (
	storyPrivateGlobalsMu sync.Mutex
	storyPrivateGlobals   = make(map[string]*cachedGlobalDefinitions)
)

func loadStoryPrivateGlobalsFor(catalog string) (map[StorySensorKey]SensorInitialDefinition, error) {
	if !storyPrivateGlobalCatalog(catalog) {
		return nil, nil
	}
	storyPrivateGlobalsMu.Lock()
	entry, ok := storyPrivateGlobals[catalog]
	if !ok {
		entry = &cachedGlobalDefinitions{}
		storyPrivateGlobals[catalog] = entry
	}
	storyPrivateGlobalsMu.Unlock()
	entry.once.Do(func() {
		scenes, err := loadPackageSceneCatalog(catalog)
		if err != nil {
			entry.err = err
			return
		}
		entry.defs, entry.err = storyPrivateGlobalDefinitions(scenes)
	})
	return entry.defs, entry.err
}

var loadStoryPrivateGlobals = sync.OnceValues(func() (map[string]map[StorySensorKey]SensorInitialDefinition, error) {
	result := map[string]map[StorySensorKey]SensorInitialDefinition{}
	for _, definition := range activityDefinitions {
		if !definition.PrimaryHostsPrivateGlobals || definition.Catalog == "" {
			continue
		}
		if _, seen := result[definition.Catalog]; seen {
			continue
		}
		defs, err := loadStoryPrivateGlobalsFor(definition.Catalog)
		if err != nil {
			return nil, err
		}
		result[definition.Catalog] = defs
	}
	return result, nil
})

var (
	primaryPrivateResourcesMu sync.Mutex
	primaryPrivateResources   = make(map[string]*cachedGlobalDefinitions)
)

func loadPrimaryPrivateResourcesFor(catalog string) (map[StorySensorKey]SensorInitialDefinition, error) {
	if catalog == "" {
		return nil, nil
	}
	primaryPrivateResourcesMu.Lock()
	entry, ok := primaryPrivateResources[catalog]
	if !ok {
		entry = &cachedGlobalDefinitions{}
		primaryPrivateResources[catalog] = entry
	}
	primaryPrivateResourcesMu.Unlock()
	entry.once.Do(func() {
		scenes, err := loadPackageSceneCatalog(catalog)
		if err != nil {
			entry.err = err
			return
		}
		entry.defs, entry.err = privateResourceDefinitions(scenes, false)
	})
	return entry.defs, entry.err
}

// A private social space owns local controllers as well as resident globals.
// Keep local definitions out of initializeStoryPrivateGlobals: visiting another
// map slice must not instantiate the previous slice's local residents.
var loadPrimaryPrivateResources = sync.OnceValues(func() (map[string]map[StorySensorKey]SensorInitialDefinition, error) {
	result := make(map[string]map[StorySensorKey]SensorInitialDefinition)
	for _, definition := range activityDefinitions {
		if !definition.PrimaryHostsPrivateAreas || definition.Catalog == "" {
			continue
		}
		if _, seen := result[definition.Catalog]; seen {
			continue
		}
		defs, err := loadPrimaryPrivateResourcesFor(definition.Catalog)
		if err != nil {
			return nil, err
		}
		result[definition.Catalog] = defs
	}
	return result, nil
})

// Publication and delivery recovery use the same primary ownership decision.
// Inbound player and incident reports still validate their separate ownership;
// this does not grant permission to report a resource owned by another service.
func (core *selectedAccountCore) ownsSensorResource(def SensorInitialDefinition) bool {
	if sensorResourceScopeAllows(def, core.Role) {
		return true
	}
	if core.Role == SelectedAccountPrimaryStream && activityDefinitions[core.Selection].PrimaryHostsPrivateAreas {
		resources, err := loadPrimaryPrivateResourcesFor(core.Catalog)
		if err != nil {
			return false
		}
		key, err := def.sensorKey()
		_, owned := resources[key]
		return err == nil && owned
	}
	if core.Role != SelectedAccountPrimaryStream || !def.Global || !storyPrivateGlobalCatalog(core.Catalog) {
		return false
	}
	globals, err := loadStoryPrivateGlobalsFor(core.Catalog)
	if err != nil {
		return false
	}
	key, err := def.sensorKey()
	_, owned := globals[key]
	return err == nil && owned
}

func storyPrivateGlobalDefinitions(scenes []packageSceneDefinition) (map[StorySensorKey]SensorInitialDefinition, error) {
	return privateResourceDefinitions(scenes, true)
}

func privateResourceDefinitions(scenes []packageSceneDefinition, globalsOnly bool) (map[StorySensorKey]SensorInitialDefinition, error) {
	globals := map[StorySensorKey]SensorInitialDefinition{}
	for _, scene := range scenes {
		if scene.Public == nil {
			return nil, fmt.Errorf("scene %s lacks authored public/private metadata", scene.StateHash)
		}
		if *scene.Public {
			continue
		}
		for _, def := range scene.Sensors {
			if globalsOnly && !def.Global || sensorResourceScopeAllows(def, SelectedAccountPrimaryStream) || !sensorResourceScopeAllows(def, SelectedAccountCurrentWorldStream) {
				continue
			}
			key, err := def.sensorKey()
			if err != nil {
				return nil, err
			}
			if previous, exists := globals[key]; exists && !reflect.DeepEqual(previous, def) {
				return nil, fmt.Errorf("conflicting private global definition %+v", key)
			}
			globals[key] = def
		}
	}
	return globals, nil
}

// Only definitions are shared across scenes. Live commands remain admission
// state, so a refresh or return cannot restart a timer or undo a changed filter.
func (core *selectedAccountCore) initializeStoryPrivateGlobals() (map[StorySensorKey]SensorInitialDefinition, error) {
	if core.Role != SelectedAccountPrimaryStream || !storyPrivateGlobalCatalog(core.Catalog) {
		return nil, nil
	}
	scenes, err := loadPackageSceneCatalog(core.Catalog)
	if err != nil {
		return nil, err
	}
	globals, err := loadStoryPrivateGlobalsFor(core.Catalog)
	if err != nil {
		return nil, err
	}
	if core.MissionAuthority == nil {
		core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}
	for key, def := range globals {
		if _, retained := core.MissionAuthority[key]; retained {
			continue
		}
		switch def.Name {
		case "obj_placement_ch4_m03._object_filter":
			token, err := authoredObjectToken(scenes, def.Key, "obj_placement_ch4_m03._object")
			if err != nil {
				return nil, err
			}
			core.MissionAuthority[key] = ObjectFilterState{Predicates: []ObjectFilterPredicate{HashFilterPredicate{Hash: token}}}
		case "wave_encounter_fallen_blast_transition._respawn_timer":
			// Reconstructed initial script policy, independently present before
			// Current in all three mission admissions. This does not infer a
			// recurring scheduler from subsequent retail timer samples.
			core.MissionAuthority[key] = missionTimerState{missionCountdownState(blastTransitionInitialRespawnTicks, int32(core.MissionClock))}
		default:
			if def.Variant == 17 {
				core.MissionAuthority[key] = missionTimerState{inactiveActivityTimer()}
			}
		}
	}
	return globals, nil
}

func authoredObjectToken(scenes []packageSceneDefinition, registry, name string) (uint32, error) {
	var token *string
	for _, scene := range scenes {
		for _, def := range scene.Sensors {
			if def.Key != registry || def.Name != name || def.Variant != 4 {
				continue
			}
			if def.ObjectToken == nil || token != nil && *token != *def.ObjectToken {
				return 0, fmt.Errorf("missing/conflicting authored object token for %s", name)
			}
			token = def.ObjectToken
		}
	}
	if token == nil {
		return 0, fmt.Errorf("missing authored object %s", name)
	}
	value, err := strconv.ParseUint(*token, 16, 32)
	return uint32(value), err
}
