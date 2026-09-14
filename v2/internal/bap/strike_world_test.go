package bap

import (
	"context"
	"encoding/binary"
	"testing"
	"time"
)

func TestStrikeGuestSensorMapRetainsTopology(t *testing.T) {
	for _, world := range []int{1, 2} {
		a := &activityInstance{kind: "devils-lair"}
		server := &Server{ExperimentalStrikePeers: true}
		host := &Session{server: server, activity: a, restorationSocket: world}
		guest := &Session{server: server, activity: a, restorationSocket: world, strikeGuest: true}
		a.strikeAdmission[world-1].host = host
		name := "strike-setup"
		if world == 2 {
			name = "strike-secondary-setup"
		}
		for _, row := range loadSelectedAccountBurstFixtureForTest(t, name).Responses {
			host.restorationWire().observe(row)
		}
		expected := *host.restorationWire()
		if !expected.sensorCountPresent || expected.sensorCount != 0x80000016 {
			t.Fatal("missing strike topology", world)
		}
		var observed towerBubbleState
		observed.observeSensorMap(guest.strikeGuestSensorMap())
		if !observed.sensorCountPresent || observed.sensorCount != expected.sensorCount {
			t.Fatal("guest bootstrap omitted topology", world)
		}
		for i, owner := range expected.sensorOwners {
			owner.enabled = false
			if observed.sensorOwners[i] != owner {
				t.Fatal("guest changed owner or became authoritative", world, i)
			}
		}
		before := observed
		observed.observeSensorMap([]byte{0, 0x80})
		if observed.sensorCount != before.sensorCount || observed.sensorCountPresent != before.sensorCountPresent {
			t.Fatal("truncated map mutated count")
		}
	}
}

func TestStrikeSharedSnapshotContainsLiveCrossStreamReferences(t *testing.T) {
	registry := NewRegistry()
	server := &Server{Registry: registry, ExperimentalStrikePeers: true, RequireAuthentication: true}
	a := &activityInstance{kind: "devils-lair"}
	var sessions [2]*Session
	for i, name := range []string{"strike-setup", "strike-secondary-setup"} {
		f := loadSelectedAccountBurstFixtureForTest(t, name)
		req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
		if err != nil {
			t.Fatal(err)
		}
		binary.BigEndian.PutUint64(req.ServiceToken[:], 0x1234567800000001+uint64(i))
		s := &Session{id: name, role: "activity", server: server, activity: a, restorationSocket: i + 1,
			authenticatedAccountID: "host", restorationSelected: true, serviceToken: req.ServiceToken}
		s.noteSelectedAccountSetup(f.CapturedRequestPayload, req.Marshal())
		sessions[i] = s
		registry.register(s)
	}
	for i, names := range [][]string{{"strike-setup", "strike-authority-2", "strike-authority-3", "strike-authority-4", "strike-admission-peer", "strike-authority-5", "strike-member-7", "strike-peer-confirm", "strike-handoff", "strike-member-9"}, {"strike-secondary-setup", "strike-secondary-init"}} {
		s := sessions[i]
		for _, name := range names {
			f := loadSelectedAccountBurstFixtureForTest(t, name)
			rows := s.rewriteSelectedAccountResponsesWithSetup(f.Responses)
			s.rewriteRestorationSharedState(rows)
		}
	}
	private, public := a.strikeAdmission[0].membership.Slots[0].Authority, a.strikeAdmission[1].membership.Slots[0].Authority
	if private.Current == nil || private.Current.Peer == nil || private.Current.Peer.Owner != binary.BigEndian.Uint64(sessions[1].serviceToken[:]) {
		t.Fatal("private snapshot retained captured public peer identity", private.Current)
	}
	if public.Identity[3] != binary.BigEndian.Uint64(sessions[0].serviceToken[:]) {
		t.Fatalf("public snapshot retained captured private activity: %x", public.Identity[3])
	}
}

