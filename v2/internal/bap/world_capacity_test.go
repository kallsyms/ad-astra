package bap

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sync"
	"testing"
)

func TestWorldPlayerLimits(t *testing.T) {
	t.Parallel()
	for destination, want := range map[string]int{"tower": 16, "reef": 9, "cosmodrome": 9, "moon": 9, "venus": 9, "mars": 9, "dreadnaught": 9, "unknown": 16, "": 16} {
		if got := worldPlayerLimit(destination); got != want || got > maxWorldPlayers {
			t.Fatalf("%q: limit=%d, want=%d", destination, got, want)
		}
	}
}

func capacityTestPlayer(server *Server, n int) *Session {
	s := &Session{id: fmt.Sprintf("player-%d", n), role: "main", server: server}
	s.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypeDirectorSelection, SelectionRaw: towerDirectorSelectionRaw})
	s.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerSetup, PeerRecord: bytes.Repeat([]byte{byte(n + 1)}, 60), PeerName: s.id})
	return s
}

// Capacity tests start from explicitly loaded rooms. The real C03/bootstrap/
// Current transition is covered separately by the public discovery entry test.
func loadCapacityTestHost(t *testing.T, main *Session) {
	t.Helper()
	room := main.sharedTower
	if room == nil || room.host != main || room.world != nil {
		t.Fatal("capacity fixture did not create a fresh host room")
	}
	world := &Session{role: "activity", server: main.server, sharedTower: room, sharedTowerMain: main}
	room.world = world
	room.streams = map[*Session]int{world: 0}
	room.bootstrapReady = true
	room.scoreboard = &ActivityScoreboard{}
	room.state.Slots[0].Identity = bytes.Repeat([]byte{1}, 40)
	room.state.Slots[0].Authority = &worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 24}}}
}

func TestTowerCapacityWaterfallAndRetries(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	server := &Server{SharedTower: true, Registry: r}
	req := DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation}
	players := make([]*Session, 33)
	for i := range players {
		s := capacityTestPlayer(server, i)
		players[i] = s
		response := s.towerDirector(req)
		if len(r.towers) != i/16+1 || s.sharedTower != r.towers[i/16] {
			t.Fatalf("player %d did not waterfall into expected room", i+1)
		}
		if i%16 == 0 {
			if response != nil || s.sharedTower.host != s {
				t.Fatal("new room must bootstrap its own host")
			}
			loadCapacityTestHost(t, s)
		} else if !bytes.Equal(response, BuildPeerDirectorStatus(req, players[i/16*16].sharedTowerPeer, players[i/16*16].sharedTowerName)) {
			t.Fatal("guest received the wrong world's peer advertisement")
		}
	}
	for i, want := range []int{16, 16, 1} {
		if len(r.towers[i].members) != want {
			t.Fatalf("room %d: got %d members", i, len(r.towers[i].members))
		}
	}
	for _, s := range players {
		s.towerDirector(req)
	}
	if len(r.towers) != 3 {
		t.Fatal("repeated polls allocated extra worlds")
	}
	// Departing a guest frees its Director admission; first-fit reuses the older
	// room even though the newest room has more space (no load balancing).
	players[1].closeTowerGeneration()
	newcomer := capacityTestPlayer(server, 33)
	newcomer.towerDirector(req)
	if newcomer.sharedTower != r.towers[0] || len(r.towers[0].members) != 16 {
		t.Fatal("oldest available room not reused")
	}
	// Retiring one host must not retire unrelated overflow rooms.
	other := r.towers[1]
	players[0].closeTowerGeneration()
	if len(r.towers) != 2 || r.towers[0] != other || other.retired {
		t.Fatal("retirement affected another world")
	}
	players[1].closeTowerGeneration()
	if other.retired {
		t.Fatal("late old-world departure retired a different room")
	}
}

func TestTowerCapacityConcurrentAdmission(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	server := &Server{SharedTower: true, Registry: r}
	players := make([]*Session, 81)
	for i := range players {
		players[i] = capacityTestPlayer(server, i)
	}
	// Allocate six independent hosts before any is eligible for discovery,
	// then race the remaining guests against their real capacity limits.
	for _, host := range players[:6] {
		host.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation})
	}
	for _, host := range players[:6] {
		loadCapacityTestHost(t, host)
	}
	var wg sync.WaitGroup
	for _, s := range players[6:] {
		wg.Go(func() { s.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation}) })
	}
	wg.Wait()
	if len(r.towers) != 6 {
		t.Fatalf("got %d rooms for 81 players", len(r.towers))
	}
	total := 0
	for _, room := range r.towers {
		if len(room.members) > 16 {
			t.Fatal("concurrent admission overbooked room")
		}
		total += len(room.members)
	}
	if total != len(players) {
		t.Fatalf("lost admissions: got %d", total)
	}
}

