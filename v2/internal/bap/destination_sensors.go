package bap

import (
	"fmt"
	"time"
)

func destinationCatalog(selection DirectorSelection) string {
	switch selection {
	case devilsLairActivity:
		return "devils-lair"
	case cosmodromePatrolActivity:
		return "patrol"
	case restorationActivity:
		return "restoration"
	case darkWithinActivity:
		return "dark-within"
	case warmindActivity:
		return "warmind"
	case guardianActivity:
		return "guardian"
	case cityArrivalActivity:
		return "city"
	case moonDarkBeyondActivity:
		return "moon"
	case marsExclusionZoneActivity:
		return "mars"
	case venusIshtarActivity:
		return "venus"
	default:
		return ""
	}
}

// Activity slice indices address one of eight authored states of a map bubble.
// StateIndex preserves the scenario's state-array index; hashes and names alone
// cannot distinguish alternate cinematic and gameplay states of the same map.
func destinationPackageScene(catalog string, index int32) (packageSceneDefinition, error) {
	scenes, err := loadPackageScenes()
	if err != nil {
		return packageSceneDefinition{}, err
	}
	for _, scene := range scenes[catalog] {
		if scene.MapBubble == index>>3 && scene.StateIndex == index&7 {
			return scene, nil
		}
	}
	return packageSceneDefinition{}, fmt.Errorf("no %s authored scene for activity slice %d", catalog, index)
}

