package bap

// missionSensorState serializes an owned controller's current authority. The
// map containing it belongs to one admitted service lease. Refreshes retain
// state; a fresh admission starts with a new map and fresh controller serials.
type missionSensorState interface {
	record(reset bool) (initialSensorRecord, error)
}

func missionCommandRecord(state missionSensorState, reset bool) (initialSensorRecord, error) {
	// These serializers supply complete mandatory authority. Native001df644
	// resets the schema before applying full initialization; observed full
	// lifetime (222) and passenger (18) records across three runs set this bit.
	// All 8,044 full family5 records in the five-source startup survey do too.
	// The same corpus has 294 full family6 authorities, all with reset set.
	// All620 full family33 records in three hardware captures also reset.
	// A filter may first be sent before its resource loads; reset=false then
	// leaves that later initial_pending resource uninitialized (native001df82c).
	// Its complete retained predicate vector has no sensed state to rewind.
	// Full player authorities likewise reset the authority schema, without
	// touching the separately framed sensed buffer (July30 Patrol13742/13917).
	// Sparse optional-field controllers keep their caller's reset policy.
	switch state.(type) {
	case missionPlayerState, ActivityLifetimeState, PassengerSensorState, SequenceSensorState, CinematicSensorState, ObjectFilterState, DeviceControllerState, GhostLinkState:
		reset = true
	}
	return state.record(reset)
}
