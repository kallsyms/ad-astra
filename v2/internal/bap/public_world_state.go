package bap

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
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
	mu                tieredMutex[rankPublicWorldMu] // Tier 2 (rank 220): Shared public-world scene claims and owners.
	Seed              uint64
	PopulationBudget  int
	Scenes            map[int32]*publicSceneState
	Owners            map[int32]publicSceneOwner
	Collectibles      map[StorySensorKey]*publicCollectibleState
	CollectibleClaims map[collectibleClaimKey]collectibleClaim
	Group             *missionGroup
	Claims            map[int32]map[publicSceneOwner]bool
}

// Scene ownership belongs to one admission, not to the reusable TCP socket.
// The core identity also guards late cleanup after that socket is readmitted.
type publicSceneOwner struct {
	session *Session
	core    *selectedAccountCore
}

func (owner publicSceneOwner) matches(session *Session, core *selectedAccountCore) bool {
	return owner.session == session && owner.core == core
}

type publicSceneState struct {
	Authority            map[StorySensorKey]missionSensorState
	Initial              map[StorySensorKey]SensorInitialState
	Squads               map[StorySensorKey]*publicSquadState
	InitialMonitorSenses map[StorySensorKey]PlayerMonitorSense
	Ambushes             map[StorySensorKey]*publicMonitorAmbushState
}

type publicSquadState struct {
	// Ambient disappearance may retire only the generation created here.
	// A mission can restart this same authored controller with its own quota.
	AmbientGeneration  uint32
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
	Key              string                       `json:"key"`
	Index            int                          `json:"index"`
	Name             string                       `json:"name"`
	DefinitionTag    string                       `json:"definition_tag"`
	DefinitionSHA256 string                       `json:"definition_sha256"`
	Members          []publicSquadMember          `json:"members"`
	AIObjective      *publicAIObjectiveDefinition `json:"ai_objective"`
}

type publicAIObjectiveDefinition struct {
	Key          string                     `json:"key"`
	Index        int                        `json:"index"`
	Name         string                     `json:"name"`
	ConfigTag    string                     `json:"config_tag"`
	ConfigSHA256 string                     `json:"config_sha256"`
	Selectors    []string                   `json:"selectors"`
	Policies     []publicAIPolicyDefinition `json:"policies"`
}

type publicAIPolicyDefinition struct {
	Row      int    `json:"row"`
	Selector int    `json:"selector"`
	NameHash string `json:"name_hash"`
}

// The first authored policy remains the reconstructed solo routing choice.
// A selector name does not prove that any policy row exists. Native 0020b7a4
// treats attachment -1 as detached; an absent row must never become row 0.
func publicSquadPolicyRow(squad publicSquadDefinition, objective SensorInitialDefinition) (int32, error) {
	definition := squad.AIObjective
	if definition == nil || definition.Key != objective.Key || definition.Index != objective.Index || definition.Name != objective.Name {
		return -1, fmt.Errorf("missing authored public AI objective: %s", squad.Name)
	}
	seen := make(map[int]bool, len(definition.Policies))
	var revisions AIObjectiveInitialState
	for _, policy := range definition.Policies {
		if policy.Row < 0 || policy.Row >= len(revisions.PolicyRevisions) || seen[policy.Row] ||
			policy.Selector < 0 || policy.Selector >= len(definition.Selectors) || policy.NameHash != definition.Selectors[policy.Selector] {
			return -1, fmt.Errorf("invalid authored public AI policy: %s", squad.Name)
		}
		seen[policy.Row] = true
	}
	if len(definition.Policies) == 0 {
		return -1, nil
	}
	return int32(definition.Policies[0].Row), nil
}

type publicEncounterScene struct {
	MapBubble  int32                   `json:"map_bubble"`
	StateIndex int32                   `json:"state_index"`
	StateHash  string                  `json:"state_hash"`
	Squads     []publicSquadDefinition `json:"squads"`
}

var publicEncounterCatalogNames = []string{"patrol_world", "moon_world", "venus_world", "mars_world", "dreadnaught_world"}

func hasPublicEncounters(catalog string) bool {
	return slices.Contains(publicEncounterCatalogNames, catalog)
}