func TestStrikePlayerSlotsUseEachWorldScene(t *testing.T) {
	for _, world := range []int{1, 2} {
		name := "strike-heartbeat-2"
		if world == 2 {
			name = "strike-secondary-init"
		}
		key, first := strikePlayerLayout(world)
		keys := [20]uint64{0x2000000000000111, 0x2000000000000222}
		found := false
		for _, row := range loadSelectedAccountBurstFixtureForTest(t, name).Responses {
			if row.RowKind != SASensorAuthUpdate || len(row.Body) < 6 || row.Body[1]&0x80 != 0 {
				continue
			}
			for _, only := range []int{-1, 1} {
				body, err := worldPlayerScene(row.Body, only, keys, [20]*towerPlayerSense{}, key, first)
				if err != nil {
					continue
				}
				found = true
				r := newBubbleReader(body)
				r.u(8)
				r.bit()
				r.u(32)
				if r.bit() != (only < 0) {
					t.Fatal("snapshot flag")
				}
				players := 0
				for r.bit() && r.err == nil {
					k, f, i := uint32(r.u(32)), int(r.u(7))-1, int(r.u(16))-32768
					bits := int(r.u(32))
					data := readOpaqueBits(r, bits)
					if k == key && f == 12 && i >= first && i < first+2 {
						if readMSBUintBits(data, 112, 64) != keys[i-first] {
							t.Fatal("wrong character assignment", world, i)
						}
						if only >= 0 && (i != first+only || bits != 244) {
							t.Fatal("partial update includes other player/sense")
						}
						players++
					}
				}
				expectedPlayers := 1
				if only < 0 {
					expectedPlayers = 2
				}
				if !r.padding() || players != expectedPlayers {
					t.Fatal("invalid projected scene", world, only, players)
				}
			}
		}
		if !found {
			t.Fatal("fixture has no player scene", world)
		}
	}
}

func TestStrikeAdmittedGuestSurvivesSoloBootstrap(t *testing.T) {
	a := strikeAdmissionFixture(t)
	guest := &Session{}
	a.guests = map[*Session]int{guest: 1}
	id := strikeTestIdentity(2)
	binary.BigEndian.PutUint64(id[24:32], 0x2000000000000222)
	a.reserved[1] = id
	a.membership.Slots[1].Identity = id
	a.membership.Slots[1].Authority = &worldAuthority{Identity: map[int]uint64{0: 2}, Requested: &worldReference{bubbleReference: bubbleReference{Index: 0}}}
	connected := uint32(3)
	a.membership.Counters[0] = &connected
	for _, row := range loadSelectedAccountBurstFixtureForTest(t, "strike-handoff").Responses {
		a.bootstrap(row)
	}
	if *a.membership.Counters[0] != 3 || a.characters()[1] != 0x2000000000000222 || a.membership.Slots[1].Authority.Identity[0] != 2 {
		t.Fatal("solo handoff erased guest")
	}
}

func TestStrikeGuestRefreshResendsFullScene(t *testing.T) {
	a := &activityInstance{kind: "devils-lair"}
	s := &Session{server: &Server{ExperimentalStrikePeers: true}, activity: a, restorationSocket: 2,
		strikeGuest: true, strikeSceneReady: true, strikeSceneSent: true, outbound: make(chan outboundBatch, 1)}
	w := &a.strikeAdmission[1]
	for _, row := range loadSelectedAccountBurstFixtureForTest(t, "strike-secondary-init").Responses {
		if row.RowKind == SASensorAuthUpdate && len(row.Body) > 20000 {
			w.scene = row.Body
		}
	}
	if len(w.scene) == 0 {
		t.Fatal("missing public snapshot")
	}
	s.restorationWire().sensorSequence = 100
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := s.handleStrikeWorld(ctx, w, strikeSchemaRequest(SAActivityClientRequestRefresh, make([]byte, 8)))
		done <- err
	}()
	select {
	case batch := <-s.outbound:
		if len(batch.messages) != 1 {
			t.Fatal("unexpected refresh batch")
		}
		row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil || row.RowKind != SASensorAuthUpdate || len(row.Body) < 20000 || bitAt(row.Body, 41) != 1 || readMSBUintBits(row.Body, 9, 32) <= 100 {
			t.Fatal("refresh did not resend a full snapshot with a fresh sequence", err)
		}
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal("refresh was ignored because a scene had already been sent")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestStrikeGuestBindingRequiresCohortAndReservation(t *testing.T) {
	for _, test := range []struct {
		name                      string
		cohort, reserved, retired bool
		want                      bool
	}{
		{"admitted", true, true, false, true}, {"other search", false, true, false, false},
		{"unreserved", true, false, false, false}, {"old launch", true, true, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			registry := NewRegistry()
			server := &Server{Registry: registry, ExperimentalStrikePeers: true, RequireAuthentication: true}
			a := &activityInstance{kind: "devils-lair", retired: test.retired}
			hostMain := &Session{id: "host-main", role: "main", server: server, activity: a, authenticatedAccountID: "host"}
			guestMain := &Session{id: "guest-main", role: "main", server: server, authenticatedAccountID: "guest"}
			host := &Session{id: "host", role: "activity", server: server, activity: a, restorationSocket: 1, authenticatedAccountID: "host"}
			old := &activityInstance{kind: "devils-lair"}
			guest := &Session{id: "guest", role: "activity", server: server, activity: old, restorationSocket: 1, authenticatedAccountID: "guest"}
			old.sockets[0] = guest
			registry.register(hostMain)
			registry.register(guestMain)
			registry.matchmaker.enter(hostMain, devilsLairSelection, time.Now())
			if test.cohort {
				registry.matchmaker.enter(guestMain, devilsLairSelection, time.Now())
			}
			a.strikeAdmission[0].host = host
			id := strikeTestIdentity(2)
			if test.reserved {
				a.strikeAdmission[0].reserved[1] = id
			}
			data := make([]byte, 52)
			copy(data[12:], id)
			data[51]++ // The completed C03 nonce differs from the reservation.
			if err := guest.bindStrikeGuest(strikeSchemaRequest(SAJoinRequest, data)); err != nil {
				t.Fatal(err)
			}
			if guest.strikeGuest != test.want {
				t.Fatal("binding", guest.strikeGuest)
			}
			if test.want {
				if guest.activity != a || old.sockets[0] != nil || a.strikeAdmission[0].guests[guest] != 1 {
					t.Fatal("binding did not detach provisional stream")
				}
				if host.restorationWire() == guest.restorationWire() {
					t.Fatal("guest shares host transport sequence state")
				}
			} else if guest.activity != old || old.sockets[0] != guest {
				t.Fatal("rejected binding changed launch")
			}
		})
	}
}

