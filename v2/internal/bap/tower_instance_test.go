package bap

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"testing"
	"time"
)

func TestTowerHostDepartureClosesGeneration(t *testing.T) {
	r := NewRegistry()
	server := &Server{SharedTower: true, Registry: r}
	makeSession := func(id, role, host string) (*Session, net.Conn) {
		left, right := net.Pipe()
		t.Cleanup(func() { left.Close(); right.Close() })
		s := &Session{id: id, role: role, remote: host + ":1000", server: server, conn: left}
		r.register(s)
		return s, right
	}
	h, _ := makeSession("host", "main", "172.30.13.11")
	j, jpeer := makeSession("joiner", "main", "172.30.13.12")
	room := &towerInstance{host: h, members: map[*Session]bool{h: true, j: true}}
	h.sharedTower = room
	h.sharedTowerMain = h
	j.sharedTower = room
	j.sharedTowerMain = j
	r.towers = []*towerInstance{room}
	hs, _ := makeSession("host-world", "activity", "172.30.13.11")
	hs.bindTowerStream()
	js, jstream := makeSession("joiner-world", "activity", "172.30.13.12")
	js.bindTowerStream()
	unrelated, _ := makeSession("orbit", "main", "172.30.13.13")
	hs.closeTowerGeneration()
	for _, conn := range []net.Conn{jpeer, jstream} {
		conn.SetReadDeadline(time.Now().Add(time.Second))
		_, err := conn.Read(make([]byte, 1))
		if err != io.EOF {
			t.Fatalf("parallel stream not closed: %v", err)
		}
	}
	if len(r.towers) != 0 || !room.retired {
		t.Fatal("generation not retired")
	}
	next := &towerInstance{host: unrelated, members: map[*Session]bool{unrelated: true}}
	unrelated.sharedTower = next
	unrelated.sharedTowerMain = unrelated
	r.towers = []*towerInstance{next}
	// Queued disconnect callbacks for any old stream cannot touch its successor.
	h.closeTowerGeneration()
	j.closeTowerGeneration()
	js.closeTowerGeneration()
	if (len(r.towers) != 1 || r.towers[0] != next) || next.retired {
		t.Fatal("late disconnect retired next host")
	}
}

func TestTowerPeerDepartureKeepsHost(t *testing.T) {
	r := NewRegistry()
	server := &Server{SharedTower: true, Registry: r}
	h := &Session{id: "host", role: "main", server: server}
	j := &Session{id: "joiner", role: "main", server: server}
	a := &towerInstance{host: h, members: map[*Session]bool{h: true, j: true}}
	r.towers = []*towerInstance{a}
	j.sharedTower = a
	j.sharedTowerMain = j
	stream := &Session{server: server, sharedTower: a, sharedTowerMain: j}
	a.streams = map[*Session]int{stream: 1}
	active, reserved, recipients := uint32(3), uint32(3), uint32(3)
	a.state.Counters[0], a.state.Counters[1], a.state.Counters[2] = &active, &reserved, &recipients
	a.state.Slots[1].Identity = make([]byte, 40)
	a.state.Slots[1].Identity[0] = 1
	a.state.Members = []bubbleMember{{Index: 24, Unknown20: 3}}
	a.playerSense[1] = &towerPlayerSense{Sequence: 2}
	j.closeTowerGeneration()
	if (len(r.towers) != 1 || r.towers[0] != a) || a.retired || a.members[j] || !a.members[h] {
		t.Fatal("guest departure disrupted host")
	}
	if *a.state.Counters[0] != 1 || *a.state.Counters[1] != 3 || *a.state.Counters[2] != 1 || a.departed != 2 || len(a.streams) != 0 || a.playerSense[1] != nil || a.state.Members[0].Unknown20 != 1 || a.state.Slots[1].Identity[0] != 1 {
		t.Fatal("departed guest retained admission or sensing state")
	}
}

