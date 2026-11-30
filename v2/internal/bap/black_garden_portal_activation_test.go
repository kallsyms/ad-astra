package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type blackGardenPortalAdmission struct {
	main, primary, world *Session
	activity             *activityInstance
	advance              func(*Session, SelectedAccountRequest)
	current              func(*Session, SelectedAccountRequest, int32)
}

// Actual leased C03, heartbeat, Current, load, Ready and Started establish both
// streams. No core, authority, readiness or native arrival credit is seeded.
func admitBlackGardenPortalForTest(t *testing.T) blackGardenPortalAdmission {
	t.Helper()

	previous, existed := activityDefinitions[marsBlackGardenActivity]
	activityDefinitions[marsBlackGardenActivity] = blackGardenDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[marsBlackGardenActivity] = previous
		} else {
			delete(activityDefinitions, marsBlackGardenActivity)
		}
	})
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(marsBlackGardenActivity); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, marsBlackGardenActivity); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	t.Cleanup(activity.cancelMissionDeadline)
	primary, join := admitTriggerReporter(t, main, "black-garden-portal-primary", 20101)
	advance := func(session *Session, request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, session, request)
		if session.selectedCore == nil {
			return
		} // Successful C0e retires this core.
		if err := session.flushSelectedAccountPublication(t.Context(), session.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	advance(primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	current := func(session *Session, request SelectedAccountRequest, index int32) {
		t.Helper()
		var w SchemaBitWriter
		w.WriteBit(true)
		writeWorldDelta(&w, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: index, Index: index, Hash: EmptyDefinitionHash, Kind: 1, Mode: 0}}})
		advance(session, NewSelectedAccountRequest(request.ServiceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0))
	}
	goal := primary.selectedCore.Startup.Playable
	current(primary, join, 144)
	advance(primary, startupLoadRequest(join, 3, goal))
	advance(primary, startupLoadRequest(join, 0, goal))
	advance(primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 18, 1, true, false))
	advance(primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 18, 2, true, true))
	world, worldJoin := admitTriggerReporter(t, main, "black-garden-portal-world", 20102)
	advance(world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	current(world, worldJoin, 208)
	current(primary, join, 208)
	advance(primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 26, 3, true, true))
	return blackGardenPortalAdmission{main, primary, world, activity, advance, current}
}

func assertBlackGardenPortalAuthority(t *testing.T, session *Session, opened bool) ObjectInitialState {
	t.Helper()
	core := session.selectedCore
	state, exists := core.MissionAuthority[StorySensorKey{blackGardenValley, 4, 41}].(ObjectInitialState)
	if !exists || !state.Enabled {
		t.Fatal("physical gate41 is unallocated", exists, state)
	}
	target := float32(0)
	if opened {
		target = 1
	}
	channels := 0
	for _, argument := range state.Arguments {
		if argument.Fields == nil {
			continue
		}
		channels++
		expectedRevision := int32(1)
		if opened {
			expectedRevision = 2
		}
		if argument.Fields.Channel2Target != target || argument.Fields.Channel2Revision != expectedRevision {
			t.Fatal("source device_position target/revision", argument.Fields, target)
		}
		if argument.Fields.Channel0Revision != 0 || argument.Fields.Channel1Revision != 0 {
			t.Fatal("gate correction changed unrelated device channels", argument.Fields)
		}
	}
	if channels != 1 {
		t.Fatal("gate omitted unique typed motion authority", channels)
	}
	start, exists := core.MissionAuthority[StorySensorKey{blackGardenValley, 4, 7}].(ObjectInitialState)
	if !exists || start.Enabled != opened || len(start.Arguments) != 0 {
		t.Fatal("original large-start allocation changed", exists, start)
	}
	if session.conn.(*storyPartialWriteConn).writes == 0 {
		t.Fatal("authority did not pass the actual serving writer")
	}
	primary := session.missionInstance().sockets[0]
	player := primary.selectedCore.currentMissionPlayer(primary.selectedCore.primaryPlayerSensorKey())
	var tokens []uint32
	if opened {
		tokens = blackGardenPortalSourceTokens(t)
	}
	if !reflect.DeepEqual(player.ObjectTokens, tokens) && !(len(player.ObjectTokens) == 0 && len(tokens) == 0) {
		t.Fatal("actual primary F12 omitted source contact admission", player.ObjectTokens, tokens)
	}
	return state
}

type blackGardenPortalSourceSpan struct {
	Offset int    `json:"offset"`
	Hex    string `json:"hex"`
}

type blackGardenPortalSourceFilter struct {
	Tag              string                        `json:"tag"`
	DefinitionOffset int                           `json:"definition_offset"`
	DefinitionSchema string                        `json:"definition_schema"`
	Spans            []blackGardenPortalSourceSpan `json:"spans"`
}

