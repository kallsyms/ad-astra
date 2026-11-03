package bap

import (
	"context"
	"testing"
	"time"
)

func TestSharedTowerGuestCommitInitializesOnlyItsFreshScene(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	type publication struct {
		peer     *Session
		messages []outboundMessage
	}
	published := make(chan publication, 32)
	makePeer := func() *Session {
		s := &Session{outbound: make(chan outboundBatch, 8), towerBubble: towerBubbleState{snapshotSent: true}}
		s.sharedTowerMain = s
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case b := <-s.outbound:
					published <- publication{s, b.messages}
					if b.done != nil {
						b.done <- nil
					}
				}
			}
		}()
		return s
	}
	host := makePeer()
	host.towerBubble.active = true
	hostJoin := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 101}}
	room := &towerInstance{world: host, host: host, managed: true, state: initialSelectedAccountMembership(hostJoin), members: map[*Session]bool{host: true}, streams: map[*Session]int{host: 0}}
	board := initialActivityScoreboard([20]uint64{101}, true)
	*(*(*board.Players)[0].Statistics)[0] = 17
	*(*board.Unknown43D4)[0] = 29
	board.ClockReference = &ActivityClockReference{Ticks: 123, WorldID: resourcePointer(uint64(456))}
	room.scoreboard = &board
	observed := initialPlayerSensorState(101)
	observed.Core.ContentOrdinal = 7
	observed.LevelMetric = 31
	room.playerSense[0] = &towerPlayerSense{Sequence: 81, State: observed}
	hostSense := room.playerSense[0]
	for generation := range 2 {
		guest := makePeer()
		room.members[guest] = true
		room.streams[guest] = 1
		room.state.Slots[1] = newSelectedAccountGroup(SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 202}})
		mask := uint32(3)
		room.state.Counters = [3]*uint32{&mask, &mask, &mask}
		current := &worldReference{bubbleReference: bubbleReference{Ordinal: 24, Hash: EmptyDefinitionHash, Index: 24, Mode: 1}}
		deltas := []worldAuthority{
			{Identity: map[int]uint64{7: 0x80000002}},
			{Current: current, Requested: &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Hash: EmptyDefinitionHash, Index: -1}}},
			{Current: current},
		}
		for phase, delta := range deltas {
			var w SchemaBitWriter
			w.WriteBit(true)
			writeWorldDelta(&w, delta)
			handled, err := guest.updateSharedTower(ctx, room, NewSelectedAccountRequest([8]byte{}, SAClientAuthoritativeDataUpdate, w.Bytes(), 0))
			if !handled || err != nil {
				t.Fatal("guest authority update failed", err)
			}
			starts := 0
			for len(published) > 0 {
				p := <-published
				for _, message := range p.messages {
					row, err := ParseSelectedAccountResponse(message.payload)
					if err != nil {
						t.Fatal(err)
					}
					if row.RowKind != SASensorAuthUpdate || len(row.Body) < 6 || bitAt(row.Body, 41) == 0 {
						continue
					}
					if p.peer != guest {
						t.Fatal("guest commit restarted host scene")
					}
					starts++
					records, err := readInitialSensorRecords(row.Body)
					if err != nil {
						t.Fatal(err)
					}
					scoreboard, reset, err := parseActivityScoreboard(records[StorySensorKey{0x40aebf90, 15, 0}])
					if err != nil || !reset || scoreboard.Players == nil || len(*scoreboard.Players) != 2 || *(*(*scoreboard.Players)[0].Statistics)[0] != 17 || scoreboard.Unknown43D4 == nil || *(*scoreboard.Unknown43D4)[0] != 29 || scoreboard.ClockReference == nil || *scoreboard.ClockReference.WorldID != 456 {
						t.Fatal("guest scene reset retained room scoreboard", err)
					}
					for slot, key := range []uint64{101, 202} {
						player, err := parsePlayerSensorRecord(records[StorySensorKey{0x40aebf90, 12, slot + 4}])
						if err != nil || player.Authority == nil || player.Authority.CharacterKey != key {
							t.Fatal("guest scene lost shared player identity", err)
						}
						if slot == 0 && (player.Authority.Core.ContentOrdinal != 7 || player.Authority.LevelMetric != 31) {
							t.Fatal("guest scene lost host observations")
						}
					}
				}
			}
			want := 0
			if phase == 1 {
				want = 1
			}
			if starts != want {
				t.Fatalf("generation%d phase%d starts%d want%d", generation, phase, starts, want)
			}
			if room.playerSense[0] != hostSense || !host.towerBubble.active {
				t.Fatal("guest commit replaced shared host state")
			}
		}
		delete(room.streams, guest)
		delete(room.members, guest)
	}
}

