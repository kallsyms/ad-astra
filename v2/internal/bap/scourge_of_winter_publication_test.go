package bap

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"
)

func TestScourgeOfWinterEarnedDoorAndPlayerWholeWriteRetry(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	scene, err := destinationPackageScene("scourge-of-winter", 88)
	if err != nil {
		t.Fatal(err)
	}
	playerKey := StorySensorKey{storyCommonRegistry, 12, 5}
	doorKey := StorySensorKey{scourgeMission, 4, 16}
	live := initialPlayerSensorState(0x2000000011f35ec8)
	live.LevelMetric = 40
	live.Core = PlayerCore{ContentOrdinal: 11, DefinitionHash: 0xaabbccdd, Unknown08: true, Unknown09: true}
	live.Adjustments = []PlayerAdjustment{{Unknown00: 3, Unknown04: 4}}
	live.ObjectTokens = []uint32{0x12345678}
	core := &selectedAccountCore{Catalog: "scourge-of-winter", Role: SelectedAccountPrimaryStream,
		PlayerCharacterKey: live.CharacterKey, Story: &storyMissionState{Kind: "scourge-of-winter"},
		Senses: map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 77, PlayerState: &live}}}
	if err := scourgeOfWinterSpec().adapter().InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	coldDoor := core.MissionAuthority[doorKey].(ObjectInitialState)
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: "scourge-of-winter"}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := scourgePopulation("travel", map[string]any{"scene": "ketch", "boardingCleared": true, "phase": "assault-throne"})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "scourge-earned-throne-passage", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("failed-write control did not refuse", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["scourge-earned-throne-passage"] {
		t.Fatal("failed passage publication was acknowledged", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "scourge-earned-throne-passage", commands) }()
	retry := nextStoryBatch(t, ctx, session)
	if len(failed.messages) != len(retry.messages) {
		t.Fatal("retry changed message count")
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retry.messages[index].payload) || message.context != retry.messages[index].context {
			t.Fatal("retry changed frozen authority bytes", index)
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	player := core.MissionAuthority[playerKey].(missionPlayerState).PlayerSensorState
	if player.CharacterKey != live.CharacterKey || player.Core != live.Core || player.LevelMetric != live.LevelMetric ||
		!reflect.DeepEqual(player.Adjustments, live.Adjustments) || len(player.ObjectTokens) != 0 ||
		core.Senses[playerKey].Sequence != 77 || !reflect.DeepEqual(*core.Senses[playerKey].PlayerState, live) {
		t.Fatal("phase authorization replacement changed the owned player/Ready/sequence")
	}
	door := core.MissionAuthority[doorKey].(ObjectInitialState)
	if !door.Enabled || door.Generation != coldDoor.Generation || len(door.Arguments) != 1 ||
		door.Arguments[0].Fields.Channel2Target != 1 || door.Arguments[0].Fields.Channel2Revision != coldDoor.Arguments[0].Fields.Channel2Revision+1 ||
		door.Arguments[0].Fields.Channel0Target != coldDoor.Arguments[0].Fields.Channel0Target {
		t.Fatal("passage merge reset the door lifetime or targeted another channel", door)
	}
	if err := activity.projectStoryCommands(ctx, "scourge-earned-throne-passage", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("acknowledged passage resent authority", err)
	}
}
