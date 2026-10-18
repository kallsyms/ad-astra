package bap

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func missionDeferredReleaseTrial(t *testing.T) (*Session, *Session, *Session, *missionGroup, *missionReplicationRoom, SelectedAccountJoin, SelectedAccountRequest) {
	t.Helper()
	leader, follower, _, _, hostJoin, guestJoin, reservation := bareWorldLeaseTrial(t)
	host := admitMissionGroupNativePrimary(t, leader, "release-host-world", hostJoin)
	reserveBareWorldGuest(t, host, guestJoin, reservation)
	guestJoin.ServiceToken = host.selectedCore.Join.ServiceToken
	guest := admitBareWorldGuest(t, follower, "release-guest-world", guestJoin)
	g, room := guest.missionGroupRoom()
	if room == nil {
		t.Fatal("auxiliary release fixture has no shared manager")
	}
	return follower, host, guest, g, room, guestJoin, reservation
}

func releaseMissionGuest(t *testing.T, host, guest *Session, g *missionGroup, room *missionReplicationRoom) {
	t.Helper()
	guest.mu.Lock()
	identity := guest.selectedCore.Join.Identity
	guest.mu.Unlock()
	g.mu.Lock()
	snapshot := cloneMembershipDelta(room.state)
	g.mu.Unlock()
	if err := g.publishMissionMembership(t.Context(), room, snapshot, nil); err != nil {
		t.Fatal("publish actual host reservation view", err)
	}
	host.mu.Lock()
	generation, revision := host.selectedCore.Membership.Groups, host.selectedCore.MembershipWireRevision
	host.mu.Unlock()
	if revision == 0 {
		t.Fatal("release has no successfully written native membership")
	}
	body := make([]byte, 16)
	binary.BigEndian.PutUint32(body, generation)
	binary.BigEndian.PutUint32(body[4:], revision)
	copy(body[8:], identity.HardwareID[:])
	request := NewSelectedAccountRequest(host.currentServiceToken(), SAReleasePeerReservation, body, 0)
	if err := host.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal("native host release", err)
	}
	g.mu.Lock()
	deferred := room.deferredRelease[1] != nil && *room.state.Counters[1]&2 != 0
	g.mu.Unlock()
	if !deferred {
		t.Fatal("release evicted a connected peer instead of deferring its reservation")
	}
}

func leaveMissionAuxiliary(t *testing.T, stream *Session) {
	t.Helper()
	request := NewSelectedAccountRequest(stream.currentServiceToken(), SAPeerLeaveRequest, (SelectedAccountPeerLeaveBody{}).Marshal(), 0)
	if err := stream.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal("native auxiliary departure", err)
	}
	stream.mu.Lock()
	retired := stream.selectedCore == nil
	stream.mu.Unlock()
	if !retired {
		t.Fatal("successful leave retained its selected-account core")
	}
}

func TestMissionGroupDeferredReleaseClearsDepartedReservation(t *testing.T) {
	follower, host, guest, g, room, join, _ := missionDeferredReleaseTrial(t)
	releaseMissionGuest(t, host, guest, g, room)
	leaveMissionAuxiliary(t, guest)
	view := follower.missionInstance()
	g.mu.Lock()
	released := *room.state.Counters[0]&2 == 0 && *room.state.Counters[1]&2 == 0 &&
		bytes.Equal(room.state.Slots[1].Identity, make([]byte, 40)) && room.deferredRelease[1] == nil && room.host == host
	stillAdmitted := g.admitted[view]
	g.mu.Unlock()
	if !released || !stillAdmitted {
		t.Fatal("exact auxiliary departure retained revoked authorization or departed the launch participant")
	}
	// Remove the old transport lease so a failure cannot be attributed to the
	// closed-owner recovery guard. The retained source manager must reject the
	// same bare C03 until its host issues a fresh reservation.
	guest.closed.Store(true)
	follower.server.Registry.unregister(guest.id)
	retry := bareMissionTransport(t, follower, "unreserved-source-return")
	if err := retry.observeResourceJoin(t.Context(), bareMissionJoinRequest(t, join).Marshal()); err == nil {
		t.Fatal("released source reservation admitted a bare reverse-travel connection")
	}
}

func TestMissionGroupDeferredReleaseCannotClearRenewedOrReplacementAdmission(t *testing.T) {
	_, host, guest, g, room, join, reservation := missionDeferredReleaseTrial(t)
	releaseMissionGuest(t, host, guest, g, room)
	g.mu.Lock()
	generation := room.state.Groups
	g.mu.Unlock()
	if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, reservation, generation, join.Identity)); err != nil {
		t.Fatal("new reservation after release", err)
	}
	guest.mu.Lock()
	oldCore := guest.selectedCore
	guest.mu.Unlock()
	leaveMissionAuxiliary(t, guest)
	g.mu.Lock()
	retained := *room.state.Counters[1]&2 != 0 && bytes.Equal(room.state.Slots[1].Identity, join.Identity.Marshal()) && room.deferredRelease[1] == nil
	g.mu.Unlock()
	if !retained {
		t.Fatal("old deferred release cleared a legitimately renewed reservation")
	}
	// Unbound native managers support leave then C03 on the same open service.
	request := bareMissionJoinRequest(t, join)
	if err := guest.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal("renewed manager claim", err)
	}
	if err := guest.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal("renewed manager admission", err)
	}
	guest.mu.Lock()
	replacement := guest.selectedCore
	retiredAgain := guest.retireMissionGroupStreamLocked(oldCore)
	guest.mu.Unlock()
	g.mu.Lock()
	intact := replacement != nil && replacement != oldCore && room.cores[guest] == replacement && *room.state.Counters[1]&2 != 0
	g.mu.Unlock()
	if retiredAgain || !intact {
		t.Fatal("late old-core departure cleared its replacement admission")
	}
}

func TestMissionGroupDeferredReleaseCannotCrossHostGeneration(t *testing.T) {
	_, host, guest, g, room, _, _ := missionDeferredReleaseTrial(t)
	releaseMissionGuest(t, host, guest, g, room)
	g.mu.Lock()
	oldGeneration := room.state.Groups
	g.mu.Unlock()
	leaveMissionAuxiliary(t, host)
	g.mu.Lock()
	promoted := room.host == guest && room.state.Groups > oldGeneration
	g.mu.Unlock()
	if !promoted {
		t.Fatal("source departure did not establish a new native manager generation")
	}
	leaveMissionAuxiliary(t, guest)
	g.mu.Lock()
	retained := *room.state.Counters[1]&2 != 0 && room.deferredRelease[1] == nil
	g.mu.Unlock()
	if !retained {
		t.Fatal("previous host's deferred release changed the new manager generation")
	}
}
