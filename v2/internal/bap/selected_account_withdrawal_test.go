package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

func pendingWithdrawalForTest(t *testing.T) (*Session, *selectedAccountCore, context.Context) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 42, ConnectionIdentity: 33}}
	core := &selectedAccountCore{Published: true, Join: join, Membership: initialSelectedAccountMembership(join)}
	s := &Session{selectedCore: core, serviceToken: [8]byte{7: 9}, outbound: make(chan outboundBatch, 8), conn: &storyPartialWriteConn{}}
	s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	b := &s.towerBubble
	b.sensorOwner = 17
	b.current = &bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}
	b.sensorOwners[3] = bubbleSensorOwner{enabled: true, owner: 17, generation: 2}
	b.sensorOwners[4] = bubbleSensorOwner{enabled: true, owner: 17, generation: 1}
	delta := towerMembership{Revision: 3, Groups: core.Membership.Groups}
	delta.Slots[0].Authority = &worldAuthority{Current: &worldReference{bubbleReference: *b.current}}
	core.Publication.stageWithdrawal(delta, nil, 3)
	t.Cleanup(func() { s.mu.Lock(); core.Publication.stopScheduling(); s.mu.Unlock() })
	return s, core, ctx
}

func TestWithdrawalWithoutReleaseUsesOrdinaryCoordinator(t *testing.T) {
	t.Parallel()
	s, core, ctx := pendingWithdrawalForTest(t)
	if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
		t.Fatal(err)
	}
	batch := nextStoryBatch(t, ctx, s)
	rows := feedbackBatchRows(t, batch)
	if len(rows) != 1 || rows[0].RowKind != SAReplicateMembership {
		t.Fatal("ordinary withdrawal waited for or manufactured entity release")
	}
	if err := finishStoryBatch(s, batch); err != nil {
		t.Fatal(err)
	}
	if !s.towerBubble.sensorOwners[3].enabled || core.Publication.prepared != nil {
		t.Fatal("ordinary member publication changed map ownership")
	}
}

func TestCompoundWithdrawalKeepsPendingSourceAndFrozenWrite(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s, core, ctx := pendingWithdrawalForTest(t)
		mask, _ := parseEntityAuthorityMask(authorityTestBody(3, 1, false), false)
		other := mask
		other.SourceMapSlot = 4
		s.mu.Lock()
		if s.prepareCompoundWithdrawalLocked(core, s.serviceToken, other, true) != nil || core.Publication.pending.membership == nil {
			t.Fatal("another source consumed pending membership")
		}
		// A reacquired owner does not reset its already-processed release occurrence.
		s.towerBubble.entityReleases = map[byte]*entityAuthorityRelease{3: {withdrawn: true, entered: true}}
		if s.prepareCompoundWithdrawalLocked(core, s.serviceToken, mask, true) != nil || core.Publication.pending.membership == nil {
			t.Fatal("claim-only preparation lost pending membership")
		}
		s.towerBubble.entityReleases = nil
		prepared := s.prepareCompoundWithdrawalLocked(core, s.serviceToken, mask, true)
		s.mu.Unlock()
		if prepared == nil {
			t.Fatal("no compound")
		}
		if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, prepared); err != nil {
			t.Fatal(err)
		}
		batch := nextStoryBatch(t, ctx, s)
		rows := feedbackBatchRows(t, batch)
		if len(rows) != 3 || rows[0].RowKind != SASensorAuthUpdate || rows[1].RowKind != SAReplicateMembership || rows[2].RowKind != 0x17 {
			t.Fatal("withdrawal order", rows)
		}
		s.conn = &storyPartialWriteConn{fail: true}
		if err := finishStoryBatch(s, batch); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
		if !s.towerBubble.sensorOwners[3].enabled || s.towerBubble.entityReleases[3] != nil {
			t.Fatal("failed write committed release")
		}
		// An urgent later member report cannot dissolve the failed compound.
		newer := cloneMembershipDelta(core.Membership)
		newer.Revision = 4
		core.Publication.stage(newer, nil)
		if core.Publication.prepared != prepared || prepared.entity == nil {
			t.Fatal("urgent report flattened compound")
		}
		s.conn = &storyPartialWriteConn{}
		if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, prepared); err != nil {
			t.Fatal(err)
		}
		retry := nextStoryBatch(t, ctx, s)
		oldReceipt := batch.messages[len(batch.messages)-1].selectedPublication
		currentReceipt := retry.messages[len(retry.messages)-1].selectedPublication
		s.failSelectedAccountPublication(oldReceipt)
		select {
		case <-currentReceipt.finished:
			t.Fatal("old attempt callback closed retry notification")
		default:
		}
		if !prepared.enqueued {
			t.Fatal("old callback cleared current enqueue")
		}
		for i, row := range feedbackBatchRows(t, retry) {
			if !bytes.Equal(row.Marshal(), rows[i].Marshal()) {
				t.Fatal("retry changed frozen payload")
			}
		}
		if err := finishStoryBatch(s, retry); err != nil {
			t.Fatal(err)
		}
		// The successful receipt may already have scheduled the newer urgent
		// member. Inspect that emitted operation rather than racing its queue.
		following := nextStoryBatch(t, ctx, s)
		followingRows := feedbackBatchRows(t, following)
		if len(followingRows) != 1 || followingRows[0].RowKind != SAReplicateMembership {
			t.Fatal("newer member publication missing")
		}
		member, ok := decodeTowerMembership(followingRows[0].Body)
		if !ok || member.Revision != newer.Revision {
			t.Fatal("newer member revision lost")
		}
		if err := finishStoryBatch(s, following); err != nil {
			t.Fatal(err)
		}
		s.mu.Lock()
		retained := !s.towerBubble.sensorOwners[3].enabled && s.towerBubble.entityReleases[3].claimed[0] == 1
		s.mu.Unlock()
		if !retained {
			t.Fatal("successful compound lost release")
		}
	})
}

