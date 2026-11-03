package bap

// Tower common state has one activity lifetime. Destination snapshots combine
// these constructors with authored package sensors; crossings omit the common
// registry after initial admission. Player assignments come from owned membership.
func towerAdmissionRecords(characters [20]uint64) (map[StorySensorKey]initialSensorRecord, error) {
	return towerAdmissionStateRecords(characters, true)
}

func socialAdmissionLayout() ActivityAdmissionLayout {
	return ActivityAdmissionLayout{
		Registry: 0x40aebf90, LifetimePhase: ActivityLifetimePlaying,
		PlayerSlots: 30, FirstPlayer: 4, Scoreboard: 0, Timer: 1, Lifetime: 2, ExperienceIndex: 3,
	}
}

func towerAdmissionLayout() ActivityAdmissionLayout {
	layout := socialAdmissionLayout()
	layout.HasGameplayStatistics = true
	// Native 003a6374 -> 002be4e4 consumes command 7 by clearing queued NUX
	// requests while preserving the active sequence. Source proof:
	// progress_logs/2026-10-26-visual-semantics/presentation/P13-f39-source-result002.json.
	layout.Experience = NewUserExperienceState{Entries: []*NewUserExperienceEntry{{Unknown00: 7, Unknown01: 0, DefinitionHash: EmptyDefinitionHash, Unknown10: 1}}}
	return layout
}

func towerAdmissionStateRecords(characters [20]uint64, reset bool) (map[StorySensorKey]initialSensorRecord, error) {
	records, err := activityAdmissionStateRecords(characters, towerAdmissionLayout(), reset, reset)
	if err != nil {
		return nil, err
	}
	cinematic := CinematicSensorState{Revision: cinematicInitialRevision, Source: nullSensorReference(), Team: -1}
	for index := range 2 {
		record, err := cinematic.record(reset)
		if err != nil {
			return nil, err
		}
		records[StorySensorKey{0xf2d88bd0, 6, index}] = record
	}
	return records, nil
}
