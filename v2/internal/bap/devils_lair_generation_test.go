package bap

import (
	"context"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestLairRefreshRetainsEncounterAndCheckpointClearsIt(t *testing.T) {
	t.Chdir(t.TempDir())
	core := &selectedAccountCore{Catalog: "devils-lair", Role: SelectedAccountPrimaryStream, PlayerCharacterKey: 9, VisitedScenes: map[int32]bool{}, VisitedSensors: map[StorySensorKey]bool{}}
	for _, index := range []int32{160, 152, 16, 168} {
		scene, err := core.destinationSensorSnapshot(index, true)
		if err != nil {
			t.Fatal(index, err)
		}
		if bitAt(scene, 41) != 1 {
			t.Fatal("new scene did not open stream", index)
		}
	}
	command := storySensorCommand{Registry: 0x4c63792c, Name: "sq_trash01_hive01", Family: 1}
	key, err := command.sensorKey("devils-lair")
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = core.applyMissionSensorCommand(key, SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{2})}, true, 90)
	if err != nil {
		t.Fatal(err)
	}
	active := core.MissionAuthority[key].(SquadSensorState)
	_, _, err = core.applyMissionSensorCommand(key, SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0})}, false, 100)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := core.destinationSensorSnapshot(152, false); err != nil {
			t.Fatal(err)
		}
		retained := core.MissionAuthority[key].(SquadSensorState)
		if (*retained.DesiredMemberCounts)[0] != 0 || *retained.Generation != *active.Generation || *retained.SpawnSeed != *active.SpawnSeed {
			t.Fatal("refresh resurrected or respawned cleared squad")
		}
	}
	objectiveCommand := storySensorCommand{Registry: 0x3c3ec728, Name: "phase01.obj_s1_phase01_m1._player_objective", Family: 32}
	objective, err := objectiveCommand.sensorKey("devils-lair")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		core.MissionAuthority[objective] = PlayerObjectiveState{Phase: 3, Completed: resourcePointer(int32(9)), Unknown2CC: resourcePointer(uint64(75)), Timer: resourcePointer(ActivityTimerState{Running: true})}
		core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 400}}
		if err := core.resetDevilsLairScene("refinery"); err != nil {
			t.Fatal(err)
		}
		reset := core.MissionAuthority[objective].(PlayerObjectiveState)
		if reset.Completed == nil || *reset.Completed != 0 || reset.Timer == nil || reset.Timer.Running || reset.Unknown2CC == nil || *reset.Unknown2CC != 0 || core.Senses[key].Sequence != 0 {
			t.Fatal("checkpoint retained prior objective or observation")
		}
	}
}

func TestObjectiveSparseUpdatePreservesOptionalState(t *testing.T) {
	key := StorySensorKey{9, 32, 1}
	original := initialPlayerObjectiveState()
	original.Phase = 3
	original.Completed = resourcePointer(int32(2))
	original.Unknown0C = resourcePointer(int32(17))
	original.Unknown2C = resourcePointer(true)
	original.Unknown2C0 = resourcePointer(int32(21))
	original.Unknown2C4 = resourcePointer(int32(23))
	original.Unknown2C8 = resourcePointer(float32(2.5))
	original.Unknown2CC = resourcePointer(uint64(100))
	original.Unknown2D4 = resourcePointer(SensorReference{9, 32, 2})
	original.Unknown2DC = resourcePointer(float32(3.5))
	original.Unknown2E0 = resourcePointer(uint32(99))
	original.Timer = resourcePointer(ActivityTimerState{Running: true, Unknown04: 16, Rate: 1})
	core := selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: original}}
	_, _, err := core.applyMissionSensorCommand(key, PlayerObjectiveState{OmitPhase: true, Completed: resourcePointer(int32(3))}, false, 101)
	if err != nil {
		t.Fatal(err)
	}
	expected := original
	expected.Completed = resourcePointer(int32(3))
	if !reflect.DeepEqual(core.MissionAuthority[key], expected) {
		t.Fatal("sparse objective update erased optional state")
	}
}

