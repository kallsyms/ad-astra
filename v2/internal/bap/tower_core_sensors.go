package bap

import "fmt"

// A Tower manager may observe resident globals and the scenes it currently
// holds or is loading. Package membership, not a decodable family alone,
// establishes authority over a sensor identity.
func towerObservationDefinitions(indices map[int32]bool) (map[StorySensorKey]SensorInitialDefinition, error) {
	scenes, err := loadPackageSceneCatalog("tower")
	if err != nil {
		return nil, err
	}
	definitions := map[StorySensorKey]SensorInitialDefinition{}
	for _, scene := range scenes {
		local := indices[scene.MapBubble<<3|scene.StateIndex]
		for _, def := range scene.Sensors {
			if !def.Global && !local {
				continue
			}
			key, err := def.sensorKey()
			if err != nil {
				return nil, err
			}
			definitions[key] = def
		}
	}
	return definitions, nil
}

func towerObservedScenes(current, requested *bubbleReference, initial int32) map[int32]bool {
	indices := map[int32]bool{}
	for _, reference := range []*bubbleReference{current, requested} {
		if reference != nil && reference.Index >= 0 {
			indices[reference.Index] = true
		}
	}
	if len(indices) == 0 {
		indices[initial] = true
	}
	return indices
}

func (s *Session) towerCoreSensorSnapshot(req SelectedAccountRequest) ([]SelectedAccountResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	core := s.selectedCore
	if core == nil || !core.Published {
		return nil, nil
	}
	index := core.Definition.InitialInsertion
	if s.towerBubble.current != nil && s.towerBubble.current.Index >= 0 {
		index = s.towerBubble.current.Index
	}
	var characters [20]uint64
	characters[0] = core.Join.Identity.CharacterKey
	scene, err := towerCurrentSensorSnapshot(index, characters)
	if err != nil {
		return nil, err
	}
	var senses [20]*towerPlayerSense
	for _, record := range core.Senses {
		if record.Sensor.Key == 0x40aebf90 && record.Sensor.Variant == 12 && record.Sensor.Index == 4 && record.PlayerState != nil {
			senses[0] = &towerPlayerSense{State: *record.PlayerState, Sequence: record.Sequence}
		}
	}
	scene, err = worldPlayerScene(scene, -1, characters, senses, 0x40aebf90, 4)
	if err != nil {
		return nil, err
	}
	row := s.towerBubble.sensorResponse(req.ServiceToken, scene)

	return []SelectedAccountResponse{row}, nil
}

// towerCurrentSensorSnapshot publishes current authority without resetting the
// client's sensor registry or overwriting its sense state.
func towerCurrentSensorSnapshot(index int32, characters [20]uint64) ([]byte, error) {
	definition, err := towerPackageScene(index)
	if err != nil {
		return nil, err
	}
	defaults, err := loadTowerSensorDefaults()
	if err != nil {
		return nil, err
	}
	records, err := towerAdmissionStateRecords(characters, false)
	if err != nil {
		return nil, err
	}
	for _, def := range definition.Sensors {
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		if _, common := records[key]; common {
			continue
		}
		body, bits, err := encodeSensorState(def, defaults[def.Key+":"+def.Name], false)
		if err != nil {
			return nil, err
		}
		records[key] = initialSensorRecord{body, bits}
	}
	scene, err := marshalSensorUpdates(records)
	if err != nil {
		return nil, err
	}
	return scene, nil
}

// Ambient Tower authority comes from authored package defaults. Sensed actor
// counters do not authorize changing server-owned activation generations. A
// fresh report receives the current authority for that sensor; player content
// and readiness come from the admitted player's validated native observation.
func (s *Session) towerCoreSensorFeedback(req SelectedAccountRequest) ([]SelectedAccountResponse, error) {
	update, err := decodeSelectedSense(req)
	if err != nil {
		return nil, err
	}
	defaults, err := loadTowerSensorDefaults()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	core := s.selectedCore
	if core == nil || !core.Published {
		return nil, fmt.Errorf("tower sensor observation before publication")
	}
	definitions, err := towerObservationDefinitions(towerObservedScenes(s.towerBubble.current, s.towerBubble.requested, core.Definition.InitialInsertion))
	if err != nil {
		return nil, err
	}
	records := map[StorySensorKey]initialSensorRecord{}
	senses := map[StorySensorKey]StorySenseRecord{}
	for _, record := range update.Records {
		def, owned := definitions[record.Sensor]
		if !owned {
			return nil, fmt.Errorf("tower observation outside admitted scenes: %v", record.Sensor)
		}
		if record.Sensor.Variant == 12 && (record.Sensor.Key != 0x40aebf90 || record.Sensor.Index != 4 || record.PlayerState == nil) {
			return nil, fmt.Errorf("tower player observation outside admitted slot")
		}
		if old, ok := core.Senses[record.Sensor]; ok && record.Sequence <= old.Sequence {
			continue
		}
		if old, ok := senses[record.Sensor]; ok && record.Sequence <= old.Sequence {
			continue
		}
		if record.Sensor.Key == 0x40aebf90 && record.Sensor.Variant == 12 {
			authority := initialPlayerSensorState(core.Join.Identity.CharacterKey)
			live := record.PlayerState
			authority.Core, authority.Adjustments, authority.LevelMetric = live.Core, live.Adjustments, live.LevelMetric
			authority.Unknown38, authority.Unknown39, authority.Unknown3A = live.Unknown38, live.Unknown39, live.Unknown3A
			value, err := (PlayerSensorRecord{Authority: &authority}).marshal()
			if err != nil {
				return nil, err
			}
			records[record.Sensor] = value
		} else if def.AuthSchema != nil {
			data, bits, err := encodeSensorState(def, defaults[def.Key+":"+def.Name], false)
			if err != nil {
				return nil, err
			}
			records[record.Sensor] = initialSensorRecord{Data: data, Bits: bits}
		}
		senses[record.Sensor] = record
	}
	body, err := marshalSensorUpdates(records)
	if err != nil {
		return nil, err
	}
	if core.Senses == nil {
		core.Senses = map[StorySensorKey]StorySenseRecord{}
	}
	for key, record := range senses {
		core.Senses[key] = record
	}
	if len(records) == 0 {
		return nil, nil
	}
	row := s.towerBubble.sensorResponse(req.ServiceToken, body)

	return []SelectedAccountResponse{row}, nil
}
