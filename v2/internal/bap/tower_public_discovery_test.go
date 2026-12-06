package bap

import (
	"bytes"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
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

func TestOrbisTowerAdvertisesOnlyCompleteCurrentHostDescriptor(t *testing.T) {
	r := NewRegistry()
	server := &Server{SharedTower: true, Registry: r, clientBuild: bapwire.ClientBuildOrbis56578}
	reservation := DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation}
	host := capacityTestPlayer(server, 0)
	host.towerDirector(reservation)
	loadCapacityTestHost(t, host)
	room := host.sharedTower
	bareGuest := capacityTestPlayer(server, 1)
	if response := bareGuest.towerDirector(reservation); response != nil || room.members[bareGuest] {
		t.Fatal("Orbis host with only a base record was advertised")
	}
	host.localOnlineName = "TowerHost"
	server.authenticated = true
	descriptor := worldwire.JoinDescriptor{Peer: liveTestPeer(33), Unknown3C: [18]byte{42, 63, 89}}
	original := descriptor.Marshal()
	host.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerSetup,
		PeerRecord: descriptor.Peer.Marshal(), PeerJoinDescriptor: &descriptor, PeerName: "untrusted"})
	descriptor.Unknown3C[0]++
	guest := capacityTestPlayer(server, 2)
	for range 2 {
		response := guest.towerDirector(reservation)
		if len(response) == 0 || !room.members[guest] {
			t.Fatal("native guest did not join published host")
		}
		body := roiStrikeDirectorNestedFields(t, response[2:], 3)
		peer := roiStrikeDirectorNestedFields(t, body, 1)
		envelope := roiStrikeDirectorNestedFields(t, peer, 1)
		record := roiStrikeDirectorNestedFields(t, envelope, 1)
		name := roiStrikeDirectorNestedFields(t, peer, 2)
		if !bytes.Equal(record, original) || string(name) != host.localOnlineName {
			t.Fatal("reservation omitted the host's native envelope or authenticated name")
		}
	}
	legacy := capacityTestPlayer(&Server{SharedTower: true, Registry: r}, 3)
	if response := legacy.towerDirector(reservation); response != nil || room.members[legacy] {
		t.Fatal("archival fixture cross-joined a native Tower")
	}
}
