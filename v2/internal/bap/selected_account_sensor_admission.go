package bap

// Admission opens the activity sensor stream before the client has a local
// scene. Only the activity scoreboard is available at this boundary. Auxiliary
// world streams do not own that registry, and later scene resets have their own
// lifetimes. A duplicate join bypasses this initializer entirely.
func (core *selectedAccountCore) admissionSensorRecords() ([]orderedInitialSensorRecord, error) {
	if core.Role != SelectedAccountPrimaryStream {
		return nil, nil
	}
	layout := towerAdmissionLayout()
	if core.Catalog != "" {
		scene, err := destinationPackageScene(core.Catalog, core.Definition.InitialInsertion)
		if err != nil {
			return nil, err
		}
		layout, err = destinationAdmissionLayout(scene)
		if err != nil {
			return nil, err
		}
	}
	key := StorySensorKey{layout.Registry, 15, layout.Scoreboard}
	state := core.admissionScoreboard(key)
	record, err := state.record(true)
	if err != nil {
		return nil, err
	}
	return []orderedInitialSensorRecord{{Key: key, initialSensorRecord: record}}, nil
}

// Admission and shared-world ownership start from the same typed state.
func (core *selectedAccountCore) admissionScoreboard(key StorySensorKey) missionSensorState {
	if retained, ok := core.MissionAuthority[key]; ok {
		return retained
	}
	board := initialActivityScoreboard([20]uint64{core.Join.Identity.CharacterKey}, core.Definition.HasGameplayStatistics)
	if !core.ResumedMission && core.Definition.GameplayClockInitiallyPaused && core.Join.ServiceToken != 0 {
		// A newly owned gameplay clock has not started. The initial reference
		// names this world; rejoined/guest streams must retain their owner's ID.
		board.ClockReference = &ActivityClockReference{WorldID: resourcePointer(core.Join.ServiceToken)}
	}
	if core.MissionAuthority == nil {
		core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}
	core.MissionAuthority[key] = board
	return board
}
