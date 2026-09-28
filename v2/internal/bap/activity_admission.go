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
		sense := initialPlayerSensorState(0)
		sense.Unknown6E = 0
		player := PlayerSensorRecord{Reset: resetAuthority, Authority: &authority}
		if resetSense {
			player.Sense = &PlayerSensorObservation{Reset: true, State: &sense}
		}
		record, err := player.marshal()
		if err != nil {
			return nil, err
		}
		add(layout.Registry, 12, layout.FirstPlayer+slot, record)
	}
	scoreboard, err := initialActivityScoreboard(characters, layout.HasGameplayStatistics).marshal(resetAuthority)
	if err != nil {
		return nil, err
	}
	add(layout.Registry, 15, layout.Scoreboard, scoreboard)
	add(layout.Registry, 17, layout.Timer, inactiveActivityTimer().record(resetAuthority))
	lifetime := initialActivityLifetimeState(layout.LifetimePhase)
	record, err := lifetime.record(resetAuthority)
	if err != nil {
		return nil, err
	}
	add(layout.Registry, 16, layout.Lifetime, record)
	experience := layout.Experience
	record, err = experience.recordWithSenseReset(resetAuthority, resetSense)
	if err != nil {
		return nil, err
	}
	add(layout.Registry, 39, layout.ExperienceIndex, record)
	return records, nil
}

func initialActivityScoreboard(characters [20]uint64, gameplayStatistics bool) ActivityScoreboard {
	playerStatistics, totalStatistics := 0, 0
	if gameplayStatistics {
		playerStatistics, totalStatistics = 23, 20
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
	return ActivityScoreboard{Players: &players, Teams: &teams, Totals: zeroScoreboardStatistics(totalStatistics), Unknown4438: &empty, DefinitionHash: &hash}
}
