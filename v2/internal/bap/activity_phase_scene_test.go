package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestPhaseSceneWaitsForWholeWriteAndRetainsOccurrence(t *testing.T) {
	for _, name := range []string{"same_admission", "replacement", "replacement_changed_current"} {
		replace, changedCurrent := name != "same_admission", name == "replacement_changed_current"
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, "phase-scene")
				_, _ = main.resourceActivity.selectActivity(guardianActivity)
				a := &activityInstance{kind: "guardian-intro", id: "phase-scene"}
				main.activity = a
				s, join := admitGeneratedMissionForTest(t, main, "phase-scene-primary", guardianActivity)
				if err := s.attachGeneratedMission(a.kind); err != nil {
					t.Fatal(err)
				}
				s.conn = &storyPartialWriteConn{}
				s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
				initial, err := s.publishSelectedAccountCore(join)
				if err != nil {
					t.Fatal(err)
				}
				if err := s.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
					t.Fatal(err)
				}
				s.outbound = make(chan outboundBatch, 8)
				core := s.selectedCore
				defer func() { s.mu.Lock(); core.Publication.stopScheduling(); s.mu.Unlock() }()
				index := core.Definition.InitialInsertion
				expectedEntry := uint64(1)
				var body SchemaBitWriter
				body.WriteBit(true)
				writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: index, Ordinal: index, Hash: core.Globals.ReferenceHash}}})
				request := NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
				done := make(chan error, 1)
				go func() { _, err := s.handleSelectedAccountCore(ctx, request); done <- err }()
				first := nextStoryBatch(t, ctx, s)
				rows := feedbackBatchRows(t, first)
				phaseIndex, sceneIndex := -1, -1
				for i, row := range rows {
					if row.RowKind == SAIncident {
						incident, err := DecodeStoryIncident(row.Body)
						if err != nil || len(incident.Events) != 1 || incident.Events[0] != incidentActivityPhase {
							t.Fatal("unexpected scene companion", err)
						}
						phase, err := DecodeActivityPhaseIncident(incident.Payload)
						life := core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}].(ActivityLifetimeState)
						if err != nil || !phase.Unknown28 || phase.PhaseHash != life.PhaseHash || phase.ActivityIndex != core.Definition.ActivityIndex || phase.Header.Subject.Key != core.MissionSeed {
							t.Fatal("phase notification lost its owned lifetime", phase, err)
						}
						phaseIndex = i
					}
					if row.RowKind == SASensorAuthUpdate {
						sceneIndex = i
					}
				}
				if phaseIndex < 0 || sceneIndex <= phaseIndex {
					t.Fatal("phase notice must precede the scene authority", phaseIndex, sceneIndex)
				}
				if core.ClientSceneInitialized || core.PhaseScenes.published != 0 {
					t.Fatal("preparation committed scene initialization")
				}
				s.conn = &storyPartialWriteConn{fail: true}
				if err := finishStoryBatch(s, first); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				select {
				case err := <-done:
					if !errors.Is(err, io.ErrClosedPipe) {
						t.Fatal(err)
					}
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				if replace {
					s.closed.Store(true)
					replacement, nextJoin := admitGeneratedMissionForTest(t, main, "phase-scene-replacement", guardianActivity, 5678)
					s, join, core = replacement, nextJoin, replacement.selectedCore
					s.conn = &storyPartialWriteConn{}
					s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
					s.outbound = make(chan outboundBatch, 8)
					baseline, err := s.publishSelectedAccountCore(join)
					if err != nil {
						t.Fatal(err)
					}
					if changedCurrent {
						index, expectedEntry = 24, 2
						current := phaseSceneReferenceForTest(t, core.Catalog, index)
						var fresh SchemaBitWriter
						fresh.WriteBit(true)
						writeWorldDelta(&fresh, worldAuthority{Current: &worldReference{bubbleReference: current}})
						request = NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, fresh.Bytes(), 0)
						if _, err := s.handleSelectedAccountCore(ctx, request); err != nil {
							t.Fatal(err)
						}
						if len(s.outbound) != 0 || core.DeferredMissionSnapshot == nil || core.DeferredMissionSnapshot.scene != index {
							t.Fatal("fresh Current was lost behind replacement baseline")
						}
					}
					if err := s.writeMessages(selectedAccountResponseBatch(baseline)); err != nil {
						t.Fatal(err)
					}
					if !changedCurrent {
						if err := s.resumePendingMissionPublications(ctx); err != nil {
							t.Fatal(err)
						}
					}
					if len(s.outbound) != 0 || core.ClientSceneInitialized {
						t.Fatal("replacement initialized before its fresh Current")
					}
					request.ServiceToken = join.ServiceToken
				}
				// The same Current does not create another phase occurrence while its
				// original whole-write attempt remains due.
				if _, err := s.handleSelectedAccountCore(ctx, request); err != nil {
					t.Fatal(err)
				}
				if core.PhaseScenes.occurrence != expectedEntry || core.ClientSceneInitialized {
					t.Fatal("duplicate request advanced an undelivered occurrence")
				}
				s.conn = &storyPartialWriteConn{}
				go func() { done <- s.resumePendingMissionPublications(ctx) }()
				retry := nextStoryBatch(t, ctx, s)
				retried := feedbackBatchRows(t, retry)
				if len(retried) != len(rows) {
					t.Fatal("retry changed scene burst length")
				}
				for i := range rows {
					if !replace && (rows[i].Context != retried[i].Context || !bytes.Equal(rows[i].Marshal(), retried[i].Marshal())) {
						t.Fatal("retry changed frozen scene publication", i)
					}
					if !changedCurrent && rows[i].RowKind == SAIncident && !bytes.Equal(rows[i].Body, retried[i].Body) {
						t.Fatal("replacement changed the frozen phase occurrence")
					}
				}
				if err := finishStoryBatch(s, retry); err != nil {
					t.Fatal(err)
				}
				select {
				case err := <-done:
					if err != nil {
						t.Fatal(err)
					}
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				if !core.ClientSceneInitialized || core.PhaseScenes.published != expectedEntry || core.MissionPublishing || len(s.outbound) != 0 {
					t.Fatal("receipt failed to retire exactly one scene occurrence")
				}
				driveCurrent := func(current bubbleReference) []SelectedAccountResponse {
					t.Helper()
					var body SchemaBitWriter
					body.WriteBit(true)
					writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: current}})
					input := NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
					return drivePhaseSceneInput(t, ctx, s, input)
				}
				for _, row := range driveCurrent(bubbleReference{Index: index, Ordinal: index + 1, Hash: core.Globals.ReferenceHash}) {
					if row.RowKind == SAIncident {
						t.Fatal("ordinal-only update manufactured a phase occurrence")
					}
				}
				driveCurrent(bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash})
				if core.ClientSceneInitialized {
					t.Fatal("departure retained the old client initialization")
				}
				reentry := driveCurrent(bubbleReference{Index: index, Ordinal: index, Hash: core.Globals.ReferenceHash})
				count := 0
				for _, row := range reentry {
					if row.RowKind != SAIncident {
						continue
					}
					incident, err := DecodeStoryIncident(row.Body)
					if err != nil {
						t.Fatal(err)
					}
					phase, err := DecodeActivityPhaseIncident(incident.Payload)
					if err != nil || !phase.Unknown28 {
						t.Fatal("re-entry lost its typed phase notification", err)
					}
					count++
				}
				if count != 1 || !core.ClientSceneInitialized {
					t.Fatal("real re-entry did not publish exactly one phase occurrence", count)
				}
				slot, valid := sensorSlotForBubble(index)
				if !valid {
					t.Fatal("fixture has no source slot")
				}
				drivePhaseSceneInput(t, ctx, s, NewSelectedAccountRequest(join.ServiceToken, 0x20, authorityTestBody(byte(slot), 1, false), 0))
				driveCurrent(bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash})
				nextIndex := int32(24)
				if index == nextIndex {
					nextIndex = 112
				}
				waiting := driveCurrent(phaseSceneReferenceForTest(t, core.Catalog, nextIndex))
				if len(waiting) != 0 || core.ClientSceneInitialized || !core.MissionPublishing {
					t.Fatal("scene crossed the pending source purge")
				}
				unrelated := drivePhaseSceneInput(t, ctx, s, NewSelectedAccountRequest(join.ServiceToken, 0x1a, authorityTestPurge(2), 0))
				for _, row := range unrelated {
					if row.RowKind == SAIncident || row.RowKind == SASensorAuthUpdate {
						t.Fatal("unrelated purge released scene demand")
					}
				}
				released := drivePhaseSceneInput(t, ctx, s, NewSelectedAccountRequest(join.ServiceToken, 0x1a, authorityTestPurge(1), 0))
				count = 0
				for _, row := range released {
					if row.RowKind == SAIncident {
						count++
					}
				}
				if count != 1 || !core.ClientSceneInitialized || core.MissionPublishing {
					t.Fatal("matching purge did not resume the retained phase occurrence", count)
				}
			})
		})
	}
}

