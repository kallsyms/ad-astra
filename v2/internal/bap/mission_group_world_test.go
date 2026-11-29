package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"reflect"
	"sync"
	"testing"
	"time"
)

func sharedMissionWorldForTest(t *testing.T) (*missionGroup, *missionReplicationRoom, *Session, *Session) {
	t.Helper()
	registry := NewRegistry()
	server := &Server{Registry: registry}
	g := &missionGroup{rooms: make(map[string]*missionReplicationRoom)}
	room := &missionReplicationRoom{streams: make(map[*Session]int), cores: make(map[*Session]*selectedAccountCore), epochReady: make(map[*Session]*selectedAccountCore)}
	g.rooms["world"] = room
	var streams []*Session
	for slot, address := range []string{"10.1.1.1:10001", "10.1.1.2:10002"} {
		a := &activityInstance{group: g, selection: darkWithinActivity}
		g.participants = append(g.participants, a)
		main := &Session{id: "main-" + address, role: "main", remote: address, server: server, activity: a}
		registry.register(main)
		join := SelectedAccountJoin{ServiceToken: uint64(100 + slot), Identity: SelectedAccountJoinIdentity{
			HardwareID: [8]byte{7: byte(slot + 1)}, AccountKey: uint64(200 + slot), CharacterKey: uint64(300 + slot)}}
		core := &selectedAccountCore{MissionGroup: g, MissionGroupSlot: slot, MissionRoomKey: "world", Join: join,
			Catalog: "patrol_world", Role: SelectedAccountCurrentWorldStream, Selection: darkWithinActivity,
			Story: &storyMissionState{Kind: "dark-within"}, MissionAuthority: make(map[StorySensorKey]missionSensorState)}
		stream := &Session{id: address, role: "activity", remote: address, server: server, activity: a, selectedCore: core,
			outbound: make(chan outboundBatch, 16), cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
		binary.BigEndian.PutUint64(stream.serviceToken[:], join.ServiceToken)
		stream.towerBubble.sensorOwner = uint64(slot + 1)
		room.streams[stream], room.cores[stream] = slot, core
		room.epochReady[stream] = core // Both fixture managers already completed their S04 baseline.
		room.state.Slots[slot] = newSelectedAccountGroup(join)
		room.state.Slots[slot].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: 56, Ordinal: 56}}
		stream.towerBubble.current = &bubbleReference{Index: 56, Ordinal: 56}
		streams = append(streams, stream)
	}
	room.state.Groups, room.state.Revision = 1, 1
	mask := uint32(3)
	room.state.Counters = [3]*uint32{&mask, &mask, &mask}
	room.host = streams[0]
	g.host = g.participants[0]
	return g, room, streams[0], streams[1]
}

func TestMissionGroupColdGuestOwnershipPreservesRecordsAndClock(t *testing.T) {
	_, room, host, guest := sharedMissionWorldForTest(t)
	owners := new([65]bubbleSensorOwner)
	owners[7] = bubbleSensorOwner{owner: 1, enabled: true, generation: 4}
	owners[64] = bubbleSensorOwner{owner: 1, enabled: true, generation: 2}
	room.sensorOwnership = owners
	record := orderedInitialSensorRecord{StorySensorKey{0x12345678, 29, 7}, initialSensorRecord{Data: []byte{0xa8}, Bits: 5}}
	row, err := guest.towerBubble.initialSensorOwnership(guest.serviceToken, 8, true, []orderedInitialSensorRecord{record})
	if err != nil {
		t.Fatal(err)
	}
	before, err := parseSensorInitializationRecords(row.Body)
	if err != nil {
		t.Fatal(err)
	}
	rows := []SelectedAccountResponse{row}
	if err := guest.prepareMissionGroupSensorRows(rows); err != nil {
		t.Fatal(err)
	}
	after, err := parseSensorInitializationRecords(rows[0].Body)
	if err != nil {
		t.Fatal(err)
	}
	if after.Header.Epoch != before.Header.Epoch || after.Header.Sequence != before.Header.Sequence || after.Header.StreamStart != before.Header.StreamStart || !reflect.DeepEqual(before.Records, after.Records) {
		t.Fatal("ownership projection changed the stream clock or opaque ordered records")
	}
	for index, enabled := range after.Header.Ownership.Changed {
		if enabled {
			t.Fatalf("cold guest acquired second simulator at map %d", index)
		}
	}
	if !room.sensorOwnership[7].enabled || room.sensorOwnership[7].owner != host.towerBubble.sensorOwner {
		t.Fatal("prewrite projection changed canonical ownership")
	}
	guest.observeMissionGroupWorldResponses(rows)
	if guest.towerBubble.sensorOwners[7].enabled || guest.towerBubble.sensorOwners[7].owner != 1 {
		t.Fatal("receipt did not correct the producer's provisional guest ownership")
	}
}

