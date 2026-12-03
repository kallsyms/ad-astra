package bap

import (
	"fmt"
	"time"
)

func destinationCatalog(selection DirectorSelection) string {
	return activityDefinitions[selection].Catalog
}

// Activity slice indices address one of eight authored states of a map bubble.
// StateIndex preserves the scenario's state-array index; hashes and names alone
// cannot distinguish alternate cinematic and gameplay states of the same map.
func destinationPackageScene(catalog string, index int32) (packageSceneDefinition, error) {
	scenes, err := loadPackageSceneCatalog(catalog)
	if err != nil {
		return packageSceneDefinition{}, err
	}
	for _, scene := range scenes {
		if scene.MapBubble == index>>3 && scene.StateIndex == index&7 {
			return scene, nil
		}
	}
	return packageSceneDefinition{}, fmt.Errorf("no %s authored scene for activity slice %d", catalog, index)
}

func destinationAdmissionLayout(scene packageSceneDefinition) (ActivityAdmissionLayout, error) {
	layout := ActivityAdmissionLayout{LifetimePhase: ActivityLifetimeInitial, PlayerSlots: 16, ExperienceIndex: -1}
	// The raid common registry omits new_user_experience and starts players
	// at slot4. Find the authored membership registry before resolving slots.
	var scoreboard *SensorInitialDefinition
	for i := range scene.Sensors {
		def := &scene.Sensors[i]
		if def.Name != "scoreboard" || def.Variant != 15 {
			continue
		}
		if scoreboard != nil {
			return layout, fmt.Errorf("scene %s has ambiguous common registries", scene.StateHash)
		}
		scoreboard = def
	}
	if scoreboard == nil {
		return layout, fmt.Errorf("scene %s has no common registry", scene.StateHash)
	}
	key, err := scoreboard.sensorKey()
	if err != nil {
		return layout, err
	}
	layout.Registry = key.Key
	if layout.Registry == socialAdmissionLayout().Registry {
		layout.LifetimePhase = ActivityLifetimePlaying
		layout.PlayerSlots = socialAdmissionLayout().PlayerSlots
	}
	registry := fmt.Sprintf("%08x", layout.Registry)
	for _, field := range []struct {
		name   string
		family int
		index  *int
	}{{"scoreboard", 15, &layout.Scoreboard}, {"lifetime_timer", 17, &layout.Timer}, {"lifetime", 16, &layout.Lifetime}, {"players[0]", 12, &layout.FirstPlayer}} {
		def, err := scene.sensorNamed(registry, field.name, field.family)
		if err != nil {
			return layout, err
		}
		*field.index = def.Index
	}
	for _, def := range scene.Sensors {
		if def.Key == registry && def.Name == "new_user_experience" && def.Variant == 39 {
			layout.ExperienceIndex = def.Index
		}
	}
	for slot := range layout.PlayerSlots {
		def, err := scene.sensorNamed(registry, fmt.Sprintf("players[%d]", slot), 12)
		if err != nil {
			return layout, err
		}
		if def.Index != layout.FirstPlayer+slot {
			return layout, fmt.Errorf("scene %s has noncontiguous player slot %d", scene.StateHash, slot)
		}
	}
	return layout, nil
}

// Destination initialization installs the authored registry and owned common
// state. Encounter activation is separately owned by the mission controller;
// a sensor's presence in a package is not evidence that it should be enabled.
// Refreshes omit resets and preserve the client's latest observed player data.
func (core *selectedAccountCore) destinationSensorSnapshot(index int32, reset bool) ([]byte, error) {
	return core.buildDestinationSensorSnapshot(index, reset, false)
}

