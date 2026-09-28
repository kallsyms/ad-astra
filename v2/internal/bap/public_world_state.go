package bap

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// World lifetime is selected by the investment generation and authored ambient
// scenario. Connections carry observations; reconnecting does not create another
// encounter or restore enemies which that world has already cleared.
type publicWorldScope struct {
	Generation uint64
	Catalog    string
	Character  uint64
}

type publicWorldState struct {
	mu               sync.Mutex
	Seed             uint64
	PopulationBudget int
	Scenes           map[int32]*publicSceneState
	Owners           map[int32]*Session
}

type publicSceneState struct {
	Authority map[StorySensorKey]missionSensorState
	Initial   map[StorySensorKey]SensorInitialState
	Squads    map[StorySensorKey]*publicSquadState
}

type publicSquadState struct {
	ObservedPopulation bool
	Cleared            bool
}

// Alternatives describe authored entity candidates. Their lengths are NOT
// population maxima or demands. The server's bounded population policy below
// supplies demand independently, only for categories with a valid candidate.
type publicSquadMember struct {
	NameHash     string      `json:"name_hash"`
	Alternatives [3][]string `json:"alternatives"`
}
type publicSquadDefinition struct {
	Key              string              `json:"key"`
	Index            int                 `json:"index"`
	Name             string              `json:"name"`
	DefinitionTag    string              `json:"definition_tag"`
	DefinitionSHA256 string              `json:"definition_sha256"`
	Members          []publicSquadMember `json:"members"`
}
type publicEncounterScene struct {
	MapBubble  int32                   `json:"map_bubble"`
	StateIndex int32                   `json:"state_index"`
	StateHash  string                  `json:"state_hash"`
	Squads     []publicSquadDefinition `json:"squads"`
}

var publicEncounterCatalogs = sync.OnceValues(func() (map[string][]publicEncounterScene, error) {
	result := map[string][]publicEncounterScene{}
	for _, catalog := range []string{"patrol_world", "venus_world"} {
		data, err := sensorCatalogFiles.ReadFile("content/" + catalog + "_encounters.json")
		if err != nil {
			return nil, err
		}
		var file struct {
			FormatVersion int                    `json:"format_version"`
			Scenes        []publicEncounterScene `json:"scenes"`
		}
		if err := json.Unmarshal(data, &file); err != nil {
			return nil, err
		}
		if file.FormatVersion != 1 {
			return nil, fmt.Errorf("unsupported public encounter catalog")
		}
		result[catalog] = file.Scenes
	}
	return result, nil
})

// bindPublicWorldLifetime runs during validated admission, while the investment
// publication lock is held. The map is owned by the investment session rather
// than any one activity socket; old/new destination sockets retain their scope.
func (s *Session) bindPublicWorldLifetime(main *Session, core *selectedAccountCore) {
	if core.Role == SelectedAccountPrimaryStream || (core.Catalog != "patrol_world" && core.Catalog != "venus_world") {
		return
	}
	main.mu.Lock()
	defer main.mu.Unlock()
	if main.publicWorlds == nil {
		main.publicWorlds = map[publicWorldScope]*publicWorldState{}
	}
	for key := range main.publicWorlds {
		if key.Generation != main.resourceActivity.Generation {
			delete(main.publicWorlds, key)
		}
	}
	key := publicWorldScope{s.resourceJoinGeneration, core.Catalog, core.PlayerCharacterKey}
	world := main.publicWorlds[key]
	if world == nil {
		budget := 16
		if s.server != nil && s.server.WorldPopulationBudget > 0 {
			budget = s.server.WorldPopulationBudget
		}
		world = &publicWorldState{Seed: core.MissionSeed, PopulationBudget: budget, Scenes: map[int32]*publicSceneState{}, Owners: map[int32]*Session{}}
		main.publicWorlds[key] = world
	}
	core.PublicWorld = world
}

// A world can have overlapping old/target service sockets, but one scene's
// observations have exactly one admitted owner. Replacement requires a closed
// predecessor; its state survives, while the old connection loses write access.
func (s *Session) claimPublicScene(core *selectedAccountCore, index int32) error {
	if core.PublicWorld == nil {
		return nil
	}
	world := core.PublicWorld
	world.mu.Lock()
	defer world.mu.Unlock()
	if previous := world.Owners[index]; previous != nil && previous != s && !previous.closed.Load() {
		return fmt.Errorf("public scene %d already has a live admitted owner", index)
	}
	world.Owners[index] = s
	return nil
}

