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

func TestQueensRansomActualLiftAcknowledgementOpensOwnShieldAndBeam(t *testing.T) {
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
	primary, join := admitQueensShieldPrimary(t, main, "ransom-lift-primary", 215)
	core := primary.selectedCore
	runCheckpointExpiryRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	for index, tuple := range []struct {
		current, content int32
	}{{224, 28}, {96, 12}} {
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, worldAuthority{
			Current: &worldReference{bubbleReference: bubbleReference{
				Index: tuple.current, Ordinal: tuple.current, Hash: EmptyDefinitionHash, Kind: 1,
			}},
			Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}},
			State:     resourcePointer(int8(0)),
		})
		runCheckpointExpiryRequest(t, primary, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
		runCheckpointExpiryRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), tuple.content, uint32(index*2+1), true, false))
		runCheckpointExpiryRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), tuple.content, uint32(index*2+2), true, true))
	}
	if !core.Story.Started || activity.game.Snapshot().State["scene"] != "juncture" {
		t.Fatal("ordinary current96/content12 admission failed")
	}
	sendPrerequisite := func(kind string, data map[string]any) {
		t.Helper()
		state := activity.game.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := activity.game.Dispatch(t.Context(), game.Event{
			ID: fmt.Sprintf("prior/%d/%s", activity.game.Snapshot().Revision, kind), Type: kind, Data: data,
		}); err != nil {
			t.Fatal(err)
		}
	}
	// The five cleared lower groups are explicit prerequisites. Only the
	// original captured lift reports below exercise authenticated native input.
	sendPrerequisite("strike.trigger", map[string]any{"name": "lower"})
	for _, group := range []struct {
		name   string
		counts []int16
	}{{"sq_fallen_entrance", []int16{1}}, {"sq_fallen_btm01", []int16{1}},
		{"sq_major_vandal_blade", []int16{1}}, {"sq_vex_btm01", []int16{1, 1}},
		{"sq_vex_btm03", []int16{1, 0}}} {
		sendPrerequisite("strike.squad", map[string]any{
			"name": group.name, "generation": 1, "authorityGeneration": 1, "sequence": 1,
			"quota": group.counts, "consumedByTemplate": group.counts,
		})
	}
	runCheckpointExpiryRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	beamKey := StorySensorKey{queensRansomMission, 4, 18}
	shieldKey := StorySensorKey{queensRansomLower, 4, 0}
	deviceFields := func(key StorySensorKey) ObjectArgumentFields {
		t.Helper()
		state, ok := core.MissionAuthority[key].(ObjectInitialState)
		if !ok || !state.Enabled {
			t.Fatal("missing committed own device", key, state)
		}
		for _, argument := range state.Arguments {
			if argument.Fields != nil {
				return *argument.Fields
			}
		}
		t.Fatal("device has no committed channel arguments", key)
		return ObjectArgumentFields{}
	}
	before := deviceFields(beamKey)
	if before.Channel0Target != 0 || before.Channel2Target != 0 {
		t.Fatal("cold beam was enabled before the interaction", before)
	}
	stats := activity.game.Snapshot().State["stats"]
	var fixture struct {
		Records []struct {
			Frame int    `json:"frame"`
			Body  string `json:"selected_body_hex"`
		} `json:"records"`
	}
	data, err := os.ReadFile("testdata/queens-ransom-lift-interaction-native.json")
	if err != nil || json.Unmarshal(data, &fixture) != nil || len(fixture.Records) != 2 ||
		fixture.Records[0].Frame != 1470 || fixture.Records[1].Frame != 2593 {
		t.Fatal("independent captured lift fixture", err)
	}
	var acknowledgedRows []SelectedAccountResponse
	for index, record := range fixture.Records {
		body, err := hex.DecodeString(record.Body)
		if err != nil {
			t.Fatal(err)
		}
		rows := runCheckpointExpiryRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
		if index == 1 {
			acknowledgedRows = rows
		}
		if index == 0 && activity.game.Snapshot().State["liftActivated"] == true {
			t.Fatal("native inactive baseline enabled the lift")
		}
	}
	state := activity.game.Snapshot().State
	beam, shield := deviceFields(beamKey), deviceFields(shieldKey)
	if state["liftActivated"] != true || state["phase"] != "ascend" || state["ascended"] == true ||
		state["completed"] == true || !reflect.DeepEqual(state["stats"], stats) {
		t.Fatal("actual acknowledgement did not preserve the earned ascent boundary", state)
	}
	if beam.Channel0Target != 1 || beam.Channel0Revision <= before.Channel0Revision ||
		beam.Channel2Target != 1 || beam.Channel2Revision <= before.Channel2Revision {
		t.Fatal("earned lift acknowledgement did not enable both beam channels", beam)
	}
	if shield.Channel2Target != 1 || shield.Channel0Target != 0 || shield.Channel0Revision != 0 {
		t.Fatal("earned ascent did not open only the own shield motion channel", shield)
	}
	wholeShield := 0
	retained := core.MissionAuthority[shieldKey].(ObjectInitialState)
	for _, row := range acknowledgedRows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		parsed, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal("whole acknowledged effect did not parse", err)
		}
		for _, record := range parsed.Records {
			if record.Key != shieldKey {
				continue
			}
			reader := newBubbleReader(record.Data)
			wanted, err := retained.record(reader.bit())
			if err != nil || reader.err != nil || !reflect.DeepEqual(wanted, record.initialSensorRecord) {
				t.Fatal("whole-written shield differs from retained typed authority", err)
			}
			wholeShield++
		}
	}
	if wholeShield != 1 {
		t.Fatal("actual lift acknowledgement did not whole-write one shield update", wholeShield)
	}
	body, err := hex.DecodeString(fixture.Records[1].Body)
	if err != nil {
		t.Fatal(err)
	}
	runCheckpointExpiryRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
	if got := deviceFields(beamKey); got != beam {
		t.Fatal("duplicate acknowledged report restarted beam interpolation", got, beam)
	}
	if got := deviceFields(shieldKey); got != shield {
		t.Fatal("duplicate acknowledgement restarted shield motion", got, shield)
	}
}

