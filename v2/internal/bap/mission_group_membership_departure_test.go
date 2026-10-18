package bap

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

// Retire through the real core lifecycle, then optionally admit a distinct core
// on the same open transport. The fixture suppresses background publishers so
// each test owns the exact peer plan and its position in the serial writer.
func replaceMissionMembershipPeer(t *testing.T, g *missionGroup, room *missionReplicationRoom, peer *Session, old *selectedAccountCore) *selectedAccountCore {
	t.Helper()
	g.mu.Lock()
	membership := cloneMembershipDelta(room.state)
	g.mu.Unlock()
	peer.mu.Lock()
	replacement := &selectedAccountCore{
		MissionGroup: g, MissionGroupSlot: old.MissionGroupSlot, MissionRoomKey: old.MissionRoomKey,
		Join: old.Join, Catalog: old.Catalog, Role: old.Role, Selection: old.Selection,
		Story:      &storyMissionState{Kind: "dark-within"},
		Membership: membership,
	}
	peer.selectedCore = replacement
	peer.resourceJoinGeneration++
	peer.towerBubble.current = &bubbleReference{Index: 56, Ordinal: 56}
	peer.mu.Unlock()
	g.mu.Lock()
	room.streams[peer], room.cores[peer] = replacement.MissionGroupSlot, replacement
	room.epochReady[peer] = replacement
	room.state.Slots[replacement.MissionGroupSlot] = newSelectedAccountGroup(replacement.Join)
	room.state.Slots[replacement.MissionGroupSlot].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: 56, Ordinal: 56}}
	g.mu.Unlock()
	return replacement
}

func TestMissionGroupMembershipSnapshotDoesNotPrepareRetiredPeer(t *testing.T) {
	for _, name := range []string{"retired", "replacement", "closed", "foreign-group"} {
		t.Run(name, func(t *testing.T) {
			g, room, peer, conn := missionMembershipWireTrial(t)
			old := peer.selectedCore // Captured with the room's earlier peer list.
			switch name {
			case "retired", "replacement":
				if !peer.clearSelectedAccountCoreIfOwned(old, peer.resourceJoinGeneration) {
					t.Fatal("fixture failed to retire the original admission")
				}
				if name == "replacement" {
					replaceMissionMembershipPeer(t, g, room, peer, old)
				}
			case "closed":
				peer.closed.Store(true)
			case "foreign-group":
				old.MissionGroup = &missionGroup{}
			}
			before := peer.towerBubble
			core := peer.selectedCore
			if row := g.prepareMissionMembershipPeer(peer, old, room.state); row != nil {
				t.Fatal("stale peer plan reserved a response for another admission")
			}
			if peer.selectedCore != core || !reflect.DeepEqual(peer.towerBubble, before) || len(peer.outbound) != 0 || len(conn.responses) != 0 {
				t.Fatal("rejected peer plan changed authority or reserved transport output")
			}
		})
	}
}

