package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiNativeNodeTrial(t *testing.T) (*retailPresentationTrial, StorySenseRecord, StorySenseRecord) {
	t.Helper()
	body, err := os.ReadFile("testdata/roi-wretched-node-retirement.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Records []struct {
			Frame  int              `json:"frame"`
			Record StorySenseRecord `json:"record"`
		} `json:"records"`
	}
	if err := json.Unmarshal(body, &fixture); err != nil || len(fixture.Records) != 2 ||
		fixture.Records[0].Frame != 7218 || fixture.Records[1].Frame != 8024 {
		t.Fatal("captured node episode changed", err)
	}
	positive, retired := fixture.Records[0].Record, fixture.Records[1].Record
	if !positive.Enabled || len(positive.Values) != 1 || retired.Enabled || len(retired.Values) != 0 ||
		positive.State != 1 || retired.State != 1 || positive.Sequence != 1 || retired.Sequence != 2 {
		t.Fatal("native episode no longer describes a bound positive followed by removal")
	}
	prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/prefix", "fixture", game.WretchedEyeDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, event := range []game.Event{
		{Type: "activity.created"}, {Type: "activity.ready"},
		{Type: "strike.scene.ready", Data: map[string]any{"id": "bunker", "epoch": float64(0), "observationEpoch": float64(0)}},
	} {
		event.ID = fmt.Sprintf("explicit-offline-prefix/%d", i)
		if err := prefix.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "wretched-eye", Selection: roiWretchedEyeSelection, Scenes: map[int]int32{1: 32},
		CutoffState:    prefix.Snapshot().State,
		CutoffEvidence: []string{"explicit reducer-only Bunker prefix, no native node credit supplied"},
	})
	primary := trial.sessions[1]
	if err := primary.handleGeneratedStory(t.Context(), roiNodePlayerFeedback(t, primary)); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.activityAdapter().Project(t.Context(), trial.activity,
		game.Command{Type: "encounter.activate", Objective: "restore-bunker"}, trial.activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	return trial, positive, retired
}

func roiNodePlayerFeedback(t *testing.T, primary *Session) SelectedAccountRequest {
	t.Helper()
	request := roiNodeNativePlayerFeedback(t, primary, 1)
	body, err := orbisSenseForMission(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	request.Body = body
	return request
}

func roiNodeNativePlayerFeedback(t *testing.T, primary *Session, sequence uint32) SelectedAccountRequest {
	t.Helper()
	return roiNodeNativePlayerLifeFeedback(t, primary, sequence, false)
}

func roiNodeNativePlayerLifeFeedback(t *testing.T, primary *Session, sequence uint32, dead bool) SelectedAccountRequest {
	t.Helper()
	key := primary.selectedCore.primaryPlayerSensorKey()
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: primary.restorationWire().current.Index >> 3,
		DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: true, Unknown0A: dead}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	if err := player.writeForBuild(&writer, bapwire.ClientBuildOrbis56578); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest(primary.serviceToken, SAKind06, writer.Bytes(), 0)
}

func sendROINativeNode(t *testing.T, trial *retailPresentationTrial, record StorySenseRecord) {
	t.Helper()
	primary := trial.sessions[1]
	body := carryRecoverySenseBatch(record)
	if err := primary.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0)); err != nil {
		t.Fatal(err)
	}
}

func TestROIStrikeNativeNodeRetirementKeepsGenericRemovalDistinct(t *testing.T) {
	trial, positive, retired := roiNativeNodeTrial(t)
	sendROINativeNode(t, trial, positive)
	state := trial.activity.game.Snapshot().State
	if state["nativeNodeScope"] == nil || state["nativeNodeScope"] == "" {
		t.Fatal("ordinary native input never established the source scope")
	}
	sendROINativeNode(t, trial, retired)
	state = trial.activity.game.Snapshot().State
	if state["nodes"].(map[string]any)["a"] != true || state["nodes"].(map[string]any)["b"] == true {
		t.Fatal("exact native node did not retire independently", state["nodes"], state["nativeNodeLives"])
	}
	object := state["objects"].(map[string]any)["node-a"].(map[string]any)
	if object["boundDead"] != false {
		t.Fatal("mission-local retirement changed generic missing-getter semantics", object)
	}
	before := trial.activity.game.Snapshot().Revision
	sendROINativeNode(t, trial, retired)
	if state["nodes"].(map[string]any)["b"] == true || trial.activity.game.Snapshot().Revision != before {
		t.Fatal("duplicate terminal changed node credit")
	}
}