func phaseSceneReferenceForTest(t *testing.T, catalog string, index int32) bubbleReference {
	t.Helper()
	scene, err := destinationPackageScene(catalog, index)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := strconv.ParseUint(scene.StateHash, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return bubbleReference{Index: index, Ordinal: index, Hash: uint32(hash)}
}

// Exercise the core input and the same ordinary coordinator used by the outer
// handler, with actual writer completion for every generated batch.
func drivePhaseSceneInput(t *testing.T, ctx context.Context, s *Session, input SelectedAccountRequest) []SelectedAccountResponse {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := s.handleSelectedAccountCore(ctx, input)
		if err == nil {
			err = s.resumePendingMissionPublications(ctx)
		}
		done <- err
	}()
	var sent []SelectedAccountResponse
	for {
		select {
		case batch := <-s.outbound:
			sent = append(sent, feedbackBatchRows(t, batch)...)
			if err := finishStoryBatch(s, batch); err != nil {
				t.Fatal(err)
			}
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return sent
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

// Scripted missions load their initial public scene before manager Ready has
// selected an authored phase. H's Dark admission failed at this real boundary:
// Current 56 followed a published null-phase lifetime, before any Ready input.
func TestScriptedInitialSceneDoesNotRequireSelectedPhase(t *testing.T) {
	for _, selection := range []DirectorSelection{darkWithinActivity, restorationActivity, warmindActivity, crotasEndActivity, crotasEndHardActivity} {
		kind := generatedStoryKind(selection)
		t.Run(kind, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, kind+"-initial-scene")
				_, _ = main.resourceActivity.selectActivity(selection)
				a := &activityInstance{kind: kind, id: kind + "-initial-scene"}
				main.activity = a
				s, join := admitGeneratedMissionForTest(t, main, "primary", selection)
				if err := s.attachGeneratedMission(kind); err != nil {
					t.Fatal(err)
				}
				s.conn = &storyPartialWriteConn{}
				s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
				initial, err := s.publishSelectedAccountCore(join)
				if err != nil {
					t.Fatal(err)
				}
				if err := s.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
					t.Fatal(err)
				}
				s.outbound = make(chan outboundBatch, 8)
				core := s.selectedCore
				defer func() { s.mu.Lock(); core.Publication.stopScheduling(); s.mu.Unlock() }()
				if _, exists := core.MissionAuthority[core.lifetimeSensorKey()]; exists {
					t.Fatal("fixture already selected a mission lifetime")
				}
				var body SchemaBitWriter
				body.WriteBit(true)
				writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: phaseSceneReferenceForTest(t, core.Catalog, core.Definition.InitialInsertion)}})
				input := NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
				done := make(chan error, 1)
				go func() { _, err := s.handleSelectedAccountCore(ctx, input); done <- err }()
				var first outboundBatch
				select {
				case first = <-s.outbound:
				case err := <-done:
					t.Fatal("initial Current rejected before scene publication", err)
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				rows := feedbackBatchRows(t, first)
				sensors := 0
				for _, row := range rows {
					if row.RowKind == SAIncident {
						t.Fatal("initial scene invented an unselected phase notice")
					}
					if row.RowKind == SASensorAuthUpdate {
						sensors++
						stream, _, _, _ := admissionStreamForTest(t, row.Body)
						found := false
						for _, record := range stream.Records {
							if record.Key != (core.lifetimeSensorKey()) {
								continue
							}
							life, err := readActivityLifetimeRecord(record.initialSensorRecord)
							if err != nil || life.Phase != ActivityLifetimeInitial || life.PhaseIndex != -1 || life.PhaseHash != EmptyDefinitionHash {
								t.Fatal("scene changed the unselected initial lifetime", life, err)
							}
							found = true
						}
						if !found {
							t.Fatal("scene omitted common lifetime initialization")
						}
					}
				}
				if sensors == 0 || core.ClientSceneInitialized {
					t.Fatal("scene preparation missing or committed before receipt")
				}
				s.conn = &storyPartialWriteConn{fail: true}
				if err := finishStoryBatch(s, first); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				if core.ClientSceneInitialized || core.PhaseScenes.published != 0 {
					t.Fatal("failed scene write committed its occurrence")
				}
				s.conn = &storyPartialWriteConn{}
				retry := drivePhaseSceneInput(t, ctx, s, input)
				if len(retry) != len(rows) {
					t.Fatal("scene retry lost frozen rows")
				}
				for i := range rows {
					if rows[i].Context != retry[i].Context || !bytes.Equal(rows[i].Marshal(), retry[i].Marshal()) {
						t.Fatal("scene retry changed its frozen publication", i)
					}
				}
				if !core.ClientSceneInitialized || core.PhaseScenes.published != core.PhaseScenes.occurrence {
					t.Fatal("successful scene receipt did not consume occurrence")
				}
				for _, row := range drivePhaseSceneInput(t, ctx, s, input) {
					if row.RowKind == SAIncident || row.RowKind == SASensorAuthUpdate {
						t.Fatal("duplicate Current reset the already delivered initial scene")
					}
				}
				if core.Story.Ready || core.Story.Started {
					t.Fatal("scene receipt fabricated manager readiness")
				}
				// The existing startup producer selects the phase later. Exercise
				// its real projection/write path, independently of admission.
				go func() {
					a.mu.Lock()
					defer a.mu.Unlock()
					done <- a.project(ctx, game.Command{Type: "activity.player-ready", Objective: kind})
				}()
				projecting := true
				for projecting {
					select {
					case batch := <-s.outbound:
						if err := finishStoryBatch(s, batch); err != nil {
							t.Fatal(err)
						}
					case err := <-done:
						if err != nil {
							t.Fatal(err)
						}
						projecting = false
					case <-ctx.Done():
						t.Fatal(ctx.Err())
					}
				}
				life := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
				// Each mission's next private scene is a distinct authored slice;
				// the lifetime may still name its earlier phase's map bubble.
				nextIndex := int32(64)
				switch selection {
				case restorationActivity:
					nextIndex = 104
				case warmindActivity:
					nextIndex = 72
				case crotasEndActivity, crotasEndHardActivity:
					nextIndex = 0
				}
				var next SchemaBitWriter
				next.WriteBit(true)
				writeWorldDelta(&next, worldAuthority{Current: &worldReference{bubbleReference: phaseSceneReferenceForTest(t, core.Catalog, nextIndex)}})
				later := NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, next.Bytes(), 0)
				notices := 0
				laterRows := drivePhaseSceneInput(t, ctx, s, later)
				for _, row := range laterRows {
					if row.RowKind != SAIncident {
						continue
					}
					event, err := DecodeStoryIncident(row.Body)
					if err != nil {
						t.Fatal(err)
					}
					phase, err := DecodeActivityPhaseIncident(event.Payload)
					if err != nil || phase.PhaseHash != life.PhaseHash || !phase.Unknown28 {
						t.Fatal("later scene lost selected phase", phase, err)
					}
					notices++
				}
				if notices != 1 {
					t.Fatal("later selected phase scene did not emit once", notices)
				}
				if selection == darkWithinActivity {
					assertDarkPhaseTriggerRows(t, laterRows, true, nil)
					// A later mission command can retire a trigger. Scene refresh
					// and real departure/re-entry must preserve that owned state.
					prior := make(map[StorySensorKey]TriggerInitialState)
					for _, index := range []int{13, 14} {
						key := StorySensorKey{0xff4a0c1a, 29, index}
						state := TriggerInitialState{Enabled: false, ActivationTick: int32(100 + index)}
						if _, _, err := core.applyMissionSensorCommand(key, state, false, core.MissionClock); err != nil {
							t.Fatal(err)
						}
						prior[key] = state
					}
					refresh, err := s.destinationCoreSensorSnapshot(join)
					if err != nil {
						t.Fatal(err)
					}
					assertDarkPhaseTriggerRows(t, refresh, false, prior)
					var departure SchemaBitWriter
					departure.WriteBit(true)
					writeWorldDelta(&departure, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}}})
					drivePhaseSceneInput(t, ctx, s, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, departure.Bytes(), 0))
					assertDarkPhaseTriggerRows(t, drivePhaseSceneInput(t, ctx, s, later), false, prior)
				}

			})
		})
	}
}

