package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type queensRansomTimedBlockFixture struct {
	Source struct {
		Objects []struct {
			Key       string
			Index     int
			Config    string
			Placement struct {
				Template  string
				Arguments []json.RawMessage
			}
		}
	} `json:"source_bindings"`
	Ascend struct {
		Frame int
		Body  string `json:"inner_body_hex"`
	} `json:"native_ascend"`
}

func queensRansomTimedBlockSource(t *testing.T) queensRansomTimedBlockFixture {
	t.Helper()
	data, err := os.ReadFile("testdata/queens-ransom-timed-blocks-source-native.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture queensRansomTimedBlockFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Source.Objects) != 10 || fixture.Ascend.Frame != 1527 {
		t.Fatal("independent timed-block fixture changed")
	}
	return fixture
}

func TestQueensRansomTimedBlocksSourceAndEarnedScope(t *testing.T) {
	fixture := queensRansomTimedBlockSource(t)
	var scene packageSceneDefinition
	for _, candidate := range queensRansomSourceFixture(t).Scenes {
		if candidate.MapBubble == 24 {
			scene = candidate
			break
		}
	}
	initial := queensRansomTimedBlockInitial(scene)
	if len(initial) != len(fixture.Source.Objects) {
		t.Fatal("cold source controller coverage")
	}
	for index, row := range fixture.Source.Objects {
		name := fmt.Sprintf("timed_blocks_%d[%d].o_block", index/5+1, index%5)
		matches := 0
		for _, sensor := range scene.Sensors {
			if sensor.Key == row.Key && sensor.Variant == 4 && sensor.Index == row.Index && sensor.Name == name {
				matches++
			}
		}
		if row.Key != "4c527387" || row.Index != index || matches != 1 || row.Config != fmt.Sprintf("%08x", 0x80fe781f+index) ||
			len(row.Placement.Arguments) != 0 || initial[index].State.Object.Enabled || initial[index].State.Object.Arguments != nil {
			t.Fatal("source controller or untouched native initialization differs", index, row)
		}
	}
	state := map[string]any{"scene": "terminus", "phase": "chasm", "lowerCleared": true,
		"liftActivated": true, "ascended": true, "chasmCrossed": false}
	commands, err := queensRansomEffects(game.Command{Type: "encounter.activate", Objective: "chasm"}, state)
	if err != nil {
		t.Fatal(err)
	}
	wanted := append(queensRansomTriggerCommands("chasm"), queensRansomTimedBlockCommands(state)...)
	if !reflect.DeepEqual(commands, wanted) || len(commands) != len(queensRansomTriggers)+10 {
		t.Fatal("earned chasm omitted source controller constructors", commands)
	}
	for _, command := range commands[len(queensRansomTriggers):] {
		object, ok := command.State.(ObjectInitialState)
		if !ok || !object.Enabled || object.Arguments != nil || command.DeviceTargets != nil || command.Restart {
			t.Fatal("native cycle was replaced by a target/timer override", command)
		}
	}
	for name, value := range map[string]any{"scene": "juncture", "phase": "ascend", "lowerCleared": false,
		"liftActivated": false, "ascended": false, "chasmCrossed": true} {
		t.Run(name, func(t *testing.T) {
			bad := maps.Clone(state)
			bad[name] = value
			actual, err := queensRansomEffects(game.Command{Type: "encounter.activate", Objective: "chasm"}, bad)
			if err != nil || !reflect.DeepEqual(actual, queensRansomTriggerCommands("chasm")) {
				t.Fatal("unearned scope constructed platforms", actual, err)
			}
		})
	}
	if len(queensRansomTimedBlockInitial(packageSceneDefinition{MapBubble: 12})) != 0 {
		t.Fatal("cold other scene received timed blocks")
	}
}

func TestQueensRansomTimedBlocksActualHandlerAfterNativeAscend(t *testing.T) {
	queensRansomRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(queensRansomSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, queensRansomSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "ransom-timed-primary", 215)
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	admit := func(current, content int32, sequence uint32) {
		t.Helper()
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, worldAuthority{
			Current:   &worldReference{bubbleReference: bubbleReference{Index: current, Ordinal: current, Hash: EmptyDefinitionHash, Kind: 1}},
			Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(0)),
		})
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
		runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), content, sequence, true, false))
		runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), content, sequence+1, true, true))
	}
	admit(224, 28, 1)
	admit(96, 12, 3)
	send := func(kind string, data map[string]any) {
		t.Helper()
		state := activity.game.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("prior/%d/%s", activity.game.Snapshot().Revision, kind), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	// Earlier combat/lift prerequisites are test scaffolding. Upper admission,
	// captured-shape ascent ingress and platform publication use normal handlers.
	send("strike.trigger", map[string]any{"name": "lower"})
	for _, group := range queensRansomEncounters[0].Groups {
		send("strike.squad", map[string]any{"name": group.Name, "generation": 1, "authorityGeneration": 1, "sequence": 1, "quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	send("strike.object", map[string]any{"name": "lift", "generation": 1, "authorityGeneration": 1, "sequence": 1, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	admit(192, 24, 5)
	for index := 0; index < 10; index++ {
		key := StorySensorKey{queensRansomTimedBlocks, 4, index}
		object, ok := core.MissionAuthority[key].(ObjectInitialState)
		if !ok || object.Enabled {
			t.Fatal("cold normal Terminus omitted inactive source authority", key, object)
		}
	}
	fixture := queensRansomTimedBlockSource(t)
	body, err := hex.DecodeString(fixture.Ascend.Body)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	if trigger.Sensor != (SensorReference{queensRansomMission, 29, 40}) || trigger.Header.Serial != 827409724 {
		t.Fatal("native source ascent tuple changed", trigger)
	}
	// Only the two selected-owner references are rebound to this disposable
	// test C03 namespace; serial, source tuple and native unknown fields stay.
	trigger.Header.Subject.Key = core.Join.Identity.CharacterKey
	trigger.Player.CharacterKey = core.Join.Identity.CharacterKey
	var writer SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := write(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	beforeStats := activity.game.Snapshot().State["stats"]
	request := NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
	runTriggerAdmissionRequest(t, primary, request)
	state := activity.game.Snapshot().State
	if state["scene"] != "terminus" || state["phase"] != "chasm" || state["ascended"] != true || state["chasmCrossed"] == true || !reflect.DeepEqual(state["stats"], beforeStats) {
		t.Fatal("actual ascent handler failed earned scope", state)
	}
	for index := 0; index < 10; index++ {
		key := StorySensorKey{queensRansomTimedBlocks, 4, index}
		object, ok := core.MissionAuthority[key].(ObjectInitialState)
		if !ok || !object.Enabled || object.Generation != 1 || object.Arguments != nil {
			t.Fatal("whole-written chasm omitted enabled source controller", key, object)
		}
	}
	before := activity.game.Snapshot()
	runTriggerAdmissionRequest(t, primary, request)
	if !reflect.DeepEqual(before, activity.game.Snapshot()) {
		t.Fatal("duplicate native ascent replayed progression")
	}
}
