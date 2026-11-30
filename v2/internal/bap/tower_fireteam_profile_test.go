package bap

import (
	"bytes"
	"reflect"
	"testing"
)

func towerReservedFireteamProfileTrial(t *testing.T) (*towerInstance, *Session, *Session, SelectedAccountJoin, SelectedAccountRequest) {
	t.Helper()
	room, leader, follower, template, reservation := towerGuestFirstTrial(t)
	delete(room.directorMembers, follower)
	delete(room.members, follower)
	follower.sharedTower, follower.sharedTowerMain = nil, nil
	host, hostJoin := admitTowerNativeHostForTest(t, leader, template)
	join := towerNativeGuestJoinForTest(t, follower, template, 2, hostJoin.Identity.HardwareID)
	// Complete actual native C03s in the successful Oct17 pair and shared068
	// report mode0 on this in-progress Fireteam route, with the same host HW.
	// Ordinary public Director guest admission separately reports mode2.
	join.Profile.Unknown00 = resourcePointer(uint8(0))
	guest, request := towerAdmissionStream(t, follower, "reserved-fireteam-profile", join)
	reserve := missionGroupReservation(t, host, reservation, room.state.Groups, join.Identity)
	if handled, err := host.handleSharedTower(t.Context(), reserve, 1, 0); !handled || err != nil {
		t.Fatal("ordinary live-host C0c reservation failed", handled, err)
	}
	if err := guest.bindTowerFireteamGuest(t.Context(), request); err != nil {
		t.Fatal("own selected-character reservation binding failed", err)
	}
	if guest.sharedTower != room || guest.sharedTowerMain != follower || !room.members[follower] || room.directorMembers[follower] {
		t.Fatal("fireteam fixture did not bind through the actual non-Director route")
	}
	return room, host, guest, join, request
}

func TestSharedTowerReservedFireteamModeZeroAdmission(t *testing.T) {
	t.Parallel()
	room, host, guest, join, request := towerReservedFireteamProfileTrial(t)
	beforeRequest := bytes.Clone(request.Marshal())
	if handled, err := guest.handleSharedTower(t.Context(), request, 1, 0); !handled || err != nil {
		t.Fatal("authorized native mode0 fireteam join refused", handled, err)
	}
	admitted, ok := room.admissions[guest]
	if !ok || room.streams[guest] != 1 || room.world != host || len(room.streams) != 2 {
		t.Fatal("fireteam join did not retain the exact host/reserved slot")
	}
	if !reflect.DeepEqual(admitted.Profile, join.Profile) || !bytes.Equal(beforeRequest, request.Marshal()) {
		t.Fatal("fireteam admission rewrote the incoming native profile/request")
	}
	if !bytes.Equal(room.state.Owner, host.resourceJoin.Identity.HardwareID[:]) ||
		!bytes.Equal(room.state.Slots[1].Identity[:32], join.Identity.Marshal()[:32]) {
		t.Fatal("fireteam admission replaced owner or selected participant identity")
	}
	if handled, err := guest.handleSharedTower(t.Context(), request, 2, 0); !handled || err != nil {
		t.Fatal("exact repeated native mode0 join lost its existing admission", handled, err)
	}
}

func TestSharedTowerModeZeroDoesNotAuthorizeOtherRoutes(t *testing.T) {
	t.Parallel()
	for _, condition := range []string{"public-director", "wrong-host", "other-mode", "unreserved", "foreign-reservation", "occupied", "retired", "closed-host", "missing-member", "missing-host-slot", "invalid-host-slot"} {
		t.Run(condition, func(t *testing.T) {
			room, host, guest, join, request := towerReservedFireteamProfileTrial(t)
			main := guest.sharedTowerMain
			switch condition {
			case "public-director":
				room.directorMembers[main] = true
			case "wrong-host":
				owner := *join.Profile.HardwareID
				owner[0] ^= 1
				join.Profile.HardwareID = resourcePointer(owner)
			case "other-mode":
				join.Profile.Unknown00 = resourcePointer(uint8(1))
			case "unreserved":
				reserved := *room.state.Counters[1] &^ uint32(2)
				room.state.Counters[1] = &reserved
			case "foreign-reservation":
				room.state.Slots[1].Identity[31] ^= 1
			case "occupied":
				room.streams[&Session{id: "different-live-occupant"}] = 1
			case "retired":
				room.retired = true
			case "closed-host":
				host.closed.Store(true)
			case "missing-member":
				delete(room.members, main)
			case "missing-host-slot":
				delete(room.streams, host)
			case "invalid-host-slot":
				room.streams[host] = worldPlayerLimit("tower")
			}
			body, err := join.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			request = NewSelectedAccountRequest(request.ServiceToken, SAJoinRequest, body, 0)
			before := cloneMembershipDelta(room.state)
			_, _ = guest.handleSharedTower(t.Context(), request, 1, 0)
			// Missing readiness/reservation can remain pending. It must not
			// become an admission or mutate the host's membership either way.
			if _, ok := room.admissions[guest]; ok {
				t.Fatal("unauthorized mode0 route obtained an admission")
			}
			if _, ok := room.streams[guest]; ok || guest.selectedCoreOwned || !reflect.DeepEqual(room.state, before) {
				t.Fatal("refused/pending route changed the room or participant")
			}
		})
	}
}