var publicEncounterCatalogs = sync.OnceValues(func() (map[string][]publicEncounterScene, error) {
	result := map[string][]publicEncounterScene{}
	for _, catalog := range publicEncounterCatalogNames {
		data, err := readEmbeddedContentJSON(sensorCatalogFiles, "content/"+catalog+"_encounters.json.gz")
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
	if s.bindMissionGroupWorld(main, core) {
		return
	}
	if core.Role == SelectedAccountPrimaryStream || !hasPublicEncounters(core.Catalog) {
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
		world = &publicWorldState{Seed: core.MissionSeed, PopulationBudget: budget, Scenes: map[int32]*publicSceneState{}, Owners: map[int32]publicSceneOwner{}}
		main.publicWorlds[key] = world
	}
	core.PublicWorld = world
}

// A world can have overlapping old/target service sockets, but one scene's
// observations have exactly one admitted owner. Explicit admission retirement
// releases its claims even when the socket stays open. Retained world state
// survives; concurrent live admissions still cannot take over each other.
// Caller holds Session.mu, including when comparing the current core identity.
func (s *Session) claimPublicScene(core *selectedAccountCore, index int32) error {
	if core.PublicWorld == nil {
		return nil
	}
	if s.selectedCore != core || s.closed.Load() {
		return fmt.Errorf("public scene claim outlived its admission")
	}
	world := core.PublicWorld
	world.mu.Lock()
	defer world.mu.Unlock()
	if world.Group != nil {
		if world.Claims == nil {
			world.Claims = make(map[int32]map[publicSceneOwner]bool)
		}
		if world.Claims[index] == nil {
			world.Claims[index] = make(map[publicSceneOwner]bool)
		}
		owner := publicSceneOwner{s, core}
		world.Claims[index][owner] = true
		if previous := world.Owners[index]; previous.session == nil || previous.session.closed.Load() {
			world.Owners[index] = owner
		}
		if reference, _ := core.auxiliarySceneReference(nil); reference != nil && reference.Index == index {
			core.AuxiliaryScene = cloneWorldReference(reference)
		}
		return nil
	}
	if previous := world.Owners[index]; previous.session != nil && !previous.matches(s, core) && !previous.session.closed.Load() {
		return fmt.Errorf("public scene %d already has a live admitted owner", index)
	}
	world.Owners[index] = publicSceneOwner{s, core}
	if reference, _ := core.auxiliarySceneReference(nil); reference != nil && reference.Index == index {
		core.AuxiliaryScene = cloneWorldReference(reference)
	}
	return nil
}

// Caller holds the retiring session lock. Never acquire another session lock
// under world.mu; exact admission identity makes cleanup local and idempotent.
func (s *Session) releasePublicSceneClaims(core *selectedAccountCore) {
	if core == nil || core.PublicWorld == nil {
		return
	}
	world := core.PublicWorld
	world.mu.Lock()
	defer world.mu.Unlock()
	for index, owner := range world.Owners {
		if owner.matches(s, core) {
			delete(world.Owners, index)
		}
	}
	for index, claims := range world.Claims {
		delete(claims, publicSceneOwner{s, core})
		if len(claims) == 0 {
			delete(world.Claims, index)
		}
	}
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
	if core.Role == SelectedAccountPrimaryStream || !hasPublicEncounters(core.Catalog) {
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
	core.advancePublicCollectiblesLocked(index, time.Now())
	return nil
}

func (core *selectedAccountCore) newPublicScene(scene packageSceneDefinition, seed uint64, budget int) (*publicSceneState, error) {
	state := &publicSceneState{
		Authority:            map[StorySensorKey]missionSensorState{},
		Initial:              map[StorySensorKey]SensorInitialState{},
		Squads:               map[StorySensorKey]*publicSquadState{},
		InitialMonitorSenses: map[StorySensorKey]PlayerMonitorSense{},
	}
	catalogs, err := publicEncounterCatalogs()
	if err != nil {
		return nil, err
	}
	if err := core.initializePublicMonitorAmbushes(scene, state, seed); err != nil {
		return nil, err
	}
	// Keep room for each reviewed monitor-triggered cohort. This priority
	// partition is server budget policy, not a recovered retail population.
	for _, ambush := range state.Ambushes {
		for _, count := range ambush.Binding.Increment {
			budget = max(0, budget-int(count))
		}
	}
	type ambientCandidate struct {
		squad  publicSquadDefinition
		policy *publicAmbientSquadPolicy
	}
	var candidates []ambientCandidate
	for _, authored := range catalogs[core.Catalog] {
		if authored.MapBubble == scene.MapBubble && authored.StateIndex == scene.StateIndex && authored.StateHash == scene.StateHash {
			for _, squad := range authored.Squads {
				policy, err := reviewedPublicAmbientPolicy(core.Catalog, scene, squad)
				if err != nil {
					return nil, err
				}
				if policy != nil || ambientSquadName(squad.Name) {
					candidates = append(candidates, ambientCandidate{squad, policy})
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
		return owned.missionSpawnSeed(squadKey(candidates[i].squad), 1) < owned.missionSpawnSeed(squadKey(candidates[j].squad), 1)
	})
	for _, candidate := range candidates {
		squad := candidate.squad
		def, err := scene.sensorNamed(squad.Key, squad.Name, 1)
		if err != nil || !sensorResourceScopeAllows(def, core.Role) {
			return nil, fmt.Errorf("public squad outside authored scope: %s", squad.Name)
		}
		if squad.AIObjective == nil {
			return nil, fmt.Errorf("missing authored public AI objective: %s", squad.Name)
		}
		objective, err := scene.sensorNamed(squad.AIObjective.Key, squad.AIObjective.Name, 3)
		if err != nil {
			return nil, err
		}
		objectiveKey, _ := objective.sensorKey()
		policyRow, err := publicSquadPolicyRow(squad, objective)
		if err != nil {
			return nil, err
		}
		counts := make([]int16, len(squad.Members))
		active := false
		if budget > 0 {
			for member, category := range squad.Members {
				if candidate.policy != nil {
					if len(category.Alternatives[candidate.policy.CandidateSet]) > 0 && budget > 0 {
						counts[member] = 1
						budget--
						active = true
					}
					continue
				}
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
		command := SquadSensorState{AIObjective: resourcePointer(SensorReference{objectiveKey.Key, 3, int16(objectiveKey.Index)}), DesiredMemberCounts: &counts, Unknown68: resourcePointer(int32(-1)), ObjectiveAttachment: resourcePointer(policyRow)}
		if candidate.policy != nil {
			command.MemberSelection = resourcePointer(SquadMemberSelection{CandidateSet: candidate.policy.CandidateSet})
		}
		_, application, err := owned.applyMissionSensorCommand(key, command, true, core.MissionClock)
		if err != nil {
			return nil, err
		}
		ambient := application.Retained.(SquadSensorState)
		state.Squads[key] = &publicSquadState{AmbientGeneration: *ambient.Generation}
		// Local startup resets the chosen authored row and trigger latches.
		// Native 00198fbc consumes revisions; these values do not enable a
		// policy row. Squad ObjectiveAttachment selects its routing row.
		if active && policyRow >= 0 {
			objectiveState := zeroAIObjectiveInitialState()
			objectiveState.PolicyRevisions[policyRow] = resourcePointer(uint8(1))
			objectiveState.TriggerRevision = 1
			state.Initial[objectiveKey] = SensorInitialState{AIObjective: objectiveState}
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
				command := initialFilteredInteraction(filterKey)
				if _, _, err := owned.applyMissionSensorCommand(key, command, false, core.MissionClock); err != nil {
					return nil, err
				}
			}
		}
		if def.Variant == 33 {
			if token, ok := publicWorldEntryFilter(core.Catalog, def.Key, def.Name); ok {
				state.Authority[key] = interactionTokenFilter(token)
			}
		}
		if def.Variant == 5 {
			state.Authority[key] = publicWorldEntrySequence(core.Catalog, scene, def)
		}
		if def.Variant == 29 && publicWorldEntryTrigger(def.Name) {
			state.Authority[key] = TriggerInitialState{Enabled: true}
		}
		if def.Variant == 28 {
			// Reconstructed fresh-world policy from independent June16,
			// July28 and July30 initial records. This is not a claim of
			// universal native constructor defaults. Existing active
			// authority is retained below, independently of sensed state.
			state.Authority[key] = PlayerMonitorState{Filter: nullSensorReference()}
			if _, observed := core.Senses[key]; !observed {
				state.InitialMonitorSenses[key] = PlayerMonitorSense{}
			}
		}
		if retained, ok := core.MissionAuthority[key]; ok {
			state.Authority[key] = retained
		}
	}
	if err := core.initializePublicCollectibles(scene, state); err != nil {
		return nil, err
	}
	return state, nil
}

// Population observations never create an encounter. A previously positive
// member count followed by an explicit zero clears the original ambient demand
// without restarting its generation or PRNG seed. Mission-restarted generations
// belong to mission policy; missing sparse count fields are not zero.
func (core *selectedAccountCore) observePublicPopulation(owner *Session, index int32, record StorySenseRecord) bool {
	if core.PublicWorld == nil || record.Sensor.Variant != 1 {
		return false
	}
	world := core.PublicWorld
	world.mu.Lock()
	defer world.mu.Unlock()
	if !world.Owners[index].matches(owner, core) || owner.closed.Load() {
		return false
	}
	scene := world.Scenes[index]
	if scene == nil {
		return false
	}
	squad := scene.Squads[record.Sensor]
	if squad == nil || squad.Cleared {
		return false
	}
	current, ok := scene.Authority[record.Sensor].(SquadSensorState)
	if !ok || current.Generation == nil || *current.Generation != squad.AmbientGeneration || current.DesiredMemberCounts == nil {
		return false
	}
	count, present := record.NativeFields[3]
	if !present {
		return false
	}
	if count > 0 {
		squad.ObservedPopulation = true
		return false
	}
	if !squad.ObservedPopulation {
		return false
	}
	counts := make([]int16, len(*current.DesiredMemberCounts))
	current.DesiredMemberCounts = &counts
	scene.Authority[record.Sensor] = current
	core.MissionAuthority[record.Sensor] = current
	squad.Cleared = true
	return true
}

// Both source and target auxiliaries carry the group's Current and Requested.
// July28 Ishtar80->224 and July30 Patrol56->48 show the new target carrying a
// foreign Current while its Requested peer owner is initially zero, then its
// own issued service. That foreign Current is context, not scene authority.
// Sparse updates retain the full peer ownership from earlier membership.
func (core *selectedAccountCore) auxiliarySceneReference(update *worldAuthority) (*worldReference, bool) {
	var current, requested *worldReference
	slot, ok := core.localMembershipGroup()
	if !ok {
		return nil, false
	}
	if retained := core.Membership.Slots[slot].Authority; retained != nil {
		current, requested = retained.Current, retained.Requested
	}
	if update != nil {
		if update.Current != nil {
			current = update.Current
		}
		if update.Requested != nil {
			requested = update.Requested
		}
	}
	owned := func(reference *worldReference) bool {
		return reference != nil && reference.Index >= 0 &&
			(core.AuxiliaryTarget == nil || reference.Index == core.AuxiliaryTarget.Index) &&
			(reference.Peer == nil || reference.Peer.Owner == 0 || reference.Peer.Owner == core.Join.ServiceToken)
	}
	if owned(current) {
		return current, true
	}
	if owned(requested) {
		return requested, false
	}
	// Losing this player's local Current does not unload the admitted
	// auxiliary's resident globals. The validated binding is resource scope,
	// not authority over either foreign membership reference.
	return core.AuxiliaryScene, false
}

// Membership keeps the group's complete references. Publication and sensing
// instead use the scene owned by this stream, with a separate commit flag.
func (core *selectedAccountCore) sceneReference(b *towerBubbleState) (*bubbleReference, bool) {
	if core.Role == SelectedAccountPrimaryStream {
		return b.current, b.current != nil && b.current.Index >= 0
	}
	reference, committed := core.auxiliarySceneReference(nil)
	if reference == nil {
		return nil, false
	}
	return &reference.bubbleReference, committed
}

// registeredScenePlacement separates resident global resources (authored
// map_bubble=-1) from the local placement of a committed client scene. Retail
// Ishtar and Patrol preload exactly the global sets; their committed snapshots
// include local placements. Native001df644/001df358 apply and wait for sensor
// +3c only when it matches the active map bubble (0014dcf4 ->00158dbc).
// Primary activity registration retains its existing lifetime.
func (core *selectedAccountCore) registeredScenePlacement(definition SensorInitialDefinition, index int32) bool {
	return definition.Global || core.sceneLocalSensorsActive(index)
}

func (core *selectedAccountCore) sceneLocalSensorsActive(index int32) bool {
	if core.Role == SelectedAccountPrimaryStream {
		return true
	}
	reference, committed := core.auxiliarySceneReference(nil)
	return committed && reference != nil && reference.Index == index
}
