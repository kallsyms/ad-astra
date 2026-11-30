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

func TestSelectedAccountPublicationFreezesCoalescesAndCommitsOwnedWrites(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testSelectedAccountPublicationWrites)
}

func testSelectedAccountPublicationWrites(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	core := &selectedAccountCore{}
	conn := &missionLevelWriteConn{}
	s := &Session{selectedCore: core, serviceToken: [8]byte{7}, conn: conn, outbound: make(chan outboundBatch, 4), towerBubble: towerBubbleState{responseContext: 90, sensorSequence: 40}}
	s.crypto, s.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	defer func() {
		s.mu.Lock()
		core.Publication.stop()
		if s.selectedCore != nil {
			s.selectedCore.Publication.stop()
		}
		s.mu.Unlock()
	}()
	globals := []SelectedAccountResponse{NewSelectedAccountResponse(s.serviceToken, SAGlobalActivityState, []byte{1}), NewSelectedAccountResponse(s.serviceToken, 2, []byte{2})}
	first := towerMembership{Revision: 5, Groups: 1}
	first.Slots[0].Authority = &worldAuthority{Flags: resourcePointer(byte(3))}
	core.Publication.stage(first, globals)
	s.mu.Lock()
	frozen := s.prepareSelectedAccountPublicationLocked(core)
	s.mu.Unlock()
	if frozen == nil || s.towerBubble.responseContext != 90 || s.towerBubble.sensorSequence != 40 {
		t.Fatal("prepare consumed wire counters")
	}
	*first.Slots[0].Authority.Flags = 99
	globals[0].Body[0] = 99
	later := towerMembership{Revision: 6, Groups: 1}
	later.Slots[0].Authority = &worldAuthority{State: resourcePointer(int8(4))}
	core.Publication.stage(later, nil)
	queue := func() outboundBatch {
		t.Helper()
		if _, err := s.queuePreparedSelectedAccountPublication(ctx, core, nil); err != nil {
			t.Fatal(err)
		}
		select {
		case batch := <-s.outbound:
			return batch
		default:
			t.Fatal("publication not queued")
			return outboundBatch{}
		}
	}
	membership := func(batch outboundBatch, want uint32) towerMembership {
		t.Helper()
		row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil || row.RowKind != SAReplicateMembership {
			t.Fatal("missing emitted membership", err)
		}
		value, ok := decodeTowerMembership(row.Body)
		if !ok || value.Revision != want {
			t.Fatalf("membership revision=%d want%d", value.Revision, want)
		}
		return value
	}
	batch := queue()
	sent := membership(batch, 5)
	if *sent.Slots[0].Authority.Flags != 3 || sent.Slots[0].Authority.State != nil || len(batch.messages) != 3 {
		t.Fatal("later sparse input or caller mutation changed prepared snapshot")
	}
	row, err := ParseSelectedAccountResponse(batch.messages[1].payload)
	if err != nil || !bytes.Equal(row.Body, []byte{1}) {
		t.Fatal("prepared globals were aliased", err)
	}
	conn.fail = true
	if err := s.writeMessages(batch.messages); err == nil || core.Publication.prepared != frozen || frozen.enqueued {
		t.Fatal("failed write cleared demand or prevented retry")
	}
	retry := queue()
	for i := range batch.messages {
		if !bytes.Equal(batch.messages[i].payload, retry.messages[i].payload) {
			t.Fatal("retry changed frozen content")
		}
		if retry.messages[i].context <= batch.messages[i].context {
			t.Fatal("retry reused an allocated context")
		}
	}
	conn.fail = false
	if err := s.writeMessages(retry.messages); err != nil {
		t.Fatal(err)
	}
	if core.Publication.prepared != nil || core.Publication.pending.membership == nil {
		t.Fatal("successful old write erased later sparse demand")
	}
	s.mu.Lock()
	s.prepareSelectedAccountPublicationLocked(core)
	s.mu.Unlock()
	urgent := towerMembership{Revision: 7, Groups: 1, Members: make([]bubbleMember, 40), Load: (MembershipLoadState{GoalPhase: 3}).Marshal()}
	core.Publication.stage(urgent, nil)
	batch = queue()
	sent = membership(batch, 7)
	if sent.Members == nil || sent.Slots[0].Authority == nil || sent.Slots[0].Authority.State == nil || *sent.Slots[0].Authority.State != 4 || !bytes.Equal(sent.Load, urgent.Load) {
		t.Fatal("urgent load supersession lost earlier sparse field or coupled member array")
	}
	urgent.Revision = 8
	urgent.Load = (MembershipLoadState{GoalPhase: 0}).Marshal()
	core.Publication.stage(urgent, nil)
	if err := s.writeMessages(batch.messages); err != nil {
		t.Fatal(err)
	}
	batch = queue()
	membership(batch, 8)
	replacement := &selectedAccountCore{}
	replacement.Publication.stage(towerMembership{Revision: 1, Groups: 1}, nil)
	prepared := replacement.Publication.prepare(s.serviceToken)
	s.mu.Lock()
	core.Publication.stop()
	s.selectedCore = replacement
	s.resourceJoinGeneration++
	s.mu.Unlock()
	if err := s.writeMessages(batch.messages); err != nil {
		t.Fatal(err)
	}
	if replacement.Publication.prepared != prepared {
		t.Fatal("old write committed replacement admission")
	}
	// An immediate producer may have reserved its older revision before a new
	// client delta arrived. Publishing it must not consume or rewind that delta.
	newer := towerMembership{Revision: 10, Groups: 1}
	newer.Slots[0].Authority = &worldAuthority{Flags: resourcePointer(byte(1))}
	replacement.Membership = cloneMembershipDelta(newer)
	replacement.Publication.stop()
	replacement.Publication = selectedAccountPublication{}
	replacement.Publication.stage(newer, []SelectedAccountResponse{
		NewSelectedAccountResponse(s.serviceToken, SAGlobalActivityState, []byte{10}),
		NewSelectedAccountResponse(s.serviceToken, 2, []byte{20}),
	})
	replacement.Publication.prepare(s.serviceToken)
	publishImmediate := func(revision uint32) towerMembership {
		t.Helper()
		delta := towerMembership{Revision: revision, Groups: 1}
		delta.Slots[0].Authority = &worldAuthority{State: resourcePointer(int8(3))}
		rows := []SelectedAccountResponse{NewSelectedAccountResponse(s.serviceToken, SAReplicateMembership, delta.marshal()), NewSelectedAccountResponse(s.serviceToken, SAGlobalActivityState, []byte{byte(revision)})}
		done := make(chan error, 1)
		go func() { done <- s.sendSelectedAccountResponsesAndWait(ctx, rows) }()
		batch := <-s.outbound
		value := membership(batch, revision)
		err := s.writeMessages(batch.messages)
		batch.done <- err
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		return value
	}
	old := publishImmediate(9)
	if old.Slots[0].Authority.Flags != nil || replacement.Membership.Revision != 10 || replacement.Publication.prepared == nil {
		t.Fatal("older immediate producer consumed or rewound newer pending state")
	}
	current := publishImmediate(11)
	if current.Slots[0].Authority.Flags == nil || *current.Slots[0].Authority.Flags != 1 || replacement.Publication.pending.membership != nil {
		t.Fatal("newer immediate producer lost earlier optional delta")
	}
	if len(replacement.Publication.pending.globals) != 1 || replacement.Publication.pending.globals[0].RowKind != 2 {
		t.Fatal("immediate S01 erased unrepresented S02 demand")
	}
}