func TestMissionGroupOwnerFollowsCurrentAndRetainsResident(t *testing.T) {
	_, room, host, guest := sharedMissionWorldForTest(t)
	participants := []missionWorldParticipant{
		{stream: host, core: host.selectedCore, identity: 1, slot: 0, current: &worldReference{bubbleReference: bubbleReference{Index: 56, Ordinal: 56}}},
		{stream: guest, core: guest.selectedCore, identity: 2, slot: 1, current: &worldReference{bubbleReference: bubbleReference{Index: 56, Ordinal: 56}}},
	}
	owners := missionRoomSensorOwners([65]bubbleSensorOwner{}, room.host, participants)
	if owners[7].owner != 1 || owners[64].owner != 1 {
		t.Fatal("cold room did not choose its native host")
	}
	participants[0].current = &worldReference{bubbleReference: bubbleReference{Index: 48, Ordinal: 48}}
	owners = missionRoomSensorOwners(owners, room.host, participants)
	if owners[6].owner != 1 || owners[7].owner != 2 || owners[64].owner != 1 {
		t.Fatal("staggered leader crossing displaced the guest's source or global host")
	}
	generation := owners[6].generation
	participants[1].current = &worldReference{bubbleReference: bubbleReference{Index: 48, Ordinal: 48}}
	owners = missionRoomSensorOwners(owners, room.host, participants)
	if owners[6].owner != 1 || owners[6].generation != generation {
		t.Fatal("catchup replaced an existing resident")
	}
	participants[1].current = &worldReference{bubbleReference: bubbleReference{Index: 64, Ordinal: 64}}
	owners = missionRoomSensorOwners(owners, room.host, participants)
	if owners[6].owner != 1 || owners[8].owner != 2 || owners[64].owner != 1 {
		t.Fatal("guest-first next crossing lost independent scene residency")
	}
	participants[0].current = &worldReference{bubbleReference: bubbleReference{Index: 64, Ordinal: 64}}
	owners = missionRoomSensorOwners(owners, room.host, participants)
	if owners[8].owner != 2 {
		t.Fatal("leader catchup stole the resident guest's native simulation")
	}
}

func TestMissionGroupSceneClaimsOverlapAndRetirementFence(t *testing.T) {
	g, _, host, guest := sharedMissionWorldForTest(t)
	world := &publicWorldState{Group: g, Owners: make(map[int32]publicSceneOwner)}
	host.selectedCore.PublicWorld, guest.selectedCore.PublicWorld = world, world
	old := host.selectedCore
	for _, stream := range []*Session{host, guest} {
		if err := stream.claimPublicScene(stream.selectedCore, 56); err != nil {
			t.Fatal(err)
		}
	}
	if len(world.Claims[56]) != 2 || world.Owners[56].session != host {
		t.Fatal("second resident rejected or replaced the existing simulation owner")
	}
	replacement := *old
	host.selectedCore = &replacement
	if err := host.claimPublicScene(&replacement, 56); err != nil {
		t.Fatal(err)
	}
	host.releasePublicSceneClaims(old)
	if !world.Claims[56][publicSceneOwner{host, &replacement}] || world.Claims[56][publicSceneOwner{host, old}] {
		t.Fatal("old admission cleanup deleted its replacement or retained a stale claim")
	}
	if err := host.claimPublicScene(old, 48); err == nil {
		t.Fatal("retired admission claimed a new scene")
	}
}

