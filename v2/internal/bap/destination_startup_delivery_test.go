package bap

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func attachStartupPublisherForTest(s *Session) {
	a := &activityInstance{kind: s.selectedCore.Catalog}
	a.sockets[0] = s
	s.activity, s.restorationSocket = a, 1
}

func startupDeliveryWriter(t *testing.T, s *Session) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	s.conn = &storyPartialWriteConn{}
	s.crypto, s.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	s.outbound = make(chan outboundBatch, 8)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-s.outbound:
				err := s.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("startup writer did not stop")
		}
	})
}

func waitStartupDelivery(t *testing.T, ctx context.Context, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		t.Fatal("startup delivery did not finish", ctx.Err())
		return ctx.Err()
	}
}

func TestDestinationStartupOwnsLaunchPublicationLifetime(t *testing.T) {
	useDestinationStartupProfileForTest(t, venusIshtarActivity)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "startup-delivery")
	main.outbound = make(chan outboundBatch, 8)
	selectDestination := func(selection DirectorSelection, revision uint32) {
		t.Helper()
		request := wire.NewEncoder()
		request.Varint(1, 2)
		request.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
		request.Varint(3, 0x1234)
		request.Bytes(11, selection.Marshal())
		if err := main.handleDirector(ctx, Plaintext{ID: MsgDirectorActivityReq, Context: revision, Payload: request.BytesValue()}); err != nil {
			t.Fatal(err)
		}
	}
	selectDestination(venusIshtarActivity, 10)
	launch := main.missionInstance()
	if launch == nil || launch.kind != "ishtar-collective" || launch.game != nil {
		t.Fatal("destination selection did not create its scriptless publication owner")
	}
	if err := launch.ready(ctx); err == nil {
		t.Fatal("scriptless launch entered gameplay script dispatch")
	}
	primary, req := admitGeneratedMissionForTest(t, main, "startup-primary", venusIshtarActivity)
	startupDeliveryWriter(t, primary)
	if handled, err := primary.handleSelectedAccountCore(ctx, req); !handled || err != nil {
		t.Fatal("primary admission", err)
	}
	if primary.missionInstance() != launch || launch.sockets[0] != primary {
		t.Fatal("admission did not bind selected launch")
	}
	if _, err := primary.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	for index, started := range []bool{false, true} {
		feedback := startupPlayerRequest(t, req, primary.selectedCore.Definition.InitialInsertion>>3, uint32(index+1), true, started)
		if handled, err := primary.handleSelectedAccountCore(ctx, feedback); !handled || err != nil {
			t.Fatal("startup feedback", err)
		}
	}
	core := primary.selectedCore
	clock, world := core.publicationGameplayClock()
	if !clock.started || clock.worldID != world || clock.ticks != 1 || core.MissionPublishing || len(launch.storyPending) != 0 {
		t.Fatal("successful Playing publication lost its clock/receipt", clock)
	}
	primary.closed.Store(true)
	replacement, replacementReq := admitGeneratedMissionForTest(t, main, "startup-replacement", venusIshtarActivity)
	startupDeliveryWriter(t, replacement)
	if handled, err := replacement.handleSelectedAccountCore(ctx, replacementReq); !handled || err != nil {
		t.Fatal("replacement admission", err)
	}
	retained, _ := replacement.selectedCore.publicationGameplayClock()
	if retained != clock || !replacement.selectedCore.ResumedMission || replacement.selectedCore.Startup.Lifetime.Phase != ActivityLifetimePlaying {
		t.Fatal("replacement restarted destination startup/world clock", retained)
	}
	selectDestination(towerActivity, 11)
	if !launch.retired || main.missionInstance() != nil {
		t.Fatal("new selection retained retired destination publisher")
	}
	if err := replacement.publishDestinationStartup(ctx); err == nil {
		t.Fatal("retired launch published startup")
	}
}