func TestMissionGroupMembershipSnapshotQueuedBeforeDepartureStaysInert(t *testing.T) {
	for _, name := range []string{"retired", "replacement", "generation"} {
		t.Run(name, func(t *testing.T) {
			g, room, peer, conn := missionMembershipWireTrial(t)
			old := peer.selectedCore
			row := g.prepareMissionMembershipPeer(peer, old, room.state)
			if row == nil {
				t.Fatal("active admission did not prepare its peer snapshot")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			finished := make(chan error, 1)
			go func() {
				finished <- peer.enqueueBatchAndWait(ctx, selectedAccountResponseBatch([]SelectedAccountResponse{*row}))
			}()
			queued := nextStoryBatch(t, ctx, peer)
			// The queue receipt is the concrete barrier: the old batch exists,
			// but no writer has validated, framed or transmitted it yet.
			if name == "generation" {
				peer.resourceJoinGeneration++
			} else {
				if !peer.clearSelectedAccountCoreIfOwned(old, peer.resourceJoinGeneration) {
					t.Fatal("fixture failed to retire the queued publication's owner")
				}
				if name == "replacement" {
					replaceMissionMembershipPeer(t, g, room, peer, old)
				}
			}
			before, core, allocated := peer.towerBubble, peer.selectedCore, old.Allocated
			nonce := bytes.Clone(peer.crypto.txNonce)
			membership, wireRevision := towerMembership{}, uint32(0)
			if core != nil {
				membership, wireRevision = cloneMembershipDelta(core.Membership), core.MembershipWireRevision
			}
			peer.outbound <- queued
			writerDone := make(chan struct{})
			go func() { defer close(writerDone); peer.writer(ctx) }()
			t.Cleanup(func() { cancel(); <-writerDone })
			if err := <-finished; err != nil {
				t.Fatal("stale peer snapshot was not skipped by the writer", err)
			}
			if peer.selectedCore != core || peer.closed.Load() || conn.closed.Load() || !reflect.DeepEqual(peer.towerBubble, before) || old.Allocated != allocated {
				t.Fatal("stale queued snapshot changed the retired or replacement admission")
			}
			if !bytes.Equal(peer.crypto.txNonce, nonce) || row.missionPublication.written.Load() ||
				(core != nil && (!reflect.DeepEqual(core.Membership, membership) || core.MembershipWireRevision != wireRevision)) {
				t.Fatal("skipped peer snapshot encrypted output or committed an admission receipt")
			}
			conn.mu.Lock()
			written := len(conn.responses)
			conn.mu.Unlock()
			if written != 0 {
				t.Fatal("stale queued snapshot reached the transport")
			}
			if core == nil {
				core = replaceMissionMembershipPeer(t, g, room, peer, old)
			}
			// A stale peer batch must not stop the real serial writer or close
			// the open transport needed by this valid same-session admission.
			if err := g.publishMissionMembership(ctx, room, room.state, otherMissionMembershipPeer(g, room, peer)); err != nil {
				t.Fatal("current peer membership refresh failed after stale batch", err)
			}
			conn.mu.Lock()
			written = len(conn.memberships)
			conn.mu.Unlock()
			if written != 1 || peer.selectedCore != core || peer.closed.Load() || core.MembershipWireRevision == 0 {
				t.Fatal("stale batch prevented the following owned membership write")
			}
		})
	}
}

func TestMissionGroupMembershipSnapshotSkipPreservesOtherOutputFailures(t *testing.T) {
	for _, name := range []string{"owned-control", "mixed-output", "selected-receipt", "activity-receipt", "sensor-receipt"} {
		t.Run(name, func(t *testing.T) {
			g, room, peer, conn := missionMembershipWireTrial(t)
			old := peer.selectedCore
			row := g.prepareMissionMembershipPeer(peer, old, room.state)
			if row == nil || !peer.clearSelectedAccountCoreIfOwned(old, peer.resourceJoinGeneration) {
				t.Fatal("fixture failed to retire the prepared peer snapshot")
			}
			messages := selectedAccountResponseBatch([]SelectedAccountResponse{*row})
			switch name {
			case "owned-control":
				messages[0].missionMembershipOrigin = missionMembershipOwnedControl
			case "mixed-output":
				messages = append(messages, outboundEncryptedMessage(MsgGeneratedResponse, 7, []byte{1}))
			case "selected-receipt":
				messages[0].selectedPublication = &selectedAccountPublicationReceipt{core: old, prepared: &selectedAccountPreparedPublication{}}
			case "activity-receipt":
				messages[0].activityCompletion = &activityCompletionReceipt{primary: &Session{}}
			case "sensor-receipt":
				messages[0].sensorWrite = &sensorWriteReceipt{}
			}
			err := peer.writeMessages(messages)
			if err == nil {
				t.Fatal("stale peer snapshot silently discarded another output obligation")
			}
			if (name == "owned-control" || name == "mixed-output" || name == "sensor-receipt") && !errors.Is(err, errStoryStreamPending) {
				t.Fatal("ordinary stale publication error changed", err)
			}
			if len(conn.responses) != 0 {
				t.Fatal("failed mixed publication reached the transport")
			}
		})
	}
}

func otherMissionMembershipPeer(g *missionGroup, room *missionReplicationRoom, peer *Session) *Session {
	g.mu.Lock()
	defer g.mu.Unlock()
	for candidate := range room.streams {
		if candidate != peer {
			return candidate
		}
	}
	return nil
}

func TestMissionGroupMembershipSnapshotRefreshesActivePeerAtWriter(t *testing.T) {
	g, room, peer, conn := missionMembershipWireTrial(t)
	core := peer.selectedCore
	core.Load = MembershipLoadState{GoalPhase: 2, Goal: WorldLoadReference{Index: 64, Hash: EmptyDefinitionHash}}
	row := g.prepareMissionMembershipPeer(peer, core, room.state)
	if row == nil {
		t.Fatal("active peer snapshot was not prepared")
	}
	before := cloneMembershipDelta(core.Membership)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		finished <- peer.enqueueBatchAndWait(ctx, selectedAccountResponseBatch([]SelectedAccountResponse{*row}))
	}()
	queued := nextStoryBatch(t, ctx, peer)
	if !reflect.DeepEqual(core.Membership, before) || core.MembershipWireRevision != 1 {
		t.Fatal("queueing a peer snapshot prematurely observed membership")
	}
	g.mu.Lock()
	room.state.Slots[1].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: 48, Ordinal: 48}}
	g.mu.Unlock()
	if err := finishStoryBatch(peer, queued); err != nil {
		t.Fatal(err)
	}
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
	conn.mu.Lock()
	defer conn.mu.Unlock()
	if len(conn.memberships) != 1 {
		t.Fatal("active peer membership did not reach the transport")
	}
	written := conn.memberships[0]
	if written.Slots[0].Authority != nil || written.Slots[1].Authority.Current.Index != 48 || !bytes.Equal(written.Load, core.Load.Marshal()) || peer.towerBubble.current.Index != 56 {
		t.Fatal("peer refresh lost current canonical peers or replaced owned scene/load")
	}
	if core.MembershipWireRevision != written.Revision || peer.towerBubble.revision < written.Revision || core.Membership.Revision < before.Revision {
		t.Fatal("whole-write membership receipt did not commit the actual wire revision")
	}
}
