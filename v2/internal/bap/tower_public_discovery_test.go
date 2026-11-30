package bap

import (
	"bytes"
	"testing"
)

func TestTowerPublicDiscoveryWaitsForActualHostBootstrapAndCurrent(t *testing.T) {
	t.Parallel()
	room, leader, follower, template, _ := towerGuestFirstTrial(t)
	delete(room.members, follower)
	delete(room.directorMembers, follower)
	follower.sharedTower, follower.sharedTowerMain = nil, nil
	leader.localOnlineName = "loaded-host"
	leader.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypeDirectorSelection, SelectionRaw: towerDirectorSelectionRaw})
	leader.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerSetup, PeerRecord: bytes.Repeat([]byte{1}, 60), PeerName: "loaded-host"})
	reservation := DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation}
	assertNotOffered := func(stage string) {
		t.Helper()
		probe := capacityTestPlayer(leader.server, 100)
		if response := probe.towerDirector(reservation); response != nil || probe.sharedTower == room || room.members[probe] {
			t.Fatalf("%s host was offered to a new public guest", stage)
		}
		probe.closeTowerGeneration()
	}
	assertNotOffered("unadmitted")
	join := towerNativeHostJoinForTest(t, leader, template, 1)
	host, request := towerAdmissionStream(t, leader, "discovery-host", join)
	host.bindTowerStream()
	if handled, err := host.handleSelectedAccountCore(t.Context(), request); !handled || err != nil {
		t.Fatal("ordinary host admission failed", err)
	}
	assertNotOffered("unbootstrapped")
	rows, err := host.publishSelectedAccountCore(NewSelectedAccountRequest(host.serviceToken, SASendClientHeartbeat, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := host.sendGeneratedAccountResponses(t.Context(), rows); err != nil {
		t.Fatal("ordinary host bootstrap failed", err)
	}
	if !room.bootstrapReady || room.scoreboard == nil {
		t.Fatal("ordinary host bootstrap did not retain its real prerequisites")
	}
	assertNotOffered("unloaded")
	current := worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 24, Index: 24, Hash: 0x811c9dc5, Kind: 0, Mode: 1}}}
	if handled, err := host.handleSelectedAccountCore(t.Context(), NewSelectedAccountRequest(host.serviceToken, SAClientAuthoritativeDataUpdate, sharedCrossingAuthority(current), 0)); !handled || err != nil {
		t.Fatal("ordinary host Current feedback failed", err)
	}
	follower.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypeDirectorSelection, SelectionRaw: towerDirectorSelectionRaw})
	want := BuildPeerDirectorStatus(reservation, leader.sharedTowerPeer, leader.sharedTowerName)
	if response := follower.towerDirector(reservation); !bytes.Equal(response, want) || follower.sharedTower != room || !room.members[follower] {
		t.Fatal("same real host was not offered after bootstrap and Current")
	}
	// A bound loading guest retains its generation even if the host temporarily
	// withdraws Current; the new-candidate policy must not rebind a poll.
	room.state.Slots[room.streams[host]].Authority.Current.Index = -1
	if response := follower.towerDirector(reservation); !bytes.Equal(response, want) || follower.sharedTower != room || len(leader.server.Registry.towers) != 1 {
		t.Fatal("existing guest poll lost its original room binding")
	}
}

func TestTowerPublicDiscoveryExcludesDeadRetiredAndUnadmittedHosts(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"host-closed", "world-closed", "retired", "missing-stream", "missing-identity", "missing-current", "negative-current", "host-not-member"} {
		t.Run(state, func(t *testing.T) {
			registry := NewRegistry()
			server := &Server{SharedTower: true, Registry: registry}
			reservation := DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation}
			host := capacityTestPlayer(server, 0)
			host.towerDirector(reservation)
			loadCapacityTestHost(t, host)
			room := host.sharedTower
			switch state {
			case "host-closed":
				host.closed.Store(true)
			case "world-closed":
				room.world.closed.Store(true)
			case "retired":
				room.retired = true
			case "missing-stream":
				delete(room.streams, room.world)
			case "missing-identity":
				room.state.Slots[0].Identity = nil
			case "missing-current":
				room.state.Slots[0].Authority.Current = nil
			case "negative-current":
				room.state.Slots[0].Authority.Current.Index = -1
			case "host-not-member":
				delete(room.members, host)
			}
			guest := capacityTestPlayer(server, 1)
			if response := guest.towerDirector(reservation); response != nil || guest.sharedTower == room || room.members[guest] {
				t.Fatal("ineligible public host was advertised", state)
			}
		})
	}
}