func TestDestinationStartupFailedWriteRebasesFullRosterAfterReplacement(t *testing.T) {
	useDestinationStartupProfileForTest(t, venusIshtarActivity)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "startup-retry")
	if err := main.selectStoryInstance(ctx, true, 1, "ishtar-collective"); err != nil {
		t.Fatal(err)
	}
	a := main.missionInstance()
	old, req := admitGeneratedMissionForTest(t, main, "startup-old", venusIshtarActivity)
	if err := old.attachGeneratedMission("ishtar-collective"); err != nil {
		t.Fatal(err)
	}
	if _, err := old.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	old.outbound = make(chan outboundBatch, 1)
	old.conn = &storyPartialWriteConn{fail: true}
	old.cryptoReady, old.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	done := make(chan error, 1)
	request := startupPlayerRequest(t, req, old.selectedCore.Definition.InitialInsertion>>3, 1, true, true)
	go func() { _, err := old.handleSelectedAccountCore(ctx, request); done <- err }()
	failed := nextStoryBatch(t, ctx, old)
	if err := finishStoryBatch(old, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("startup did not fail at actual writer", err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	oldPlan := a.storyPending["destination-startup"]
	if oldPlan == nil {
		t.Fatal("failed startup lost its frozen plan")
	}
	oldOrigin := oldPlan.batches[0].receipt.clock.origin
	if clock, _ := old.selectedCore.publicationGameplayClock(); clock.started {
		t.Fatal("failed startup committed gameplay origin")
	}
	old.closed.Store(true)
	replacement, replacementReq := admitGeneratedMissionForTest(t, main, "startup-new", venusIshtarActivity)
	if _, err := replacement.publishSelectedAccountCore(replacementReq); err != nil {
		t.Fatal(err)
	}
	replacement.outbound = make(chan outboundBatch, 1)
	conn := &storyPartialWriteConn{fail: true}
	replacement.conn = conn
	replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	go func() { done <- replacement.publishDestinationStartup(ctx) }()
	reset := nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, reset); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if clock, _ := replacement.selectedCore.publicationGameplayClock(); clock.started {
		t.Fatal("failed recovery snapshot started gameplay clock")
	}
	conn.fail = false
	go func() { done <- replacement.publishDestinationStartup(ctx) }()
	reset = nextStoryBatch(t, ctx, replacement)
	if err := finishStoryBatch(replacement, reset); err != nil {
		t.Fatal(err)
	}
	pending := nextStoryBatch(t, ctx, replacement)
	rows := feedbackBatchRows(t, pending)
	first, _, sequence, _ := admissionStreamForTest(t, rows[0].Body)
	players := 0
	for _, record := range first.Records {
		if record.Key.Variant == 12 {
			player, err := parsePlayerSensorRecord(record.initialSensorRecord)
			if err != nil || player.Authority == nil || player.Authority.Unknown44 != 1 {
				t.Fatal("rebased startup lost player transition", err)
			}
			players++
		}
	}
	if players != 16 || sequence == oldOrigin {
		t.Fatal("replacement did not rebase configured full roster/start origin", players, sequence, oldOrigin)
	}
	if err := finishStoryBatch(replacement, pending); err != nil {
		t.Fatal(err)
	}
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	clock, _ := replacement.selectedCore.publicationGameplayClock()
	if !clock.started || clock.origin != sequence || clock.ticks != 1 || len(a.storyPending) != 0 {
		t.Fatal("replacement startup did not commit rebased world clock", clock)
	}
}

type startupBlockedConn struct {
	net.Conn
	entered chan struct{}
	release chan struct{}
	first   sync.Once
}

func (c *startupBlockedConn) Write(body []byte) (int, error) {
	c.first.Do(func() { close(c.entered); <-c.release })
	return len(body), nil
}

