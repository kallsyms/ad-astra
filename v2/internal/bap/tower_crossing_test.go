package bap

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

type towerCrossingPublication struct {
	peer *Session
	rows []SelectedAccountResponse
}

func sharedCrossingRoom(t *testing.T) (*towerInstance, *Session, *Session) {
	t.Helper()
	registry := NewRegistry()
	server := &Server{Registry: registry, SharedTower: true}
	hostMain, guestMain := &Session{role: "main", server: server}, &Session{role: "main", server: server}
	makeStream := func(main *Session) *Session {
		return &Session{role: "activity", server: server, sharedTowerMain: main, outbound: make(chan outboundBatch, 8),
			conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	}
	host, guest := makeStream(hostMain), makeStream(guestMain)
	room := &towerInstance{host: hostMain, world: host, managed: true, members: map[*Session]bool{hostMain: true, guestMain: true}, streams: map[*Session]int{host: 0, guest: 1}}
	for _, main := range []*Session{hostMain, guestMain} {
		main.sharedTower, main.sharedTowerMain = room, main
	}
	registry.towers = []*towerInstance{room}
	room.state = initialSelectedAccountMembership(SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{HardwareID: [8]byte{7: 1}, CharacterKey: 11}})
	room.state.Slots[1] = newSelectedAccountGroup(SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{HardwareID: [8]byte{7: 2}, CharacterKey: 22}})
	mask := uint32(3)
	room.state.Counters = [3]*uint32{&mask, &mask, &mask}
	for slot, peer := range []*Session{host, guest} {
		peer.sharedTower = room
		ref := bubbleReference{Index: 24, Ordinal: 24, Hash: EmptyDefinitionHash}
		room.state.Slots[slot].Authority.Current = &worldReference{bubbleReference: ref}
		peer.towerBubble = towerBubbleState{tower: true, active: true, snapshotSent: true, current: &ref, admittedGroup: true, localGroup: slot, sensorOwner: 1}
		for _, index := range []int{2, 3, 64} {
			peer.towerBubble.sensorOwners[index] = bubbleSensorOwner{enabled: slot == 0, owner: 1, generation: 1}
		}
	}
	room.state.Members[0] = bubbleMember{Index: 24, Group: 0, Owner: 1, Unknown20: 3, Ready: true}
	return room, host, guest
}

func sharedCrossingRequest(t *testing.T, sender, host, guest *Session, kind SelectedAccountKind, body []byte, failScene bool) ([]towerCrossingPublication, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		handled, err := sender.handleSharedTower(ctx, NewSelectedAccountRequest(sender.serviceToken, kind, body, 0), 1, 0)
		if !handled && err == nil {
			err = errors.New("shared crossing escaped room owner")
		}
		done <- err
	}()
	var output []towerCrossingPublication
	write := func(peer *Session, batch outboundBatch) {
		rows := feedbackBatchRows(t, batch)
		peer.conn.(*storyPartialWriteConn).fail = false
		for _, row := range rows {
			if failScene && peer == sender && row.RowKind == SASensorAuthUpdate && len(row.Body) > 1000 {
				peer.conn.(*storyPartialWriteConn).fail = true
			}
		}
		_ = finishStoryBatch(peer, batch)
		output = append(output, towerCrossingPublication{peer: peer, rows: rows})
	}
	for {
		select {
		case batch := <-host.outbound:
			write(host, batch)
		case batch := <-guest.outbound:
			write(guest, batch)
		case err := <-done:
			return output, err
		case <-ctx.Done():
			t.Fatal("shared crossing timed out", ctx.Err())
		}
	}
}

func sharedCrossingAuthority(auth worldAuthority) []byte {
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, auth)
	return w.Bytes()
}

func assertSharedDestination(t *testing.T, output []towerCrossingPublication, sender *Session, want int) {
	t.Helper()
	scenes := 0
	for _, publication := range output {
		for _, row := range publication.rows {
			if row.RowKind != SASensorAuthUpdate || len(row.Body) <= 1000 {
				continue
			}
			if publication.peer != sender {
				t.Fatal("crossing reset another player's scene")
			}
			scenes++
			records, err := readInitialSensorRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			for key := range records {
				if key.Key == 0x40aebf90 || key.Key == 0xf2d88bd0 {
					t.Fatal("crossing reset activity-wide authority")
				}
			}
		}
	}
	if scenes != want {
		t.Fatal("destination publication count", scenes, want)
	}
}

