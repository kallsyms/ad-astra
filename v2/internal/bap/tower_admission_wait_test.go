package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"
	"time"
)

func towerGuestFirstTrial(t *testing.T) (*towerInstance, *Session, *Session, SelectedAccountJoin, SelectedAccountRequest) {
	t.Helper()
	leader, follower, join, reservation := newMissionGroupPair(t)
	room := &towerInstance{host: leader, members: map[*Session]bool{leader: true, follower: true}, directorMembers: map[*Session]bool{follower: true}}
	leader.server.Registry.towers = []*towerInstance{room}
	for _, main := range []*Session{leader, follower} {
		main.server.SharedTower = true
		main.sharedTower, main.sharedTowerMain = room, main
		_, _ = main.resourceActivity.selectActivity(towerActivity)
		// Tower has no scripted game runtime, matching Director selection.
		if err := main.selectMissionInstance(t.Context(), false, 2, towerActivity); err != nil {
			t.Fatal(err)
		}
	}
	return room, leader, follower, join, reservation
}

func towerAdmissionStream(t *testing.T, main *Session, name string, join SelectedAccountJoin) (*Session, SelectedAccountRequest) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	stream := &Session{id: name, role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID,
		lifetime: ctx, outbound: make(chan outboundBatch, 32), conn: &storyPartialWriteConn{}, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	main.server.Registry.register(stream)
	requestTowerServiceForTest(t, stream)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-stream.outbound:
				err := stream.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { stream.closed.Store(true); cancel(); <-done })
	token := stream.currentServiceToken()
	join.ServiceToken = binary.BigEndian.Uint64(token[:])
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := stream.observeResourceJoin(ctx, req.Marshal()); err != nil {
		t.Fatal(err)
	}
	return stream, req
}

func waitForTowerAdmissionWaiter(t *testing.T, room *towerInstance) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for {
		room.mu.Lock()
		waiting := room.admissionChanged != nil
		room.mu.Unlock()
		if waiting {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("guest C03 did not wait for host admission")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestSharedTowerGuestFirstC03SeparatesPublicDirectorAndFireteamAdmission(t *testing.T) {
	t.Parallel()
	for _, public := range []bool{false, true} {
		name := "direct-fireteam"
		if public {
			name = "public-director"
		}
		t.Run(name, func(t *testing.T) {
			room, leader, follower, template, reservation := towerGuestFirstTrial(t)
			if !public {
				delete(room.directorMembers, follower)
			}
			hostJoin := missionGroupJoinIdentity(t, leader, template, 1)
			guestJoin := towerNativeGuestJoinForTest(t, follower, template, 2, hostJoin.Identity.HardwareID)
			guest, guestReq := towerAdmissionStream(t, follower, "guest-first", guestJoin)
			if handled, err := guest.handleSharedTower(t.Context(), guestReq, 1, 0); !handled || err != nil {
				t.Fatal("guest C03 did not defer without blocking its reader", err)
			}
			waitForTowerAdmissionWaiter(t, room)
			room.mu.Lock()
			pending := room.pendingAdmissions[guest]
			room.mu.Unlock()
			if pending == nil {
				t.Fatal("guest C03 lost its connection-scoped pending operation")
			}
			if !room.events.TryLock() {
				t.Fatal("waiting guest held the host gameplay event lock")
			}
			room.events.Unlock()
			if !leader.resourcePublishMu.TryLock() || !follower.resourcePublishMu.TryLock() {
				t.Fatal("waiting guest held an investment publication lock")
			}
			leader.resourcePublishMu.Unlock()
			follower.resourcePublishMu.Unlock()
			if handled, err := guest.handleSharedTower(t.Context(), guestReq, 2, 0); !handled || err != nil {
				t.Fatal("pending retransmission did not retain the same admission", err)
			}
			host, hostReq := towerAdmissionStream(t, leader, "original-host", hostJoin)
			if handled, err := host.handleSharedTower(t.Context(), hostReq, 1, 0); handled || err != nil {
				t.Fatal("original host did not retain solo bootstrap", err)
			}
			if handled, err := host.handleSelectedAccountCore(t.Context(), hostReq); !handled || err != nil {
				t.Fatal("original host C03 failed", err)
			}
			room.mu.Lock()
			board := room.scoreboard
			room.mu.Unlock()
			if board == nil {
				t.Fatal("real host C03 did not establish its typed scoreboard")
			}
			rows, err := host.publishSelectedAccountCore(NewSelectedAccountRequest(host.serviceToken, SASendClientHeartbeat, nil, 0))
			if err != nil {
				t.Fatal(err)
			}
			if err := host.sendGeneratedAccountResponses(t.Context(), rows); err != nil {
				t.Fatal("host global/world bootstrap failed", err)
			}
			if !public {
				select {
				case <-pending.done:
					t.Fatal("direct fireteam guest bypassed its exact C0c reservation")
				default:
				}
				reserve := missionGroupReservation(t, host, reservation, room.state.Groups, guestJoin.Identity)
				if handled, err := host.handleSharedTower(t.Context(), reserve, 1, 0); !handled || err != nil {
					t.Fatal("host native reservation failed", err)
				}
			}
			select {
			case <-pending.done:
			case <-time.After(time.Second):
				t.Fatal("authorized host bootstrap did not complete pending admission")
			}
			room.mu.Lock()
			defer room.mu.Unlock()
			if room.host != leader || room.world != host || room.scoreboard != board || room.streams[guest] != 1 || room.admissions[guest].Identity != guestJoin.Identity || len(room.streams) != 2 {
				t.Fatal("guest-first ordering changed host, scoreboard, or authorized identity/slot")
			}
		})
	}
}

func TestSharedTowerGuestAdmissionWaitCancelsAndRetires(t *testing.T) {
	t.Parallel()
	for _, reason := range []string{"cancel", "retire", "selection-exit", "concurrent-departure"} {
		t.Run(reason, func(t *testing.T) {
			room, leader, follower, template, _ := towerGuestFirstTrial(t)
			hostJoin := missionGroupJoinIdentity(t, leader, template, 1)
			guestJoin := towerNativeGuestJoinForTest(t, follower, template, 2, hostJoin.Identity.HardwareID)
			guest, req := towerAdmissionStream(t, follower, "waiting-guest", guestJoin)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if handled, err := guest.handleSharedTower(ctx, req, 1, 0); !handled || err != nil {
				t.Fatal("waiting admission blocked or failed the reader", err)
			}
			waitForTowerAdmissionWaiter(t, room)
			room.mu.Lock()
			pending := room.pendingAdmissions[guest]
			room.mu.Unlock()
			switch reason {
			case "cancel":
				cancel() // The real reader can now reach EOF and cancel this context.
			case "retire":
				leader.closeTowerGeneration()
			case "selection-exit":
				follower.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypeDirectorSelection})
			case "concurrent-departure":
				departed := make(chan struct{})
				go func() { follower.departTowerGeneration(true); close(departed) }()
				<-departed
			}
			select {
			case <-pending.done:
			case <-time.After(time.Second):
				t.Fatal("cancelled/retired selection leaked its pending admission")
			}
			room.mu.Lock()
			admitted := len(room.streams) != 0 || len(room.admissions) != 0 || room.scoreboard != nil || len(room.pendingAdmissions) != 0
			room.mu.Unlock()
			if admitted || guest.selectedCoreOwned {
				t.Fatal("cancelled admission manufactured room or player state")
			}
		})
	}
}

