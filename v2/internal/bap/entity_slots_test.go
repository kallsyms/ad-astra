package bap

import (
	"bytes"
	"testing"
)

func TestSoloTowerReturnsSlotsToSharedPoolBeforeGuestJoins(t *testing.T) {
	t.Parallel()
	registry := NewRegistry()
	server := &Server{SharedTower: true, Registry: registry}
	main := &Session{role: "main", server: server}
	peer := &Session{role: "activity", server: server, sharedTowerMain: main}
	room := &towerInstance{host: main, world: peer, streams: map[*Session]int{peer: 0}, members: map[*Session]bool{main: true}}
	main.sharedTower, main.sharedTowerMain, peer.sharedTower = room, main, room
	registry.towers = []*towerInstance{room}
	grant, err := room.allocateEntities(peer, [3]int{100, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(peer.serviceToken, SAFreeEntityIndices, grant, 0)
	if handled, err := peer.handleSharedTower(t.Context(), request, 1, 0); !handled || err != nil {
		t.Fatal("solo host return bypassed the shared pool", handled, err)
	}
	if room.allocated != ([entityMaskBytes]byte{}) || len(room.entityOwners) != 0 {
		t.Fatal("solo return left slots reserved for a later guest")
	}
}

func TestTowerReturnsUnusedEntitySlotsAcrossChurn(t *testing.T) {
	t.Parallel()
	host, guest := &Session{}, &Session{}
	room := &towerInstance{streams: map[*Session]int{host: 0, guest: 1}}
	hostGrant, err := room.allocateEntities(host, [3]int{100, 0, 0})
	if err != nil {
		t.Fatal(err)
	}
	for range 100 {
		grant, err := room.allocateEntities(guest, [3]int{100, 50, 25})
		if err != nil {
			t.Fatal("join churn exhausted returned indices", err)
		}
		for i := range grant {
			if grant[i]&hostGrant[i] != 0 {
				t.Fatal("guest reused resident host allocation")
			}
		}
		request := NewSelectedAccountRequest(guest.serviceToken, SAFreeEntityIndices, grant, 0)
		for range 2 {
			if handled, err := guest.updateSharedTower(t.Context(), room, request); !handled || err != nil {
				t.Fatal("unused-slot return was not handled idempotently", handled, err)
			}
		}
		if !bytes.Equal(room.allocated[:], hostGrant) || len(room.entityOwners) != 1 {
			t.Fatal("return changed a resident allocation or retained an empty owner")
		}
	}
	before := room.allocated
	if _, err := guest.updateSharedTower(t.Context(), room, NewSelectedAccountRequest(guest.serviceToken, SAFreeEntityIndices, hostGrant, 0)); err == nil || room.allocated != before {
		t.Fatal("guest freed another manager's slots")
	}
	if _, err := guest.updateSharedTower(t.Context(), room, NewSelectedAccountRequest(guest.serviceToken, SAFreeEntityIndices, hostGrant[:100], 0)); err == nil || room.allocated != before {
		t.Fatal("truncated return changed allocation")
	}
}

func TestMissionEntityReturnsCannotFreeAnotherParticipant(t *testing.T) {
	t.Parallel()
	_, room, host, guest := sharedMissionWorldForTest(t)
	hostGrant, err := host.updateSelectedEntitySlotsLocked(host.selectedCore.MissionGroup, 100, EntitySlotMask{})
	if err != nil {
		t.Fatal(err)
	}
	for range 100 {
		grant, err := guest.updateSelectedEntitySlotsLocked(guest.selectedCore.MissionGroup, 100, EntitySlotMask{})
		if err != nil {
			t.Fatal(err)
		}
		if handled, err := guest.updateSelectedEntitySlots(t.Context(), NewSelectedAccountRequest(guest.serviceToken, SAFreeEntityIndices, grant, 0)); !handled || err != nil {
			t.Fatal("mission return failed", handled, err)
		}
	}
	before := room.allocated
	if _, err := guest.updateSelectedEntitySlots(t.Context(), NewSelectedAccountRequest(guest.serviceToken, SAFreeEntityIndices, hostGrant, 0)); err == nil || room.allocated != before {
		t.Fatal("mission guest freed host allocation")
	}
}