func TestSharedTowerJoinPublishesRoomStateAndDuplicateRetainsLifetime(t *testing.T) {
	t.Chdir(t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	type publication struct {
		peer     *Session
		messages []outboundMessage
	}
	published := make(chan publication, 32)
	makePeer := func() *Session {
		s := &Session{outbound: make(chan outboundBatch, 8)}
		s.sharedTowerMain = s
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case b := <-s.outbound:
					published <- publication{s, b.messages}
					if b.done != nil {
						b.done <- nil
					}
				}
			}
		}()
		return s
	}
	host := makePeer()

	host.towerBubble.active = true
	host.towerBubble.epoch = 253
	hostJoin := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 101, HardwareID: [8]byte{1}}}
	guestJoin := SelectedAccountJoin{ServiceToken: 777, Identity: SelectedAccountJoinIdentity{CharacterKey: 202, HardwareID: [8]byte{2}},
		Profile: SelectedAccountJoinProfile{Unknown00: resourcePointer(uint8(2)), HardwareID: resourcePointer(hostJoin.Identity.HardwareID)}}
	room := &towerInstance{world: host, host: host, members: map[*Session]bool{host: true}, streams: map[*Session]int{host: 0}, state: initialSelectedAccountMembership(hostJoin)}
	board := initialActivityScoreboard([20]uint64{101, 202}, true)
	*(*(*board.Players)[0].Statistics)[0] = 17
	*(*(*board.Players)[1].Statistics)[0] = 41
	*(*board.Unknown43D4)[0] = 58
	board.ClockReference = &ActivityClockReference{Ticks: 123, WorldID: resourcePointer(uint64(456))}
	room.scoreboard = &board
	room.clock = sensorClockState{Sequence: 1234}
	for generation := range 2 {
		if err := room.advanceEpoch(ctx); err != nil {
			t.Fatal(err)
		}
		guest := makePeer()
		room.members[guest] = true
		room.state.Slots[1] = newSelectedAccountGroup(guestJoin)
		body, err := guestJoin.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		req := NewSelectedAccountRequest([8]byte{6: 3, 7: 9}, SAJoinRequest, body, 0)
		for attempt := range 2 {
			beforeAllocated, beforeRevision := room.allocated, room.state.Revision
			if handled, err := guest.joinSharedTower(ctx, room, req); !handled || err != nil {
				t.Fatal(err)
			}
			starts, grants := 0, 0
			var anchor int32
			for len(published) > 0 {
				pub := <-published
				if pub.peer != guest {
					continue
				}
				for _, message := range pub.messages {
					row, err := ParseSelectedAccountResponse(message.payload)
					if err != nil {
						t.Fatal(err)
					}
					if row.RowKind == 4 {
						hostState, err := ParseSelectedAccountJoinResult(row.Body)
						if err != nil {
							t.Fatal(err)
						}
						if hostState.ReplicationEpoch != room.currentEntityEpoch() || guest.towerBubble.epoch != room.currentEntityEpoch() {
							t.Fatal("late join reset room entity epoch")
						}
						anchor = hostState.ClockAnchorTicks
						if anchor < 1234 {
							t.Fatal("guest join reset room clock")
						}
					}
					if row.RowKind == 0 {
						grants++
					}
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					records, _, sequence, start := admissionStreamForTest(t, row.Body)
					if sequence != uint32(anchor)+1 {
						t.Fatal("guest sensor stream does not follow room clock anchor")
					}
					if !start {
						continue
					}
					starts++
					if len(records.Records) != 1 {
						t.Fatal("guest admission did not isolate initial scoreboard")
					}
					got, reset, err := parseActivityScoreboard(records.Records[0].initialSensorRecord)
					if err != nil || !reset || got.Players == nil || len(*got.Players) != 2 {
						t.Fatal("guest scoreboard roster/reset", err)
					}
					for slot, key := range []uint64{101, 202} {
						p := (*got.Players)[slot]
						want := float32(17)
						if slot == 1 {
							want = 41
						}
						if p.CharacterKey == nil || *p.CharacterKey != key || p.Statistics == nil || *(*p.Statistics)[0] != want {
							t.Fatal("lost room-owned character statistics")
						}
					}
					if got.Unknown43D4 == nil || *(*got.Unknown43D4)[0] != 58 || got.ClockReference == nil || *got.ClockReference.WorldID != 456 {
						t.Fatal("guest replaced room scoreboard reference/totals")
					}
				}
			}
			if attempt == 0 && (starts != 1 || grants != 1) {
				t.Fatalf("generation%d starts%d grants%d", generation, starts, grants)
			}
			if attempt == 1 && (starts != 0 || grants != 0 || room.allocated != beforeAllocated || room.state.Revision != beforeRevision) {
				t.Fatal("duplicate join reset stream or membership/allocation")
			}
		}
		delete(room.streams, guest)
		delete(room.admissions, guest)
		delete(room.members, guest)
	}
	// The room's data outlives the original host session. A promoted host's
	// projection excludes departed players while preserving the surviving stats.
	replacement := makePeer()
	room.world, room.host = replacement, replacement
	room.streams = map[*Session]int{replacement: 1}
	room.state.Counters[0] = resourcePointer(uint32(2))
	record, err := room.scoreboardRecordLocked()
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := parseActivityScoreboard(record)
	if err != nil || len(*got.Players) != 1 || *(*got.Players)[0].CharacterKey != 202 || *(*(*got.Players)[0].Statistics)[0] != 41 || *(*got.Unknown43D4)[0] != 58 {
		t.Fatal("host replacement lost room-owned state", err)
	}
}