func TestCompoundWithdrawalSerializesOtherSourceAfterCanceledWait(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s, core, ctx := pendingWithdrawalForTest(t)
		operation, cancel := context.WithCancel(ctx)
		first := make(chan error, 1)
		req := NewSelectedAccountRequest(s.serviceToken, 0x20, authorityTestBody(3, 1, false), 0)
		go func() { _, err := s.handlePrivateBubble(operation, req, req.Body, authorityTestScene); first <- err }()
		batch := nextStoryBatch(t, ctx, s)
		cancel()
		select {
		case err := <-first:
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		later := make(chan error, 1)
		second := NewSelectedAccountRequest(s.serviceToken, 0x20, authorityTestBody(4, 2, false), 0)
		go func() { _, err := s.handlePrivateBubble(ctx, second, second.Body, authorityTestScene); later <- err }()
		synctest.Wait()
		select {
		case <-s.outbound:
			t.Fatal("later source overtook pending compound")
		default:
		}
		if err := finishStoryBatch(s, batch); err != nil {
			t.Fatal(err)
		}
		next := nextStoryBatch(t, ctx, s)
		if err := finishStoryBatch(s, next); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-later:
			if err != nil {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		if s.towerBubble.entityReleases[3].claimed[0] != 1 || s.towerBubble.entityReleases[4].claimed[0] != 2 || s.towerBubble.sensorOwners[3].enabled || s.towerBubble.sensorOwners[4].enabled {
			t.Fatal("later source rewound an earlier receipt")
		}
		if core.Publication.prepared != nil {
			t.Fatal("compound remains pending")
		}
	})
}

func TestWithdrawalReplacementRebuildsAfterOwnedBaseline(t *testing.T) {
	t.Parallel()
	for _, scenario := range []struct {
		name         string
		replaceAgain bool
		leave        bool
	}{
		{name: "ordinary_coordinator"},
		{name: "second_replacement_then_leave", replaceAgain: true, leave: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			testWithdrawalReplacement(t, scenario.replaceAgain, scenario.leave)
		})
	}
}

