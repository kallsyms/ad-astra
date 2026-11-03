package bap

// ActivityAdmissionLayout comes from the authored common registry. Local scene
// controllers are deliberately excluded from this activity-wide membership state.
type ActivityAdmissionLayout struct {
	LifetimePhase                                                          ActivityLifetimePhase
	Registry                                                               uint32
	PlayerSlots, FirstPlayer, Scoreboard, Timer, Lifetime, ExperienceIndex int
	Experience                                                             NewUserExperienceState
	HasGameplayStatistics                                                  bool
}

func activityAdmissionStateRecords(characters [20]uint64, layout ActivityAdmissionLayout, resetAuthority, resetSense bool) (map[StorySensorKey]initialSensorRecord, error) {
	records := map[StorySensorKey]initialSensorRecord{}
	add := func(key uint32, family, index int, record initialSensorRecord) {
		records[StorySensorKey{key, family, index}] = record
	}
	for slot := range layout.PlayerSlots {
		var key uint64
		if slot < len(characters) {
			key = characters[slot]
		}
		authority := initialPlayerSensorState(key)
		player := initialPlayerSensorRecord(authority, resetAuthority, resetSense)
		record, err := player.marshal()
		if err != nil {
			return nil, err
		}
		add(layout.Registry, 12, layout.FirstPlayer+slot, record)
	}
	for key, state := range activityAdmissionAuthorities(characters, layout) {
		if key.Variant == 12 {
			continue
		}
		var record initialSensorRecord
		var err error
		if experience, ok := state.(NewUserExperienceState); ok {
			record, err = experience.recordWithSenseReset(resetAuthority, resetSense)
		} else {
			record, err = state.record(resetAuthority)
		}
		if err != nil {
			return nil, err
		}
		records[key] = record
	}
	return records, nil
}

func initialActivityScoreboard(characters [20]uint64, gameplayStatistics bool) ActivityScoreboard {
	playerStatistics, unknownVectorCount := 0, 0
	if gameplayStatistics {
		playerStatistics, unknownVectorCount = 23, 20
	}
	players := []ActivityScoreboardPlayer{}
	for _, key := range characters {
		if key != 0 {
			live := key
			players = append(players, ActivityScoreboardPlayer{CharacterKey: &live, Statistics: zeroScoreboardStatistics(playerStatistics), ClearRewards: true})
		}
	}
	team := int8(0)
	teams := []ActivityScoreboardTeam{{Team: &team, Statistics: zeroScoreboardStatistics(0)}}
	empty := []ActivityScoreboardEntry{}
	hash := uint32(EmptyDefinitionHash)
	return ActivityScoreboard{Players: &players, Teams: &teams, Unknown43D4: zeroScoreboardStatistics(unknownVectorCount), Unknown4438: &empty, ConfigurationKey: &hash}
}

// Common admission authority exists even before a mission command populates
// MissionAuthority. Recovery uses the same typed initializer as admission.
func activityAdmissionAuthorities(characters [20]uint64, layout ActivityAdmissionLayout) map[StorySensorKey]missionSensorState {
	states := make(map[StorySensorKey]missionSensorState)
	for slot := range layout.PlayerSlots {
		var character uint64
		if slot < len(characters) {
			character = characters[slot]
		}
		states[StorySensorKey{layout.Registry, 12, layout.FirstPlayer + slot}] = missionPlayerState{initialPlayerSensorState(character)}
	}
	states[StorySensorKey{layout.Registry, 15, layout.Scoreboard}] = initialActivityScoreboard(characters, layout.HasGameplayStatistics)
	states[StorySensorKey{layout.Registry, 17, layout.Timer}] = missionTimerState{inactiveActivityTimer()}
	states[StorySensorKey{layout.Registry, 16, layout.Lifetime}] = initialActivityLifetimeState(layout.LifetimePhase)
	if layout.ExperienceIndex >= 0 {
		states[StorySensorKey{layout.Registry, 39, layout.ExperienceIndex}] = layout.Experience
	}
	return states
}

// Social and gameplay common registries have different player/lifetime slots.
// Authored scene validation remains in destinationAdmissionLayout.
func (core *selectedAccountCore) primaryPlayerSensorKey() StorySensorKey {
	if core.Admission != nil {
		return StorySensorKey{core.Admission.Registry, 12, core.Admission.FirstPlayer + core.MissionGroupSlot}
	}
	if core.Selection.ActivityType == directorActivityTypeSocial {
		return StorySensorKey{0x40aebf90, 12, 4}
	}
	return StorySensorKey{storyCommonRegistry, 12, 5}
}

func (core *selectedAccountCore) scoreboardSensorKey() StorySensorKey {
	if core.Admission != nil {
		return StorySensorKey{core.Admission.Registry, 15, core.Admission.Scoreboard}
	}
	return StorySensorKey{core.primaryPlayerSensorKey().Key, 15, 0}
}

func (core *selectedAccountCore) activityTimerSensorKey() StorySensorKey {
	if core.Admission != nil {
		return StorySensorKey{core.Admission.Registry, 17, core.Admission.Timer}
	}
	return StorySensorKey{core.primaryPlayerSensorKey().Key, 17, 2}
}

func (core *selectedAccountCore) lifetimeSensorKey() StorySensorKey {
	if core.Admission != nil {
		return StorySensorKey{core.Admission.Registry, 16, core.Admission.Lifetime}
	}
	if core.Selection.ActivityType == directorActivityTypeSocial {
		return StorySensorKey{0x40aebf90, 16, 2}
	}
	return StorySensorKey{storyCommonRegistry, 16, 3}
}