// Ambient template names are authored content classifications, not mission
// selection labels. Event/mission/ambush and transport-only templates remain
// under their own controllers. One member per available category within an
// explicit actor budget is local server policy, not recovered retail scheduling.
func ambientSquadName(name string) bool {
	if !strings.HasSuffix(name, "._squad[0]") {
		return false
	}
	for _, prefix := range []string{"amb_smpl_", "amb_ptrl_smpl_", "amb_dropship_", "simple_", "dropship_", "vex_dropship_"} {
		if strings.HasPrefix(name, prefix) && !strings.Contains(name, "_m2_") {
			return true
		}
	}
	return false
}

func (core *selectedAccountCore) initializePublicWorldScene(scene packageSceneDefinition) error {
	if core.Role == SelectedAccountPrimaryStream || (core.Catalog != "patrol_world" && core.Catalog != "venus_world") {
		return nil
	}
	if core.PublicWorld == nil {
		return fmt.Errorf("public world snapshot lacks a validated lifetime binding")
	}
	world := core.PublicWorld
	world.mu.Lock()
	defer world.mu.Unlock()
	index := scene.MapBubble*8 + scene.StateIndex
	state := world.Scenes[index]
	if state == nil {
		var err error
		state, err = core.newPublicScene(scene, world.Seed, world.PopulationBudget)
		if err != nil {
			return err
		}
		world.Scenes[index] = state
	}
	if core.MissionAuthority == nil {
		core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}
	if core.SensorAuthority == nil {
		core.SensorAuthority = map[StorySensorKey]SensorInitialState{}
	}
	for key, value := range state.Authority {
		core.MissionAuthority[key] = value
	}
	for key, value := range state.Initial {
		core.SensorAuthority[key] = value
	}
	return nil
}

func (core *selectedAccountCore) newPublicScene(scene packageSceneDefinition, seed uint64, budget int) (*publicSceneState, error) {
	state := &publicSceneState{Authority: map[StorySensorKey]missionSensorState{}, Initial: map[StorySensorKey]SensorInitialState{}, Squads: map[StorySensorKey]*publicSquadState{}}
	catalogs, err := publicEncounterCatalogs()
	if err != nil {
		return nil, err
	}
	var candidates []publicSquadDefinition
	for _, authored := range catalogs[core.Catalog] {
		if authored.MapBubble == scene.MapBubble && authored.StateIndex == scene.StateIndex && authored.StateHash == scene.StateHash {
			for _, squad := range authored.Squads {
				if ambientSquadName(squad.Name) {
					candidates = append(candidates, squad)
				}
			}
		}
	}
	// Stable seed ordering spreads the local budget among authored encounters;
	// it is retained for this world's lifetime, never rerolled on a refresh.
	owned := &selectedAccountCore{Catalog: core.Catalog, Role: core.Role, MissionSeed: seed, MissionAuthority: state.Authority}
	if core.Catalog == "patrol_world" {
		if err := owned.initializeStoryWorldScene(scene); err != nil {
			return nil, err
		}
	}
	squadKey := func(s publicSquadDefinition) StorySensorKey {
		k, _ := strconv.ParseUint(s.Key, 16, 32)
		return StorySensorKey{uint32(k), 1, s.Index}
	}
	sort.Slice(candidates, func(i, j int) bool {
		return owned.missionSpawnSeed(squadKey(candidates[i]), 1) < owned.missionSpawnSeed(squadKey(candidates[j]), 1)
	})
	for _, squad := range candidates {
		def, err := scene.sensorNamed(squad.Key, squad.Name, 1)
		if err != nil || !sensorResourceScopeAllows(def, core.Role) {
			return nil, fmt.Errorf("public squad outside authored scope: %s", squad.Name)
		}
		objectiveName := strings.TrimSuffix(squad.Name, "._squad[0]") + "._objective"
		objective, err := scene.sensorNamed(squad.Key, objectiveName, 3)
		if err != nil {
			return nil, err
		}
		objectiveKey, _ := objective.sensorKey()
		counts := make([]int16, len(squad.Members))
		active := false
		if budget > 0 {
			for member, category := range squad.Members {
				for _, alternatives := range category.Alternatives {
					if len(alternatives) > 0 && budget > 0 {
						counts[member] = 1
						budget--
						active = true
						break
					}
				}
			}
		}
		key := squadKey(squad)
		command := SquadSensorState{AIObjective: resourcePointer(SensorReference{objectiveKey.Key, 3, int16(objectiveKey.Index)}), DesiredMemberCounts: &counts, Unknown68: resourcePointer(int32(-1)), ObjectiveAttachment: resourcePointer(int32(0))}
		if _, _, err := owned.applyMissionSensorCommand(key, command, true, core.MissionClock); err != nil {
			return nil, err
		}
		state.Squads[key] = &publicSquadState{}
		// Local scheduling activates the first objective policy row.
		// The signed-byte flags and +18 remain unnamed; this is not a
		// reconstruction of retail per-template scheduling.
		if active {
			state.Initial[objectiveKey] = SensorInitialState{AIObjective: &AIObjectiveInitialState{Values: [24]int8{1}, Field1: 1}}
		}
	}
	for _, def := range scene.Sensors {
		if !sensorResourceScopeAllows(def, core.Role) {
			continue
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		if def.Variant == 4 && (strings.HasPrefix(def.Name, "candy_dynamic_objects[") || strings.HasPrefix(def.Name, "candy_explosive_objects[") || strings.HasPrefix(def.Name, "patrol_beacons[")) {
			if _, _, err := owned.applyMissionSensorCommand(key, ObjectInitialState{Enabled: true}, false, core.MissionClock); err != nil {
				return nil, err
			}
		}
		if def.Variant == 4 {
			if name, ok := publicWorldEntryObject(core.Catalog, def.Key, def.Name); ok {
				filter, err := scene.sensorNamed(def.Key, name, 33)
				if err != nil {
					return nil, err
				}
				filterKey, err := filter.sensorKey()
				if err != nil {
					return nil, err
				}
				command := ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Filter: &ObjectFilterArgument{Field0: 1, Reference: &filterKey}}, {Fields: &ObjectArgumentFields{Field2: 1}}}}
				if _, _, err := owned.applyMissionSensorCommand(key, command, false, core.MissionClock); err != nil {
					return nil, err
				}
			}
		}
		if def.Variant == 33 {
			if token, ok := publicWorldEntryFilter(core.Catalog, def.Key, def.Name); ok {
				state.Authority[key] = ObjectFilterState{Predicates: []ObjectFilterPredicate{HashFilterPredicate{Hash: token}}}
			}
		}
		if def.Variant == 5 {
			state.Authority[key] = publicWorldStoppedSequence()
		}
		if def.Variant == 29 && publicWorldEntryTrigger(def.Name) {
			state.Authority[key] = TriggerInitialState{Enabled: true}
		}
		if retained, ok := core.MissionAuthority[key]; ok {
			state.Authority[key] = retained
		}
	}
	return state, nil
}

