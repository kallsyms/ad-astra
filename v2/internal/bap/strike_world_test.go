package bap

import (
	"context"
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

func TestStrikeGuestRefreshResendsFullScene(t *testing.T) {
	a := &activityInstance{kind: "devils-lair"}
	s := &Session{server: &Server{ExperimentalStrikePeers: true}, activity: a, restorationSocket: 2,
		strikeGuest: true, strikeSceneReady: true, strikeSceneSent: true, outbound: make(chan outboundBatch, 1)}
	w := &a.strikeAdmission[1]
	w.host = &Session{selectedCoreOwned: true, selectedCore: &selectedAccountCore{Catalog: "patrol_world", Published: true, Role: SelectedAccountCurrentWorldStream, PlayerCharacterKey: 7, VisitedSensors: map[StorySensorKey]bool{}, VisitedScenes: map[int32]bool{}, PublicWorld: &publicWorldState{Seed: 1, PopulationBudget: 16, Scenes: map[int32]*publicSceneState{}, Owners: map[int32]publicSceneOwner{}}}}
	w.host.towerBubble.current = &bubbleReference{Index: 96}
	s.restorationWire().sensorSequence = 100
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := s.handleStrikeWorld(ctx, w, strikeSchemaRequest(SAActivityClientRequestRefresh, []byte{0, 0, 0, 0, 0x80, 0, 0, 0}))
		done <- err
	}()
	select {
	case batch := <-s.outbound:
		if len(batch.messages) != 1 {
			t.Fatal("unexpected refresh batch")
		}
		row, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil || row.RowKind != SASensorAuthUpdate || bitAt(row.Body, 41) != 0 || readMSBUintBits(row.Body, 9, 32) <= 100 {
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
			identity, err := ParseSelectedAccountJoinIdentity(id)
			if err != nil {
				t.Fatal(err)
			}
			identity.ConnectionIdentity++ // The completed C03 nonce differs from the reservation.
			join := SelectedAccountJoin{Identity: identity}
			data, err := join.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if err := guest.bindStrikeGuest(NewSelectedAccountRequest([8]byte{}, SAJoinRequest, data, 0)); err != nil {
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