func testWithdrawalReplacement(t *testing.T, replaceAgain, leave bool) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "withdrawal-replacement")
	_, _ = main.resourceActivity.selectActivity(cityArrivalActivity)
	a := &activityInstance{kind: "city-arrival", id: "withdrawal-replacement"}
	main.activity = a
	old, req := admitGeneratedMissionForTest(t, main, "old", cityArrivalActivity)
	if err := old.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	initial, err := old.publishSelectedAccountCore(req)
	if err != nil {
		t.Fatal(err)
	}
	old.conn = &storyPartialWriteConn{}
	old.cryptoReady, old.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	if err := old.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
		t.Fatal(err)
	}
	core := old.selectedCore
	// Prior scene26 and its processed entity bit are delivered same-world state.
	core.City.Phase = 2
	core.City.Lifetime.Phase = ActivityLifetimePhase(8)
	core.City.Lifetime.PhaseIndex = 2
	core.Globals.ReferenceIndex = 26
	core.Load.Goal = WorldLoadReference{Unknown00: 2, Index: 26, Hash: EmptyDefinitionHash}
	core.Load.GoalPhase = 0
	core.Membership.Load = core.Load.Marshal()
	core.VisitedScenes[26] = true
	core.ClientSceneInitialized = true
	old.towerBubble.current = &bubbleReference{Index: 26, Ordinal: 26, Hash: EmptyDefinitionHash}
	old.towerBubble.sensorOwners[3] = bubbleSensorOwner{enabled: true, owner: old.towerBubble.sensorOwner, generation: 3}
	old.towerBubble.entityReleases = map[byte]*entityAuthorityRelease{3: {entered: true, claimed: [entityMaskBytes]byte{1}}}
	old.outbound = make(chan outboundBatch, 8)
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}}})
	if _, err := old.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	release := NewSelectedAccountRequest(req.ServiceToken, 0x20, authorityTestBody(3, 3, false), 0)
	go func() { _, err := old.handlePrivateBubble(ctx, release, release.Body, authorityTestScene); done <- err }()
	batch := nextStoryBatch(t, ctx, old)
	old.conn = &storyPartialWriteConn{fail: true}
	if err := finishStoryBatch(old, batch); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("missing failed write")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	old.closed.Store(true)
	old.mu.Lock()
	core.Publication.stopScheduling()
	old.mu.Unlock()
	next, nextReq := admitGeneratedMissionForTest(t, main, "replacement", cityArrivalActivity, core.Join.Identity.ConnectionIdentity+1)
	core = next.selectedCore
	t.Cleanup(func() { next.mu.Lock(); core.Publication.stopScheduling(); next.mu.Unlock() })
	if core.Publication.recovery == nil || core.Publication.loadBaseline == nil {
		t.Fatal("replacement lost pending semantic release")
	}
	if replaceAgain {
		prior := core.Publication.recovery
		next.closed.Store(true)
		next.mu.Lock()
		core.Publication.stopScheduling()
		next.mu.Unlock()
		next, nextReq = admitGeneratedMissionForTest(t, main, "replacement-again", cityArrivalActivity, core.Join.Identity.ConnectionIdentity+1)
		core = next.selectedCore
		got := core.Publication.recovery
		if got == nil || got == prior || got.mask == prior.mask || got.current == prior.current || *got.mask != *prior.mask || *got.current != *prior.current || got.processed != prior.processed || len(got.globals) != len(prior.globals) {
			t.Fatal("second replacement lost or aliased retained replication")
		}
	}
	next.outbound = make(chan outboundBatch, 8)
	next.conn = &storyPartialWriteConn{}
	next.cryptoReady, next.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	baseline, err := next.publishSelectedAccountCore(nextReq)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := next.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-next.outbound:
		t.Fatal("recovery preceded baseline receipt")
	default:
	}
	if err := next.writeMessages(selectedAccountResponseBatch(baseline)); err != nil {
		t.Fatal(err)
	}
	var left chan error
	if leave {
		// No ordinary coordinator has restored the retained demand yet.
		left = make(chan error, 1)
		go func() { left <- next.leaveSelectedAccount(ctx, core) }()
	} else if _, err := next.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
		t.Fatal(err)
	}
	recovered := nextStoryBatch(t, ctx, next)
	rows := feedbackBatchRows(t, recovered)
	if len(rows) != 3 || rows[0].RowKind != SASensorAuthUpdate || rows[1].RowKind != SAReplicateMembership || rows[2].RowKind != 0x17 {
		t.Fatal("recovered withdrawal order", rows)
	}
	if rows[2].Body[1] != 2 {
		t.Fatal("replacement reclaimed already-processed bits")
	}
	member, ok := decodeTowerMembership(rows[1].Body)
	if !ok {
		t.Fatal("membership")
	}
	group, _ := core.localMembershipGroup()
	if member.Slots[group].Authority.Current.Index != -1 || core.Join.Identity.ConnectionIdentity == old.selectedCore.Join.Identity.ConnectionIdentity || rows[1].ServiceToken != nextReq.ServiceToken {
		t.Fatal("replacement reused former admission identity")
	}
	if err := finishStoryBatch(next, recovered); err != nil {
		t.Fatal(err)
	}
	if !leave {
		if _, err := next.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
			t.Fatal(err)
		}
	}
	globals := nextStoryBatch(t, ctx, next)
	for _, row := range feedbackBatchRows(t, globals) {
		if row.RowKind != SAGlobalActivityState && row.RowKind != 2 {
			t.Fatal("unexpected recovered global work")
		}
	}
	if err := finishStoryBatch(next, globals); err != nil {
		t.Fatal(err)
	}
	if leave {
		select {
		case err := <-left:
			if err != nil {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		if next.selectedCore != nil {
			t.Fatal("leave did not retire delivered owner")
		}
	}
	if core.Publication.recovery != nil || core.Publication.prepared != nil {
		t.Fatal("replacement did not consume pending output")
	}
}
