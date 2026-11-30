package bap

import (
	"bytes"
	"reflect"
	"testing"
)

func towerNativeGuestJoinForTest(t *testing.T, main *Session, template SelectedAccountJoin, hardware byte, owner [8]byte) SelectedAccountJoin {
	t.Helper()
	join := missionGroupJoinIdentity(t, main, template, hardware)
	// These are independent observed guest inputs, not values repaired by the
	// server: successful P27/127 C03 reports profile 2 and the host's identity.
	join.Profile.Unknown00 = resourcePointer(uint8(2))
	join.Profile.HardwareID = resourcePointer(owner)
	join.Profile.UnknownAC = resourcePointer(int32(2))
	return join
}

func towerNativeHostJoinForTest(t *testing.T, main *Session, template SelectedAccountJoin, hardware byte) SelectedAccountJoin {
	t.Helper()
	join := missionGroupJoinIdentity(t, main, template, hardware)
	join.Profile.Unknown00 = resourcePointer(uint8(3))
	join.Profile.HardwareID = resourcePointer(join.Identity.HardwareID)
	join.Profile.UnknownAC = resourcePointer(int32(1))
	return join
}

func admitTowerNativeHostForTest(t *testing.T, leader *Session, template SelectedAccountJoin) (*Session, SelectedAccountJoin) {
	t.Helper()
	join := towerNativeHostJoinForTest(t, leader, template, 1)
	host, req := towerAdmissionStream(t, leader, "loaded-host", join)
	host.bindTowerStream()
	if handled, err := host.handleSelectedAccountCore(t.Context(), req); !handled || err != nil {
		t.Fatal(err)
	}
	rows, err := host.publishSelectedAccountCore(NewSelectedAccountRequest(host.serviceToken, SASendClientHeartbeat, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := host.sendGeneratedAccountResponses(t.Context(), rows); err != nil {
		t.Fatal(err)
	}
	return host, join
}

func TestSharedTowerSimultaneousNativeHostsKeepIndependentRooms(t *testing.T) {
	t.Parallel()
	original, leader, follower, template, _ := towerGuestFirstTrial(t)
	guestJoin := towerNativeHostJoinForTest(t, follower, template, 2)
	guest, guestReq := towerAdmissionStream(t, follower, "native-fallback", guestJoin)
	beforeActivity := follower.resourceActivity
	beforeToken := guest.serviceToken
	beforeRequest := bytes.Clone(guestReq.Marshal())
	sibling := &Session{id: "unadmitted-sibling", role: "activity", server: follower.server,
		sharedTower: original, sharedTowerMain: follower}
	follower.server.Registry.register(sibling)
	t.Cleanup(func() { follower.server.Registry.unregister(sibling.id) })
	if handled, err := guest.handleSharedTower(t.Context(), guestReq, 1, 0); handled || err != nil {
		t.Fatal("explicit native host did not retain ordinary host admission", handled, err)
	}
	room := guest.towerRoom()
	if room == original || room.host != follower || follower.sharedTower != room || sibling.sharedTower != room {
		t.Fatal("native fallback did not atomically rebind only its provisional streams")
	}
	if original.host != leader || original.retired || !original.members[leader] || original.members[follower] || original.directorMembers[follower] {
		t.Fatal("fallback damaged the original host or retained its provisional guest")
	}
	if !reflect.DeepEqual(follower.resourceActivity, beforeActivity) || guest.serviceToken != beforeToken || !bytes.Equal(beforeRequest, guestReq.Marshal()) {
		t.Fatal("fallback changed selection, admission lease, token or native request")
	}
	if handled, err := guest.handleSelectedAccountCore(t.Context(), guestReq); !handled || err != nil {
		t.Fatal("fallback native host core admission failed", err)
	}
	hostJoin := towerNativeHostJoinForTest(t, leader, template, 1)
	host, hostReq := towerAdmissionStream(t, leader, "original-host", hostJoin)
	if handled, err := host.handleSharedTower(t.Context(), hostReq, 1, 0); handled || err != nil {
		t.Fatal("original native host lost its ordinary admission", handled, err)
	}
	if handled, err := host.handleSelectedAccountCore(t.Context(), hostReq); !handled || err != nil {
		t.Fatal("original native host core admission failed", err)
	}
	for _, trial := range []struct {
		stream *Session
		join   SelectedAccountJoin
		room   *towerInstance
	}{{guest, guestJoin, room}, {host, hostJoin, original}} {
		core := trial.stream.selectedCore
		if core == nil || !reflect.DeepEqual(core.Join.Profile, trial.join.Profile) ||
			!bytes.Equal(core.Membership.Owner, trial.join.Identity.HardwareID[:]) ||
			!reflect.DeepEqual(core.Membership.Slots[0].Authority.profile(), trial.join.Profile) {
			t.Fatal("ordinary host admission replaced the native profile or mesh owner")
		}
		if len(trial.room.members) != 1 || len(trial.room.streams) != 1 || trial.room.streams[trial.stream] != 0 {
			t.Fatal("independent native hosts were joined into a fabricated shared room")
		}
	}
}

func TestSharedTowerNativeFallbackRefusesExistingRoomOwnership(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"admitted-stream", "admission", "pending", "published-reservation", "wire-reservation", "retired"} {
		t.Run(state, func(t *testing.T) {
			room, _, follower, template, _ := towerGuestFirstTrial(t)
			join := towerNativeHostJoinForTest(t, follower, template, 2)
			stream, _ := towerAdmissionStream(t, follower, "fallback-refusal", join)
			stream.bindTowerStream()
			switch state {
			case "admitted-stream":
				room.streams = map[*Session]int{stream: 1}
			case "admission":
				room.admissions = map[*Session]SelectedAccountJoin{stream: join}
			case "pending":
				room.pendingAdmissions = map[*Session]*towerPendingAdmission{stream: {main: follower}}
			case "published-reservation":
				room.directorReservations = map[*Session]towerDirectorReservationReceipt{follower: {host: room.host}}
			case "wire-reservation":
				room.state.Slots[1].Identity = join.Identity.Marshal()
			case "retired":
				room.retired = true
			}
			if _, err := stream.honorTowerNativeHostFallback(room, join); err == nil {
				t.Fatal("fallback replaced existing or retired ownership")
			}
			if follower.sharedTower != room || stream.sharedTower != room || !room.members[follower] || len(follower.server.Registry.towers) != 1 {
				t.Fatal("refused fallback partially changed room bindings")
			}
		})
	}
}

func TestSharedTowerPublicGuestMustNameOfferedNativeHost(t *testing.T) {
	t.Parallel()
	room, leader, follower, template, _ := towerGuestFirstTrial(t)
	_, hostJoin := admitTowerNativeHostForTest(t, leader, template)
	wrong := hostJoin.Identity.HardwareID
	wrong[0] ^= 1
	join := towerNativeGuestJoinForTest(t, follower, template, 2, wrong)
	guest, req := towerAdmissionStream(t, follower, "wrong-native-owner", join)
	if handled, err := guest.handleSharedTower(t.Context(), req, 1, 0); !handled || err == nil {
		t.Fatal("public guest with a different native owner was manufactured as connected", handled, err)
	}
	if _, ok := room.streams[guest]; ok || room.directorReservations[follower].host != nil {
		t.Fatal("wrong-owner refusal published a reservation or admitted the guest")
	}
	if !reflect.DeepEqual(guest.resourceJoin.Profile, join.Profile) {
		t.Fatal("wrong-owner refusal rewrote the native profile")
	}
}

func TestSharedTowerDirectReservationDoesNotRewriteNativeSelfHost(t *testing.T) {
	t.Parallel()
	room, leader, follower, template, reservation := towerGuestFirstTrial(t)
	delete(room.directorMembers, follower)
	host, _ := admitTowerNativeHostForTest(t, leader, template)
	join := towerNativeHostJoinForTest(t, follower, template, 2)
	guest, req := towerAdmissionStream(t, follower, "reserved-native-self-host", join)
	reserve := missionGroupReservation(t, host, reservation, room.state.Groups, join.Identity)
	if handled, err := host.handleSharedTower(t.Context(), reserve, 1, 0); !handled || err != nil {
		t.Fatal("real host reservation setup failed", err)
	}
	before := cloneMembershipDelta(room.state)
	if handled, err := guest.handleSharedTower(t.Context(), req, 1, 0); !handled || err == nil {
		t.Fatal("direct reservation rewrote a native self-host into a connected guest", handled, err)
	}
	if !reflect.DeepEqual(room.state, before) || guest.sharedTower != room || guest.selectedCoreOwned {
		t.Fatal("refused direct self-host partially changed membership or admission")
	}
	if !reflect.DeepEqual(guest.resourceJoin.Profile, join.Profile) {
		t.Fatal("direct self-host refusal changed its incoming native profile")
	}
}

func TestSharedTowerAdmittedGuestKeepsOriginalProfileOnRepeatedJoin(t *testing.T) {
	t.Parallel()
	room, leader, follower, template, _ := towerGuestFirstTrial(t)
	_, hostJoin := admitTowerNativeHostForTest(t, leader, template)
	join := towerNativeGuestJoinForTest(t, follower, template, 2, hostJoin.Identity.HardwareID)
	guest, req := towerAdmissionStream(t, follower, "repeated-native-guest", join)
	if handled, err := guest.handleSharedTower(t.Context(), req, 1, 0); !handled || err != nil {
		t.Fatal(err)
	}
	admitted := room.admissions[guest]
	// A later room-owner change does not turn an exact repeated C03 into a
	// fresh admission. Its original identity/profile must remain immutable.
	room.mu.Lock()
	room.state.Owner = bytes.Repeat([]byte{0x5a}, 8)
	room.mu.Unlock()
	if handled, err := guest.handleSharedTower(t.Context(), req, 2, 0); !handled || err != nil {
		t.Fatal("existing admission was reclassified against a later owner", err)
	}
	if !reflect.DeepEqual(room.admissions[guest], admitted) || len(room.streams) != 2 || room.streams[guest] != 1 {
		t.Fatal("repeated C03 replaced an existing native admission")
	}
	_, changed, err := ParseSelectedAccountJoinRequest(req.Marshal())
	if err != nil {
		t.Fatal(err)
	}
	changed.Profile.Unknown90 = nil
	body, err := changed.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	changedRequest := NewSelectedAccountRequest(req.ServiceToken, SAJoinRequest, body, 0)
	before := cloneMembershipDelta(room.state)
	if handled, err := guest.handleSharedTower(t.Context(), changedRequest, 3, 0); !handled || err == nil {
		t.Fatal("repeated C03 silently changed optional profile inputs", handled, err)
	}
	if !reflect.DeepEqual(room.state, before) || !reflect.DeepEqual(room.admissions[guest], admitted) {
		t.Fatal("refused profile change mutated an existing admission")
	}
}

func TestSharedTowerGuestPreservesOptionalNativeProfileOnWire(t *testing.T) {
	t.Parallel()
	room, leader, follower, template, _ := towerGuestFirstTrial(t)
	_, hostJoin := admitTowerNativeHostForTest(t, leader, template)
	join := towerNativeGuestJoinForTest(t, follower, template, 2, hostJoin.Identity.HardwareID)
	// These fields are independently optional in 80800b1f. Matching the host
	// is not permission to insert a tag or a previously absent scalar.
	join.Profile.ClientTag = nil
	join.Profile.Unknown90 = nil
	guest, req := towerAdmissionStream(t, follower, "sparse-native-guest", join)
	capture := &missionMembershipCaptureConn{key: bytes.Clone(guest.crypto.key), nonce: bytes.Clone(guest.crypto.txNonce)}
	guest.conn = capture
	if handled, err := guest.handleSharedTower(t.Context(), req, 1, 0); !handled || err != nil {
		t.Fatal(err)
	}
	capture.mu.Lock()
	responses := append([]SelectedAccountResponse(nil), capture.responses...)
	capture.mu.Unlock()
	var admission, membership bool
	for _, response := range responses {
		switch response.RowKind {
		case 4:
			result, err := ParseSelectedAccountJoinResult(response.Body)
			if err != nil || !reflect.DeepEqual(result.Join.Profile, join.Profile) {
				t.Fatal("whole-written admission changed optional native profile fields", err)
			}
			admission = true
		case SAReplicateMembership:
			state, ok := decodeTowerMembership(response.Body)
			if !ok {
				t.Fatal("invalid whole-written membership")
			}
			profile := state.Slots[1].Authority
			if profile != nil && len(profile.Identity) != 0 {
				if !reflect.DeepEqual(profile.profile(), join.Profile) {
					t.Fatal("whole-written guest profile manufactured optional fields")
				}
				membership = true
			}
		}
	}
	if !admission || !membership || room.streams[guest] != 1 {
		t.Fatal("native profile controls did not traverse the actual admission writer")
	}
}

func TestSharedTowerNativeFallbackConcurrentStreamBinding(t *testing.T) {
	t.Parallel()
	for iteration := range 64 {
		registry := NewRegistry()
		server := &Server{Registry: registry, SharedTower: true, RequireAuthentication: true}
		host := &Session{id: "host", role: "main", server: server, authenticatedAccountID: "host-account"}
		main := &Session{id: "fallback-main", role: "main", server: server, authenticatedAccountID: "fallback-account"}
		room := &towerInstance{host: host, members: map[*Session]bool{host: true, main: true}, directorMembers: map[*Session]bool{main: true}}
		registry.towers = []*towerInstance{room}
		host.sharedTower, host.sharedTowerMain = room, host
		main.sharedTower, main.sharedTowerMain = room, main
		stream := &Session{id: "fallback-stream", role: "activity", server: server, authenticatedAccountID: main.authenticatedAccountID,
			sharedTower: room, sharedTowerMain: main}
		for _, peer := range []*Session{host, main, stream} {
			registry.register(peer)
		}
		join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{HardwareID: [8]byte{2}}}
		join.Profile.Unknown00 = resourcePointer(uint8(3))
		join.Profile.HardwareID = resourcePointer(join.Identity.HardwareID)
		sibling := &Session{id: "registering-stream", role: "activity", server: server, authenticatedAccountID: main.authenticatedAccountID}
		start := make(chan struct{})
		result := make(chan error, 1)
		bound := make(chan struct{})
		go func() {
			<-start
			_, err := stream.honorTowerNativeHostFallback(room, join)
			result <- err
		}()
		go func() {
			<-start
			registry.register(sibling)
			sibling.bindTowerStream()
			close(bound)
		}()
		close(start)
		if err := <-result; err != nil {
			t.Fatal(err)
		}
		<-bound
		if sibling.sharedTower != main.sharedTower || sibling.sharedTower == room || sibling.sharedTowerMain != main {
			t.Fatalf("iteration %d retained a stale room on the concurrently registered stream", iteration)
		}
	}
}
