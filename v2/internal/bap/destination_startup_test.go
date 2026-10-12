package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"testing"
	"time"
)

func startupSession(t *testing.T, selection DirectorSelection, character uint64) (*Session, SelectedAccountRequest, context.Context) {
	t.Helper()
	token := [8]byte{7: 9}
	join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: character, ConnectionIdentity: 33}}
	return startupSessionWithJoin(t, selection, token, join)
}

func startupSessionWithJoin(t *testing.T, selection DirectorSelection, token [8]byte, join SelectedAccountJoin, observe ...func(outboundBatch)) (*Session, SelectedAccountRequest, context.Context) {
	t.Helper()
	// These publisher fixtures exercise destination-only startup. Scripted
	// admission is covered separately with a real mission service and captures.
	survey, hasSurvey := builtinActivityDefinitions()[selection]
	if hasSurvey && !survey.StoryProtocol && activityDefinitions[selection].StoryProtocol &&
		(survey.Kind == "moon" || survey.Kind == "venus" || survey.Kind == "mars") {
		useBuiltinDestinationSurveyForTest(t, selection)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{role: "activity", serviceToken: token, conn: &missionLevelWriteConn{}, outbound: make(chan outboundBatch, 16)}
	s.crypto, s.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	writerDone := make(chan struct{})
	t.Cleanup(func() { cancel(); <-writerDone })
	go func() {
		defer close(writerDone)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-s.outbound:
				err := s.writeMessages(batch.messages)
				if err == nil {
					for _, observer := range observe {
						observer(batch)
					}
				}
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if _, err := s.admitSelectedAccountCore(ctx, req, selection); err != nil {
		t.Fatal(err)
	}
	if _, err := s.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	return s, req, ctx
}

func useBuiltinDestinationSurveyForTest(t *testing.T, selection DirectorSelection) {
	t.Helper()
	definition, found := builtinActivityDefinitions()[selection]
	if !found || definition.StoryProtocol || definition.Mission != nil ||
		(definition.Kind != "moon" && definition.Kind != "venus" && definition.Kind != "mars") {
		t.Fatal("selection has no explicit destination survey profile", selection)
	}
	prior := activityDefinitions[selection]
	activityDefinitions[selection] = definition
	t.Cleanup(func() { activityDefinitions[selection] = prior })
}
func startupLoadRequest(req SelectedAccountRequest, phase int8, goal WorldLoadReference) SelectedAccountRequest {
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, worldAuthority{SliceTransitionState: (WorldSliceTransitionState{Phase: phase, Reference: goal, StartTick: 915}).Marshal()})
	return NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0)
}

func startupLoad(t *testing.T, s *Session, req SelectedAccountRequest, ctx context.Context, phase int8, goal WorldLoadReference) {
	t.Helper()
	if handled, err := s.handleSelectedAccountCore(ctx, startupLoadRequest(req, phase, goal)); !handled || err != nil {
		t.Fatal("load report", err)
	}
	// The load coordinator applies the reported goal at its own publication
	// boundary, after the client observation has been replicated.
	if err := s.flushSelectedAccountPublication(ctx, s.selectedCore); err != nil {
		t.Fatal("load application", err)
	}
}
func startupPlayerRequest(t *testing.T, req SelectedAccountRequest, ordinal int32, sequence uint32, ready, started bool) SelectedAccountRequest {
	t.Helper()
	return startupPlayerSensorRequest(t, req, StorySensorKey{0x4786c0e0, 12, 5}, ordinal, sequence, ready, started)
}
func startupPlayerSensorRequest(t *testing.T, req SelectedAccountRequest, key StorySensorKey, ordinal int32, sequence uint32, ready, started bool) SelectedAccountRequest {
	t.Helper()
	state := initialPlayerSensorState(0)
	state.Core = PlayerCore{ContentOrdinal: ordinal, DefinitionHash: EmptyDefinitionHash, Unknown08: ready, Unknown09: started}
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	w.WriteBit(true)
	w.WriteUint(uint64(key.Key), 32)
	w.WriteUint(uint64(key.Variant+1), 7)
	w.WriteUint(uint64(key.Index+32768), 16)
	w.WriteBit(true)
	if err := state.write(&w); err != nil {
		t.Fatal(err)
	}
	w.WriteUint(uint64(sequence), 32)
	w.WriteBit(false)
	return NewSelectedAccountRequest(req.ServiceToken, SAKind06, w.Bytes(), 0)
}
func startupPlayer(t *testing.T, s *Session, req SelectedAccountRequest, seq uint32, ready, started bool) []SelectedAccountResponse {
	t.Helper()
	request := startupPlayerRequest(t, req, s.selectedCore.Definition.InitialInsertion>>3, seq, ready, started)
	rows, err := s.destinationCoreSensorFeedback(request)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}