func TestDestinationCinematicRetirementWaitsForStartupWrite(t *testing.T) {
	for _, selection := range []DirectorSelection{moonDarkBeyondActivity, marsExclusionZoneActivity} {
		t.Run(destinationCatalog(selection), func(t *testing.T) {
			written := make(chan outboundBatch, 16)
			token := [8]byte{7: 9}
			join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 42, ConnectionIdentity: 33}}
			s, req, ctx := startupSessionWithJoin(t, selection, token, join, func(batch outboundBatch) { written <- batch })
			a := &activityInstance{kind: destinationCatalog(selection)}
			a.sockets[0] = s
			s.activity, s.restorationSocket = a, 1
			core := s.selectedCore
			startupLoad(t, s, req, ctx, 3, core.Load.Goal)
			startupLoad(t, s, req, ctx, 0, core.Load.Goal)
			for len(written) != 0 {
				<-written
			}
			conn := &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
			s.conn = conn
			var release sync.Once
			t.Cleanup(func() { release.Do(func() { close(conn.release) }) })
			done := make(chan error, 1)
			request := startupPlayerRequest(t, req, core.Definition.InitialInsertion>>3, 1, true, true)
			go func() { _, err := s.handleSelectedAccountCore(ctx, request); done <- err }()
			select {
			case <-conn.entered:
			case err := <-done:
				t.Fatal("startup did not reach writer", err)
			case <-time.After(5 * time.Second):
				t.Fatal("startup writer timeout")
			}
			retired := cinematicRequest(t, req, IncidentCinematicRetired, 11, join.Identity.CharacterKey, *core.Startup.CinematicKey)
			if handled, err := s.handleSelectedAccountCore(ctx, retired); !handled || err != nil {
				t.Fatal("retirement while startup pending", err)
			}
			if len(written) != 0 || core.DeferredMissionSnapshot == nil || !core.DeferredMissionSnapshot.destinationLoad {
				t.Fatal("one-shot retirement escaped pending write or lost load demand")
			}
			release.Do(func() { close(conn.release) })
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("startup/retirement delivery did not finish")
			}
			var sawRetired, sawGlobals, sawMembership bool
			for len(written) != 0 {
				for _, row := range feedbackBatchRows(t, <-written) {
					switch row.RowKind {
					case SASensorAuthUpdate:
						stream, err := parseSensorInitializationRecords(row.Body)
						if err != nil {
							t.Fatal(err)
						}
						for _, record := range stream.Records {
							if record.Key == *core.Startup.CinematicKey {
								reader := newBubbleReader(record.Data)
								reader.u(2)  // authority reset/presence
								reader.u(32) // native cinematic sample
								sawRetired = sawRetired || CinematicRevision(reader.u(32)) == cinematicClearRevision
							}
						}
					case SAGlobalActivityState:
						sawGlobals = true
					case SAReplicateMembership:
						sawMembership = true
					}
				}
			}
			if !sawRetired || !sawGlobals || !sawMembership || core.MissionPublishing || core.DeferredMissionSnapshot != nil {
				t.Fatal("retirement did not deliver decoded controller/load obligations")
			}
			startupLoad(t, s, req, ctx, 3, core.Startup.Playable)
			startupLoad(t, s, req, ctx, 0, core.Startup.Playable)
			if clock, _ := core.publicationGameplayClock(); !clock.started || core.Startup.Lifetime.Phase != ActivityLifetimePlaying {
				t.Fatal("owned playable load did not start publication clock", clock)
			}
		})
	}
}

func TestDestinationRetirementFailedWriteRetainsPlayableIntent(t *testing.T) {
	for _, selection := range []DirectorSelection{moonDarkBeyondActivity, marsExclusionZoneActivity} {
		t.Run(destinationCatalog(selection), func(t *testing.T) {
			s, req, ctx := startupSession(t, selection, 42)
			attachStartupPublisherForTest(s)
			core := s.selectedCore
			startupLoad(t, s, req, ctx, 3, core.Load.Goal)
			startupLoad(t, s, req, ctx, 0, core.Load.Goal)
			if _, err := s.handleSelectedAccountCore(ctx, startupPlayerRequest(t, req, core.Definition.InitialInsertion>>3, 1, true, true)); err != nil {
				t.Fatal(err)
			}
			key := *core.Startup.CinematicKey
			beforeLoad, beforeGlobals := core.Load, core.Globals
			beforeRevision := core.Membership.Revision
			conn := &storyPartialWriteConn{fail: true}
			s.conn = conn
			retired := cinematicRequest(t, req, IncidentCinematicRetired, 11, 42, key)
			if _, err := s.handleSelectedAccountCore(ctx, retired); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("retirement did not reach failing writer", err)
			}
			if core.Startup.PlayableRequested || core.Load != beforeLoad || !reflect.DeepEqual(core.Globals, beforeGlobals) || core.MissionAuthority[key].(CinematicSensorState).Revision != cinematicStartRevision {
				t.Fatal("failed retirement committed cinematic or playable load")
			}
			plan := s.activity.storyPending["destination-state"]
			if plan == nil || plan.owners[1].snapshot == nil {
				t.Fatal("direct one-shot retirement lost its frozen publication")
			}
			batch := plan.owners[1].snapshot
			rows := batch.rows
			if len(rows) != 3 || rows[0].RowKind != SASensorAuthUpdate || rows[1].RowKind != SAGlobalActivityState || rows[2].RowKind != SAReplicateMembership {
				t.Fatal("retirement lost compound movie/load order")
			}
			stream, err := parseSensorInitializationRecords(rows[0].Body)
			if err != nil || len(stream.Records) != 1 || stream.Records[0].Key != key {
				t.Fatal("retirement echoed unrelated scene or lifetime state", err)
			}
			if changed, err := s.destinationCoreIncident(retired); err != nil || changed {
				t.Fatal("duplicate incident consumed or replaced pending retirement", err)
			}
			conn.fail = false
			// Ordinary traffic's existing drain resumes the one-shot operation.
			if err := s.resumePendingMissionPublications(ctx); err != nil {
				t.Fatal(err)
			}
			if !batch.receipt.written.Load() || !core.Startup.PlayableRequested || core.Load.GoalPhase != 2 || core.Load.Goal != core.Startup.Playable || core.Globals.ReferenceIndex != core.Startup.Playable.Index || core.Membership.Revision != beforeRevision+1 || core.MissionAuthority[key].(CinematicSensorState).Revision != cinematicClearRevision || core.MissionPublishing {
				t.Fatal("retirement retry did not commit its single playable transition")
			}
			if err := s.resumePendingMissionPublications(ctx); err != nil || core.Membership.Revision != beforeRevision+1 {
				t.Fatal("ordinary drain repeated the committed load", err)
			}
		})
	}
}