func TestTowerGuestBubbleRequestEnablesReplicationToGuest(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	connected, reserved, recipients := uint32(3), uint32(7), uint32(1)
	peer := &Session{outbound: make(chan outboundBatch, 1)}
	peer.sharedTowerMain = peer
	a := &towerInstance{streams: map[*Session]int{peer: 0}, members: map[*Session]bool{peer: true}}
	a.state.Counters = [3]*uint32{&connected, &reserved, &recipients}
	// The world host retains bubble ownership; slot 1 only requests to join it.
	a.state.Members = []bubbleMember{{Index: 24, Group: 0, Unknown20: 3}}
	a.state.Slots[0].Authority = &worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 24}}}
	d := towerMembership{}
	d.Slots[1].Authority = &worldAuthority{Requested: &worldReference{bubbleReference: bubbleReference{Index: 24}}}
	done := make(chan error, 1)
	go func() { done <- a.emitMembership(ctx, d) }()
	select {
	case batch := <-peer.outbound:
		batch.done <- nil
		response, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		m, ok := decodeTowerMembership(response.Body)
		if !ok || m.Counters[2] == nil || *m.Counters[2] != 3 {
			t.Fatal("guest did not become an entity recipient, or unjoined reservation was enabled")
		}
	case <-ctx.Done():
		t.Fatal("recipient update was not published")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	// A transient unset bubble must not destroy an established native view.
	a.state.Slots[1].Authority = &worldAuthority{}
	if a.state.enableRequestedRecipients() || *a.state.Counters[2] != 3 {
		t.Fatal("recipient gate did not remain latched until departure")
	}
}

func TestTowerBroadcastFailureClosesDestinationGenerationOnly(t *testing.T) {
	for _, hostFails := range []bool{false, true} {
		t.Run(map[bool]string{false: "guest", true: "host"}[hostFails], func(t *testing.T) {
			r := NewRegistry()
			server := &Server{SharedTower: true, Registry: r}
			host := &Session{id: "host", role: "main", server: server}
			guest := &Session{id: "guest", role: "main", server: server}
			a := &towerInstance{host: host, members: map[*Session]bool{host: true, guest: true}}
			r.towers = []*towerInstance{a}
			for _, s := range []*Session{host, guest} {
				s.sharedTower, s.sharedTowerMain = a, s
			}
			target := guest
			if hostFails {
				target = host
			}
			target.closed.Store(true)
			if err := a.publishToPeer(context.Background(), target, []SelectedAccountResponse{{RowKind: SAReplicateMembership}}); err != nil {
				t.Fatal(err)
			}
			if a.retired != hostFails || (len(r.towers) == 0) != hostFails {
				t.Fatal("broadcast failure retired the wrong generation")
			}
			if !hostFails && a.members[guest] {
				t.Fatal("failed guest remains admitted")
			}
		})
	}
}

func TestTowerHostIdentityUpdateBeforeGuestAdmission(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r := NewRegistry()
	server := &Server{SharedTower: true, Registry: r}
	host := &Session{role: "main", server: server}
	a := &towerInstance{host: host, members: map[*Session]bool{host: true}}
	r.towers = []*towerInstance{a}
	host.sharedTower, host.sharedTowerMain = a, host
	s := &Session{role: "activity", server: server, sharedTower: a, sharedTowerMain: host, outbound: make(chan outboundBatch, 1)}
	s.observeSharedTower(SelectedAccountResponse{RowKind: 4})
	a.state.Slots[0].Authority = &worldAuthority{Identity: map[int]uint64{7: 0x80000001}, Current: &worldReference{bubbleReference: bubbleReference{Index: 24}}}
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, worldAuthority{Identity: map[int]uint64{7: 0x80000002}})
	data := append(make([]byte, 4), w.Bytes()...)
	var trailer [4]byte
	copy(trailer[:], data[len(data)-4:])
	req := requestFromHistoricalCaptureParts([8]byte{}, SAClientAuthoritativeDataUpdate, data[:len(data)-4], trailer)
	result := make(chan error, 1)
	go func() {
		handled, err := s.handleSharedTower(ctx, req, 1, 0)
		if !handled && err == nil {
			err = io.ErrUnexpectedEOF
		}
		result <- err
	}()
	select {
	case batch := <-s.outbound:
		batch.done <- nil
		response, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		m, ok := decodeTowerMembership(response.Body)
		if !ok || m.Slots[0].Authority == nil || m.Slots[0].Authority.Identity[7] != 0x80000002 {
			t.Fatal("host identity revision not acknowledged before guest admission")
		}
	case <-ctx.Done():
		t.Fatal("no host identity acknowledgement")
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if a.state.Slots[0].Authority.Identity[7] != 0x80000002 || a.state.Slots[0].Authority.Current.Index != 24 || len(a.streams) != 1 {
		t.Fatal("joining snapshot lost host revision or existing bubble")
	}
}