func TestSelectedAccountPublicationTimerAndRetirement(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		core := &selectedAccountCore{}
		s := &Session{selectedCore: core, serviceToken: [8]byte{7}, conn: &missionLevelWriteConn{}, outbound: make(chan outboundBatch, 1)}
		s.crypto, s.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
		s.mu.Lock()
		core.Publication.stage(towerMembership{Revision: 2, Groups: 1}, []SelectedAccountResponse{NewSelectedAccountResponse(s.serviceToken, SAGlobalActivityState, []byte{1})})
		s.scheduleSelectedAccountPublication(ctx, core)
		s.mu.Unlock()
		time.Sleep(selectedAccountPublicationInterval - time.Millisecond)
		select {
		case <-s.outbound:
			t.Fatal("normal replication flushed before its deadline")
		default:
		}
		time.Sleep(time.Millisecond)
		synctest.Wait()
		select {
		case batch := <-s.outbound:
			if len(batch.messages) != 2 {
				t.Fatal("normal tick lost pending membership/global grouping")
			}
			err := s.writeMessages(batch.messages)
			batch.done <- err
			if err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatal("normal deadline did not enqueue")
		}
		synctest.Wait()
		s.mu.Lock()
		core.Publication.stage(towerMembership{Revision: 3, Groups: 1}, nil)
		s.scheduleSelectedAccountPublication(ctx, core)
		s.mu.Unlock()
		s.retireSelectedAccountCore()
		time.Sleep(2 * selectedAccountPublicationInterval)
		synctest.Wait()
		select {
		case <-s.outbound:
			t.Fatal("retired admission emitted pending rows")
		default:
		}
	})
}