func destinationAdmissionLayout(scene packageSceneDefinition) (ActivityAdmissionLayout, error) {
	layout := ActivityAdmissionLayout{LifetimePhase: ActivityLifetimeInitial, Registry: 0x4786c0e0, PlayerSlots: 16, FirstPlayer: 5}
	for _, field := range []struct {
		name   string
		family int
		index  *int
	}{{"scoreboard", 15, &layout.Scoreboard}, {"lifetime_timer", 17, &layout.Timer}, {"lifetime", 16, &layout.Lifetime}, {"new_user_experience", 39, &layout.ExperienceIndex}} {
		def, err := scene.sensorNamed("4786c0e0", field.name, field.family)
		if err != nil {
			return layout, err
		}
		*field.index = def.Index
	}
	for slot := range layout.PlayerSlots {
		def, err := scene.sensorNamed("4786c0e0", fmt.Sprintf("players[%d]", slot), 12)
		if err != nil || def.Index != layout.FirstPlayer+slot {
			return layout, fmt.Errorf("invalid authored destination player layout: %w", err)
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

// initializeClient installs current authority into a newly committed client
// manager. Authored visitation is not native initialization: pre-load records
// can be discarded before resources exist. Native001df82c discards nonreset
// authority for an initial_pending sensor, independently of the stream-start
// gate. Observations have a separate reset bit and must not be rewound here.
func (core *selectedAccountCore) buildDestinationSensorSnapshot(index int32, reset, initializeClient bool) ([]byte, error) {
	initializeActivity := !core.Published || initializeClient
	resetCommon := reset && initializeActivity
	resetSensor := func(key StorySensorKey) bool {
		return reset && (initializeClient || !core.VisitedSensors[key])
	}
	scene, err := destinationPackageScene(core.Catalog, index)
	if err != nil {
		return nil, err
	}
	if err := core.initializeDevilsLairScene(scene); err != nil {
		return nil, err
	}
	if err := core.initializeGuardianScene(scene, index); err != nil {
		return nil, err
	}
	if err := core.initializeStoryScene(scene); err != nil {
		return nil, err
	}
	if err := core.initializePublicWorldScene(scene); err != nil {
		return nil, err
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		return nil, err
	}
	layout.HasGameplayStatistics = core.Definition.HasGameplayStatistics
	var characters [20]uint64
	characters[0] = core.PlayerCharacterKey
	if characters[0] == 0 {
		characters[0] = core.Join.Identity.CharacterKey
	}
	records, err := activityAdmissionStateRecords(characters, layout, resetCommon, reset && !core.Published)
	if err != nil {
		return nil, err
	}
	if core.Role != SelectedAccountPrimaryStream {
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
			state := initialPlayerSensorState(characters[slot])
			player, err := (PlayerSensorRecord{Reset: resetSensor(key), Authority: &state}).marshal()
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
		if !sensorResourceScopeAllows(def, core.Role) {
			continue
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		if core.Role != SelectedAccountPrimaryStream && key.Key == 0x4786c0e0 || core.Role == SelectedAccountPrimaryStream && key.Key == 0xeaaf16e2 {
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
		// A retained controller only belongs in scenes that declare its sensor.
		if _, exists := records[key]; !exists {
			continue
		}
		var record initialSensorRecord
		var err error
		if experience, ok := state.(NewUserExperienceState); ok && initializeClient {
			record, err = experience.recordWithSenseReset(resetSensor(key), false)
		} else {
			record, err = state.record(resetSensor(key))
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
	if live, ok := core.Senses[StorySensorKey{layout.Registry, 12, layout.FirstPlayer}]; ok && live.PlayerState != nil {
		authority := core.currentMissionPlayer(live.Sensor)
		authority.Core, authority.Adjustments, authority.Level = live.PlayerState.Core, live.PlayerState.Adjustments, live.PlayerState.Level
		authority.Unknown38, authority.Unknown39, authority.Unknown3A = live.PlayerState.Unknown38, live.PlayerState.Unknown39, live.PlayerState.Unknown3A
		// Opening a newly committed stream does not rewind a previously
		// initialized player's sensed buffer.
		player, err := (PlayerSensorRecord{Reset: resetSensor(live.Sensor), Authority: &authority}).marshal()
		if err != nil {
			return nil, err
		}
		records[live.Sensor] = player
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
	core := s.selectedCore
	if core == nil || !core.Published {
		return nil, nil
	}
	index := core.Definition.InitialInsertion
	if current := s.towerBubble.current; current != nil && current.Index >= 0 {
		index = current.Index
	} else if core.Role != SelectedAccountPrimaryStream {
		if requested := s.towerBubble.requested; requested != nil && requested.Index >= 0 {
			index = requested.Index
		} else {
			return nil, nil
		}
	}
	body, err := core.destinationSensorSnapshot(index, false)
	if err != nil {
		return nil, err
	}
	return []SelectedAccountResponse{s.towerBubble.sensorResponse(req.ServiceToken, body)}, nil
}

func (s *Session) destinationCoreSensorFeedback(req SelectedAccountRequest) ([]SelectedAccountResponse, error) {
	update, err := decodeSelectedSense(req)
	if err != nil {
		return nil, err
	}
	unlock, err := s.lockDestinationAdmission(req)
	if err != nil {
		return nil, err
	}
	core := s.selectedCore
	if core == nil || !core.Published {
		unlock()
		return nil, fmt.Errorf("destination observation before publication")
	}
	playerRegistry, firstPlayer := uint32(0x4786c0e0), 5
	if core.Role != SelectedAccountPrimaryStream {
		playerRegistry, firstPlayer = 0xeaaf16e2, 0
	}
	// Validate ownership for the whole report before committing any observations.
	authored := map[StorySensorKey]int32{}
	for _, reference := range []*bubbleReference{s.towerBubble.current, s.towerBubble.requested} {
		if reference == nil || reference.Index < 0 {
			continue
		}
		if core.PublicWorld != nil {
			core.PublicWorld.mu.Lock()
			owner := core.PublicWorld.Owners[reference.Index]
			core.PublicWorld.mu.Unlock()
			if owner != s {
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
			if err == nil && sensorResourceScopeAllows(def, core.Role) {
				authored[key] = reference.Index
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
	changed := false
	for _, record := range update.Records {
		if old, exists := core.Senses[record.Sensor]; exists && record.Sequence <= old.Sequence {
			continue
		}
		core.Senses[record.Sensor] = record
		if index, owns := authored[record.Sensor]; owns {
			core.observePublicPopulation(s, index, record)
		}
		changed = true
	}
	s.towerBubble.advanceSensorClock(time.Now())
	if _, err := core.advanceDestinationStartup(s.towerBubble.sensorSequence); err != nil {
		unlock()
		return nil, err
	}
	unlock()
	if !changed {
		return nil, nil
	}
	return s.destinationCoreSensorSnapshot(req)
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