func TestTowerDepartureAdvancesEpochBeforeRemovingRecipient(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	peer := &Session{outbound: make(chan outboundBatch, 1)}
	peer.towerBubble.epoch = 7
	peer.sharedTowerMain = peer
	a := &towerInstance{world: peer, streams: map[*Session]int{peer: 0}, members: map[*Session]bool{peer: true}, departed: 2}
	connected := uint32(1)
	reserved := uint32(3)
	a.state.Counters = [3]*uint32{&connected, &reserved, &connected}
	done := make(chan error, 1)
	go func() { done <- a.flushDepartures(ctx) }()
	for index, kind := range []SelectedAccountKind{0x2a, SAReplicateMembership, SASensorAuthUpdate, 0x1b} {
		select {
		case batch := <-peer.outbound:
			row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
			if err != nil {
				t.Fatal(err)
			}
			if row.RowKind != kind {
				t.Fatalf("message %d kind %x, want %x", index, row.RowKind, kind)
			}
			if index == 0 && !bytes.Equal(row.Body, []byte{8, 0}) {
				t.Fatalf("epoch body %x", row.Body)
			}
			if index == 1 {
				m, ok := decodeTowerMembership(row.Body)
				if !ok || m.Counters[1] == nil {
					t.Fatal("missing reservation state")
				}
				if *m.Counters[1] != 3 || m.Slots[1].Identity != nil || m.Slots[1].Authority.Identity[6] != 0x7fffffff {
					t.Fatal("invalidation released the reservation too early")
				}
			}
			batch.done <- nil
		case <-ctx.Done():
			t.Fatal("departure publication timed out")
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if peer.towerBubble.epoch != 8 || a.departed != 0 {
		t.Fatal("departure barrier was not retained")
	}
}

func TestTowerLastSurvivorKeepaliveUsesSharedHandler(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	registry := NewRegistry()
	server := &Server{SharedTower: true, Registry: registry}
	main := &Session{role: "main", server: server}
	peer := &Session{role: "activity", server: server, sharedTowerMain: main, outbound: make(chan outboundBatch, 1)}
	a := &towerInstance{host: main, world: peer, managed: true, streams: map[*Session]int{peer: 0}, members: map[*Session]bool{main: true}}
	main.sharedTower, main.sharedTowerMain, peer.sharedTower = a, main, a
	registry.towers = []*towerInstance{a}
	// The native selector is no longer zero after reconnect. Solo handling
	// rejects it, which used to stop keepalive responses after the guest left.
	req := SelectedAccountRequest{Kind: SAActivityClientKeepaliveRequest, Body: []byte{0, 0, 0, 2}}
	done := make(chan error, 1)
	go func() {
		handled, err := peer.handleSharedTower(ctx, req, 20, 1)
		if !handled && err == nil {
			err = io.ErrUnexpectedEOF
		}
		done <- err
	}()
	select {
	case batch := <-peer.outbound:
		row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind != SASensorAuthUpdate {
			t.Fatalf("keepalive response kind %x", row.RowKind)
		}
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal("last survivor received no keepalive response")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestTowerHostMigrationPreservesSurvivorSlotAndPublishesNewOwner(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	registry := NewRegistry()
	server := &Server{SharedTower: true, Registry: registry}
	oldMain := &Session{server: server, role: "main"}
	newMain := &Session{server: server, role: "main"}
	oldWorld := &Session{server: server, role: "activity", sharedTowerMain: oldMain}
	newWorld := &Session{server: server, role: "activity", sharedTowerMain: newMain, outbound: make(chan outboundBatch, 1)}
	a := &towerInstance{host: oldMain, world: oldWorld, managed: true, members: map[*Session]bool{oldMain: true, newMain: true}, streams: map[*Session]int{oldWorld: 0, newWorld: 1}}
	registry.towers = []*towerInstance{a}
	for _, s := range []*Session{oldMain, newMain, oldWorld, newWorld} {
		s.sharedTower = a
	}
	oldMain.sharedTowerMain = oldMain
	newMain.sharedTowerMain = newMain
	mask := uint32(3)
	a.state.Counters = [3]*uint32{&mask, &mask, &mask}
	a.state.Groups = 1
	for i := 0; i < 2; i++ {
		a.state.Slots[i].Identity = make([]byte, 40)
		a.state.Slots[i].Identity[0] = byte(i + 1)
		a.state.Slots[i].Identity[31] = byte(i + 1)
		a.state.Slots[i].Authority = &worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 24, Mode: 1}}}
	}
	a.state.Owner = append([]byte(nil), a.state.Slots[0].Identity[:8]...)
	a.state.Members = make([]bubbleMember, 40)
	for i := range a.state.Members {
		a.state.Members[i].Index = -1
	}
	a.state.Members[0] = bubbleMember{Index: 24, Group: 0, Owner: 1, Unknown20: 3, Flags: 1, Ready: true}
	a.state.Load = make([]byte, 12)
	oldMain.closeTowerGeneration()
	if a.retired || a.host != newMain || a.world != newWorld || a.streams[newWorld] != 1 || a.members[oldMain] {
		t.Fatal("host migration disrupted surviving session")
	}
	done := make(chan error, 1)
	go func() { done <- a.flushDepartures(ctx) }()
	foundOwner := false
	for _, kind := range []SelectedAccountKind{0x2a, SAReplicateMembership, SASensorAuthUpdate, 0x1b} {
		select {
		case batch := <-newWorld.outbound:
			row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
			if err != nil {
				t.Fatal(err)
			}
			if row.RowKind != kind {
				t.Fatalf("kind %x want %x", row.RowKind, kind)
			}
			if kind == SAReplicateMembership && !foundOwner {
				m, ok := decodeTowerMembership(row.Body)
				if !ok || m.Groups != 2 || !bytes.Equal(m.Owner, a.state.Slots[1].Identity[:8]) || m.Slots[1].Authority.Identity[0] != 3 || m.Members[0].Group != 1 {
					t.Fatalf("invalid migrated membership: %+v", m)
				}
				foundOwner = true
			}
			batch.done <- nil
		case <-ctx.Done():
			t.Fatal("migration publication timed out")
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !foundOwner {
		t.Fatal("missing new owner")
	}
	oldWorld.closeTowerGeneration()
	if a.retired || a.host != newMain {
		t.Fatal("late old-host close retired migrated world")
	}
}

func TestTowerReleaseWaitsForHostRequest(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	host := &Session{outbound: make(chan outboundBatch, 1)}
	host.sharedTowerMain = host
	connected, reserved := uint32(1), uint32(3)
	a := &towerInstance{world: host, streams: map[*Session]int{host: 0}, members: map[*Session]bool{host: true}}
	a.state.Counters = [3]*uint32{&connected, &reserved, &connected}
	identity := make([]byte, 40)
	copy(identity, []byte{1, 2, 3, 4, 5, 6, 7, 8})
	a.state.Slots[1].Identity = identity
	reason := towerDisconnectRemoved
	a.state.Slots[1].DisconnectReason = &reason
	req := SelectedAccountRequest{Kind: SAReleasePeerReservation, Body: append(make([]byte, 8), identity[:8]...)}
	connected = 3
	if err := host.releaseTowerReservation(ctx, a, req); err != nil {
		t.Fatal(err)
	}
	if len(host.outbound) != 0 || *a.state.Counters[1] != 3 {
		t.Fatal("released a connected member")
	}
	connected = 1
	follower := &Session{}
	if err := follower.releaseTowerReservation(ctx, a, req); err != nil {
		t.Fatal("follower cache cleanup disconnected it", err)
	}
	if *a.state.Counters[1] != 3 || len(host.outbound) != 0 {
		t.Fatal("follower revoked host reservation")
	}
	done := make(chan error, 1)
	go func() { done <- host.releaseTowerReservation(ctx, a, req) }()
	select {
	case batch := <-host.outbound:
		row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		m, ok := decodeTowerMembership(row.Body)
		if !ok || m.Counters[1] == nil || *m.Counters[1] != 1 || !bytes.Equal(m.Slots[1].Identity, make([]byte, 40)) || m.Slots[1].Authority.Identity[6] != 0x80000000 {
			t.Fatal("release did not restore reusable slot")
		}
		if m.Slots[1].DisconnectReason == nil || *m.Slots[1].DisconnectReason != towerDisconnectNone {
			t.Fatal("release retained peer termination reason")
		}
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal("no release response")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := host.releaseTowerReservation(ctx, a, req); err != nil {
		t.Fatal(err)
	}
	if len(host.outbound) != 0 {
		t.Fatal("duplicate release republished")
	}
}

// Joining a nearby player's fireteam first leaves the current activity. That
// must not close the main stream, and delayed cleanup must not remove a rejoin.
func TestTowerGracefulLeavePreservesMainAndAllowsRejoin(t *testing.T) {
	r := NewRegistry()
	server := &Server{SharedTower: true, Registry: r}
	makeSession := func(id, role, address string) (*Session, net.Conn) {
		left, right := net.Pipe()
		t.Cleanup(func() { left.Close(); right.Close() })
		s := &Session{id: id, role: role, remote: address + ":1000", server: server, conn: left}
		r.register(s)
		return s, right
	}
	host, hostWire := makeSession("host", "main", "127.0.0.1")
	guest, guestWire := makeSession("guest", "main", "127.0.0.2")
	activity, activityWire := makeSession("old-activity", "activity", "127.0.0.2")
	room := &towerInstance{host: host, members: map[*Session]bool{host: true, guest: true}, streams: map[*Session]int{activity: 1}}
	r.towers = []*towerInstance{room}
	host.sharedTower, host.sharedTowerMain = room, host
	guest.sharedTower, guest.sharedTowerMain = room, guest
	activity.bindTowerStream()
	activity.leaveSharedTower()
	activity.closeTowerGeneration()
	activity.conn.Close()
	activityWire.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := activityWire.Read(make([]byte, 1)); err != io.EOF {
		t.Fatalf("old activity remains open: %v", err)
	}
	for _, wire := range []net.Conn{hostWire, guestWire} {
		wire.SetReadDeadline(time.Now().Add(10 * time.Millisecond))
		_, err := wire.Read(make([]byte, 1))
		if e, ok := err.(net.Error); !ok || !e.Timeout() {
			t.Fatalf("main connection closed: %v", err)
		}
	}
	if guest.sharedTower != nil || guest.sharedTowerMain != nil || room.members[guest] || room.retired {
		t.Fatal("departure retained admission or retired survivor")
	}
	if room.departed != 2 {
		t.Fatal("graceful leave did not queue native peer termination")
	}
	// Rejoin the SAME room before the old socket's deferred close callback runs.
	guest.sharedTower, guest.sharedTowerMain = room, guest
	room.members[guest] = true
	next, _ := makeSession("new-activity", "activity", "127.0.0.2")
	next.bindTowerStream()
	room.streams[next] = 1
	activity.closeTowerGeneration()
	if !room.members[guest] || next.sharedTower != room || guest.sharedTower != room {
		t.Fatal("late cleanup removed the new admission")
	}
}

func TestTowerDeparturePublishesTermination(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	host := &Session{outbound: make(chan outboundBatch, 1)}
	host.sharedTowerMain = host
	connected, reserved := uint32(1), uint32(3)
	a := &towerInstance{world: host, streams: map[*Session]int{host: 0}, members: map[*Session]bool{host: true}, departed: 2}
	a.state.Counters = [3]*uint32{&connected, &reserved, &connected}
	a.state.Load = make([]byte, 12)
	a.state.Members = make([]bubbleMember, 40)
	for i := range a.state.Members {
		a.state.Members[i].Index = -1
	}
	done := make(chan error, 1)
	go func() { done <- a.flushDepartures(ctx) }()
	found := false
	for {
		select {
		case batch := <-host.outbound:
			for _, message := range batch.messages {
				row, err := ParseSelectedAccountResponse(message.payload)
				if err != nil {
					t.Fatal(err)
				}
				if row.RowKind == SAReplicateMembership {
					m, ok := decodeTowerMembership(row.Body)
					if !ok || m.Slots[1].DisconnectReason == nil || *m.Slots[1].DisconnectReason != towerDisconnectRemoved || m.Counters[1] == nil || *m.Counters[1] != 3 {
						t.Fatal("missing termination with retained reservation")
					}
					found = true
				}
			}
			batch.done <- nil
		case err := <-done:
			if err != nil || !found || a.departed != 0 {
				t.Fatal("departure publication failed", err)
			}
			return
		case <-ctx.Done():
			t.Fatal("departure publication timed out")
		}
	}
}

func TestSharedTowerInformationalRequestsRemainWithAdmittedOwner(t *testing.T) {
	for _, kind := range []SelectedAccountKind{SAConnectivityFailure, SAReportLagSwitch, SAConnectionQualityReport, SARefreshInspirations} {
		t.Run(fmt.Sprintf("kind-%02x", kind), func(t *testing.T) {
			registry := NewRegistry()
			server := &Server{SharedTower: true, Registry: registry}
			host := &Session{role: "main", server: server}
			main := &Session{role: "main", server: server}
			peer := &Session{role: "activity", server: server, sharedTowerMain: main,
				selectedCoreOwned: true, outbound: make(chan outboundBatch, 1)}
			room := &towerInstance{host: host, managed: true,
				members: map[*Session]bool{host: true, main: true}, streams: map[*Session]int{peer: 1}}
			main.sharedTower, main.sharedTowerMain, peer.sharedTower = room, main, room
			registry.towers = []*towerInstance{room}
			request := NewSelectedAccountRequest([8]byte{}, kind, make([]byte, 4), 1)
			if err := peer.handleSelectedAccount(context.Background(), Plaintext{Payload: request.Marshal()}); err != nil {
				t.Fatalf("admitted shared peer disconnected on informational request: %v", err)
			}
			if peer.selectedCore != nil || len(peer.outbound) != 0 || room.state.Revision != 0 {
				t.Fatal("informational request created solo state or changed/published membership")
			}
			if kind == SARefreshInspirations {
				malformed := request
				malformed.Body = make([]byte, 3)
				if err := peer.handleSelectedAccount(context.Background(), Plaintext{Payload: malformed.Marshal()}); err == nil {
					t.Fatal("malformed shared inspiration refresh accepted")
				}
			}
			// A departed stream retains its generation binding but no admission.
			delete(room.streams, peer)
			delete(room.members, main)
			if err := peer.handleSelectedAccount(context.Background(), Plaintext{Payload: request.Marshal()}); err == nil {
				t.Fatal("departed stream accepted an informational request")
			}
		})
	}
}
