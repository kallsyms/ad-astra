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

func TestTheArchivePhaseTokensFollowActualGhostGate(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"hall", "clear-hall", "access", "vault", "core", "defend", "repair-1", "repair-2", "clear-final", "extract"} {
		t.Run(id, func(t *testing.T) {
			commands, err := theArchiveObjectiveCommands(id)
			if err != nil {
				t.Fatal(err)
			}
			expected := []uint32{}
			for _, binding := range theArchiveInteractions {
				if binding.ID == id {
					expected = []uint32{binding.Token}
				}
			}
			count := 0
			for _, command := range commands {
				if command.PlayerTokens == nil {
					continue
				}
				count++
				key, err := command.sensorKey("the-archive")
				if err != nil || key != (StorySensorKey{storyCommonRegistry, 12, 5}) || command.Role != 1 || !reflect.DeepEqual(*command.PlayerTokens, expected) {
					t.Fatal("phase token is not the exact current primary authorization", command, err)
				}
			}
			if count != 1 {
				t.Fatal("phase did not publish one token-only replacement")
			}
		})
	}
	commands, err := theArchivePopulation("finished", map[string]any{"scene": "vault"})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.PlayerTokens != nil && len(*command.PlayerTokens) != 0 {
			t.Fatal("completion retained an interaction authorization")
		}
		if object, ok := command.State.(ObjectInitialState); ok && object.Enabled {
			t.Fatal("completion retained an enabled Ghost interaction")
		}
	}
}

func TestTheArchiveTokensPreserveCurrentPlayerAndFrozenRetry(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	key := StorySensorKey{storyCommonRegistry, 12, 5}
	live := initialPlayerSensorState(0x2000000011f35ec8)
	live.LevelMetric = 40
	live.Core = PlayerCore{ContentOrdinal: 26, DefinitionHash: 0xaabbccdd, Unknown08: true, Unknown09: true}
	live.Adjustments = []PlayerAdjustment{{Unknown00: 3, Unknown04: 4}}
	live.ObjectTokens = []uint32{0x54b8d9f7}
	core := &selectedAccountCore{Catalog: "the-archive", Role: SelectedAccountPrimaryStream,
		PlayerCharacterKey: live.CharacterKey, Story: &storyMissionState{Kind: "the-archive"},
		Senses: map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 77, PlayerState: &live}}}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: "the-archive"}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := theArchiveObjectiveCommands("repair-1")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "archive-earned-first-repair", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("transport failure control did not refuse the actual whole write", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["archive-earned-first-repair"] {
		t.Fatal("failed publication acknowledged the repair gate", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "archive-earned-first-repair", commands) }()
	retry := nextStoryBatch(t, ctx, session)
	if len(failed.messages) != len(retry.messages) {
		t.Fatal("retry changed the frozen phase message count")
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retry.messages[index].payload) || message.context != retry.messages[index].context {
			t.Fatal("failed whole-write retry changed authority bytes", index)
		}
	}
	if err := finishStoryBatch(session, retry); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	current := core.MissionAuthority[key].(missionPlayerState).PlayerSensorState
	if current.CharacterKey != live.CharacterKey || current.Core != live.Core || current.LevelMetric != 40 ||
		!reflect.DeepEqual(current.Adjustments, live.Adjustments) || core.Senses[key].Sequence != 77 ||
		!reflect.DeepEqual(*core.Senses[key].PlayerState, live) || !reflect.DeepEqual(current.ObjectTokens, []uint32{0x2a17e6ce}) {
		t.Fatal("token replacement changed player identity, Ready, sequence or adjustments")
	}
	if err := activity.projectStoryCommands(ctx, "archive-earned-first-repair", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("acknowledged repair phase resent authority", err)
	}
}