func TestMissionGroupForeignAuxiliaryRequiresExactLiveAdmission(t *testing.T) {
	_, room, host, guest := sharedMissionWorldForTest(t)
	reference := &worldReference{bubbleReference: bubbleReference{Index: 56}, Peer: &worldPeer{Owner: guest.selectedCore.Join.ServiceToken}}
	if grouped, err := host.validateMissionGroupWorldOwner(host.selectedCore, reference); !grouped || err != nil {
		t.Fatal("authenticated foreign auxiliary rejected", grouped, err)
	}
	guest.closed.Store(true)
	if _, err := host.validateMissionGroupWorldOwner(host.selectedCore, reference); err == nil {
		t.Fatal("closed foreign auxiliary accepted")
	}
	guest.closed.Store(false)
	delete(room.cores, guest)
	if _, err := host.validateMissionGroupWorldOwner(host.selectedCore, reference); err == nil {
		t.Fatal("retired auxiliary core accepted by an old service token")
	}
}

func TestMissionGroupOwnershipReceiptAndFailedEpochDelivery(t *testing.T) {
	g, room, host, guest := sharedMissionWorldForTest(t)
	row, err := host.towerBubble.initialSensorOwnership(host.serviceToken, 8, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	host.conn = &storyPartialWriteConn{fail: true}
	messages := selectedAccountResponseBatch([]SelectedAccountResponse{row})
	if err := host.writeMessages(messages); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected failed ownership transport", err)
	}
	if room.sensorOwnership != nil {
		t.Fatal("failed initial ownership write seeded shared authority")
	}
	host.conn.(*storyPartialWriteConn).fail = false
	if err := host.writeMessages(messages); err != nil {
		t.Fatal(err)
	}
	if room.sensorOwnership == nil || !room.sensorOwnership[7].enabled || room.sensorOwnership[7].owner != 1 {
		t.Fatal("whole ownership write did not seed room authority")
	}
	guest.conn = nil
	barrier := SelectedAccountResponse{ServiceToken: guest.serviceToken, RowKind: 0x2a, Body: (EntityReplicationEpoch{Epoch: 1}).marshal(), missionMembershipForwarded: true}
	done := make(chan error, 1)
	go func() {
		done <- g.publishMissionWorldRows(context.Background(), room, guest, []SelectedAccountResponse{barrier})
	}()
	select {
	case batch := <-guest.outbound:
		if guest.towerBubble.epoch != 0 {
			t.Fatal("epoch committed before receipt")
		}
		batch.done <- io.ErrClosedPipe
	case <-time.After(5 * time.Second):
		t.Fatal("epoch write was not queued")
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("epoch failure lost", err)
	}
	if _, admitted := room.streams[guest]; admitted || guest.towerBubble.epoch != 0 {
		t.Fatal("ambiguous recipient retained admission or committed epoch")
	}
}