func TestDestinationLaterRetirementSurvivesCanceledEndedWait(t *testing.T) {
	s, req, ctx := startupSession(t, moonDarkBeyondActivity, 42)
	attachStartupPublisherForTest(s)
	core := s.selectedCore
	startupLoad(t, s, req, ctx, 3, core.Load.Goal)
	startupLoad(t, s, req, ctx, 0, core.Load.Goal)
	if _, err := s.handleSelectedAccountCore(ctx, startupPlayerRequest(t, req, core.Definition.InitialInsertion>>3, 1, true, true)); err != nil {
		t.Fatal(err)
	}
	key := *core.Startup.CinematicKey
	conn := &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
	s.conn = conn
	var release sync.Once
	t.Cleanup(func() { release.Do(func() { close(conn.release) }) })
	operation, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := s.handleSelectedAccountCore(operation, cinematicRequest(t, req, IncidentCinematicEnded, 10, 42, key))
		done <- err
	}()
	select {
	case <-conn.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("Ended did not reach writer")
	}
	if _, err := s.handleSelectedAccountCore(ctx, cinematicRequest(t, req, IncidentCinematicRetired, 11, 42, key)); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := waitStartupDelivery(t, ctx, done); !errors.Is(err, context.Canceled) {
		t.Fatal("wait did not cancel", err)
	}
	if core.Startup.PlayableRequested || core.MissionAuthority[key].(CinematicSensorState).Revision != cinematicStartRevision {
		t.Fatal("blocked write committed newer retirement")
	}
	release.Do(func() { close(conn.release) })
	if err := s.resumePendingMissionPublications(ctx); err != nil {
		t.Fatal(err)
	}
	if !core.Startup.PlayableRequested || core.MissionAuthority[key].(CinematicSensorState).Revision != cinematicClearRevision || len(core.Startup.observed) != 0 || len(s.activity.storyPending) != 0 {
		t.Fatal("late Ended receipt erased newer retirement intent")
	}
}