func blackGardenPortalSourceTokens(t *testing.T) []uint32 {
	t.Helper()
	data, err := os.ReadFile("testdata/black-garden-portal-contact-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source      blackGardenPortalSourceFilter `json:"source"`
		Destination blackGardenPortalSourceFilter `json:"destination"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	filters := []struct {
		source      blackGardenPortalSourceFilter
		tag         string
		mode        byte
		rowOffset   int
		rowRelative uint32
	}{
		{fixture.Source, "816ce0b4", 1, 432, 48},
		{fixture.Destination, "809c43a8", 2, 560, 176},
	}
	var tokens []uint32
	for _, filter := range filters {
		if filter.source.Tag != filter.tag || filter.source.DefinitionOffset != 196 || filter.source.DefinitionSchema != "808027f0" {
			t.Fatal("source portal component definition changed", filter.tag)
		}
		spans := map[int][]byte{}
		for _, span := range filter.source.Spans {
			decoded, err := hex.DecodeString(span.Hex)
			if err != nil {
				t.Fatal(err)
			}
			spans[span.Offset] = decoded
		}
		mode, header, row := spans[280], spans[356], spans[filter.rowOffset]
		if len(mode) != 4 || mode[1] != filter.mode || mode[2] != 21 ||
			len(header) != 16 || len(row) != 16 || header[4] != 0 ||
			binary.BigEndian.Uint32(header[8:]) != 1 || binary.BigEndian.Uint32(header[12:]) != filter.rowRelative ||
			row[0] != 0 || binary.BigEndian.Uint32(row[4:]) != 8 || binary.BigEndian.Uint32(row[8:]) != 0x808026a0 {
			t.Fatal("source portal filter is not the exact group21 all/single/non-inverted identifier predicate", filter.tag)
		}
		tokens = append(tokens, binary.BigEndian.Uint32(row[12:]))
	}
	return tokens
}

func blackGardenPortalNativeRequests(t *testing.T, session *Session) []SelectedAccountRequest {
	t.Helper()
	data, err := os.ReadFile("testdata/black-garden-gate-activation-native.json")
	if err != nil {
		t.Fatal(err)
	}
	type captured struct {
		Body  string `json:"request_body_hex"`
		Hash  string `json:"request_body_sha256"`
		Frame int    `json:"frame"`
	}
	var fixture struct {
		Initial captured `json:"initial"`
		Final   captured `json:"row"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Initial.Frame != 6117 || fixture.Final.Frame != 9481 {
		t.Fatal("actual201 sparse generation/quota chronology changed")
	}
	var requests []SelectedAccountRequest
	for _, row := range []captured{fixture.Initial, fixture.Final} {
		body, err := hex.DecodeString(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(body)
		if hex.EncodeToString(hash[:]) != row.Hash {
			t.Fatal("native201 body changed")
		}
		update, err := DecodeStorySense(body)
		if err != nil {
			t.Fatal("complete native201 C06", err)
		}
		found := false
		for _, record := range update.Records {
			if record.Sensor != (StorySensorKey{blackGardenValley, 1, 35}) {
				continue
			}
			sensed, ok := record.SquadState()
			if !ok {
				t.Fatal("native squad35 schema")
			}
			if row.Frame == 6117 && (sensed.Generation == nil || *sensed.Generation != 1) {
				t.Fatal("captured initial generation")
			}
			if row.Frame == 9481 && (sensed.Generation != nil || !reflect.DeepEqual(sensed.ConsumedByTemplate, []int32{1})) {
				t.Fatal("captured final sparse quota")
			}
			found = true
		}
		if !found {
			t.Fatal("complete native body omitted squad35")
		}
		requests = append(requests, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
	}
	return requests
}

func TestBlackGardenActualGateActivationColdQuotaDuplicateAndEarnedReload(t *testing.T) {
	trial := admitBlackGardenPortalForTest(t)
	activity, world := trial.activity, trial.world
	t.Run("cold", func(t *testing.T) {
		assertBlackGardenPortalAuthority(t, world, false)
		state := activity.game.Snapshot().State
		if state["valleyReached"] == true || state["gateGuardsCleared"] == true || state["gateEntered"] == true {
			t.Fatal("cold constructor granted an encounter or arrival", state)
		}
		if _, exists := trial.primary.selectedCore.MissionAuthority[StorySensorKey{blackGardenValley, 4, 41}]; exists {
			t.Fatal("primary acquired the world-owned physical gate")
		}
	})
	// Labelled offline prerequisites exclude the final source squad35. Only
	// its complete captured native201 C06 below supplies the last clear.
	snapshot := activity.game.Snapshot().State
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "offline-portal-approach", Type: "strike.trigger", Data: map[string]any{
		"name": "valley", "scene": snapshot["scene"], "epoch": snapshot["sceneEpoch"], "observationEpoch": snapshot["observationEpoch"],
	}}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, group := range blackGardenCohorts["gate"].Groups {
		if group.Name == "scp_vexcloud_gate._squad[3]" {
			continue
		}
		state := activity.game.Snapshot().State
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: "offline-clear/" + group.Name, Type: "strike.squad", Data: map[string]any{
			"name": group.Name, "sequence": 1, "generation": 1, "authorityGeneration": 1, "quota": group.Counts, "consumedByTemplate": group.Counts,
			"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		}}); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	requests := blackGardenPortalNativeRequests(t, world)
	trial.advance(world, requests[0])
	t.Run("five-clear-native-initial", func(t *testing.T) {
		assertBlackGardenPortalAuthority(t, world, false)
		state := activity.game.Snapshot().State
		if state["gateGuardsCleared"] == true || len(state["clearedGroups"].(map[string]any)) != 5 {
			t.Fatal("five offline prerequisites did not retain exactly five clears", state)
		}
	})
	beforePlayer := trial.primary.selectedCore.currentMissionPlayer(trial.primary.selectedCore.primaryPlayerSensorKey())
	trial.advance(world, requests[1])
	opened := assertBlackGardenPortalAuthority(t, world, true)
	afterPlayer := trial.primary.selectedCore.currentMissionPlayer(trial.primary.selectedCore.primaryPlayerSensorKey())
	afterPlayer.ObjectTokens = beforePlayer.ObjectTokens
	if !reflect.DeepEqual(afterPlayer, beforePlayer) {
		t.Fatal("actual last-clear token publication replaced unrelated player fields")
	}
	earned := activity.game.Snapshot()
	t.Run("captured-last-clear", func(t *testing.T) {
		if earned.State["gateGuardsCleared"] != true || earned.State["phase"] != "gate" || earned.State["gateEntered"] == true || len(earned.Pending) != 0 {
			t.Fatal("native last quota failed activation or invented arrival", earned)
		}
	})
	trial.advance(world, requests[1])
	t.Run("duplicate", func(t *testing.T) {
		if !reflect.DeepEqual(opened, assertBlackGardenPortalAuthority(t, world, true)) || !reflect.DeepEqual(earned.State, activity.game.Snapshot().State) {
			t.Fatal("duplicate native quota restarted motion or changed earned state")
		}
	})
	// Normal auxiliary departure and a new authenticated lease replace the
	// stream. The owned primary/earned mission remain; no old core is carried.
	oldCore := world.selectedCore
	trial.advance(world, NewSelectedAccountRequest(world.serviceToken, SAPeerLeaveRequest, (SelectedAccountPeerLeaveBody{}).Marshal(), 0))
	if world.selectedCore != nil || activity.sockets[1] != nil {
		t.Fatal("ordinary world departure failed")
	}
	fresh, join := admitTriggerReporter(t, trial.main, "black-garden-portal-reload", 20103)
	trial.advance(fresh, NewSelectedAccountRequest(fresh.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	trial.current(fresh, join, 208)
	// A replacement world alone does not replay an already reconciled scene.
	// Exercise the existing earned-reload Resume producer, then consume a fresh
	// owned primary player report before restoring the physical projection.
	if err := activity.activityAdapter().Resume(t.Context(), activity, "portal-earned-reload"); err != nil {
		t.Fatal(err)
	}
	trial.advance(trial.primary, startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: trial.primary.serviceToken}, trial.primary.selectedCore.primaryPlayerSensorKey(), 26, 4, true, true))
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Run("earned-reload", func(t *testing.T) {
		if fresh.selectedCore == oldCore || fresh.selectedCore.Role != SelectedAccountCurrentWorldStream {
			t.Fatal("readmission retained retired native authority")
		}
		assertBlackGardenPortalAuthority(t, fresh, true)
		state := activity.game.Snapshot().State
		if state["gateGuardsCleared"] != true || state["gateEntered"] == true || state["completed"] == true {
			t.Fatal("readmission changed earned clear or credited arrival", state)
		}
	})
}

func TestBlackGardenPortalContactTokenScopeAndLowerPolicy(t *testing.T) {
	tokens := blackGardenPortalSourceTokens(t)
	for _, tc := range []struct {
		name  string
		state map[string]any
		want  []uint32
	}{
		{"earned-valley", map[string]any{"scene": "valley", "phase": "gate", "gateGuardsCleared": true}, tokens},
		{"cold", map[string]any{"scene": "valley", "phase": "gate"}, nil},
		{"pre-clear", map[string]any{"scene": "valley", "phase": "gate", "gateGuardsCleared": false}, nil},
		{"wrong-phase", map[string]any{"scene": "valley", "phase": "travel", "gateGuardsCleared": true}, nil},
		{"other-scene", map[string]any{"scene": "catacombs", "phase": "gate", "gateGuardsCleared": true}, nil},
		{"arrival-clears", map[string]any{"scene": "valley", "phase": "gate", "gateGuardsCleared": true, "gateEntered": true}, nil},
		{"completed-clears", map[string]any{"scene": "valley", "phase": "gate", "gateGuardsCleared": true, "completed": true}, nil},
		{"lower-two-scans", map[string]any{"scene": "lower", "lowerReached": true}, []uint32{0x2d8f17df, 0xf348e09a}},
		{"lower-east-only", map[string]any{"scene": "lower", "lowerReached": true, "westScanned": true}, []uint32{0xf348e09a}},
		{"lower-conflux", map[string]any{"scene": "lower", "lowerReached": true, "westScanned": true, "eastScanned": true}, []uint32{0xe2e80144}},
		{"lower-consumed", map[string]any{"scene": "lower", "lowerReached": true, "confluxScanned": true}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			command := blackGardenPlayerTokens(tc.state)
			if command.Role != 1 || command.Registry != storyCommonRegistry || command.Name != "players[0]" || command.Family != 12 || command.PlayerTokens == nil {
				t.Fatal("token publication escaped the owned primary player")
			}
			got := *command.PlayerTokens
			if len(got) != len(tc.want) || len(got) != 0 && !reflect.DeepEqual(got, tc.want) {
				t.Fatal("source portal scope or existing Lower token policy changed", got, tc.want)
			}
		})
	}
}

func TestBlackGardenPortalContactTokenFrozenWritePreservesOwnedPlayer(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	key := StorySensorKey{storyCommonRegistry, 12, 5}
	live := initialPlayerSensorState(0x123456789abcdef)
	live.Core = PlayerCore{ContentOrdinal: 26, DefinitionHash: 0xaabbccdd, Unknown08: true, Unknown09: true}
	live.LevelMetric = 37
	live.Adjustments = []PlayerAdjustment{{Unknown00: 3, Unknown04: 4}}
	core := &selectedAccountCore{Catalog: "black-garden", Role: SelectedAccountPrimaryStream, Story: &storyMissionState{Started: true},
		PlayerCharacterKey: live.CharacterKey, Senses: map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 77, PlayerState: &live}}}
	connection := &storyPartialWriteConn{fail: true}
	activity := &activityInstance{kind: "black-garden"}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		outbound: make(chan outboundBatch, 1), conn: connection, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	activity.sockets[0] = session
	command := blackGardenPlayerTokens(map[string]any{"scene": "valley", "phase": "gate", "gateGuardsCleared": true})
	done := make(chan error, 1)
	go func() {
		done <- activity.projectStoryCommands(ctx, "earned-portal-token", []storySensorCommand{command})
	}()
	failed := nextStoryBatch(t, ctx, session)
	if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("partial write control did not refuse", err)
	}
	if err := <-done; !errors.Is(err, io.ErrClosedPipe) || activity.storyApplied["earned-portal-token"] {
		t.Fatal("partial token write acquired an acknowledgement", err)
	}
	connection.fail = false
	go func() {
		done <- activity.projectStoryCommands(ctx, "earned-portal-token", []storySensorCommand{command})
	}()
	retried := nextStoryBatch(t, ctx, session)
	if len(failed.messages) != len(retried.messages) {
		t.Fatal("same-owner retry changed whole batch extent")
	}
	for index, message := range failed.messages {
		if !bytes.Equal(message.payload, retried.messages[index].payload) || message.context != retried.messages[index].context {
			t.Fatal("same-owner token retry changed frozen bytes/context")
		}
	}
	if err := finishStoryBatch(session, retried); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	current := core.currentMissionPlayer(key)
	if !reflect.DeepEqual(current.ObjectTokens, blackGardenPortalSourceTokens(t)) {
		t.Fatal("successful whole write omitted exact source contact identifier")
	}
	current.ObjectTokens = live.ObjectTokens
	if !reflect.DeepEqual(current, live) || core.Senses[key].Sequence != 77 || !reflect.DeepEqual(*core.Senses[key].PlayerState, live) {
		t.Fatal("token publication replaced unrelated identity/observations")
	}
	if err := activity.projectStoryCommands(ctx, "earned-portal-token", []storySensorCommand{command}); err != nil || len(session.outbound) != 0 {
		t.Fatal("duplicate token effect resent acknowledged authority", err)
	}
}
