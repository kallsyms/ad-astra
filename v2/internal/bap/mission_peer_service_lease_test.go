package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func nativeBareMissionRequests(t *testing.T) map[string]SelectedAccountRequest {
	t.Helper()
	raw, err := os.ReadFile("../../../captures/rpcs3/analysis/20261016-fireteam-launch-order/candidate9-bare-guest-request-order.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Requests []struct {
			Name       string `json:"name"`
			PayloadHex string `json:"payload_hex"`
		}
		Events []struct {
			Connection  int `json:"connection"`
			OuterID     int `json:"outer_id"`
			SourceFrame int `json:"source_frame"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	auxiliaryService := false
	for _, event := range fixture.Events {
		if event.Connection == 8 && event.OuterID == int(MsgServiceSelectRequest) {
			t.Fatal("native bare guest fixture gained a preceding service selection")
		}
		auxiliaryService = auxiliaryService || event.Connection == 10 && event.OuterID == int(MsgServiceSelectRequest) && event.SourceFrame < 2591
	}
	if !auxiliaryService {
		t.Fatal("native auxiliary fixture lacks its later service selection")
	}
	requests := make(map[string]SelectedAccountRequest)
	for _, item := range fixture.Requests {
		payload, err := hex.DecodeString(item.PayloadHex)
		if err != nil {
			t.Fatal(err)
		}
		request, err := ParseSelectedAccountRequest(payload)
		if err != nil {
			t.Fatal(err)
		}
		requests[item.Name] = request
	}
	return requests
}

func bareMissionTransport(t *testing.T, main *Session, name string) *Session {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	s := &Session{id: name, role: "activity", remote: main.remote, server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, metricsAccountID: main.registryAccountID(),
		lifetime: ctx, outbound: make(chan outboundBatch, 32), conn: &storyPartialWriteConn{}, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	main.server.Registry.register(s)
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
	t.Cleanup(func() { s.closed.Store(true); cancel(); <-done })
	return s
}

func bindMissionPairLocally(t *testing.T, leader, follower *Session) {
	t.Helper()
	bindings := map[string]string{
		"192.0.2.10": leader.registryAccountID(),
		"192.0.2.11": follower.registryAccountID(),
	}
	for index, main := range []*Session{leader, follower} {
		main.server.Registry.unregister(main.id)
		main.metricsAccountID = main.authenticatedAccountID
		main.authenticatedAccountID = ""
		main.remote = []string{"192.0.2.10:10000", "192.0.2.11:10001"}[index]
		main.server.RequireAuthentication = false
		main.server.LocalAccountBindings = bindings
		main.server.Registry.register(main)
	}
}

func admitLocalMissionService(t *testing.T, main *Session, name string, join SelectedAccountJoin) *Session {
	t.Helper()
	stream := bareMissionTransport(t, main, name)
	if err := stream.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := stream.currentServiceToken()
	join.ServiceToken = binary.BigEndian.Uint64(token[:])
	request := bareMissionJoinRequest(t, join)
	if err := stream.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	if err := stream.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	return stream
}

func TestMissionGroupLocalBoundBareGuestRetainsPrimaryBeforeAuxiliary(t *testing.T) {
	t.Parallel()
	requests := nativeBareMissionRequests(t)
	hostTemplate, err := ParseSelectedAccountJoin(requests["native_leader_primary_join"].Body)
	if err != nil {
		t.Fatal(err)
	}
	guestTemplate, err := ParseSelectedAccountJoin(requests["native_guest_bare_primary_join"].Body)
	if err != nil {
		t.Fatal(err)
	}
	leader, follower, _, _ := newMissionGroupPair(t)
	bindMissionPairLocally(t, leader, follower)
	host := admitLocalMissionService(t, leader, "local-host", missionGroupJoinIdentity(t, leader, hostTemplate, 1))
	join := missionGroupJoinIdentity(t, follower, guestTemplate, 2)
	join.ServiceToken = host.selectedCore.Join.ServiceToken
	reservation := missionGroupReservation(t, host, requests["native_leader_reserves_guest"], 1, join.Identity)
	if err := host.handleGeneratedStory(t.Context(), reservation); err != nil {
		t.Fatal(err)
	}
	guest := bareMissionTransport(t, follower, "local-bare-primary")
	request := bareMissionJoinRequest(t, join)
	if err := guest.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	if err := guest.handleGeneratedStory(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	view := follower.missionInstance()
	auxiliaryTemplate, err := ParseSelectedAccountJoin(requests["native_guest_auxiliary_join"].Body)
	if err != nil {
		t.Fatal(err)
	}
	auxiliary := admitLocalMissionService(t, follower, "local-auxiliary", missionGroupJoinIdentity(t, follower, auxiliaryTemplate, 2))
	lease, exists := follower.activityServiceLeases[guest.id]
	if !exists || !guest.resourceServiceOwned || lease.Role != SelectedAccountPrimaryStream ||
		lease.MissionRoomKey != "primary" || lease.Token != host.currentServiceToken() ||
		guest.selectedCore.MissionGroupSlot != 1 || guest.selectedCore.MissionProjection != view ||
		view == leader.missionInstance() ||
		auxiliary.selectedCore.Role != SelectedAccountCurrentWorldStream || view.sockets[0] != guest ||
		auxiliary.selectedCore.MissionGroupSlot != 1 || auxiliary.selectedCore.MissionRoomKey == "primary" ||
		guest.closed.Load() || host.closed.Load() {
		t.Fatal("later local service displaced the live reserved primary")
	}
}

func TestMissionGroupLocalBoundBareGuestRejectsInvalidBindingAndReservation(t *testing.T) {
	t.Parallel()
	for _, negative := range []string{"unbound-stream", "foreign-binding", "unbound-main", "foreign-main-binding", "foreign-recorded-account", "foreign-token", "unreserved", "foreign-character"} {
		t.Run(negative, func(t *testing.T) {
			leader, follower, template, reservation := newMissionGroupPair(t)
			bindMissionPairLocally(t, leader, follower)
			host := admitLocalMissionService(t, leader, "local-host", missionGroupJoinIdentity(t, leader, template, 1))
			join := missionGroupJoinIdentity(t, follower, template, 2)
			join.ServiceToken = host.selectedCore.Join.ServiceToken
			if negative != "unreserved" {
				if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, reservation, 1, join.Identity)); err != nil {
					t.Fatal(err)
				}
			}
			stream := bareMissionTransport(t, follower, "local-negative")
			switch negative {
			case "unbound-stream":
				delete(stream.server.LocalAccountBindings, connectionHost(stream.remote))
			case "foreign-binding":
				stream.server.LocalAccountBindings[connectionHost(stream.remote)] = leader.registryAccountID()
			case "unbound-main", "foreign-main-binding":
				// Keep the stream binding intact while changing only its main's
				// address policy; associatedMain still resolves the original IP.
				copyServer := *follower.server
				copyServer.LocalAccountBindings = map[string]string{}
				if negative == "foreign-main-binding" {
					copyServer.LocalAccountBindings[connectionHost(follower.remote)] = leader.registryAccountID()
				}
				follower.server = &copyServer
			case "foreign-recorded-account":
				stream.metricsAccountID = leader.registryAccountID()
			case "foreign-token":
				join.ServiceToken++
			case "foreign-character":
				join.Identity.CharacterKey++
			}
			if err := stream.observeResourceJoin(t.Context(), bareMissionJoinRequest(t, join).Marshal()); err == nil {
				t.Fatal("unqualified local direct join obtained admission")
			}
			if stream.resourceServiceOwned || stream.selectedCore != nil || len(follower.activityServiceLeases) != 0 ||
				follower.missionInstance().sockets[0] != nil || host.selectedCore.MissionGroupSlot != 0 {
				t.Fatal("rejected local join changed a service lease or primary owner")
			}
		})
	}
}

func bareMissionJoinRequest(t *testing.T, join SelectedAccountJoin) SelectedAccountRequest {
	t.Helper()
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var token [8]byte
	binary.BigEndian.PutUint64(token[:], join.ServiceToken)
	return NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
}

func TestMissionGroupNativeBareGuestClaimsOwnPrimaryLeaseBeforeAuxiliary(t *testing.T) {
	t.Parallel()
	requests := nativeBareMissionRequests(t)
	hostJoin, err := ParseSelectedAccountJoin(requests["native_leader_primary_join"].Body)
	if err != nil {
		t.Fatal(err)
	}
	guestJoin, err := ParseSelectedAccountJoin(requests["native_guest_bare_primary_join"].Body)
	if err != nil {
		t.Fatal(err)
	}
	if guestJoin.ServiceToken != hostJoin.ServiceToken {
		t.Fatal("native direct guest no longer claims the issued host manager token")
	}
	leader, follower, _, _ := newMissionGroupPair(t)
	host := admitMissionGroupNativePrimary(t, leader, "host-primary", missionGroupJoinIdentity(t, leader, hostJoin, 1))
	guestJoin = missionGroupJoinIdentity(t, follower, guestJoin, 2)
	guestJoin.ServiceToken = host.selectedCore.Join.ServiceToken
	reservation := missionGroupReservation(t, host, requests["native_leader_reserves_guest"], 1, guestJoin.Identity)
	if err := host.handleGeneratedStory(t.Context(), reservation); err != nil {
		t.Fatal(err)
	}
	guest := bareMissionTransport(t, follower, "bare-guest-primary")
	if guest.associatedMain() != follower || guest.resourceServiceOwned || len(follower.activityServiceLeases) != 0 {
		t.Fatal("bare connection did not resolve its authenticated account independently of C03")
	}
	join := bareMissionJoinRequest(t, guestJoin)
	if err := guest.observeResourceJoin(t.Context(), join.Marshal()); err != nil {
		t.Fatal(err)
	}
	if err := guest.handleGeneratedStory(t.Context(), join); err != nil {
		t.Fatal(err)
	}
	view := follower.missionInstance()
	lease := follower.activityServiceLeases[guest.id]
	if !guest.resourceServiceOwned || lease.Session != guest || lease.Role != SelectedAccountPrimaryStream || lease.Generation != follower.resourceActivity.Generation ||
		binary.BigEndian.Uint64(lease.Token[:]) != host.selectedCore.Join.ServiceToken || guest.selectedCore.MissionGroup != view.group || guest.selectedCore.MissionGroupSlot != 1 || !view.group.admitted[view] {
		t.Fatal("direct guest bypassed its own lease, shared player slot, or participation admission")
	}
	copyStore, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "admission-copy.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer copyStore.Close()
	counts, err := follower.server.Store.CopyTo(t.Context(), copyStore)
	if err != nil || counts["game_participants"] != 1 {
		t.Fatal("bare guest did not persist its own authenticated participation", counts["game_participants"], err)
	}
	auxiliaryJoin, err := ParseSelectedAccountJoin(requests["native_guest_auxiliary_join"].Body)
	if err != nil {
		t.Fatal(err)
	}
	auxiliaryJoin = missionGroupJoinIdentity(t, follower, auxiliaryJoin, 2)
	auxiliary := admitMissionGroupNativePrimary(t, follower, "guest-auxiliary", auxiliaryJoin)
	if auxiliary.selectedCore.Role != SelectedAccountCurrentWorldStream || view.sockets[0] != guest || auxiliary.selectedCore.MissionGroupSlot != 1 || auxiliary.selectedCore.MissionRoomKey == "primary" {
		t.Fatal("subsequent service selection replaced the guest primary instead of opening its world manager")
	}
}

func TestMissionGroupBareGuestRejectsUnreservedStaleForeignAndWrongMain(t *testing.T) {
	t.Parallel()
	for _, negative := range []string{"unreserved", "stale-selection", "foreign-token", "wrong-main", "unreserved-nonce"} {
		t.Run(negative, func(t *testing.T) {
			leader, follower, template, reservation := newMissionGroupPair(t)
			host := admitMissionGroupNativePrimary(t, leader, "host-primary", missionGroupJoinIdentity(t, leader, template, 1))
			join := missionGroupJoinIdentity(t, follower, template, 2)
			join.ServiceToken = host.selectedCore.Join.ServiceToken
			if negative != "unreserved" {
				if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, reservation, 1, join.Identity)); err != nil {
					t.Fatal(err)
				}
			}
			owner := follower
			switch negative {
			case "stale-selection":
				follower.mu.Lock()
				_, err := follower.resourceActivity.selectActivity(warmindActivity)
				follower.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
			case "foreign-token":
				join.ServiceToken++
			case "wrong-main":
				owner = leader // Authentic leader credentials cannot claim the guest character.
			case "unreserved-nonce":
				join.Identity.ConnectionIdentity++
				join.Profile.ConnectionIdentity = resourcePointer(join.Identity.ConnectionIdentity)
			}
			stream := bareMissionTransport(t, owner, "bare-negative")
			if stream.associatedMain() != owner {
				t.Fatal("claimed identity influenced authenticated main resolution")
			}
			if err := stream.observeResourceJoin(t.Context(), bareMissionJoinRequest(t, join).Marshal()); err == nil {
				t.Fatal("unqualified direct C03 manufactured a primary service lease")
			}
			if stream.resourceServiceOwned || follower.missionInstance().sockets[0] != nil || host.selectedCore.MissionGroupSlot != 0 {
				t.Fatal("rejected direct C03 changed another account's primary ownership")
			}
		})
	}
}