func TestDestinationRetirementReceiptPreservesLaterMembership(t *testing.T) {
	s, req, ctx := startupSession(t, marsExclusionZoneActivity, 42)
	attachStartupPublisherForTest(s)
	core := s.selectedCore
	startupLoad(t, s, req, ctx, 3, core.Load.Goal)
	startupLoad(t, s, req, ctx, 0, core.Load.Goal)
	if _, err := s.handleSelectedAccountCore(ctx, startupPlayerRequest(t, req, core.Definition.InitialInsertion>>3, 1, true, true)); err != nil {
		t.Fatal(err)
	}
	conn := &startupBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
	s.conn = conn
	var release sync.Once
	t.Cleanup(func() { release.Do(func() { close(conn.release) }) })
	done := make(chan error, 1)
	go func() {
		_, err := s.handleSelectedAccountCore(ctx, cinematicRequest(t, req, IncidentCinematicRetired, 11, 42, *core.Startup.CinematicKey))
		done <- err
	}()
	select {
	case <-conn.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("retirement writer not reached")
	}
	frozenRevision := core.Membership.Revision
	var ack [4]byte
	binary.BigEndian.PutUint32(ack[:], frozenRevision)
	if _, err := s.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(req.ServiceToken, SAMembershipAcknowledgement, ack[:], 0)); err != nil {
		t.Fatal(err)
	}
	current := worldReference{bubbleReference: bubbleReference{Ordinal: 90, Index: core.Definition.InitialInsertion, Hash: core.Definition.InitialSpawnHash}}
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{WorldPresent: true, Current: &current})
	if _, err := s.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)); err != nil {
		t.Fatal(err)
	}
	newRevision := core.Membership.Revision
	if newRevision <= frozenRevision || core.MembershipAcknowledged != frozenRevision {
		t.Fatal("new membership or early acknowledgment was discarded")
	}
	release.Do(func() { close(conn.release) })
	if err := waitStartupDelivery(t, ctx, done); err != nil {
		t.Fatal(err)
	}
	group, _ := core.localMembershipGroup()
	if core.Membership.Revision < newRevision || core.Membership.Slots[group].Authority.Current.Ordinal != current.Ordinal || core.MembershipAcknowledged != frozenRevision || !core.Startup.PlayableRequested || core.Load.Goal != core.Startup.Playable || core.Load.GoalPhase != 2 {
		t.Fatal("retirement receipt replaced newer Current or acknowledgment")
	}
}

func TestDestinationRetirementReplacementRecoversPendingLoad(t *testing.T) {
	useDestinationStartupProfileForTest(t, moonDarkBeyondActivity)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "destination-retirement-replacement")
	_, _ = main.resourceActivity.selectActivity(moonDarkBeyondActivity)
	a := &activityInstance{kind: "dark-beyond", id: "destination-retirement-replacement"}
	main.activity = a
	old, req := admitGeneratedMissionForTest(t, main, "old", moonDarkBeyondActivity)
	if err := old.attachGeneratedMission("dark-beyond"); err != nil {
		t.Fatal(err)
	}
	if _, err := old.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	startupDeliveryWriter(t, old)
	core := old.selectedCore
	startupLoad(t, old, req, ctx, 3, core.Load.Goal)
	startupLoad(t, old, req, ctx, 0, core.Load.Goal)
	if _, err := old.handleSelectedAccountCore(ctx, startupPlayerRequest(t, req, core.Definition.InitialInsertion>>3, 1, true, true)); err != nil {
		t.Fatal(err)
	}
	key := *core.Startup.CinematicKey
	old.conn.(*storyPartialWriteConn).fail = true
	retired := cinematicRequest(t, req, IncidentCinematicRetired, 11, core.Join.Identity.CharacterKey, key)
	if _, err := old.handleSelectedAccountCore(ctx, retired); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	old.closed.Store(true)
	replacement, nextReq := admitGeneratedMissionForTest(t, main, "new", moonDarkBeyondActivity)
	core = replacement.selectedCore
	if core.Startup.PlayableRequested || core.Startup.LastIncident != nil || core.MissionAuthority[key].(CinematicSensorState).Revision != cinematicStartRevision || len(core.Startup.observed) != 1 {
		t.Fatal("replacement lost pending retirement or inherited old manager serial")
	}
	if _, err := replacement.publishSelectedAccountCore(nextReq); err != nil {
		t.Fatal(err)
	}
	startupDeliveryWriter(t, replacement)
	if err := replacement.resumePendingMissionPublications(ctx); err != nil {
		t.Fatal(err)
	}
	if !core.Startup.PlayableRequested || core.Load.Goal != core.Startup.Playable || core.Load.GoalPhase != 2 || core.MissionAuthority[key].(CinematicSensorState).Revision != cinematicClearRevision || len(core.Startup.observed) != 0 || core.MissionPublishing || len(a.storyPending) != 0 {
		t.Fatal("replacement did not restore baseline then deliver one-shot playable load")
	}
}

func (c *startupBlockedConn) SetWriteDeadline(time.Time) error { return nil }