// initializeClient installs current authority for a newly committed scene.
// Authored visitation is not native initialization: pre-load records
// can be discarded before resources exist. Native001df82c discards nonreset
// authority for an initial_pending sensor, independently of the stream-start
// gate. Observations have a separate reset bit and must not be rewound here.
func (core *selectedAccountCore) buildDestinationSensorSnapshot(index int32, reset, initializeClient bool) ([]byte, error) {
	if core.deferMissionSnapshot(index, reset, initializeClient) {
		return nil, nil
	}
	initializeActivity := !core.Published || initializeClient
	resetCommon := reset && initializeActivity
	resetSensor := func(key StorySensorKey) bool {
		return reset && (initializeClient || !core.VisitedSensors[key])
	}
	scene, err := destinationPackageScene(core.Catalog, index)
	if err != nil {
		return nil, err
	}
	adapter := core.activityAdapter()
	if adapter != nil && adapter.SceneGlobals != nil && core.Role == SelectedAccountPrimaryStream {
		scene, err = adapter.SceneGlobals(scene)
		if err != nil {
			return nil, err
		}
	}
	if core.Selection.ActivityType == directorActivityTypePatrol && core.Role == SelectedAccountPrimaryStream {
		globals, err := loadPatrolGlobalDefinitionsFor(core.Catalog)
		if err != nil {
			return nil, err
		}
		scene, err = sceneWithGlobalDefinitions(scene, globals)
		if err != nil {
			return nil, err
		}
	}
	privateGlobals, err := core.initializeStoryPrivateGlobals()
	if err != nil {
		return nil, err
	}
	// Private-area globals belong to the admitted primary even when their
	// authored object table is in resource group1. Preserve that source scope.
	scene, err = sceneWithGlobalDefinitions(scene, privateGlobals)
	if err != nil {
		return nil, err
	}
	if err := core.initializeGuardianScene(scene, index); err != nil {
		return nil, err
	}
	if err := core.initializeStoryScene(scene); err != nil {
		return nil, err
	}
	if err := core.initializeSocialScene(scene); err != nil {
		return nil, err
	}
	if err := core.initializePatrolScene(scene); err != nil {
		return nil, err
	}
	// Construct retained world authority once, including resident global
	// controllers. The registered-placement gate below controls publication;
	// constructing local commands does not mark them visited or emit effects.
	if err := core.initializePublicWorldScene(scene); err != nil {
		return nil, err
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		return nil, err
	}
	layout.HasGameplayStatistics = core.Definition.HasGameplayStatistics
	characters := core.missionPlayerCharacters()
	records, err := activityAdmissionStateRecords(characters, layout, resetCommon, reset && !core.Published)
	if err != nil {
		return nil, err
	}
	if core.Role != SelectedAccountPrimaryStream {
		characters, err = core.ambientPlayerCharacters(layout.PlayerSlots)
		if err != nil {
			return nil, err
		}
		records = map[StorySensorKey]initialSensorRecord{}
		layout.Registry, layout.FirstPlayer = 0xeaaf16e2, 0
		for slot := range layout.PlayerSlots {
			// Ambient public areas contain a separate world-player registry.
			// Private areas need not instantiate this registry at all.
			def, err := scene.sensorNamed("eaaf16e2", fmt.Sprintf("players[%d]", slot), 12)
			if err != nil {
				continue
			}
			key, _ := def.sensorKey()
			player, err := core.ambientPlayerRecord(key, characters[slot], resetSensor(key), reset && (initializeClient || !core.VisitedSensors[key])).marshal()
			if err != nil {
				return nil, err
			}
			records[key] = player
		}
	}
	if !initializeActivity {
		for key := range records {
			if key.Variant != 12 {
				delete(records, key)
			}
		}
	}
	for _, def := range scene.Sensors {
		if len(def.ResourceGroups) == 0 {
			return nil, fmt.Errorf("%s sensor %s lacks authored resource scope", core.Catalog, def.Name)
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		if !core.ownsSensorResource(def) || !core.registeredScenePlacement(def, index) {
			continue
		}
		if core.Role != SelectedAccountPrimaryStream && key.Key == storyCommonRegistry || core.Role == SelectedAccountPrimaryStream && key.Key == 0xeaaf16e2 {
			continue
		}
		if _, common := records[key]; common {
			continue
		}
		body, bits, err := encodeSensorState(def, core.SensorAuthority[key], resetSensor(key))
		if err != nil {
			return nil, err
		}
		records[key] = initialSensorRecord{body, bits}
	}
	if core.Startup != nil {
		owned, err := core.Startup.records(resetCommon)
		if err != nil {
			return nil, err
		}
		for key, record := range owned {
			records[key] = record
		}
	}
	for key, state := range core.MissionAuthority {
		state = core.preservePassengerSenseLifetime(key, state)
		// A retained controller only belongs in scenes that declare its sensor.
		if _, exists := records[key]; !exists {
			continue
		}
		if core.Role != SelectedAccountPrimaryStream && key.Key == 0xeaaf16e2 && key.Variant == 12 {
			continue // Ambient player authority and sensed initialization were composed together above.
		}
		var record initialSensorRecord
		var err error
		if passenger, ok := state.(PassengerSensorState); ok {
			record, err = passenger.recordWithInitialSense(resetSensor(key), resetSensor(key))
		} else if squad, ok := state.(SquadSensorState); ok && resetSensor(key) && core.needsPassengerSquadInitializer(key, squad, index) {
			record, err = squad.recordWithPassengerInitializer(resetSensor(key), true)
		} else if monitor, ok := state.(PlayerMonitorState); ok && resetSensor(key) {
			record, err = monitor.recordWithInitialSense(true, core.initialPublicMonitorSense(index, key))
		} else if experience, ok := state.(NewUserExperienceState); ok && initializeClient {
			record, err = experience.recordWithSenseReset(resetSensor(key), false)
		} else {
			record, err = missionCommandRecord(state, resetSensor(key))
		}
		if err != nil {
			return nil, err
		}
		records[key] = record
	}
	if core.City != nil {
		owned, err := core.City.records(core, resetCommon)
		if err != nil {
			return nil, err
		}
		for key, record := range owned {
			records[key] = record
		}
	}
	if live, ok := core.Senses[core.primaryPlayerSensorKey()]; core.Role == SelectedAccountPrimaryStream && ok && live.PlayerState != nil {
		authority := core.currentMissionPlayer(live.Sensor)
		authority.Core, authority.Adjustments, authority.LevelMetric = live.PlayerState.Core, live.PlayerState.Adjustments, live.PlayerState.LevelMetric
		authority.Unknown38, authority.Unknown39, authority.Unknown3A = live.PlayerState.Unknown38, live.PlayerState.Unknown39, live.PlayerState.Unknown3A
		// Opening a newly committed stream does not rewind a previously
		// initialized player's sensed buffer.
		player, err := (PlayerSensorRecord{Reset: resetSensor(live.Sensor), Authority: &authority}).marshal()
		if err != nil {
			return nil, err
		}
		records[live.Sensor] = player
	}
	if err := core.restoreStoryBaselineRecords(records); err != nil {
		return nil, err
	}
	if err := core.initializeRespawnRestriction(records, initializeActivity); err != nil {
		return nil, err
	}
	body, err := marshalSensorRecords(records, reset)
	if err == nil && reset {
		if core.VisitedSensors == nil {
			core.VisitedSensors = map[StorySensorKey]bool{}
		}
		for key := range records {
			core.VisitedSensors[key] = true
		}
	}
	return body, err
}

func (s *Session) destinationCoreSensorSnapshot(req SelectedAccountRequest) ([]SelectedAccountResponse, error) {
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return nil, err
	}
	defer unlock()
	return s.destinationCoreSensorSnapshotLocked(req.ServiceToken)
}

