package bap

import (
	"context"
	"encoding/binary"
	"reflect"
	"testing"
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
		core.MissionAuthority[objective] = PlayerObjectiveState{Phase: 3, ShowTimer: resourcePointer(true), PlayerMask: resourcePointer(ObjectivePlayerMask(16)), Completed: resourcePointer(int32(9)), Unknown2CC: resourcePointer(uint64(75)), Timer: resourcePointer(ActivityTimerState{Running: true})}
		core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 400}}
		if err := core.resetDevilsLairScene("refinery"); err != nil {
			t.Fatal(err)
		}
		reset := core.MissionAuthority[objective].(PlayerObjectiveState)
		if reset.Completed == nil || *reset.Completed != 0 || reset.Timer == nil || reset.Timer.Running || reset.ShowTimer == nil || *reset.ShowTimer || reset.PlayerMask == nil || *reset.PlayerMask != 0 || reset.Unknown2CC == nil || *reset.Unknown2CC != 0 || core.Senses[key].Sequence != 0 {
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
	original.ShowTimer = resourcePointer(true)
	original.PlayerMask = resourcePointer(ObjectivePlayerMask(21))
	original.ObjectiveCount = resourcePointer(int32(23))
	original.Unknown2C8 = resourcePointer(float32(2.5))
	original.Unknown2CC = resourcePointer(uint64(100))
	original.Unknown2D4 = resourcePointer(SensorReference{9, 32, 2})
	original.Unknown2DC = resourcePointer(float32(3.5))
	original.Unknown2E0 = resourcePointer(uint32(99))
	original.Timer = resourcePointer(ActivityTimerState{Running: true, MinElapsedTicks: 16, Rate: 1})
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
	if board.Unknown43D4 != nil || board.ConfigurationKey != nil || board.Teams != nil {
		t.Fatal("membership refresh replaced controller state")
	}
}