func TestStrikeAcknowledgementsCannotPublishOrSkipPeerAdmission(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, "strike-acks")
	_, _ = main.resourceActivity.selectActivity(devilsLairActivity)
	main.activity = &activityInstance{kind: "devils-lair"}
	primary, request := admitGeneratedMissionForTest(t, main, "strike", devilsLairActivity)
	if err := primary.attachGeneratedMission("devils-lair"); err != nil {
		t.Fatal(err)
	}
	core := primary.selectedCore
	core.Membership.Revision = 4
	for _, revision := range []uint32{5, 3, 3, 2, 4, 99} {
		var body [4]byte
		binary.BigEndian.PutUint32(body[:], revision)
		req := NewSelectedAccountRequest(request.ServiceToken, SAMembershipAcknowledgement, body[:], 0)
		if _, err := primary.handleSelectedAccountCore(context.Background(), req); err != nil {
			t.Fatal(err)
		}
		if core.Published || core.Story.Ready || core.Story.Started || primary.towerBubble.current != nil {
			t.Fatal("ack fabricated publication, peer reference or readiness")
		}
	}
	if core.MembershipAcknowledged != 4 {
		t.Fatal("cumulative acknowledgement regressed or accepted unsent revision")
	}
}

func TestStrikeGeneratedGuestAdmissionSharesWorldAndOwnsGrant(t *testing.T) {
	for _, role := range []int{1, 2} {
		t.Run(fmt.Sprint(role), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			server := &Server{ExperimentalStrikePeers: true}
			mission := &activityInstance{kind: "devils-lair"}
			host := &Session{server: server, role: "activity", activity: mission, restorationSocket: role, outbound: make(chan outboundBatch, 8)}
			mission.sockets[role-1] = host
			hostJoin := SelectedAccountJoin{ServiceToken: 11, Identity: SelectedAccountJoinIdentity{HardwareID: [8]byte{1}, AccountKey: 11, CharacterKey: 21, ConnectionIdentity: 31}}
			hostBody, err := hostJoin.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			hostRequest := NewSelectedAccountRequest([8]byte{7: 11}, SAJoinRequest, hostBody, 0)
			if _, err := host.admitSelectedAccountCore(ctx, hostRequest, devilsLairActivity); err != nil {
				t.Fatal(err)
			}
			shared := &publicWorldState{Seed: 11, PopulationBudget: 16, Scenes: map[int32]*publicSceneState{}, Owners: map[int32]publicSceneOwner{}}
			host.selectedCore.PublicWorld = shared
			if role == 2 {
				host.towerBubble.current = &bubbleReference{Index: 96}
			}
			if _, err := host.publishSelectedAccountCore(hostRequest); err != nil {
				t.Fatal(err)
			}
			if err := host.registerGeneratedStrikeHost(); err != nil {
				t.Fatal(err)
			}
			w := &mission.strikeAdmission[role-1]
			guest := &Session{server: server, role: "activity", activity: mission, restorationSocket: role, strikeGuest: true, outbound: make(chan outboundBatch, 8)}
			guestJoin := SelectedAccountJoin{ServiceToken: 12, Identity: SelectedAccountJoinIdentity{HardwareID: [8]byte{2}, AccountKey: 12, CharacterKey: 22, ConnectionIdentity: 32}, Profile: SelectedAccountJoinProfile{Unknown90: resourcePointer(uint64(44))}}
			if _, sent, err := w.reserve(strikeReservationBytes(w.membership.Groups, guestJoin.Identity.Marshal())); err != nil || !sent {
				t.Fatal("reservation", sent, err)
			}
			if *w.membership.Counters[0] != 1 || *w.membership.Counters[1] != 3 {
				t.Fatal("reservation connected a guest")
			}
			w.guests = map[*Session]int{guest: 1}
			go func() {
				for {
					select {
					case batch := <-host.outbound:
						if batch.done != nil {
							batch.done <- nil
						}
					case <-ctx.Done():
						return
					}
				}
			}()
			guestBody, err := guestJoin.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			request := NewSelectedAccountRequest([8]byte{7: 12}, SAJoinRequest, guestBody, 0)
			join := func() []SelectedAccountResponse {
				t.Helper()
				done := make(chan error, 1)
				go func() { done <- guest.admitGeneratedStrikeGuest(ctx, request) }()
				var rows []SelectedAccountResponse
				select {
				case batch := <-guest.outbound:
					for _, message := range batch.messages {
						row, err := ParseSelectedAccountResponse(message.payload)
						if err != nil {
							t.Fatal(err)
						}
						rows = append(rows, row)
					}
					batch.done <- nil
				case err := <-done:
					t.Fatal("admission produced no response", err)
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				if err := <-done; err != nil {
					t.Fatal(err)
				}
				return rows
			}
			rows := join()
			board, ownsBoard := guest.selectedCore.MissionAuthority[StorySensorKey{0x4786c0e0, 15, 0}].(ActivityScoreboard)
			if role == 2 && ownsBoard {
				t.Fatal("auxiliary guest owns an activity scoreboard")
			}
			if role == 1 && (!ownsBoard || board.ClockReference == nil || board.ClockReference.WorldID == nil || *board.ClockReference.WorldID != hostJoin.ServiceToken) {
				t.Fatal("guest retained its provisional clock identity instead of the host world")
			}
			grants := 0
			for _, row := range rows {
				if row.RowKind == 0 {
					grants++
					for i, value := range row.Body {
						if value&host.selectedCore.Allocated[i] != 0 {
							t.Fatal("guest entity grant overlaps host")
						}
					}
				}
				if row.RowKind == SASensorAuthUpdate && row.Body[1]&0x80 == 0 {
					t.Fatal("guest received scene before authority readiness")
				}
			}
			if grants != 1 || guest.selectedCore.PublicWorld != shared || *w.membership.Counters[0] != 3 || w.membership.Slots[1].Authority.Identity[3] != 44 {
				t.Fatal("guest lost allocation, shared lifetime or private association")
			}
			host.selectedCore.Membership = initialSelectedAccountMembership(hostJoin)
			host.syncGeneratedStrikeHost()
			if *w.membership.Counters[0] != 3 || *w.membership.Counters[1] != 3 || w.membership.Slots[1].Authority.Identity[3] != 44 {
				t.Fatal("host publication erased connected/reserved guest")
			}
			playerRegistry, firstPlayer := strikePlayerLayout(role)
			playerKey := StorySensorKey{playerRegistry, 12, firstPlayer}
			livePlayer := initialPlayerSensorState(hostJoin.Identity.CharacterKey)
			host.selectedCore.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, PlayerState: &livePlayer}}
			for _, start := range []bool{true, false} {
				body, err := w.currentScene(start)
				if err != nil {
					t.Fatal(err)
				}
				key, first := strikePlayerLayout(role)
				body, err = worldPlayerScene(body, -1, w.characters(), w.playerSense, key, first)
				if err != nil {
					t.Fatal(err)
				}
				if (bitAt(body, 41) != 0) != start {
					t.Fatal("guest stream start differs from admission lifecycle")
				}
				parsed, err := parseSensorInitializationRecords(body)
				if err != nil {
					t.Fatal(err)
				}
				players := 0
				for _, record := range parsed.Records {
					if record.Key.Key != key || record.Key.Variant != 12 {
						continue
					}
					player, err := parsePlayerSensorRecord(record.initialSensorRecord)
					if err != nil {
						t.Fatal(err)
					}
					if player.Reset != start {
						t.Fatal("guest refresh changed player reset lifecycle")
					}
					players++
				}
				if players < 2 {
					t.Fatal("guest scene omitted player roster")
				}
			}
			allocation := w.allocated
			for _, row := range join() {
				if row.RowKind == 0 {
					t.Fatal("duplicate C03 allocated twice")
				}
			}
			if allocation != w.allocated {
				t.Fatal("duplicate admission consumed entities")
			}
		})
	}
}