// The caller holds the admission/session lock. Startup transitions retain the
// existing complete publication until their independent application stages
// and companion records are reconstructed; ordinary observations do not.
func (s *Session) destinationCoreSensorSnapshotLocked(token [8]byte) ([]SelectedAccountResponse, error) {
	core := s.selectedCore
	if core == nil || !core.Published {
		return nil, nil
	}
	index := core.Definition.InitialInsertion
	if reference, _ := core.sceneReference(&s.towerBubble); reference != nil && reference.Index >= 0 {
		index = reference.Index
	} else if core.Role != SelectedAccountPrimaryStream {
		return nil, nil
	}
	body, err := core.destinationSensorSnapshot(index, false)
	if err != nil {
		return nil, err
	}
	if body == nil {
		return nil, nil
	}
	return []SelectedAccountResponse{s.towerBubble.sensorResponse(token, body)}, nil
}

func (s *Session) destinationCoreSensorFeedback(req SelectedAccountRequest) ([]SelectedAccountResponse, error) {
	receivedAt := time.Now()
	update, err := decodeSelectedSense(req)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	preCore := s.selectedCore
	s.mu.Unlock()
	sensorSnapshot := s.missionGroupSensorOwnershipSnapshot(preCore)
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return nil, err
	}
	core := s.selectedCore
	if core == nil || !core.Published {
		unlock()
		return nil, fmt.Errorf("destination observation before publication")
	}
	if core != preCore {
		unlock()
		sensorSnapshot = s.missionGroupSensorOwnershipSnapshot(core)
		unlock, err = s.lockDestinationAdmission(req)
		if err != nil {
			return nil, err
		}
		if s.selectedCore != core || !core.Published {
			unlock()
			return nil, fmt.Errorf("destination observation before publication")
		}
	}
	// Native001d8518 copies the committed membership-load epoch into the C06
	// prefix. A delayed previous-reset batch cannot seed new player or NPC
	// observations even when its constructor reused a sequence/generation.
	if byte(update.Prefix>>1) != s.restorationWire().sensorEpoch {
		core.freshSquadSenseGenerations = nil
		core.freshActorSenseGenerations = nil
		core.freshObjectSenses = nil
		core.freshRaidDispenserSenses = nil
		unlock()
		return nil, nil
	}
	playerKey := core.primaryPlayerSensorKey()
	playerRegistry, firstPlayer := playerKey.Key, playerKey.Index
	if core.Role != SelectedAccountPrimaryStream {
		playerRegistry = 0xeaaf16e2
		firstPlayer, err = core.localAmbientPlayerIndex()
		if err != nil {
			unlock()
			return nil, err
		}
	}
	// Validate ownership for the whole report before committing any observations.
	authored := map[StorySensorKey]int32{}
	simulated := map[StorySensorKey]bool{}
	references := []*bubbleReference{s.towerBubble.current, s.towerBubble.requested}
	if core.Role != SelectedAccountPrimaryStream {
		reference, _ := core.sceneReference(&s.towerBubble)
		references = []*bubbleReference{reference}
	}
	for _, reference := range references {
		if reference == nil || reference.Index < 0 {
			continue
		}
		if core.PublicWorld != nil {
			core.PublicWorld.mu.Lock()
			owner := core.PublicWorld.Owners[reference.Index]
			shared := core.PublicWorld.Group != nil
			core.PublicWorld.mu.Unlock()
			if !shared && !owner.matches(s, core) {
				continue
			}
		}
		scene, err := destinationPackageScene(core.Catalog, reference.Index)
		if err != nil {
			unlock()
			return nil, err
		}
		for _, def := range scene.Sensors {
			key, err := def.sensorKey()
			// Inbound reports may have been queued before departure. The
			// retained scene owner authorizes feedback; current publication
			// eligibility does not revoke that ownership.
			if err == nil && core.ownsSensorResource(def) {
				authored[key] = reference.Index
				simulated[key] = s.ownsMissionGroupSensorFeedbackSnapshot(core, sensorSnapshot, reference.Index, def)
			}
		}
	}
	for _, record := range update.Records {
		if record.Sensor.Variant == 12 && (record.Sensor.Key != playerRegistry || record.Sensor.Index != firstPlayer || record.PlayerState == nil) {
			unlock()
			return nil, fmt.Errorf("destination observation outside admitted player slot")
		}
		if _, owns := authored[record.Sensor]; record.Sensor.Variant != 12 && !owns {
			unlock()
			return nil, fmt.Errorf("destination observation outside current authored resource scope")
		}
	}
	if core.Senses == nil {
		core.Senses = map[StorySensorKey]StorySenseRecord{}
	}
	// This whole batch is authored and owned before a carrier acknowledgment
	// can qualify any sparse passenger identity, independent of record order.
	s.qualifyPassengerSquadBatch(core, update, simulated, authored)
	core.freshSquadSenseGenerations = nil
	core.freshActorSenseGenerations = nil
	core.freshObjectSenses = nil
	core.freshRaidDispenserSenses = nil
	changedAuthority := map[StorySensorKey]int32{}
	for recordIndex, record := range update.Records {
		if record.Sensor.Variant != 12 && !simulated[record.Sensor] {
			// An old owner can have queued feedback when the resident changes.
			// It remains valid authored data, but cannot mutate shared progress.
			continue
		}
		if !core.admitSenseSequence(record) {
			continue
		}
		core.noteRespawnRestrictionPlayer(s, record)
		core.Senses[record.Sensor] = record
		if core.observeOrbisPlayerWord(s.restorationWire(), record) {
			changedAuthority[record.Sensor] = s.restorationWire().current.Index
		}
		core.noteCommittedSquadSense(record, recordIndex)
		core.noteCommittedActorSense(record, recordIndex)
		if record.Sensor.Variant == 4 {
			if core.freshObjectSenses == nil {
				core.freshObjectSenses = map[committedObjectSenseKey]time.Time{}
			}
			core.freshObjectSenses[committedObjectSenseKey{record.Sensor, record.Sequence, recordIndex}] = receivedAt
		}
		if core.Catalog == roiRaidCatalog && core.Selection == roiRaidNormalSelection &&
			(isROIRaidVosikDispenser(record.Sensor) || isROIRaidFoundryChargeSpinner(record.Sensor)) {
			if core.freshRaidDispenserSenses == nil {
				core.freshRaidDispenserSenses = make(map[int]StorySenseRecord)
			}
			core.freshRaidDispenserSenses[recordIndex] = record
		}
		if record.Sensor.Variant == 37 {
			if core.passengerSenseRetired == nil {
				core.passengerSenseRetired = map[StorySensorKey]bool{}
			}
			core.passengerSenseRetired[record.Sensor] = true
		}
		if passenger, ok := core.MissionAuthority[record.Sensor].(PassengerSensorState); ok {
			passenger.initialSense = nil
			core.retainMissionSensorState(record.Sensor, passenger)
		}
		if record.Sensor.Variant == 12 && core.Role != SelectedAccountPrimaryStream {
			if core.PlayerSenseOwners == nil {
				core.PlayerSenseOwners = map[StorySensorKey]uint64{}
			}
			core.PlayerSenseOwners[record.Sensor] = core.Join.Identity.CharacterKey
		}
		if index, owns := authored[record.Sensor]; owns {
			if core.observeAmbientPlayer(record.Sensor) {
				changedAuthority[record.Sensor] = index
			}
			if core.observePublicPopulation(s, index, record) {
				changedAuthority[record.Sensor] = index
			}
			core.observePublicMonitor(s, index, record)
			if key, changed := core.observePublicMonitorAmbush(s, index, record); changed {
				changedAuthority[key] = index
			}
			core.observePublicCollectible(s, index, record)
		}
	}
	if reference, _ := core.sceneReference(&s.towerBubble); reference != nil {
		for key, index := range core.advancePublicCollectibles(s, reference.Index, time.Now()) {
			changedAuthority[key] = index
		}
	}
	s.towerBubble.advanceSensorClock(time.Now())
	startupChanged, err := core.advanceDestinationStartup(s.towerBubble.sensorSequence)
	if err != nil {
		unlock()
		return nil, err
	}
	defer unlock()
	if len(changedAuthority) == 0 && !startupChanged {
		return nil, nil
	}
	if demand := core.pendingMissionSnapshot(); demand != nil {
		demand.addFeedback(changedAuthority, startupChanged)
		return nil, nil
	}
	return s.destinationFeedbackRowsLocked(req.ServiceToken, changedAuthority, startupChanged)
}

