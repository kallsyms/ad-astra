package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func nativeBareWorldRequests(t *testing.T) map[string]SelectedAccountRequest {
	t.Helper()
	raw, err := os.ReadFile("../../../captures/rpcs3/analysis/20261016-fireteam-launch-order/candidate10-bare-auxiliary-request-order.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Requests []struct {
			Name       string `json:"name"`
			PayloadHex string `json:"payload_hex"`
		}
		Events []struct {
			Connection int `json:"connection"`
			OuterID    int `json:"outer_id"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, event := range fixture.Events {
		if event.Connection == 8 && event.OuterID == int(MsgServiceSelectRequest) {
			t.Fatal("native bare auxiliary fixture gained a service selection")
		}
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

func bareWorldLeaseTrial(t *testing.T) (*Session, *Session, *Session, *Session, SelectedAccountJoin, SelectedAccountJoin, SelectedAccountRequest) {
	t.Helper()
	requests := nativeBareWorldRequests(t)
	hostAuxiliary, err := ParseSelectedAccountJoin(requests["native_host_auxiliary_join"].Body)
	if err != nil {
		t.Fatal(err)
	}
	guestAuxiliary, err := ParseSelectedAccountJoin(requests["native_guest_bare_auxiliary_join"].Body)
	if err != nil {
		t.Fatal(err)
	}
	if hostAuxiliary.ServiceToken != guestAuxiliary.ServiceToken {
		t.Fatal("native auxiliary guest does not claim its host manager token")
	}
	leader, follower, template, reservation := newMissionGroupPair(t)
	host := admitMissionGroupNativePrimary(t, leader, "host-primary", missionGroupJoinIdentity(t, leader, template, 1))
	guestJoin := missionGroupJoinIdentity(t, follower, template, 2)
	guestJoin.ServiceToken = host.selectedCore.Join.ServiceToken
	if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, reservation, 1, guestJoin.Identity)); err != nil {
		t.Fatal(err)
	}
	guest := bareMissionTransport(t, follower, "guest-primary")
	req := bareMissionJoinRequest(t, guestJoin)
	if err := guest.observeResourceJoin(t.Context(), req.Marshal()); err != nil {
		t.Fatal(err)
	}
	if err := guest.handleGeneratedStory(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	// Separate redacted artifacts use independent synthetic stable identities.
	// Bind both auxiliary shapes to the already authenticated primary aliases.
	hostAuxiliary = missionGroupJoinIdentity(t, leader, hostAuxiliary, 1)
	hostAuxiliary.Identity.HardwareID, hostAuxiliary.Identity.Unknown08 = host.selectedCore.Join.Identity.HardwareID, host.selectedCore.Join.Identity.Unknown08
	hostAuxiliary.Profile.HardwareID = resourcePointer(hostAuxiliary.Identity.HardwareID)
	guestAuxiliary = missionGroupJoinIdentity(t, follower, guestAuxiliary, 2)
	guestAuxiliary.Identity.HardwareID, guestAuxiliary.Identity.Unknown08 = guestJoin.Identity.HardwareID, guestJoin.Identity.Unknown08
	guestAuxiliary.Profile.HardwareID = resourcePointer(guestAuxiliary.Identity.HardwareID)
	return leader, follower, host, guest, hostAuxiliary, guestAuxiliary, requests["native_host_auxiliary_reserves_guest"]
}

func reserveBareWorldGuest(t *testing.T, host *Session, guest SelectedAccountJoin, template SelectedAccountRequest) {
	t.Helper()
	if err := host.handleGeneratedStory(t.Context(), missionGroupReservation(t, host, template, 1, guest.Identity)); err != nil {
		t.Fatal(err)
	}
}

func admitBareWorldGuest(t *testing.T, main *Session, name string, join SelectedAccountJoin) *Session {
	t.Helper()
	s := bareMissionTransport(t, main, name)
	req := bareMissionJoinRequest(t, join)
	if err := s.observeResourceJoin(t.Context(), req.Marshal()); err != nil {
		t.Fatal(err)
	}
	if err := s.handleGeneratedStory(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestMissionGroupBareAuxiliaryLeaseRetainsExactOverlappingManagers(t *testing.T) {
	t.Parallel()
	leader, follower, _, primary, hostJoin, guestJoin, reservation := bareWorldLeaseTrial(t)
	source := admitMissionGroupNativePrimary(t, leader, "host-source-world", hostJoin)
	target := admitMissionGroupNativePrimary(t, leader, "host-target-world", hostJoin)
	reserveBareWorldGuest(t, source, guestJoin, reservation)
	reserveBareWorldGuest(t, target, guestJoin, reservation)
	if source.selectedCore.Catalog != target.selectedCore.Catalog || source.selectedCore.MissionRoomKey == target.selectedCore.MissionRoomKey {
		t.Fatal("overlap fixture did not create distinct same-catalog managers")
	}
	// Both rooms reserve the identical full guest identity. Token provenance
	// selects target first, despite source's older unoccupied reservation.
	guestJoin.ServiceToken = target.selectedCore.Join.ServiceToken
	guestTarget := admitBareWorldGuest(t, follower, "guest-target-world", guestJoin)
	guestJoin.ServiceToken = source.selectedCore.Join.ServiceToken
	guestSource := admitBareWorldGuest(t, follower, "guest-source-world", guestJoin)
	for _, pair := range [][2]*Session{{source, guestSource}, {target, guestTarget}} {
		host, guest := pair[0], pair[1]
		lease := follower.activityServiceLeases[guest.id]
		if lease.Role != SelectedAccountCurrentWorldStream || guest.selectedCore.Role != lease.Role || lease.MissionRoomKey != host.selectedCore.MissionRoomKey ||
			guest.selectedCore.MissionRoomKey != lease.MissionRoomKey || guest.selectedCore.MissionGroupSlot != 1 || guest.selectedCore.MissionGroup != primary.selectedCore.MissionGroup {
			t.Fatal("bare auxiliary lease lost its exact manager or per-account role")
		}
	}
	if follower.missionInstance().sockets[0] != primary || !primary.resourceServiceOwned || follower.missionInstance().game != leader.missionInstance().game {
		t.Fatal("overlapping auxiliary admission replaced the private primary or common runtime")
	}
}

func TestMissionGroupBareAuxiliaryRejectsRetiredStaleAndOccupiedManagers(t *testing.T) {
	t.Parallel()
	for _, negative := range []string{"retired-manager", "stale-generation", "occupied-manager"} {
		t.Run(negative, func(t *testing.T) {
			leader, follower, _, primary, hostJoin, guestJoin, reservation := bareWorldLeaseTrial(t)
			host := admitMissionGroupNativePrimary(t, leader, "host-world", hostJoin)
			reserveBareWorldGuest(t, host, guestJoin, reservation)
			guestJoin.ServiceToken = host.selectedCore.Join.ServiceToken
			if negative == "occupied-manager" {
				_ = admitBareWorldGuest(t, follower, "existing-world-guest", guestJoin)
			}
			if negative == "retired-manager" {
				host.closed.Store(true)
			}
			stream := bareMissionTransport(t, follower, "rejected-world-guest")
			req := bareMissionJoinRequest(t, guestJoin)
			err := stream.observeResourceJoin(t.Context(), req.Marshal())
			if negative == "stale-generation" {
				if err != nil {
					t.Fatal("qualified manager claim failed before generation changed", err)
				}
				group := follower.missionInstance().group
				group.mu.Lock()
				group.rooms[host.selectedCore.MissionRoomKey].state.Groups++
				group.mu.Unlock()
				err = stream.handleGeneratedStory(t.Context(), req)
			}
			if err == nil || stream.selectedCore != nil || follower.missionInstance().sockets[0] != primary {
				t.Fatal("retired/stale/occupied manager changed live participant ownership")
			}
		})
	}
}
