package bap

import (
	"bytes"
	"context"

	"encoding/binary"
	"encoding/hex"

	"errors"
	"io"

	"reflect"

	"testing"
	"time"
)

type ishtarSourceFixture struct {
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	Interactions   []struct {
		Key, Name, Config   string
		Index, Family, Role int
		DefinitionOffset    int `json:"definition_offset"`
	}
	AIObjectives []struct {
		Config   string
		Policies []struct{ Row, Selector, Offset int }
	} `json:"ai_objectives"`
	Squads []struct {
		Key, Name, Definition string
		Index                 int
		Members               []struct {
			Offset    int
			NameHash  string `json:"name_hash"`
			Templates [][]struct {
				Offset int
				Tag    string
			}
		}
	}
	HUDPoints []struct {
		Key       string
		MapBubble int32 `json:"map_bubble"`
		Offset    int
		Position  [3]float32
	} `json:"hud_points"`
	RawSpans []struct {
		Tag    string
		Offset int
		Raw    string `json:"raw_hex"`
	} `json:"raw_spans"`
}

func (fixture ishtarSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	for _, span := range fixture.RawSpans {
		if span.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(span.Raw)
		if err != nil {
			t.Fatal(err)
		}
		start := offset - span.Offset
		if start >= 0 && start+4 <= len(blob) {
			return binary.BigEndian.Uint32(blob[start : start+4])
		}
	}
	t.Fatalf("missing installed word %s+%x", tag, offset)
	return 0
}

func TestIshtarCollectiveColdSceneDoesNotSkipClearOrReturn(t *testing.T) {
	t.Parallel()
	for _, current := range []int32{80, 168} {
		scene, err := destinationPackageScene("ishtar-collective", current)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "ishtar-collective", Selection: ishtarCollectiveSelection, Role: SelectedAccountPrimaryStream}
		if err := ishtarCollectiveSpec().adapter().InitializeScene(core, scene); err != nil {
			t.Fatal(current, err)
		}
		for key, state := range core.MissionAuthority {
			if key.Variant == 1 || key.Variant == 2 {
				t.Fatal("cold initialization admitted combatants", key, state)
			}
		}
		if current == 168 {
			if object, ok := core.MissionAuthority[StorySensorKey{ishtarMission, 4, 20}].(ObjectInitialState); !ok || object.Enabled {
				t.Fatal("cold Campus skipped Fallen clear", object)
			}
			if trigger, ok := core.MissionAuthority[StorySensorKey{ishtarMission, 29, 31}].(TriggerInitialState); !ok || trigger.Enabled {
				t.Fatal("cold Campus allowed return before defense", trigger)
			}
		}
	}
	for _, effect := range []string{"cyclops", "collect_core", "campus", "clear_site", "analyze", "wave_1", "wave_2", "wave_3", "return_ghost", "finished"} {
		commands, err := ishtarCollectivePopulation(effect)
		if err != nil {
			t.Fatal(effect, err)
		}
		missionPolicyRecords(t, &selectedAccountCore{Catalog: "ishtar-collective"}, commands)
	}
}

func TestIshtarCollectiveGhostAuthorizationRetriesFrozenWholeWrite(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	key := StorySensorKey{storyCommonRegistry, 12, 5}
	live := initialPlayerSensorState(0x2000000011f35ec8)
	live.LevelMetric = 40
	live.Core = PlayerCore{ContentOrdinal: 21, DefinitionHash: 0xaabbccdd, Unknown08: true, Unknown09: true}
	live.ObjectTokens = []uint32{0xdeadbeef}
	core := &selectedAccountCore{Catalog: "ishtar-collective", Role: SelectedAccountPrimaryStream,
		PlayerCharacterKey: live.CharacterKey, Story: &storyMissionState{Kind: "ishtar-collective"},
		Senses: map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 17, PlayerState: &live}}}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: "ishtar-collective"}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	commands, err := ishtarCollectiveObjective("analyze")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- activity.projectStoryCommands(ctx, "owned-ghost-analysis", commands) }()
	failed := nextStoryBatch(t, ctx, session)
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("negative transport did not exercise the partial write", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["owned-ghost-analysis"] {
		t.Fatal("partial publication acknowledged Ghost authorization", err)
	}
	connection.fail = false
	go func() { done <- activity.projectStoryCommands(ctx, "owned-ghost-analysis", commands) }()
	retried := nextStoryBatch(t, ctx, session)
	if len(retried.messages) != len(failed.messages) {
		t.Fatal("retry rebuilt phase publication")
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retried.messages[index].payload) || message.context != retried.messages[index].context {
			t.Fatal("retry changed frozen Ghost/player bytes", index)
		}
	}
	if err := finishStoryBatch(session, retried); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	current := core.MissionAuthority[key].(missionPlayerState).PlayerSensorState
	if current.Core != live.Core || current.CharacterKey != live.CharacterKey || current.LevelMetric != live.LevelMetric ||
		core.Senses[key].Sequence != 17 || !reflect.DeepEqual(*core.Senses[key].PlayerState, live) ||
		!reflect.DeepEqual(current.ObjectTokens, []uint32{ishtarAnalyzeToken}) {
		t.Fatal("phase token replacement changed current player/Ready/sequence", current)
	}
	if err := activity.projectStoryCommands(ctx, "owned-ghost-analysis", commands); err != nil || len(session.outbound) != 0 {
		t.Fatal("duplicate resent acknowledged Ghost authority", err)
	}
}