func TestSharedTowerHostAndGuestCrossingRetainOtherPlayers(t *testing.T) {
	t.Parallel()
	for _, hostMoves := range []bool{false, true} {
		t.Run(map[bool]string{false: "guest", true: "host"}[hostMoves], func(t *testing.T) {
			room, host, guest := sharedCrossingRoom(t)
			mover, slot := guest, 1
			if hostMoves {
				mover, slot = host, 0
			}
			ref := &worldReference{bubbleReference: bubbleReference{Index: 16, Ordinal: 16, Hash: EmptyDefinitionHash}}
			for _, auth := range []worldAuthority{{Requested: ref, State: resourcePointer(int8(3))}, {Current: ref, Requested: &worldReference{bubbleReference: bubbleReference{Index: -1}}}} {
				output, err := sharedCrossingRequest(t, mover, host, guest, SAClientAuthoritativeDataUpdate, sharedCrossingAuthority(auth), false)
				if err != nil {
					t.Fatal(err)
				}
				want := 0
				if auth.Current != nil {
					want = 1
				}
				assertSharedDestination(t, output, mover, want)
			}
			groupBits := map[int32]uint32{}
			for _, member := range room.state.Members {
				if member.Index >= 0 {
					groupBits[member.Index] = member.Unknown20
				}
			}
			if groupBits[16] != 1<<slot || groupBits[24] != 1<<(1-slot) || mover.towerBubble.current.Index != 16 || mover.towerBubble.sharedScene.Index != 16 {
				t.Fatal("shared crossing lost current scene or other participant", groupBits)
			}
			output, err := sharedCrossingRequest(t, mover, host, guest, SAClientAuthoritativeDataUpdate, sharedCrossingAuthority(worldAuthority{Current: ref}), false)
			if err != nil {
				t.Fatal(err)
			}
			assertSharedDestination(t, output, mover, 0)
		})
	}
}

func TestSharedTowerCrossingWaitsForMatchingSourcePurge(t *testing.T) {
	t.Parallel()
	for _, purgeFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "current-first", true: "purge-first"}[purgeFirst], func(t *testing.T) {
			_, host, guest := sharedCrossingRoom(t)
			if _, err := sharedCrossingRequest(t, host, host, guest, 0x20, authorityTestBody(3, 1, false), false); err != nil {
				t.Fatal(err)
			}
			purge := func(want int) {
				output, err := sharedCrossingRequest(t, host, host, guest, 0x1a, authorityTestPurge(1), false)
				if err != nil {
					t.Fatal(err)
				}
				assertSharedDestination(t, output, host, want)
			}
			if purgeFirst {
				purge(0)
			}
			ref := &worldReference{bubbleReference: bubbleReference{Index: 16, Ordinal: 16}}
			output, err := sharedCrossingRequest(t, host, host, guest, SAClientAuthoritativeDataUpdate, sharedCrossingAuthority(worldAuthority{Current: ref}), false)
			if err != nil {
				t.Fatal(err)
			}
			want := 0
			if purgeFirst {
				want = 1
			}
			assertSharedDestination(t, output, host, want)
			if !purgeFirst {
				purge(1)
			}
			purge(0)
			if host.towerBubble.pendingScene != nil || host.towerBubble.sensorOwners[3].enabled || !guest.towerBubble.sensorOwners[3].enabled || guest.towerBubble.sensorOwners[3].owner != 2 || guest.towerBubble.sensorOwners[3].generation != 2 {
				t.Fatal("crossing did not transfer released source to the remaining resident exactly once")
			}
		})
	}
}

func TestSharedTowerFailedSceneWriteDoesNotCompleteInitialization(t *testing.T) {
	t.Parallel()
	_, host, guest := sharedCrossingRoom(t)
	body := sharedCrossingAuthority(worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 16, Ordinal: 16}}})
	if _, err := sharedCrossingRequest(t, host, host, guest, SAClientAuthoritativeDataUpdate, body, true); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("scene write did not fail", err)
	}
	if host.towerBubble.sharedScene.Index != 24 {
		t.Fatal("failed write marked destination initialized")
	}
	output, err := sharedCrossingRequest(t, host, host, guest, SAClientAuthoritativeDataUpdate, body, false)
	if err != nil {
		t.Fatal(err)
	}
	assertSharedDestination(t, output, host, 1)
}