func TestSharedTowerOwnsTypedHostAdmissionBeyondSessionReplacement(t *testing.T) {
	host := &Session{}
	room := &towerInstance{host: host}
	registry := NewRegistry()
	definition, err := activityGlobalDefinition(towerActivity)
	if err != nil {
		t.Fatal(err)
	}
	board := initialActivityScoreboard([20]uint64{123}, true)
	*(*board.Unknown43D4)[0] = 27
	core := &selectedAccountCore{Definition: definition, Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 123}}, MissionAuthority: map[StorySensorKey]missionSensorState{{0x40aebf90, 15, 0}: board}}
	stream := &Session{role: "activity", server: &Server{Registry: registry, SharedTower: true}, sharedTower: room, sharedTowerMain: host, selectedCore: core}
	stream.observeSharedTower(SelectedAccountResponse{RowKind: SASensorAuthUpdate})
	if room.scoreboard == nil || *(*room.scoreboard.Unknown43D4)[0] != 27 {
		t.Fatal("room did not acquire typed host admission")
	}
	// A later snapshot or host replacement cannot reinitialize the room.
	core.MissionAuthority = nil
	stream.observeSharedTower(SelectedAccountResponse{RowKind: SASensorAuthUpdate})
	if *(*room.scoreboard.Unknown43D4)[0] != 27 {
		t.Fatal("repeated publication reset scoreboard")
	}
}