func TestSelectedAccountPublicationFailedTimerWriteClosesTransport(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		core := &selectedAccountCore{}
		conn := &storyPartialWriteConn{fail: true}
		s := &Session{selectedCore: core, conn: conn, outbound: make(chan outboundBatch, 1)}
		s.crypto, s.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
		defer s.retireSelectedAccountCore()
		s.mu.Lock()
		core.Publication.stage(towerMembership{Revision: 2, Groups: 1}, nil)
		s.scheduleSelectedAccountPublication(t.Context(), core)
		s.mu.Unlock()
		time.Sleep(selectedAccountPublicationInterval)
		synctest.Wait()
		select {
		case batch := <-s.outbound:
			if err := finishStoryBatch(s, batch); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("expected partial transport failure", err)
			}
		default:
			t.Fatal("publication deadline did not enqueue")
		}
		synctest.Wait()
		if !conn.closed.Load() {
			t.Fatal("failed asynchronous publication left transport open")
		}
		if core.Publication.prepared == nil {
			t.Fatal("failed write committed its publication")
		}
	})
}

func TestLoadApplicationKeepsFrozenBoundaryAndRejectsChangedGoal(t *testing.T) {
	t.Parallel()
	before := MembershipLoadState{GoalPhase: 3, Goal: WorldLoadReference{Index: 113, Hash: EmptyDefinitionHash}}
	after := before
	after.GoalPhase = 0
	core := &selectedAccountCore{Published: true, Load: before, Membership: towerMembership{Revision: 3, Groups: 1, Members: make([]bubbleMember, 40)}}
	s := &Session{selectedCore: core}
	core.Publication.pending.load = &selectedAccountLoadTransition{before: before, after: after}
	core.Publication.stage(towerMembership{Revision: 3, Groups: 1}, nil)
	frozen := s.prepareSelectedAccountPublicationLocked(core)
	if frozen == nil || len(frozen.rows) != 2 {
		t.Fatal("observation/application stages missing")
	}
	original := clonePublicationRows(frozen.rows)
	newer := towerMembership{Revision: 5, Groups: 1, Members: make([]bubbleMember, 40), Load: after.Marshal()}
	newer.Slots[0].Authority = &worldAuthority{State: resourcePointer(int8(4))}
	core.Publication.stage(newer, nil)
	if core.Publication.prepared != frozen {
		t.Fatal("urgent member change superseded frozen load application")
	}
	for i, row := range original {
		if !bytes.Equal(row.Marshal(), frozen.rows[i].Marshal()) {
			t.Fatal("new member state changed frozen application")
		}
	}
	core.Publication.commit(frozen)
	next := s.prepareSelectedAccountPublicationLocked(core)
	if next == nil || len(next.rows) != 1 {
		t.Fatal("new member demand was lost")
	}
	member, ok := decodeTowerMembership(next.rows[0].Body)
	if !ok || member.Revision != 5 || member.Slots[0].Authority == nil || member.Slots[0].Authority.State == nil || *member.Slots[0].Authority.State != 4 {
		t.Fatal("new member authority not retained")
	}
	core.Publication.commit(next)
	// An independently authored new load invalidates the old observed-goal
	// application before prepare; it must not reset the new goal to idle.
	core.Publication.pending.load = &selectedAccountLoadTransition{before: before, after: after}
	core.Load = before
	core.Load.Goal.Index = 112
	core.Load.GoalPhase = 2
	if stale := s.prepareSelectedAccountPublicationLocked(core); stale != nil || core.Load.GoalPhase != 2 || core.Load.Goal.Index != 112 || core.Publication.loadPending() {
		t.Fatal("obsolete observation applied to a new authored load")
	}
}