func TestMissionGroupProjectionKeepsSoloDefaultAndForwardedRows(t *testing.T) {
	g, _, _, guest := sharedMissionWorldForTest(t)
	row, err := guest.towerBubble.initialSensorOwnership(guest.serviceToken, 8, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	original := bytes.Clone(row.Body)
	g.participants = g.participants[:1]
	rows := []SelectedAccountResponse{row}
	if err := guest.prepareMissionGroupSensorRows(rows); err != nil || !bytes.Equal(rows[0].Body, original) {
		t.Fatal("solo ownership changed", err)
	}
	g.participants = append(g.participants, &activityInstance{})
	rows[0].missionMembershipForwarded = true
	if err := guest.prepareMissionGroupSensorRows(rows); err != nil || !bytes.Equal(rows[0].Body, original) {
		t.Fatal("forwarded ledger row was projected again", err)
	}
}

func missionGroupCrossingStep(t *testing.T, sender, host, guest *Session, kind SelectedAccountKind, body []byte) []towerCrossingPublication {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		handled, err := sender.handleMissionGroupCrossing(ctx, NewSelectedAccountRequest(sender.serviceToken, kind, body, 0))
		if !handled && err == nil {
			err = errors.New("group crossing escaped its native room")
		}
		done <- err
	}()
	var publications []towerCrossingPublication
	for {
		var peer *Session
		var batch outboundBatch
		select {
		case batch = <-host.outbound:
			peer = host
		case batch = <-guest.outbound:
			peer = guest
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return publications
		case <-ctx.Done():
			t.Fatal("shared mission crossing blocked", ctx.Err())
		}
		rows := feedbackBatchRows(t, batch)
		publications = append(publications, towerCrossingPublication{peer: peer, rows: rows})
		batch.done <- nil
	}
}

// Native accepts S2a/S18 at exactly current+1, and S17 at current or
// current+1. This independent consumer catches per-player epoch derivation,
// claim fanout, wraparound and interleaved source/target contributions.
func TestMissionGroupInterleavedEntityEpochsAndPrivateClaims(t *testing.T) {
	_, room, host, guest := sharedMissionWorldForTest(t)
	room.state.Slots[1].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: 48, Ordinal: 48}}
	guest.towerBubble.current = &bubbleReference{Index: 48, Ordinal: 48}
	owners := new([65]bubbleSensorOwner)
	owners[7], owners[6], owners[64] = bubbleSensorOwner{enabled: true, owner: 1, generation: 1}, bubbleSensorOwner{enabled: true, owner: 2, generation: 1}, bubbleSensorOwner{enabled: true, owner: 1, generation: 1}
	room.sensorOwnership = owners
	native := map[*Session]byte{host: 254, guest: 254}
	for _, peer := range []*Session{host, guest} {
		peer.towerBubble.epoch = 254
		peer.towerBubble.sensorOwners = *owners
		for slot := range peer.towerBubble.sensorOwners {
			peer.towerBubble.sensorOwners[slot].enabled = owners[slot].enabled && owners[slot].owner == peer.towerBubble.sensorOwner
		}
	}
	steps := []struct {
		sender *Session
		kind   SelectedAccountKind
		body   []byte
	}{
		{host, 0x20, authorityTestBody(7, 1, false)},
		{guest, 0x19, authorityTestBody(6, 2, true)},
		{host, 0x19, authorityTestBody(7, 4, true)},
		{host, 0x1a, authorityTestPurge(1)},
		{guest, 0x1a, authorityTestPurge(2)},
		{host, 0x19, authorityTestBody(7, 8, true)},
		{guest, 0x1a, authorityTestPurge(2)},
	}
	for index, step := range steps {
		output := missionGroupCrossingStep(t, step.sender, host, guest, step.kind, step.body)
		for _, publication := range output {
			for _, row := range publication.rows {
				old := native[publication.peer]
				var epoch byte
				switch row.RowKind {
				case 0x2a:
					epoch = row.Body[0]
				case 0x18:
					epoch = byte(readMSBUintBits(row.Body, 3, 8))
				case 0x17:
					if publication.peer != step.sender {
						t.Fatal("private source entity claim leaked to another participant")
					}
					epoch = row.Body[0]
					if epoch != old && epoch != old+1 {
						t.Fatalf("step %d claim skipped native epoch %d to %d", index, old, epoch)
					}
					native[publication.peer] = epoch
					continue
				default:
					continue
				}
				if epoch != old+1 {
					t.Fatalf("step %d row %x skipped native epoch %d to %d", index, row.RowKind, old, epoch)
				}
				native[publication.peer] = epoch
			}
		}
		if native[host] != native[guest] || host.towerBubble.epoch != native[host] || guest.towerBubble.epoch != native[guest] || *room.entityEpoch != native[host] {
			t.Fatalf("step %d room/native epochs diverged: %v", index, native)
		}
	}
	if native[host] != 3 {
		t.Fatal("claim/purge epoch wrap did not finish at 3", native[host])
	}
}

