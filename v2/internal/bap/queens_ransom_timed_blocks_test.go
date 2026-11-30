package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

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