// Public C03 carries its already-connected private activity reference. The
// guest bootstrap must not reset it to a solo-template zero (run 4).
func TestStrikeJoinPreservesPrivateActivityIdentity(t *testing.T) {
	fixture := loadSelectedAccountBurstFixtureForTest(t, "strike-secondary-setup")
	req, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	_, data, ok := selectedAccountSchemaBody(req)
	if !ok {
		t.Fatal("schema")
	}
	writeMSBUintBits(data, 0x1a1, 4, 2)
	writeMSBUintBits(data, 0x5e8, 64, 0x123456789abcdef0)
	req = strikeSchemaRequest(SAJoinRequest, data)
	a := &activityInstance{kind: "devils-lair"}
	server := &Server{ExperimentalStrikePeers: true}
	host := &Session{server: server, activity: a, restorationSocket: 2}
	guest := &Session{server: server, activity: a, restorationSocket: 2, strikeGuest: true, outbound: make(chan outboundBatch, 2)}
	w := &a.strikeAdmission[1]
	w.host = host
	w.guests = map[*Session]int{guest: 1}
	for _, row := range fixture.Responses {
		w.bootstrap(row)
		host.restorationWire().observe(row)
	}
	// Even with a cached full public scene, C03 must finish without sending
	// that scene before the guest has announced its authority.
	for _, row := range loadSelectedAccountBurstFixtureForTest(t, "strike-secondary-init").Responses {
		if row.RowKind == SASensorAuthUpdate && len(row.Body) > 20000 {
			w.scene = row.Body
		}
	}
	// Publication to the host is irrelevant to this guest initialization test.
	host.closed.Store(true)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := guest.joinStrikeWorld(ctx, w, req); done <- err }()
	var batch outboundBatch
	select {
	case batch = <-guest.outbound:
	case <-ctx.Done():
		t.Fatal("no bootstrap")
	}
	var membership *towerMembership
	for _, msg := range batch.messages {
		if msg.msgID != 9 {
			continue
		}
		row, err := ParseSelectedAccountResponse(msg.payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind == 11 {
			m, ok := decodeTowerMembership(row.Body)
			if !ok {
				t.Fatal("membership")
			}
			membership = &m
		}
	}
	batch.done <- nil
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if membership == nil || membership.Slots[1].Authority.Identity[3] != 0x123456789abcdef0 || membership.Slots[1].Authority.Identity[0] != 2 {
		t.Fatal("join overwrote private-world association")
	}
}