func TestMissionGroupNaturalPublicationCannotOvertakeRevocationReceipt(t *testing.T) {
	g, room, host, guest := sharedMissionWorldForTest(t)
	room.state.Slots[0].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: 48, Ordinal: 48}}
	owners := new([65]bubbleSensorOwner)
	for _, index := range []int{6, 7, 64} {
		owners[index] = bubbleSensorOwner{enabled: true, owner: 1, generation: 1}
	}
	room.sensorOwnership = owners
	host.towerBubble.sensorOwners = *owners
	guest.towerBubble.sensorOwners = *owners
	for index := range guest.towerBubble.sensorOwners {
		guest.towerBubble.sensorOwners[index].enabled = false
	}
	done := make(chan error, 1)
	go func() { done <- g.reconcileMissionGroupWorld(context.Background(), room) }()
	var withdrawal outboundBatch
	select {
	case withdrawal = <-host.outbound:
	case <-time.After(5 * time.Second):
		t.Fatal("old simulator did not receive its withdrawal")
	}
	rows := feedbackBatchRows(t, withdrawal)
	header := readSensorHeader(newBubbleReader(rows[0].Body))
	if header.Ownership == nil || header.Ownership.Changed[7] {
		t.Fatal("first publication did not revoke the old source simulator")
	}
	// The writer holding withdrawal has not acknowledged it. A completely
	// independent guest write must still be projected against committed owner1.
	natural, err := guest.towerBubble.initialSensorOwnership(guest.serviceToken, 8, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	naturalRows := []SelectedAccountResponse{natural}
	if err := guest.prepareMissionGroupSensorRows(naturalRows); err != nil {
		t.Fatal(err)
	}
	header = readSensorHeader(newBubbleReader(naturalRows[0].Body))
	if header.Ownership.Changed[7] || room.sensorOwnership[7].owner != 1 || !room.sensorOwnership[7].enabled {
		t.Fatal("concurrent natural write granted the guest before old withdrawal receipt")
	}
	guest.observeMissionGroupWorldResponses(naturalRows)
	withdrawal.done <- nil
	granted := false
	for {
		var peer *Session
		var batch outboundBatch
		select {
		case batch = <-host.outbound:
			peer = host
		case batch = <-guest.outbound:
			peer = guest
		case err := <-done:
			if err != nil || !granted || room.sensorOwnership[7].owner != 2 || !room.sensorOwnership[7].enabled {
				t.Fatal("receipt-fenced guest ownership did not settle", granted, err)
			}
			return
		case <-time.After(5 * time.Second):
			t.Fatal("ownership transfer failed to settle after withdrawal receipt")
		}
		for _, row := range feedbackBatchRows(t, batch) {
			header := readSensorHeader(newBubbleReader(row.Body))
			if peer == guest && header.Ownership != nil && header.Ownership.Changed[7] {
				granted = true
				if room.sensorOwnership[7].enabled && room.sensorOwnership[7].owner == 2 {
					t.Fatal("grant committed before the guest's own write receipt")
				}
			}
		}
		batch.done <- nil
	}
}

