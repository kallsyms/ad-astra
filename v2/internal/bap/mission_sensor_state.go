package bap

// missionSensorState serializes an owned controller's current authority. The
// map containing it belongs to one admitted service lease. Refreshes retain
// state; a fresh admission starts with a new map and fresh controller serials.
type missionSensorState interface {
	record(reset bool) (initialSensorRecord, error)
}