func TestROIStrikeNativeNodeRetirementSurvivesOuterPlayerUpdates(t *testing.T) {
	trial, positive, retired := roiNativeNodeTrial(t)
	primary := trial.sessions[1]
	input := func(request SelectedAccountRequest) {
		t.Helper()
		if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal("actual outer native input", err)
		}
	}
	input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(positive), 0))
	before := trial.activity.game.Snapshot().State
	scope, revision := before["nativeNodeScope"], before["nativeNodeScopeRevision"]
	if scope == nil || scope == "" {
		t.Fatal("missing admitted node scope")
	}
	// Ordinary F12 updates carry a native-only word. The outer handler removes
	// it before mission adapters receive the batch, including between real hits.
	input(roiNodeNativePlayerFeedback(t, primary, 2))
	after := trial.activity.game.Snapshot().State
	if after["nativeNodeScope"] != scope || after["nativeNodeScopeRevision"] != revision ||
		!reflect.DeepEqual(after["nativeNodeLives"], before["nativeNodeLives"]) {
		t.Fatal("normalized living-player update invalidated the node witness", after["nativeNodeScopeRevision"])
	}
	input(NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(retired), 0))
	state := trial.activity.game.Snapshot().State
	if state["nodes"].(map[string]any)["a"] != true || state["objects"].(map[string]any)["node-a"].(map[string]any)["boundDead"] != false {
		t.Fatal("outer native live/player/removal episode lost its distinct mission retirement", state["nodes"])
	}
}

func TestROIStrikeNativeNodeRetirementRejectsColdAndReplacedLives(t *testing.T) {
	for _, control := range []string{"first-zero", "unbound-positive", "new-admission", "new-generation", "dead-player", "wrong-owner", "unpublished-generation"} {
		t.Run(control, func(t *testing.T) {
			trial, positive, retired := roiNativeNodeTrial(t)
			if control != "first-zero" {
				if control == "unbound-positive" {
					positive.Values = nil
				}
				sendROINativeNode(t, trial, positive)
			}
			primary := trial.sessions[1]
			switch control {
			case "new-admission":
				primary.selectedCore.combatAdmissionIdentity[0] ^= 1
			case "new-generation":
				retired.State++
			case "dead-player":
				primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown0A = true
			case "wrong-owner":
				trial.activity.sockets[0] = trial.main
			case "unpublished-generation":
				key := positive.Sensor
				demand := primary.selectedCore.MissionAuthority[key].(ObjectInitialState)
				demand.Generation++
				primary.selectedCore.MissionAuthority[key] = demand
			}
			sendROINativeNode(t, trial, retired)
			if trial.activity.game.Snapshot().State["nodes"].(map[string]any)["a"] == true {
				t.Fatal("unqualified node retirement earned progress", control)
			}
		})
	}
}

func TestROIStrikeNativeNodeRetirementRetriesFailedWholeWrite(t *testing.T) {
	trial, positive, retired := roiNativeNodeTrial(t)
	sendROINativeNode(t, trial, positive)
	primary := trial.sessions[1]
	trial.connections[1].fail.Store(true)
	err := primary.handleGeneratedStory(t.Context(), NewSelectedAccountRequest(primary.serviceToken,
		SAKind06, carryRecoverySenseBatch(retired), 0))
	if err == nil {
		t.Fatal("expected the real objective/disable publication to fail")
	}
	state := trial.activity.game.Snapshot().State
	if state["nodes"].(map[string]any)["a"] != true || len(trial.activity.game.Snapshot().Pending) == 0 {
		t.Fatal("failed publication lost the committed native retirement")
	}
	proof := state["nativeNodeRetirements"].(map[string]any)["a"]
	trial.connections[1].fail.Store(false)
	if err := trial.activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(trial.activity.game.Snapshot().Pending) != 0 {
		t.Fatal("successful retry retained the original outbox")
	}
	sendROINativeNode(t, trial, retired)
	if !reflect.DeepEqual(trial.activity.game.Snapshot().State["nativeNodeRetirements"].(map[string]any)["a"], proof) {
		t.Fatal("retry or duplicate replaced the original source proof")
	}
}