func TestMissionGroupSourceReentryKeepsRemainingResidentOwner(t *testing.T) {
	g, room, host, guest := sharedMissionWorldForTest(t)
	owners := new([65]bubbleSensorOwner)
	owners[7] = bubbleSensorOwner{enabled: true, owner: 1, generation: 9}
	owners[64] = bubbleSensorOwner{enabled: true, owner: 1, generation: 1}
	room.sensorOwnership = owners
	host.towerBubble.sensorOwners = *owners
	guest.towerBubble.sensorOwners = *owners
	for index := range guest.towerBubble.sensorOwners {
		guest.towerBubble.sensorOwners[index].enabled = false
	}
	missionGroupCrossingStep(t, host, host, guest, 0x20, authorityTestBody(7, 1, false))
	if room.sensorOwnership[7].owner != 2 || !room.sensorOwnership[7].enabled || room.sensorOwnership[7].generation != 10 {
		t.Fatal("source release did not transfer simulation to its remaining resident")
	}
	missionGroupCrossingStep(t, host, host, guest, 0x1a, authorityTestPurge(1))
	ref := &bubbleReference{Index: 56, Ordinal: 56}
	host.towerBubble.setCurrent(ref)
	room.state.Slots[0].Authority.Current = &worldReference{bubbleReference: *ref}
	row := host.towerBubble.sensorMapResponse(host.serviceToken, 7, true)
	rows := []SelectedAccountResponse{row}
	if err := host.prepareMissionGroupSensorRows(rows); err != nil {
		t.Fatal(err)
	}
	header := readSensorHeader(newBubbleReader(rows[0].Body))
	if header.Ownership.Changed[7] || *header.Ownership.State.Slots[7].Peer != 2 || *header.Ownership.State.Slots[7].Generation != 10 {
		t.Fatal("old source's local reacquisition stole the remaining resident's lifetime")
	}
	if room.sensorOwnership[7].owner != 2 || g.rooms["world"] != room {
		t.Fatal("reentry replaced the retained manager or canonical owner")
	}
}