func TestTowerCapacityPendingNativeRelease(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	server := &Server{SharedTower: true, Registry: r}
	req := DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation}
	host := capacityTestPlayer(server, 0)
	host.towerDirector(req)
	loadCapacityTestHost(t, host)
	room := host.sharedTower
	mask := uint32(0xffff)
	room.state.Counters[1] = &mask // disconnected native reservations still pending C0d
	guest := capacityTestPlayer(server, 1)
	guest.towerDirector(req)
	if guest.sharedTower == room {
		t.Fatal("advertised a room with no free native reservation slot")
	}
	mask &^= 1 << 1 // native release now acknowledged
	later := capacityTestPlayer(server, 2)
	later.towerDirector(req)
	if later.sharedTower != room {
		t.Fatal("released native slot was not reusable")
	}
}

func TestTowerCapacityCountsDepartedReservationsAndNewAdmissions(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	server := &Server{SharedTower: true, Registry: r}
	req := DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation}
	players := make([]*Session, 16)
	for i := range players {
		players[i] = capacityTestPlayer(server, i)
		players[i].towerDirector(req)
		if i == 0 {
			loadCapacityTestHost(t, players[i])
		}
	}
	room := players[0].sharedTower
	// Only host + first guest completed native reservations; the other fourteen
	// have Director seats. Losing the guest must retain its reserved seat until
	// C0d, not allow len(members)==15 to hide sixteen occupied/pending seats.
	reserved := uint32(3)
	room.state.Counters[1] = &reserved
	stream := &Session{sharedTowerMain: players[1]}
	room.streams[stream] = 1
	players[1].closeTowerGeneration()
	next := capacityTestPlayer(server, 16)
	next.towerDirector(req)
	if next.sharedTower == room {
		t.Fatal("departed native seat plus pending admissions overbooked the room")
	}
	reserved = 1
	later := capacityTestPlayer(server, 17)
	later.towerDirector(req)
	if later.sharedTower != room {
		t.Fatal("did not reuse acknowledged release")
	}
}

func TestTowerReservationsRespectPopulationLimit(t *testing.T) {
	t.Parallel()
	identity := func(n int) []byte { b := make([]byte, 40); binary.BigEndian.PutUint64(b, uint64(n)); return b }
	state := towerMembership{}
	state.Slots[0].Identity = identity(1)
	mask := uint32(1)
	state.Counters[1] = &mask
	ids := [][]byte{}
	for n := 2; n <= 16; n++ {
		ids = append(ids, identity(n))
	}
	d, err := reserveTowerPeers(state, 0, ids)
	if err != nil {
		t.Fatal(err)
	}
	if *d.Counters[1] != 0xffff || *state.Counters[1] != 1 {
		t.Fatal("incorrect or prematurely committed reservations")
	}
	mergeTowerMembership(&state, d)
	if _, err := reserveTowerPeers(state, 0, [][]byte{identity(17)}); err == nil {
		t.Fatal("used wire slot 16 for seventeenth player")
	}
	if _, err := reserveTowerPeers(state, 0, [][]byte{identity(16)}); err != nil {
		t.Fatal("existing reservation rejected at capacity:", err)
	}
	// Duplicate identities within a batch consume one slot, not multiple slots.
	state.Counters[1] = &mask
	d, err = reserveTowerPeers(state, 0, [][]byte{identity(2), identity(2)})
	if err != nil || *d.Counters[1] != 3 {
		t.Fatal("duplicate batch identity consumed multiple slots")
	}
	// Oversized batches are atomic, including their partial successful prefix.
	if _, err := reserveTowerPeers(state, 0, append(ids, identity(17))); err == nil || *state.Counters[1] != 1 {
		t.Fatal("overflow batch partially committed")
	}
	// Migration can put the host in another slot; reserve that slot even when
	// the reservation mask is absent, rather than allocate it to a guest.
	state = towerMembership{}
	d, err = reserveTowerPeers(state, 5, [][]byte{identity(2)})
	if err != nil || *d.Counters[1] != 33 || d.Slots[0].Identity == nil {
		t.Fatal("did not protect migrated host slot")
	}
}
