package bap

// destinationFeedbackRowsLocked publishes only authority changed by an owned
// observation. Receiving a sensed buffer is not a request to republish every
// controller in the scene. Explicit refresh and manager initialization retain
// their separate snapshot paths. The caller holds Session.mu.
func (s *Session) destinationFeedbackRowsLocked(token [8]byte, changed map[StorySensorKey]int32, startupChanged bool) ([]SelectedAccountResponse, error) {
	core := s.selectedCore
	if core == nil {
		return nil, nil
	}
	if startupChanged {
		if s.activity == nil {
			core.retainMissionSensorState(StorySensorKey{storyCommonRegistry, 16, 3}, core.Startup.Lifetime)
			return s.destinationCoreSensorSnapshotLocked(token)
		}
		// The launch-owned publisher freezes startup separately from public
		// population feedback and retains its application/write boundary.
	}
	records := map[StorySensorKey]initialSensorRecord{}
	reference, _ := core.sceneReference(&s.towerBubble)
	for key, index := range changed {
		// Deferred feedback cannot publish a departed scene into its successor.
		if reference == nil || reference.Index != index {
			continue
		}
		if core.PublicWorld != nil {
			core.PublicWorld.mu.Lock()
			owned := core.PublicWorld.Owners[index].matches(s, core)
			core.PublicWorld.mu.Unlock()
			if !owned {
				continue
			}
		}
		scene, err := destinationPackageScene(core.Catalog, index)
		if err != nil {
			return nil, err
		}
		registered := false
		for _, def := range scene.Sensors {
			candidate, err := def.sensorKey()
			if err == nil && candidate == key && core.ownsSensorResource(def) && core.registeredScenePlacement(def, index) {
				registered = true
				break
			}
		}
		if !registered {
			continue
		}
		state := core.MissionAuthority[key]
		if state == nil {
			continue
		}
		record, err := missionCommandRecord(state, false)
		if err != nil {
			return nil, err
		}
		records[key] = record
	}
	if len(records) == 0 {
		return nil, nil
	}
	body, err := marshalSensorUpdates(records)
	if err != nil {
		return nil, err
	}
	return []SelectedAccountResponse{s.towerBubble.sensorResponse(token, body)}, nil
}