// Exercise the source crossing through the encrypted writer rather than a
// hand-written done acknowledgement. Membership serial rebasing must preserve
// the source's own withdrawal and return its actual written serial to the room.
func TestMissionGroupSourceWithdrawalSurvivesActualWriterRebase(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "successful-whole-write", true: "partial-write"}[fail], func(t *testing.T) {
			g, room, host, guest := sharedMissionWorldForTest(t)
			g.publishingMembership = true // This test owns every resulting publication.
			room.state.Slots[1].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: 48, Ordinal: 48}}
			guest.towerBubble.current = &bubbleReference{Index: 48, Ordinal: 48}
			owners := new([65]bubbleSensorOwner)
			owners[7] = bubbleSensorOwner{enabled: true, owner: 1, generation: 9}
			owners[6] = bubbleSensorOwner{enabled: true, owner: 2, generation: 4}
			owners[64] = bubbleSensorOwner{enabled: true, owner: 1, generation: 1}
			room.sensorOwnership = owners
			for slot, peer := range []*Session{host, guest} {
				peer.selectedCoreOwned = true
				peer.selectedCore.Membership = cloneMembershipDelta(room.state)
				peer.selectedCore.MembershipWireRevision = 50
				peer.selectedCore.Membership.Revision = 50
				peer.towerBubble.admittedGroup, peer.towerBubble.localGroup, peer.towerBubble.revision = true, slot, 50
				peer.towerBubble.sensorOwners = *owners
				for index := range peer.towerBubble.sensorOwners {
					peer.towerBubble.sensorOwners[index].enabled = owners[index].enabled && owners[index].owner == peer.towerBubble.sensorOwner
				}
			}
			sourceCore := host.selectedCore
			entered, release := make(chan struct{}), make(chan struct{})
			var releaseOnce sync.Once
			t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
			hostConn := &missionMembershipCaptureConn{key: bytes.Clone(host.crypto.key), nonce: bytes.Clone(host.crypto.txNonce), entered: entered, release: release, fail: fail}
			guestConn := &missionMembershipCaptureConn{key: bytes.Clone(guest.crypto.key), nonce: bytes.Clone(guest.crypto.txNonce)}
			host.conn, guest.conn = hostConn, guestConn
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			writerDone := make(chan struct{}, 2)
			sourceReceipts := make(chan *missionPublicationReceipt, 1)
			for _, peer := range []*Session{host, guest} {
				go func(peer *Session) {
					defer func() { writerDone <- struct{}{} }()
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-peer.outbound:
							for _, message := range batch.messages {
								if peer == host && message.missionMembershipOrigin == missionMembershipOwnedControl {
									sourceReceipts <- message.missionPublication
								}
							}
							err := peer.writeMessages(batch.messages)
							if batch.done != nil {
								batch.done <- err
							}
						}
					}
				}(peer)
			}
			done := make(chan error, 1)
			go func() {
				handled, err := host.handleMissionGroupCrossing(ctx, NewSelectedAccountRequest(host.serviceToken, 0x20, authorityTestBody(7, 1, false), 0))
				if !handled && err == nil {
					err = errors.New("source release escaped shared handler")
				}
				done <- err
			}()
			select {
			case <-entered:
			case <-ctx.Done():
				t.Fatal("source writer never reached held encrypted transport", ctx.Err())
			}
			if sourceCore.MembershipWireRevision != 50 || sourceCore.Membership.Slots[0].Authority.Current.Ordinal != 56 || room.state.Slots[0].Authority.Current.Ordinal != 56 {
				t.Fatal("unacknowledged source withdrawal committed membership or serial")
			}
			releaseOnce.Do(func() { close(release) })
			var err error
			select {
			case err = <-done:
			case <-ctx.Done():
				t.Fatal("source release did not settle after its writer receipt", ctx.Err())
			}
			cancel()
			<-writerDone
			<-writerDone
			receipt := <-sourceReceipts
			if receipt == nil {
				t.Fatal("source control lost its admission-owned receipt")
			}
			hostConn.mu.Lock()
			written := append([]towerMembership(nil), hostConn.memberships...)
			hostConn.mu.Unlock()
			if len(written) != 1 || written[0].Slots[0].Authority == nil || written[0].Slots[0].Authority.Current == nil || written[0].Slots[0].Authority.Current.Ordinal != -1 {
				t.Fatal("writer replaced the source-owned withdrawal with a peer-only snapshot")
			}
			if written[0].Revision != 51 {
				t.Fatal("source control did not rebase above the actual connection high water", written[0].Revision)
			}
			if fail {
				if !errors.Is(err, io.ErrClosedPipe) || receipt.membershipWireRevision.Load() != 0 || receipt.written.Load() || sourceCore.MembershipWireRevision != 50 || sourceCore.Membership.Slots[0].Authority.Current.Ordinal != 56 {
					t.Fatal("partial source write committed withdrawal or its actual serial", err)
				}
				g.mu.Lock()
				failedOver := room.host == guest && room.state.Slots[0].DisconnectReason != nil && *room.state.Slots[0].DisconnectReason == towerDisconnectRemoved && (room.state.Counters[0] == nil || *room.state.Counters[0]&1 == 0)
				g.mu.Unlock()
				if !failedOver {
					t.Fatal("partial source write did not retire failed host and fail over room ownership")
				}
				return
			}
			if err != nil || receipt.membershipWireRevision.Load() != 51 || !receipt.written.Load() {
				t.Fatal("whole source write lost its actual membership receipt", err)
			}
			if sourceCore.MembershipWireRevision != 51 || sourceCore.Membership.Slots[0].Authority.Current.Ordinal != -1 || host.towerBubble.current.Ordinal != -1 || room.state.Revision != 51 || room.state.Slots[0].Authority.Current.Ordinal != -1 {
				t.Fatal("written source withdrawal did not settle in core, wire and room")
			}
			if room.state.Slots[1].Authority.Current.Index != 48 || guest.selectedCore.Membership.Slots[1].Authority.Current.Index != 48 {
				t.Fatal("source withdrawal rewound the other player's Current")
			}
		})
	}
}