func TestSharedTowerMapAuthorityFollowsResidentWithoutDuplicateSimulation(t *testing.T) {
	t.Parallel()
	_, host, guest := sharedCrossingRoom(t)
	move := func(peer *Session, index int32) []towerCrossingPublication {
		t.Helper()
		body := sharedCrossingAuthority(worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: index, Ordinal: index}}})
		output, err := sharedCrossingRequest(t, peer, host, guest, SAClientAuthoritativeDataUpdate, body, false)
		if err != nil {
			t.Fatal(err)
		}
		return output
	}
	check := func(index int, owner uint64) {
		t.Helper()
		enabled := 0
		for _, peer := range []*Session{host, guest} {
			entry := peer.towerBubble.sensorOwners[index]
			if entry.owner != owner {
				t.Fatalf("map %d inconsistent owner %d, want %d", index, entry.owner, owner)
			}
			if entry.enabled {
				enabled++
			}
		}
		if enabled != 1 {
			t.Fatalf("map %d has %d simulators", index, enabled)
		}
	}
	output := move(guest, 16)
	check(2, 2)
	check(3, 1)
	check(64, 1)
	revoked, granted := false, false
	for _, publication := range output {
		for _, row := range publication.rows {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			header := readSensorHeader(newBubbleReader(row.Body))
			if header.Ownership != nil {
				if publication.peer == host && !header.Ownership.Changed[2] {
					revoked = true
				}
				if publication.peer == guest && header.Ownership.Changed[2] {
					if !revoked {
						t.Fatal("destination granted before previous owner revoked")
					}
					granted = true
				}
			}
			if publication.peer == guest && len(row.Body) > 1000 && !granted {
				t.Fatal("destination scene preceded map authority")
			}
		}
	}
	if !revoked || !granted {
		t.Fatal("missing ownership transfer")
	}
	// Entering an already simulated bubble preserves its resident owner.
	move(host, 16)
	check(2, 2)
	check(64, 1)
	// When that owner leaves, the remaining resident takes over, even though
	// the world host and the map's previous owner are different peers.
	move(guest, 24)
	check(2, 1)
	check(3, 2)
	check(64, 1)
	move(host, 24)
	check(3, 2)
	check(64, 1)
}

// This models the independent native acceptance rules: S2a/S18 require the
// immediately following byte epoch, whereas repeated S17 fragments may retain
// the current epoch. Claims remain private; epoch-only barriers do not claim.
func TestSharedTowerEntityEpochsAcrossInterleavedClaimsAndPurges(t *testing.T) {
	t.Parallel()
	room, host, guest := sharedCrossingRoom(t)
	for _, peer := range []*Session{host, guest} {
		peer.towerBubble.epoch = 254
	}
	epochs := map[*Session]byte{host: 254, guest: 254}
	steps := []struct {
		sender *Session
		kind   SelectedAccountKind
		body   []byte
	}{
		{host, 0x20, authorityTestBody(3, 1, false)},
		{guest, 0x19, authorityTestBody(2, 2, true)},
		{host, 0x19, authorityTestBody(3, 4, true)},
		{host, 0x1a, authorityTestPurge(1)},
		{guest, 0x1a, authorityTestPurge(2)},
		{host, 0x19, authorityTestBody(3, 8, true)},
		{guest, 0x1a, authorityTestPurge(2)},
	}
	for step, request := range steps {
		output, err := sharedCrossingRequest(t, request.sender, host, guest, request.kind, request.body, false)
		if err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
		for _, publication := range output {
			for _, row := range publication.rows {
				old := epochs[publication.peer]
				var epoch byte
				switch row.RowKind {
				case 0x2a:
					epoch = row.Body[0]
				case 0x18:
					epoch = byte(readMSBUintBits(row.Body, 3, 8))
				case 0x17:
					if publication.peer != request.sender {
						t.Fatal("entity claim broadcast to uninvolved peer")
					}
					epoch = row.Body[0]
					if epoch != old && epoch != old+1 {
						t.Fatalf("step %d: claim skipped epoch %d -> %d", step, old, epoch)
					}
					epochs[publication.peer] = epoch
					continue
				default:
					continue
				}
				if epoch != old+1 {
					t.Fatalf("step %d: kind %x skipped epoch %d -> %d", step, row.RowKind, old, epoch)
				}
				epochs[publication.peer] = epoch
			}
		}
		if epochs[host] != epochs[guest] || host.towerBubble.epoch != epochs[host] || guest.towerBubble.epoch != epochs[guest] || room.currentEntityEpoch() != epochs[host] {
			t.Fatalf("step %d: room/native/server epochs diverged: %v", step, epochs)
		}
	}
	if epochs[host] != 3 {
		t.Fatal("wrap/fragment/purge sequence", epochs[host])
	}
}