func TestQueensRansomLiftPowerNativeFixtureAndOtherSceneRemainScoped(t *testing.T) {
	data, err := os.ReadFile("testdata/queens-ransom-lift-interaction-native.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Records []struct {
			Original string `json:"original_body_hex"`
			Selected string `json:"selected_body_hex"`
		} `json:"records"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil || len(fixture.Records) != 2 {
		t.Fatal("native lift source fixture", err)
	}
	for index, row := range fixture.Records {
		original, err := hex.DecodeString(row.Original)
		if err != nil {
			t.Fatal(err)
		}
		selected, err := hex.DecodeString(row.Selected)
		if err != nil {
			t.Fatal(err)
		}
		full, err := DecodeStorySense(original)
		if err != nil {
			t.Fatal("whole original native lift batch", err)
		}
		isolated, err := DecodeStorySense(selected)
		if err != nil || len(isolated.Records) != 1 || isolated.Prefix != full.Prefix {
			t.Fatal("isolated source record lost the original prefix", err)
		}
		record := isolated.Records[0]
		if record.Sensor != (StorySensorKey{queensRansomLower, 4, 17}) || record.Sequence != uint32(index+1) {
			t.Fatal("original lift identity or sequence changed", record)
		}
		matches := 0
		for _, candidate := range full.Records {
			if reflect.DeepEqual(candidate, record) {
				matches++
			}
		}
		state, ok := record.ObjectState()
		interaction, present := state.Interaction()
		if matches != 1 || !ok || !present || interaction.Revision != 1 || interaction.Active != (index == 1) {
			t.Fatal("captured inactive to active acknowledgement differs", state, interaction)
		}
	}
	commands, err := queensRansomEffects(game.Command{Type: "encounter.activate", Objective: "ascend"}, map[string]any{"scene": "terminus"})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if len(command.DeviceTargets) != 0 {
			t.Fatal("Terminus ascent updates an old Juncture device", command)
		}
	}
}