func TestSharedTowerPublicReservationRequiresHostWriteReceipt(t *testing.T) {
	t.Parallel()
	room, leader, follower, template, _ := towerGuestFirstTrial(t)
	hostJoin := missionGroupJoinIdentity(t, leader, template, 1)
	host, hostReq := towerAdmissionStream(t, leader, "original-host", hostJoin)
	host.bindTowerStream()
	if handled, err := host.handleSelectedAccountCore(t.Context(), hostReq); !handled || err != nil {
		t.Fatal(err)
	}
	rows, err := host.publishSelectedAccountCore(NewSelectedAccountRequest(host.serviceToken, SASendClientHeartbeat, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := host.sendGeneratedAccountResponses(t.Context(), rows); err != nil {
		t.Fatal(err)
	}
	guestJoin := towerNativeGuestJoinForTest(t, follower, template, 2, hostJoin.Identity.HardwareID)
	guest, req := towerAdmissionStream(t, follower, "public-guest", guestJoin)
	guest.bindTowerStream()
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	room.events.Lock()
	err = guest.reserveDirectorTowerGuest(cancelled, room, follower, guestJoin)
	room.events.Unlock()
	if !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled reservation publication unexpectedly succeeded", err)
	}
	room.mu.Lock()
	logicalReservation := room.state.Counters[1] != nil && *room.state.Counters[1] == 3
	visible := room.directorReservations[follower].host != nil
	room.mu.Unlock()
	if !logicalReservation || visible {
		t.Fatal("cancelled host publication committed public peer visibility")
	}
	// The cancelled call may have queued a batch before observing cancellation.
	// Drain that writer before replacing this fixture's transport with a hold.
	status := SelectedAccountResponse{RowKind: SASensorAuthUpdate, Body: (SensorStreamStatus{}).Marshal()}
	if err := host.sendSelectedAccountResponsesAndWait(t.Context(), []SelectedAccountResponse{status}); err != nil {
		t.Fatal(err)
	}
	conn := &missionMembershipCaptureConn{key: bytes.Clone(host.crypto.key), nonce: bytes.Clone(host.crypto.txNonce), entered: make(chan struct{}), release: make(chan struct{})}
	entered, release := conn.entered, conn.release
	host.conn = conn
	done := make(chan error, 1)
	go func() { _, err := guest.handleSharedTower(t.Context(), req, 1, 0); done <- err }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("retry skipped host publication because its logical reservation already existed")
	}
	room.mu.Lock()
	_, admitted := room.streams[guest]
	visible = room.directorReservations[follower].host != nil
	room.mu.Unlock()
	close(release)
	if admitted || visible {
		t.Fatal("guest became visible before the host's reservation whole-write receipt")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	room.mu.Lock()
	defer room.mu.Unlock()
	if room.directorReservations[follower].host != host || room.streams[guest] != 1 {
		t.Fatal("successful host reservation receipt did not release public guest admission")
	}
}