// The authored resource list has three separate arrays at +04/+0c/+14.
// Hardware primary streams publish arrays0+2; public world streams own0+1.
// The common primary/ambient player registries are separated by the caller.
func sensorResourceScopeAllows(def SensorInitialDefinition, role SelectedAccountStreamRole) bool {
	if len(def.ResourceGroups) == 0 {
		return false
	}
	for _, group := range def.ResourceGroups {
		if group == 0 || role == SelectedAccountPrimaryStream && group == 2 || role != SelectedAccountPrimaryStream && group == 1 {
			return true
		}
	}
	return false
}

// Caller holds Session.mu. Immediate C15 and deferred publication share the
// same ownership handoff and scene-registration boundary.
func (s *Session) destinationSceneRowsLocked(token [8]byte, index int32, committed bool, scene []byte) []SelectedAccountResponse {
	core, b := s.selectedCore, s.restorationWire()
	supersession := b.destinationSceneSupersession(core, index, committed)
	rows := destinationSceneRows(core, b, token, index, committed, scene)
	if supersession != nil && len(rows) != 0 {
		rows[len(rows)-1].missionPublication = &missionPublicationReceipt{core: core, generation: s.resourceJoinGeneration,
			scene: &missionScenePublication{scene: index, supersession: supersession}}
	}
	return rows
}