func TestStrikeGuestReferencesRequireLiveSharedAuxiliary(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, "strike-peer-owners")
	_, _ = main.resourceActivity.selectActivity(devilsLairActivity)
	mission := &activityInstance{kind: "devils-lair"}
	main.activity = mission
	primary, _ := admitGeneratedMissionForTest(t, main, "host-primary", devilsLairActivity)
	auxiliary, _ := admitGeneratedMissionForTest(t, main, "host-ambient", devilsLairActivity)
	shared := &publicWorldState{}
	primary.selectedCore.PublicWorld = shared
	auxiliary.selectedCore.PublicWorld = shared
	mission.sockets[0], mission.sockets[1] = primary, auxiliary
	primary.activity, auxiliary.activity = mission, mission
	mission.strikeAdmission[1].host = auxiliary
	guest := &Session{activity: mission, selectedCore: &selectedAccountCore{Catalog: "devils-lair"}}
	reference := worldReference{bubbleReference: bubbleReference{Index: 96}, Peer: &worldPeer{Owner: auxiliary.selectedCore.Join.ServiceToken}}
	authority := worldAuthority{Current: &reference}
	if err := guest.validateStrikeGuestReferences(authority); err != nil {
		t.Fatal("admitted shared auxiliary rejected", err)
	}
	foreignMain := newPeerPublicationSession(t, main.server.Registry, nil, "other-strike-cohort")
	_, _ = foreignMain.resourceActivity.selectActivity(devilsLairActivity)
	_, _ = admitGeneratedMissionForTest(t, foreignMain, "foreign-primary", devilsLairActivity)
	foreignAuxiliary, _ := admitGeneratedMissionForTest(t, foreignMain, "foreign-ambient", devilsLairActivity)
	foreignAuxiliary.selectedCore.PublicWorld = shared
	reference.Peer.Owner = foreignAuxiliary.selectedCore.Join.ServiceToken
	if err := guest.validateStrikeGuestReferences(authority); err == nil {
		t.Fatal("same-destination auxiliary outside the admitted cohort accepted")
	}
	reference.Peer.Owner = auxiliary.selectedCore.Join.ServiceToken
	reference.Index = 9999
	if err := guest.validateStrikeGuestReferences(authority); err == nil {
		t.Fatal("accepted a scene outside the admitted catalog")
	}
	reference.Index = 96
	reference.Peer.Owner = primary.selectedCore.Join.ServiceToken
	if err := guest.validateStrikeGuestReferences(authority); err == nil {
		t.Fatal("primary service claimed auxiliary ownership")
	}
	reference.Peer.Owner = auxiliary.selectedCore.Join.ServiceToken
	guest.selectedCore.PublicWorld = shared
	auxiliary.selectedCore.PublicWorld = &publicWorldState{}
	if err := guest.validateStrikeGuestReferences(authority); err == nil {
		t.Fatal("accepted an auxiliary from another world lifetime")
	}
	auxiliary.selectedCore.PublicWorld = shared
	main.resourceActivity.Generation++
	if err := guest.validateStrikeGuestReferences(authority); err == nil {
		t.Fatal("revoked auxiliary lease retained peer ownership")
	}
}

func TestWorldPlayerRefreshPreservesOmittedScoreboardValues(t *testing.T) {
	var absent SchemaBitWriter
	absent.WriteBit(false) // Existing sensor.
	absent.WriteBit(false) // No scoreboard authority changed.
	body, bits, err := towerCommonPlayers(absent.Bytes(), absent.BitLen(), [20]uint64{11, 22}, false)
	if err != nil {
		t.Fatal(err)
	}
	board, reset, err := parseActivityScoreboard(initialSensorRecord{Data: body, Bits: bits})
	if err != nil || reset || board.Players == nil || len(*board.Players) != 2 {
		t.Fatal("invalid sparse player-list refresh", reset, err)
	}
	for _, player := range *board.Players {
		if player.Statistics != nil || player.ClearRewards {
			t.Fatal("membership refresh reset statistics or rewards")
		}
	}
	if board.Totals != nil || board.DefinitionHash != nil || board.Teams != nil {
		t.Fatal("membership refresh replaced controller state")
	}
}