// Population observations never create an encounter. A previously positive
// member count followed by an explicit zero clears demand without restarting
// its generation or PRNG seed. Missing sparse count fields are not zero.
func (core *selectedAccountCore) observePublicPopulation(owner *Session, index int32, record StorySenseRecord) {
	if core.PublicWorld == nil || record.Sensor.Variant != 1 {
		return
	}
	world := core.PublicWorld
	world.mu.Lock()
	defer world.mu.Unlock()
	if world.Owners[index] != owner || owner.closed.Load() {
		return
	}
	scene := world.Scenes[index]
	if scene == nil {
		return
	}
	squad := scene.Squads[record.Sensor]
	if squad == nil || squad.Cleared {
		return
	}
	count, present := record.NativeFields[3]
	if !present {
		return
	}
	if count > 0 {
		squad.ObservedPopulation = true
		return
	}
	if !squad.ObservedPopulation {
		return
	}
	current, ok := scene.Authority[record.Sensor].(SquadSensorState)
	if !ok || current.DesiredMemberCounts == nil {
		return
	}
	counts := make([]int16, len(*current.DesiredMemberCounts))
	current.DesiredMemberCounts = &counts
	scene.Authority[record.Sensor] = current
	core.MissionAuthority[record.Sensor] = current
	squad.Cleared = true
}

// The host may be admitted for a requested target before it becomes current.
func publicSceneReference(b *towerBubbleState) *bubbleReference {
	if b.current != nil && b.current.Index >= 0 {
		return b.current
	}
	return b.requested
}

// A source host advertising a target still owns its current scene. Only a
// target host without a current reference admits the requested scene.
func effectivePublicWorldReference(current *bubbleReference, update *worldReference, requested *bubbleReference) *worldReference {
	if current != nil && current.Index >= 0 {
		return &worldReference{bubbleReference: *current}
	}
	if update != nil {
		return update
	}
	if requested != nil {
		return &worldReference{bubbleReference: *requested}
	}
	return nil
}