func assertDarkPhaseTriggerRows(t *testing.T, rows []SelectedAccountResponse, enabled bool, prior map[StorySensorKey]TriggerInitialState) {
	t.Helper()
	found := map[int]bool{}
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, _, _, _ := admissionStreamForTest(t, row.Body)
		for _, record := range stream.Records {
			key := record.Key
			if key.Key != 0xff4a0c1a || key.Variant != 29 || (key.Index != 13 && key.Index != 14) {
				continue
			}
			r := newBubbleReader(record.Data)
			r.bit() // Envelope reset is independent of retained trigger authority.
			if !r.bit() {
				t.Fatal("authored phase trigger lacks explicit authority", key)
			}
			state := TriggerInitialState{Enabled: r.bit(), ActivationTick: int32(uint32(r.u(32)) ^ 0x80000000)}
			if r.err != nil || r.Position != record.Bits || state.Enabled != enabled {
				t.Fatal("invalid phase trigger authority", key, state, r.err)
			}
			if prior != nil && state != prior[key] {
				t.Fatal("scene reset live phase trigger", key, state, prior[key])
			}
			found[key.Index] = true
		}
	}
	if len(found) != 2 {
		t.Fatal("Lunar publication omitted authored phase triggers", found)
	}
}

// A handoff can report Requested before withdrawing Current. The old scene's
// deferred snapshot may then become obsolete, but its membership input remains
// a live client observation and must reach the peer in either packetization.
func TestPhaseSceneWithdrawalRetainsSparseAuthority(t *testing.T) {
	for _, split := range []bool{false, true} {
		name := "combined"
		if split {
			name = "split"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var emitted []SelectedAccountResponse
				token := [8]byte{7: 9}
				join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 42, ConnectionIdentity: 33}}
				s, req, ctx := startupSessionWithJoin(t, guardianActivity, token, join, func(batch outboundBatch) {
					emitted = append(emitted, feedbackBatchRows(t, batch)...)
				})
				defer s.retireSelectedAccountCore()
				runtime, err := game.Open(ctx, "split-handoff", "owner", "guardian-intro", game.GuardianScript, nil)
				if err != nil {
					t.Fatal(err)
				}
				a := &activityInstance{kind: "guardian-intro", game: runtime}
				a.sockets[0] = s
				s.activity = a
				core, wire := s.selectedCore, &s.towerBubble
				current := phaseSceneReferenceForTest(t, core.Catalog, 104)
				wire.current = &current
				wire.handoff, wire.purgeReceived = true, false
				core.ClientSceneInitialized = true
				core.VisitedScenes[104] = true
				core.PhaseScenes.observeCurrent(current)
				core.PhaseScenes.published = core.PhaseScenes.occurrence
				goal := WorldLoadReference{Unknown00: 3, Index: 105, Hash: EmptyDefinitionHash}
				core.Load.GoalPhase, core.Load.Goal = 2, goal
				core.Membership.Load = core.Load.Marshal()
				requested := worldAuthority{
					Requested: &worldReference{bubbleReference: bubbleReference{Ordinal: 105, Index: 105, Hash: EmptyDefinitionHash}},
					Flags:     resourcePointer(byte(10)), OtherFlags: resourcePointer(byte(3)),
					SliceTransitionState: (WorldSliceTransitionState{Phase: 1, Reference: goal, StartTick: 100}).Marshal(),
				}
				withdrawn := &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
				send := func(authority worldAuthority) {
					t.Helper()
					var body SchemaBitWriter
					body.WriteBit(true)
					writeWorldDelta(&body, authority)
					if _, err := s.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)); err != nil {
						t.Fatal(err)
					}
				}
				if split {
					send(requested)
					send(worldAuthority{Current: withdrawn})
				} else {
					requested.Current = withdrawn
					send(requested)
				}
				if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				var received towerMembership
				for _, row := range emitted {
					if row.RowKind == SAReplicateMembership {
						delta, ok := decodeTowerMembership(row.Body)
						if !ok {
							t.Fatal("invalid membership")
						}
						mergeTowerMembership(&received, delta)
					}
				}
				got := received.Slots[0].Authority
				if got == nil || got.Current == nil || got.Current.Index != -1 || got.Requested == nil || got.Requested.Index != 105 || got.Flags == nil || *got.Flags != 10 || got.OtherFlags == nil || *got.OtherFlags != 3 || !bytes.Equal(got.SliceTransitionState, requested.SliceTransitionState) {
					t.Fatalf("withdrawal lost preceding sparse authority: %+v", got)
				}
			})
		})
	}
}