func cinematicRequest(t *testing.T, req SelectedAccountRequest, event uint16, serial uint32, character uint64, key StorySensorKey) SelectedAccountRequest {
	t.Helper()
	var payload SchemaBitWriter
	payload.WriteUint(uint64(serial), 32)
	payload.WriteUint(2, 3)
	payload.WriteUint(character, 64)
	payload.WriteUint(character, 64)
	payload.WriteUint(3, 6)
	payload.WriteUint(55, 64)
	payload.WriteUint(66, 64)
	payload.WriteBit(false)
	payload.WriteUint(2, 3)
	payload.WriteUint(1, 2)
	if err := (SensorReference{key.Key, int8(key.Variant), int16(key.Index)}).write(&payload); err != nil {
		t.Fatal(err)
	}
	payload.WriteUint(0x80001234, 32)
	payload.WriteUint(0, 32)
	var w SchemaBitWriter
	w.WriteUint(1, 5)
	w.WriteUint(uint64(event), 12)
	w.WriteBit(false)
	w.WriteUint(uint64(len(payload.Bytes())), 9)
	for _, value := range payload.Bytes() {
		w.WriteUint(uint64(value), 8)
	}
	return NewSelectedAccountRequest(req.ServiceToken, SAIncident, w.Bytes(), 0)
}
func TestDestinationStartupFromAdmissionToFirstObjective(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, selection := range []DirectorSelection{moonDarkBeyondActivity, marsExclusionZoneActivity, venusIshtarActivity} {
		t.Run(destinationCatalog(selection), func(t *testing.T) {
			written := make(chan outboundBatch, 64)
			token := [8]byte{7: 9}
			join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 0x2000000123456789, ConnectionIdentity: 33}}
			s, req, ctx := startupSessionWithJoin(t, selection, token, join, func(batch outboundBatch) { written <- batch })
			attachStartupPublisherForTest(s)
			clockAnchor := s.towerBubble.sensorClockAt
			if clockAnchor.IsZero() {
				t.Fatal("fresh admission has no running sensor clock")
			}
			if _, err := s.admitSelectedAccountCore(ctx, req, selection); err != nil {
				t.Fatal(err)
			}
			if s.towerBubble.sensorClockAt != clockAnchor {
				t.Fatal("repeated admission restarted sensor clock")
			}
			s.towerBubble.advanceSensorClock(clockAnchor.Add(time.Second))
			if s.towerBubble.sensorSequence < s.towerBubble.sensorClockFrame+10 {
				t.Fatal("sensor clock stalled without outgoing packets")
			}
			core := s.selectedCore
			startup := core.Startup
			initialGoal := core.Load.Goal
			if startup.CinematicKey != nil {
				startupPlayer(t, s, req, 1, true, true)
				if startup.Lifetime.Phase != ActivityLifetimeReady || startup.Cinematic.Phase != CinematicIdle {
					t.Fatal("readiness did not preserve the pending cinematic load")
				}
				startupLoad(t, s, req, ctx, 0, initialGoal)
				if startup.InitialLoadComplete {
					t.Fatal("idle before committed load was accepted")
				}
				startupLoad(t, s, req, ctx, 3, initialGoal)
				startupLoad(t, s, req, ctx, 0, initialGoal)
			} else {
				startupPlayer(t, s, req, 1, true, false)
				if startup.Lifetime.Phase != ActivityLifetimeReady {
					t.Fatal("ready report not acknowledged")
				}
			}
			startupPlayer(t, s, req, 2, true, true)
			if startup.CinematicKey != nil {
				if startup.Lifetime.Phase != ActivityLifetimeCinematic || startup.Cinematic.Phase != CinematicPlaying {
					t.Fatal("cinematic did not start")
				}
				key := *startup.CinematicKey
				clock := startup.Cinematic.Unknown00
				if _, err := s.destinationCoreSensorSnapshot(req); err != nil {
					t.Fatal(err)
				}
				startupPlayer(t, s, req, 2, true, true)
				if startup.Cinematic.Unknown00 != clock {
					t.Fatal("refresh restarted cinematic")
				}
				wrong := key
				wrong.Index++
				for _, request := range []SelectedAccountRequest{cinematicRequest(t, req, IncidentCinematicRetired, 7, 22, key), cinematicRequest(t, req, IncidentCinematicRetired, 8, core.Join.Identity.CharacterKey, wrong)} {
					if changed, err := s.destinationCoreIncident(request); err != nil || changed {
						t.Fatal("foreign participant/sensor advanced startup", err)
					}
				}
				ended := cinematicRequest(t, req, IncidentCinematicEnded, 10, core.Join.Identity.CharacterKey, key)
				if _, err := s.handleSelectedAccountCore(ctx, ended); err != nil {
					t.Fatal(err)
				}
				if len(startup.Cinematic.Unknown18) != 1 || startup.Cinematic.Unknown18[0] != core.Join.Identity.CharacterKey {
					t.Fatal("completion lost live participant")
				}
				if changed, err := s.destinationCoreIncident(cinematicRequest(t, req, IncidentCinematicRetired, 9, core.Join.Identity.CharacterKey, key)); err != nil || changed {
					t.Fatal("reordered event retired cinematic")
				}
				retired := cinematicRequest(t, req, IncidentCinematicRetired, 11, core.Join.Identity.CharacterKey, key)
				_, err := s.handleSelectedAccountCore(ctx, retired)
				if err != nil {
					t.Fatal("retirement did not publish playable load", err)
				}
				if core.Load.GoalPhase != 2 || core.Globals.InsertionPoint != startup.Playable.Index {
					t.Fatal("playable global/membership load disagrees")
				}
				startupLoad(t, s, req, ctx, 3, initialGoal)
				if core.Load.GoalPhase != 2 {
					t.Fatal("old load completed new insertion")
				}
				startupLoad(t, s, req, ctx, 3, startup.Playable)
				for len(written) != 0 {
					<-written
				}
				wantGlobal := bytes.Clone(s.towerBubble.global)
				s.mu.Lock()
				core.Publication.pending.globals = []SelectedAccountResponse{NewSelectedAccountResponse(req.ServiceToken, SAGlobalActivityState, append([]byte(nil), s.towerBubble.global...))}
				s.mu.Unlock()
				startupLoad(t, s, req, ctx, 0, startup.Playable)
				s.mu.Lock()
				retainedGlobalDemand := len(core.Publication.pending.globals) != 0
				s.mu.Unlock()
				var publishedGlobal bool
				for len(written) != 0 {
					for _, row := range feedbackBatchRows(t, <-written) {
						publishedGlobal = publishedGlobal || row.RowKind == SAGlobalActivityState && bytes.Equal(row.Body, wantGlobal)
					}
				}
				if retainedGlobalDemand || !publishedGlobal {
					t.Fatal("goal completion did not deliver its pending global publication")
				}
				if changed, err := s.destinationCoreIncident(retired); err != nil || changed {
					t.Fatal("duplicate retirement restarted loading")
				}
			}
			if !startup.Complete || startup.Lifetime.Phase != ActivityLifetimePlaying || startup.Objective == nil {
				t.Fatal("startup did not activate first objective")
			}
			if selection == venusIshtarActivity && (startup.Objective.Waypoints == nil || startup.Objective.Waypoints[0].Target.Index != 36) {
				t.Fatal("missing authored Venus HUD target")
			}
			for range 2 {
				rows, err := s.destinationCoreSensorSnapshot(req)
				if err != nil {
					t.Fatal(err)
				}
				records, err := readInitialSensorRecords(rows[0].Body)
				if err != nil {
					t.Fatal(err)
				}
				if records[startup.ObjectiveKey].Bits < 21 {
					t.Fatal("refresh lost owned objective")
				}
				if s.towerBubble.sensorClockAt != clockAnchor {
					t.Fatal("refresh restarted sensor clock")
				}
			}
		})
	}
}
func TestDestinationCinematicSkipAndWrongService(t *testing.T) {
	s, req, ctx := startupSession(t, moonDarkBeyondActivity, 12345)
	attachStartupPublisherForTest(s)
	core := s.selectedCore
	startupLoad(t, s, req, ctx, 3, core.Load.Goal)
	startupLoad(t, s, req, ctx, 0, core.Load.Goal)
	startupPlayer(t, s, req, 1, true, true)
	request := cinematicRequest(t, req, IncidentCinematicRetired, 1, core.Join.Identity.CharacterKey, *core.Startup.CinematicKey)
	wrong := request
	binary.BigEndian.PutUint64(wrong.ServiceToken[:], 10)
	if _, err := s.destinationCoreIncident(wrong); err == nil {
		t.Fatal("accepted another service token")
	}
	if _, err := s.handleSelectedAccountCore(ctx, request); err != nil {
		t.Fatal(err)
	}
	if !core.Startup.PlayableRequested {
		t.Fatal("direct skip required an ended event")
	}
}