// Only destination snapshots carry a known scene identity. Legacy pending
// snapshots retain their existing purge fence and cannot be inferred obsolete.
type pendingDestinationScene struct {
	index int32
}

func (b *towerBubbleState) setPendingScene(body []byte) {
	b.pendingScene, b.pendingDestinationScene = body, nil
}

type destinationSceneSupersession struct {
	pending    *pendingDestinationScene
	current    bubbleReference
	occurrence uint64
}

func (b *towerBubbleState) destinationSceneSupersession(core *selectedAccountCore, index int32, committed bool) *destinationSceneSupersession {
	if !committed || b.handoff || b.pendingScene == nil || b.pendingDestinationScene == nil ||
		b.pendingDestinationScene.index == index || b.current == nil || b.current.Ordinal < 0 || b.current.Index != index {
		return nil
	}
	return &destinationSceneSupersession{pending: b.pendingDestinationScene, current: *b.current, occurrence: core.PhaseScenes.occurrence}
}

func (b *towerBubbleState) commitDestinationSceneSupersession(core *selectedAccountCore, publication *destinationSceneSupersession) {
	if publication != nil && b.pendingDestinationScene == publication.pending && b.current != nil &&
		*b.current == publication.current && core.PhaseScenes.occurrence == publication.occurrence {
		// The newer Current's complete scene write has succeeded. Its snapshot
		// supersedes the old source demand without inventing an entity purge.
		b.setPendingScene(nil)
	}
}

func destinationSceneRows(core *selectedAccountCore, b *towerBubbleState, token [8]byte, index int32, committed bool, scene []byte) []SelectedAccountResponse {
	core.VisitedScenes[index] = true
	ready := core.Role == SelectedAccountPrimaryStream || committed
	supersession := b.destinationSceneSupersession(core, index, committed)
	var rows []SelectedAccountResponse
	if b.handoff && ready {
		b.pendingScene, b.handoff = scene, false
		b.pendingDestinationScene = &pendingDestinationScene{index: index}
	} else if b.handoff {
		// Preload does not reacquire a released source's map.
		rows = append(rows, b.sensorResponse(token, scene))
	} else {
		rows = append(rows, b.sceneResponses(token, scene)...)
	}
	if ready && supersession == nil {
		rows = append(rows, b.readySceneResponses(token)...)
	}
	return rows
}
