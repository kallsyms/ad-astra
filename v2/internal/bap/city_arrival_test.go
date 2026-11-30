package bap

import "testing"

const cityArrivalSource = "captures/ps3/analysis/guardian-intro/reassembled-city-arrival.jsonl"

func cityStateForTest(t *testing.T) *selectedAccountCore {
	t.Helper()
	definition, err := activityGlobalDefinition(cityArrivalActivity)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "city", Role: SelectedAccountPrimaryStream, Definition: definition, Published: true, VisitedSensors: map[StorySensorKey]bool{}, Senses: map[StorySensorKey]StorySenseRecord{}, Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 0xfedcba9876543210}}}
	core.Load = MembershipLoadState{Goal: WorldLoadReference{Unknown00: 1, Index: 25, Hash: EmptyDefinitionHash}}
	core.City, err = newCityArrivalState(core)
	if err != nil {
		t.Fatal(err)
	}
	return core
}
func cityEventForTest(core *selectedAccountCore, index int, serial uint32) CinematicIncident {
	key := core.City.Keys[index]
	return CinematicIncident{SensorIncidentContext: SensorIncidentContext{Header: SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: core.Join.Identity.CharacterKey}}, Player: SensorIncidentPlayer{CharacterKey: core.Join.Identity.CharacterKey}, Sensor: SensorReference{key.Key, int8(key.Variant), int16(key.Index)}}}
}
func TestCityCinematicOwnershipAndOrdering(t *testing.T) {
	t.Parallel()
	core := cityStateForTest(t)
	state := core.City
	event := cityEventForTest(core, 0, 1)
	if changed, _ := state.incident(core, IncidentCinematicRetired, event); changed {
		t.Fatal("retired before command")
	}
	state.Movies[0].Revision = cinematicStartRevision
	state.Movies[0].Unknown08 = true
	core.setCinematicLifecycle(state.Keys[0], cinematicPlaying)
	if changed, _ := state.incident(core, IncidentCinematicRetired, event); changed {
		t.Fatal("retired before started observation")
	}
	foreign := event
	foreign.Player.CharacterKey++
	state.incident(core, IncidentCinematicStarted, foreign)
	if state.Started[0] {
		t.Fatal("accepted mismatched nested owner")
	}
	foreign = event
	foreign.Header.Subject.Key++
	state.incident(core, IncidentCinematicStarted, foreign)
	if state.Started[0] {
		t.Fatal("accepted mismatched subject")
	}
	state.incident(core, IncidentCinematicStarted, event)
	if !state.Started[0] {
		t.Fatal("owned start ignored")
	}
	if changed, _ := state.incident(core, IncidentCinematicRetired, event); changed {
		t.Fatal("duplicate serial advanced")
	}
	event.Header.Serial = 2
	if changed, err := state.incident(core, IncidentCinematicRetired, event); err != nil || !changed {
		t.Fatalf("natural retirement: %v %v", changed, err)
	}
	if state.Phase != 0 || core.Load.Goal.Index != 25 || state.continuation != cityNoContinuation {
		t.Fatal("retirement advanced before publication receipt")
	}
	observed := state.observed[state.Keys[0]]
	core.acknowledgeCityObservations(map[StorySensorKey]uint64{state.Keys[0]: observed.revision})
	if state.continuation != cityNextScene || state.Phase != 0 {
		t.Fatal("retirement receipt lost deferred next scene")
	}
	event.Header.Serial = 3
	if changed, _ := state.incident(core, IncidentCinematicRetired, event); changed {
		t.Fatal("previous scene advanced current scene")
	}
	if state.LastIncident[1] != nil {
		t.Fatal("serial leaked between sensors")
	}
}
func TestCityFlyInWaitsForCurrentLoadAndAcknowledgement(t *testing.T) {
	t.Parallel()
	core := cityStateForTest(t)
	state := core.City
	state.selectPhase(1)
	core.Load.Goal = WorldLoadReference{Unknown00: 2, Index: 26, Hash: EmptyDefinitionHash}
	core.Load.GoalPhase = 2
	if changed, _ := state.advance(core, true); changed {
		t.Fatal("started before scene load")
	}
	core.Load.GoalPhase = 0
	state.advance(core, false)
	if state.Movies[1].Revision != cinematicInitialRevision {
		t.Fatal("started before client acknowledgement")
	}
	core.Publication.pending.load = &selectedAccountLoadTransition{after: core.Load}
	if changed, err := state.advance(core, true); err != nil || changed {
		t.Fatal("unwritten load consumed fly-in acknowledgement", err)
	}
	core.Publication.pending.load = nil
	if changed, err := state.advance(core, false); err != nil || !changed {
		t.Fatal("did not start ready scene", err)
	}
	state.advance(core, true)
	if state.Movies[1].Revision != cinematicStartRevision {
		t.Fatal("repeated acknowledgement changed pending movie")
	}
	if _, err := core.destinationSensorSnapshot(26, false); err != nil {
		t.Fatal(err)
	}
	if state.Movies[1].Revision != cinematicStartRevision {
		t.Fatal("refresh lost pending cinematic")
	}
	event := cityEventForTest(core, 1, 17)
	state.incident(core, IncidentCinematicStarted, event)
	event.Header.Serial++
	state.incident(core, IncidentCinematicRetired, event)
	if state.Phase != 1 || state.Lifetime.MapBubble != 3 || core.Load.Goal.Index != 26 {
		t.Fatal("retirement requested unloading before its receipt")
	}
	observed := state.observed[state.Keys[1]]
	core.acknowledgeCityObservations(map[StorySensorKey]uint64{state.Keys[1]: observed.revision})
	if state.continuation != cityCountdown {
		t.Fatal("retirement receipt lost countdown")
	}
}
