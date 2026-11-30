package bap

import (
	"context"
	"encoding/binary"
	"testing"
)

func TestGuardianShipCinematicWaitsForMatchingContentAndDoesNotRestart(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	core := guardianCoreForTest(t)
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSent: map[string]bool{"guardian-gameplay-current": true}, outbound: make(chan outboundBatch, 8)}
	session.activity = &activityInstance{kind: "guardian-intro"}
	session.activity.sockets[0] = session
	writerDone := make(chan struct{})
	defer func() { cancel(); <-writerDone }()
	go func() {
		defer close(writerDone)
		for {
			select {
			case batch := <-session.outbound:
				if batch.done != nil {
					batch.done <- nil
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	var token [8]byte
	binary.BigEndian.PutUint64(token[:], core.Join.ServiceToken)
	req := NewSelectedAccountRequest(token, SAKind06, nil, 0)
	ordinal := int32(19)
	session.guardianState().shipContentOrdinal = &ordinal
	core.Senses = map[StorySensorKey]StorySenseRecord{{0x4786c0e0, 12, 5}: {PlayerState: &PlayerSensorState{Core: PlayerCore{ContentOrdinal: 18, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: true, Unknown0A: true}}}}
	checkWaiting := func() {
		t.Helper()
		if err := session.tryGuardianShipCinematic(ctx, req); err != nil {
			t.Fatal(err)
		}
		if session.restorationSent["guardian-effect/ship-cinematic"] {
			t.Fatal("started before matching load and sensed content")
		}
	}
	// Preparation has reached the ship goal, but its application is unreceived.
	// Neither the final-load completion handler nor the movie may consume it.
	core.Load = MembershipLoadState{GoalPhase: 0, Goal: WorldLoadReference{Index: guardianShipCinematicBubble, Hash: EmptyDefinitionHash}}
	core.Publication.pending.load = &selectedAccountLoadTransition{after: core.Load}
	session.restorationSent["guardian-effect/ship-ready"] = true
	if _, err := session.handleGuardianFinalLoad(ctx, SelectedAccountRequest{ServiceToken: token}, nil); err != nil {
		t.Fatal(err)
	}
	if session.guardianState().shipGoalReady {
		t.Fatal("unwritten ship load granted completion readiness")
	}
	delete(session.restorationSent, "guardian-effect/ship-ready")
	checkWaiting()
	session.guardianState().shipGoalReady = true
	observed := core.Senses[StorySensorKey{0x4786c0e0, 12, 5}]
	observed.PlayerState.Core.ContentOrdinal = ordinal
	checkWaiting()
	core.Publication.pending.load = nil
	observed.PlayerState.Core.ContentOrdinal = 18
	session.guardianState().shipGoalReady = true
	checkWaiting()
	observed = core.Senses[StorySensorKey{0x4786c0e0, 12, 5}]
	observed.PlayerState.Core.ContentOrdinal = ordinal
	if err := session.tryGuardianShipCinematic(ctx, req); err != nil {
		t.Fatal(err)
	}
	if !session.restorationSent["guardian-effect/ship-cinematic"] {
		t.Fatal("ready ship movie did not start")
	}
	movie := core.MissionAuthority[core.Guardian.MovieKeys[2]].(CinematicSensorState)
	if movie.Revision != cinematicStartRevision {
		t.Fatal("missing playing authority")
	}
	if err := session.tryGuardianShipCinematic(ctx, req); err != nil {
		t.Fatal(err)
	}
	again := core.MissionAuthority[core.Guardian.MovieKeys[2]].(CinematicSensorState)
	if again.Unknown00 != movie.Unknown00 {
		t.Fatal("repeat ready restarted movie")
	}
}