func TestDestinationStartupRejectsObsoleteLease(t *testing.T) {
	ctx := context.Background()
	registry := NewRegistry()
	main := newPeerPublicationSession(t, registry, nil, "startup-lease")
	s := &Session{id: "startup-world", role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
	registry.register(s)
	if err := s.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	account, character, err := main.server.selectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	token := s.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{AccountKey: accountKey, CharacterKey: characterKey, ConnectionIdentity: 33}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := s.observeResourceJoin(ctx, req.Marshal()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.admitSelectedAccountCore(ctx, req, venusIshtarActivity); err != nil {
		t.Fatal(err)
	}
	if _, err := s.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	main.resourcePublishMu.Lock()
	main.mu.Lock()
	_, _ = main.resourceActivity.selectActivity(moonDarkBeyondActivity)
	main.mu.Unlock()
	main.resourcePublishMu.Unlock()
	request := startupPlayerRequest(t, req, 10, 1, true, true)
	if _, err := s.destinationCoreSensorFeedback(request); err == nil {
		t.Fatal("obsolete generation accepted readiness")
	}
	if s.selectedCore.Startup.Lifetime.Phase != ActivityLifetimeInitial {
		t.Fatal("obsolete observation mutated retained world")
	}
}

func TestCinematicIncidentRejectsMalformedBodies(t *testing.T) {
	req := cinematicRequest(t, SelectedAccountRequest{}, IncidentCinematicEnded, 123, 456, StorySensorKey{0x7029bd3d, 6, 0})
	in, err := DecodeStoryIncident(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := DecodeCinematicIncident(in)
	if err != nil || !parsed.ownedBy(456) || parsed.ownedBy(457) {
		t.Fatal("incorrect incident ownership", err)
	}
	for n := 0; n < len(in.Payload); n++ {
		bad := in
		bad.Payload = in.Payload[:n]
		if _, err := DecodeCinematicIncident(bad); err == nil {
			t.Fatalf("accepted truncation%d", n)
		}
	}
	bad := in
	bad.Payload = append(append([]byte(nil), in.Payload...), 0)
	if _, err := DecodeCinematicIncident(bad); err == nil {
		t.Fatal("accepted trailing bytes")
	}
	bad = in
	bad.Payload = append([]byte(nil), in.Payload...)
	bad.Payload[len(bad.Payload)-1] |= 1
	if _, err := DecodeCinematicIncident(bad); err == nil {
		t.Fatal("accepted nonzero padding")
	}
}
