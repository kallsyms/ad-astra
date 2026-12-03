package bap

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func plagueDestructibleRetirementTrial(t *testing.T, stageID string, current int32) *retailPresentationTrial {
	t.Helper()
	chapter := roiPlaguelandsChapter()
	prefix, err := game.OpenDefinition(t.Context(), t.Name()+"/cutoff", "fixture", chapter.gameDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := prefix.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	cutoff := prefix.Snapshot().State
	earned := cutoff["earnedStages"].(map[string]any)
	for index, stage := range chapter.Stages {
		if stage.ID == stageID {
			cutoff["stageIndex"], cutoff["phase"], cutoff["scene"] = float64(index), stage.ID, roiCampaignSceneID(current)
			cutoff["sceneEpoch"] = float64(1)
			break
		}
		earned[stage.ID] = true
	}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: chapter.Kind, Selection: chapter.Selection, Scenes: map[int]int32{1: current},
		MainWriter: true, CutoffState: cutoff,
		CutoffEvidence: []string{"explicit offline Plaguelands prefix; no current object credit supplied"},
	})
	t.Cleanup(trial.activity.cancelMissionDeadline)
	primary := trial.sessions[1]
	inputPlagueNativeSense(t, primary, roiCampaignNativePlayerFeedback(t, primary, current/8, 1, true))
	roiCampaignPublishNativeWorld(t, trial)
	if err := trial.activity.activityAdapter().Project(t.Context(), trial.activity,
		game.Command{Type: "encounter.activate", Objective: "current"}, trial.activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	return trial
}

func plagueGeneratorRetirementTrial(t *testing.T) (*retailPresentationTrial, [2][2]StorySenseRecord) {
	t.Helper()
	trial := plagueDestructibleRetirementTrial(t, "destroy-shield-generators", 32)
	// Retain the exact fields of both real Orbis C06 pairs. The test encodes
	// them with the current test admission and published generation.
	body, err := os.ReadFile("testdata/roi-plaguelands-generator-retirements.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Build      int `json:"build"`
		Current    int `json:"current"`
		Generators [][]struct {
			FrameOrder int              `json:"frame_order"`
			Record     StorySenseRecord `json:"record"`
		} `json:"generators"`
	}
	if err := json.Unmarshal(body, &fixture); err != nil || fixture.Build != 56578 || fixture.Current != 32 || len(fixture.Generators) != 2 {
		t.Fatal("missing two captured native F4 lifetimes", err)
	}
	var records [2][2]StorySenseRecord
	for generator, pair := range fixture.Generators {
		if len(pair) != 2 || pair[0].FrameOrder >= pair[1].FrameOrder {
			t.Fatal("native F4 allocation and withdrawal are out of order", generator)
		}
		key := StorySensorKey{roiPlagueBunker, 4, generator + 39}
		live, ok := pair[0].Record.ObjectState()
		_, bound := live.BoundEntity()
		gone, retired := pair[1].Record.ObjectState()
		if pair[0].Record.Sensor != key || pair[1].Record.Sensor != key || !ok || !bound || !live.HasLiveEntity ||
			!retired || gone.HasLiveEntity || len(gone.Values) != 0 || live.Generation <= 0 || live.Generation != gone.Generation ||
			pair[0].Record.Sequence != 1 || pair[1].Record.Sequence != 2 {
			t.Fatal("retained known native generator fields differ", generator)
		}
		records[generator] = [2]StorySenseRecord{pair[0].Record, pair[1].Record}
	}
	return trial, records
}

func plagueArtilleryReports(t *testing.T) [3][2]StorySenseRecord {
	t.Helper()
	body, err := os.ReadFile("testdata/roi-plaguelands-artillery-retirement.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Build   int `json:"build"`
		Current int `json:"current"`
		Guns    [][]struct {
			FrameOrder int              `json:"frame_order"`
			Record     StorySenseRecord `json:"record"`
		} `json:"guns"`
	}
	if err := json.Unmarshal(body, &fixture); err != nil || fixture.Build != 56578 || fixture.Current != 160 || len(fixture.Guns) != 3 {
		t.Fatal("missing the three native artillery F4 lifetimes", err)
	}
	var records [3][2]StorySenseRecord
	for offset, pair := range fixture.Guns {
		if len(pair) != 2 || pair[0].FrameOrder >= pair[1].FrameOrder {
			t.Fatal("native artillery allocation and withdrawal are out of order", offset)
		}
		key := StorySensorKey{roiPlagueTrenches, 4, 82 + offset}
		live, terminal := pair[0].Record, pair[1].Record
		liveState, livePresent := live.ObjectState()
		terminalState, terminalPresent := terminal.ObjectState()
		_, bound := liveState.BoundEntity()
		if live.Sensor != key || terminal.Sensor != key || !livePresent || !liveState.HasLiveEntity || !bound ||
			!terminalPresent || terminalState.HasLiveEntity || len(terminalState.Values) != 0 ||
			liveState.Generation != 5 || terminalState.Generation != 5 || live.LoadEpoch != 4 || terminal.LoadEpoch != 4 ||
			live.Sequence != 1 || terminal.Sequence != 2 {
			t.Fatal("captured final-life artillery fields changed", live, terminal)
		}
		records[offset] = [2]StorySenseRecord{live, terminal}
	}
	return records
}

func sendPlagueArtilleryReport(t *testing.T, primary *Session, report StorySenseRecord) {
	t.Helper()
	// The request prefix carries the owned test load epoch. The record keeps
	// the native argument/body shape while reflecting this test's allocation.
	var body SchemaBitWriter
	native := carryRecoverySenseBatch(report)
	body.WriteUint(uint64(report.LoadEpoch)<<1, 10)
	copySchemaBits(&body, native, 10, len(native)*8)
	inputPlagueNativeSense(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, body.Bytes(), 0))
}

func plagueAllocatedArtilleryReports(t *testing.T, primary *Session, reports [2]StorySenseRecord) [2]StorySenseRecord {
	t.Helper()
	key := reports[0].Sensor
	demand, ok := primary.selectedCore.MissionAuthority[key].(ObjectInitialState)
	if !ok || !demand.Enabled || demand.Generation <= 0 || len(demand.Arguments) != 1 ||
		!demand.Arguments[0].ReportBoundEntity {
		t.Fatal("artillery object lacks a published bound-entity demand", key, demand)
	}
	for index := range reports {
		reports[index].State = demand.Generation
		reports[index].LoadEpoch = primary.restorationWire().sensorEpoch
	}
	return reports
}

func TestROIPlagueArtilleryNativeWithdrawalStopsOnlyItsBoundGun(t *testing.T) {
	trial := plagueDestructibleRetirementTrial(t, "disable-guns", 160)
	primary := trial.sessions[1]
	reports := plagueAllocatedArtilleryReports(t, primary, plagueArtilleryReports(t)[1])
	motions := func() [3]DeviceControllerChannel {
		t.Helper()
		var result [3]DeviceControllerChannel
		for offset := range result {
			key := StorySensorKey{roiPlagueTrenches, 22, 57 + offset}
			device, ok := primary.selectedCore.MissionAuthority[key].(DeviceControllerState)
			if !ok {
				t.Fatal("missing authored artillery device", key)
			}
			result[offset] = device.Channels[deviceControllerMotionChannel]
		}
		return result
	}
	before := motions()
	if before[0].Target != 1 || before[1].Target != 1 || before[2].Target != 1 {
		t.Fatal("artillery does not start active", before)
	}
	for _, report := range reports {
		sendPlagueArtilleryReport(t, primary, report)
	}
	state := trial.activity.game.Snapshot().State
	proofs := state["stageProofs"].(map[string]any)
	if len(proofs) != 1 || proofs["bound-object-dead/gun-two"] != true || state["phase"] != "disable-guns" {
		t.Fatal("withdrawal changed the wrong artillery progress", state["phase"], proofs)
	}
	object := state["objects"].(map[string]any)["gun-two"].(map[string]any)
	if object["hasLiveEntity"] != false || object["boundDead"] != false {
		t.Fatal("withdrawal changed the generic bound-death semantics", object)
	}
	after := motions()
	if after[0] != before[0] || after[2] != before[2] || after[1].Target != 0 || after[1].Revision != before[1].Revision+1 {
		t.Fatal("withdrawal did not stop only the exact authored gun", before, after)
	}
}

func TestROIPlagueArtilleryRetirementsSurviveCheckpointRetry(t *testing.T) {
	trial := plagueDestructibleRetirementTrial(t, "disable-guns", 160)
	primary, activity := trial.sessions[1], trial.activity
	captured := plagueArtilleryReports(t)
	retire := func(reports [2]StorySenseRecord) {
		t.Helper()
		for _, report := range plagueAllocatedArtilleryReports(t, primary, reports) {
			sendPlagueArtilleryReport(t, primary, report)
		}
	}
	published := func(disabled int) {
		t.Helper()
		for offset, pair := range captured {
			key := pair[0].Sensor
			active := offset >= disabled
			object, ok := activity.publishedObjectState(primary, primary.selectedCore, key)
			deviceKey := StorySensorKey{roiPlagueTrenches, 22, 57 + offset}
			device, deviceOK := activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, deviceKey).(DeviceControllerState)
			if !ok || object.Enabled != active || !deviceOK ||
				device.Channels[deviceControllerMotionChannel].Target != binaryDeviceMotionTarget(active) {
				t.Fatal("artillery F4 allocation and F22 projection disagree", key, active, object, device)
			}
		}
	}
	dispatch := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(t.Context()); err != nil {
			t.Fatal(err)
		}
	}

	published(0)
	first := plagueAllocatedArtilleryReports(t, primary, captured[0])
	retire(captured[0])
	published(1)
	state := activity.game.Snapshot().State
	receipt := state["plagueDestructibleRetirements"].(map[string]any)["gun-one"]
	scene, epoch := state["scene"].(string), state["sceneEpoch"].(float64)
	dispatch("gun-retry/ordinary-death", "combat.report", map[string]any{
		"kind": "death", "solo": false, "checkpointWipe": false,
	})
	if activity.game.Snapshot().State["interrupted"] == true {
		t.Fatal("ordinary death armed a wipe")
	}
	dispatch("gun-retry/ordinary-respawn", "player.respawned", map[string]any{"scene": scene, "epoch": epoch})
	published(1)

	dispatch("gun-retry/wipe", "combat.report", map[string]any{
		"kind": "death", "solo": true, "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": scene, "index": 160, "epoch": epoch, "phase": "disable-guns"},
	})
	if activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("qualified wipe did not interrupt the encounter")
	}
	// Exercise the real checkpoint definition and fixed-object constructor
	// used by the checkpoint service before it emits the retry event.
	definition, err := activity.checkpointDefinition(scene, "disable-guns")
	if err != nil {
		t.Fatal(err)
	}
	body, err := activity.checkpointPolicy().Generate(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := primary.selectedCore
	lifetimes, err := prepareCheckpointObjectLifetime(activity, primary, core, body)
	if err != nil {
		t.Fatal(err)
	}
	prepared := checkpointArmPreparation{
		core: core, next: sceneCheckpoint{epoch: 1}, definition: definition, objects: lifetimes,
		generate: func(string, byte) ([]byte, error) { return body, nil },
	}
	prepared.bindObjectLifetime(scene)
	constructor, err := prepared.generate(scene, 1)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := parseSensorInitializationRecords(constructor)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, record := range stream.Records {
		if record.Key.Key != roiPlagueTrenches || record.Key.Variant != 4 || record.Key.Index < 82 || record.Key.Index > 84 {
			continue
		}
		_, present, err := checkpointObjectRecordGeneration(record.initialSensorRecord)
		if err != nil {
			t.Fatal(err)
		}
		if present {
			reader := newBubbleReader(record.Data)
			reader.u(34) // Reset, authority-present bit and generation.
			if reader.bit() {
				t.Fatal("checkpoint constructor allocated artillery before applying encounter state", record.Key)
			}
		}
		count++
	}
	if count != len(captured) {
		t.Fatal("missing artillery constructors", count)
	}
	if err := prepared.definition.Reset(core, scene); err != nil {
		t.Fatal(err)
	}
	inputPlagueNativeSense(t, primary, roiCampaignNativePlayerFeedback(t, primary, 20, 2, true))
	dispatch("gun-retry/reload", "strike.checkpoint.retry", map[string]any{"scene": scene, "epoch": epoch + 1})
	published(1)
	state = activity.game.Snapshot().State
	if stageProofs := state["stageProofs"].(map[string]any); state["phase"] != "disable-guns" ||
		len(stageProofs) != 1 || stageProofs["bound-object-dead/gun-one"] != true {
		t.Fatal("checkpoint retry lost or added artillery credit", state["phase"], stageProofs)
	}
	remaining := plagueAllocatedArtilleryReports(t, primary, captured[1])
	if remaining[0].State <= first[0].State {
		t.Fatal("remaining gun was not allocated in the new lifetime", remaining[0].State, first[0].State)
	}
	for _, stale := range first {
		sendPlagueArtilleryReport(t, primary, stale)
		stale.Sensor = captured[1][0].Sensor
		sendPlagueArtilleryReport(t, primary, stale)
	}
	if state = activity.game.Snapshot().State; len(state["stageProofs"].(map[string]any)) != 1 ||
		!reflect.DeepEqual(state["plagueDestructibleRetirements"].(map[string]any)["gun-one"], receipt) {
		t.Fatal("old generation changed earned or remaining artillery credit", state)
	}
	retire(captured[1])
	published(2)
	if state = activity.game.Snapshot().State; state["phase"] != "disable-guns" ||
		state["earnedStages"].(map[string]any)["disable-guns"] == true {
		t.Fatal("two retirements completed the three-gun objective", state)
	}
	retire(captured[2])
	published(3)
	state = activity.game.Snapshot().State
	if state["phase"] != "destroy-walker" || state["earnedStages"].(map[string]any)["disable-guns"] != true {
		t.Fatal("three distinct retirements did not complete the saved encounter", state)
	}
}

func TestROIPlagueArtilleryLegacyReceiptMigration(t *testing.T) {
	trial := plagueDestructibleRetirementTrial(t, "disable-guns", 160)
	activity := trial.activity
	primary := trial.sessions[1]
	captured := plagueArtilleryReports(t)
	for _, report := range plagueAllocatedArtilleryReports(t, primary, captured[0]) {
		sendPlagueArtilleryReport(t, primary, report)
	}

	// Model an older journal that retained its receipt but had already
	// cleared stageProofs during retry. Reopen through the real stored game.
	snapshot := activity.game.Snapshot()
	receipts := snapshot.State["plagueDestructibleRetirements"].(map[string]any)
	valid := receipts["gun-one"].(map[string]any)
	receipts["gun-two"] = map[string]any{}
	scope := valid["scope"].(string)
	receipts["gun-three"] = map[string]any{"scope": scope[:strings.LastIndex(scope, "/")+1] + "999",
		"generation": valid["generation"], "liveSequence": valid["liveSequence"], "retiredSequence": valid["retiredSequence"]}
	snapshot.State["stageProofs"] = map[string]any{}
	snapshot.State["sceneEpoch"] = snapshot.State["sceneEpoch"].(float64) + 1
	snapshot.State["interactionRevision"] = snapshot.State["interactionRevision"].(float64) + 1
	snapshot.StateVersion = 0
	prior := snapshot.Revision
	snapshot.Revision++
	body, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	store := trial.main.server.Store
	if err := store.CommitGameState(t.Context(), activity.id, prior, body, []byte(`{"type":"test.legacy-artillery-checkpoint"}`)); err != nil {
		t.Fatal(err)
	}
	definition, _ := activity.activityDefinition()
	gameDefinition, _ := definition.gameDefinition()
	gameDefinition.ActivityHash = activity.selection.ActivityHash
	activity.game, err = game.OpenDefinition(t.Context(), activity.id, activity.owner, gameDefinition, store)
	if err != nil {
		t.Fatal(err)
	}
	state := activity.game.Snapshot().State
	if proofs := state["stageProofs"].(map[string]any); len(proofs) != 1 || proofs["bound-object-dead/gun-one"] != true {
		t.Fatal("migration failed to keep only the eligible artillery receipt", proofs)
	}
	if err := activity.activityAdapter().Project(t.Context(), activity,
		game.Command{Type: "encounter.activate", Objective: "current"}, state); err != nil {
		t.Fatal(err)
	}
	for _, report := range plagueAllocatedArtilleryReports(t, primary, captured[1]) {
		sendPlagueArtilleryReport(t, primary, report)
	}
	if activity.game.Snapshot().State["phase"] != "disable-guns" {
		t.Fatal("an invalid or future legacy receipt counted as the third gun")
	}
	for _, report := range plagueAllocatedArtilleryReports(t, primary, captured[2]) {
		sendPlagueArtilleryReport(t, primary, report)
	}
	if activity.game.Snapshot().State["phase"] != "destroy-walker" {
		t.Fatal("the eligible legacy receipt failed to count with both new native retirements")
	}
}

func inputPlagueNativeSense(t *testing.T, primary *Session, request SelectedAccountRequest) {
	t.Helper()
	if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
		t.Fatal("outer Orbis sense ingress", err)
	}
}

func plagueGeneratorReports(t *testing.T, trial *retailPresentationTrial, captured [2][2]StorySenseRecord, index int) [2]StorySenseRecord {
	t.Helper()
	key := StorySensorKey{roiPlagueBunker, 4, index}
	templates := captured[index-39]
	demand, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(ObjectInitialState)
	if !ok || !demand.Enabled || demand.Generation <= 0 || len(demand.Arguments) != 1 || !demand.Arguments[0].ReportBoundEntity {
		t.Fatal("generator did not receive its actual enabled bound-object request", key, demand)
	}
	for i := range templates {
		templates[i].Sensor = key
		templates[i].State = demand.Generation
	}
	return templates
}

func TestROIPlagueGeneratorReplacementStartsAnIndependentNativeSequence(t *testing.T) {
	trial, captured := plagueGeneratorRetirementTrial(t)
	primary := trial.sessions[1]
	reports := plagueGeneratorReports(t, trial, captured, 39)
	key := reports[0].Sensor
	oldLive := reports[0]
	oldLive.Sequence = 80
	sendPlagueGeneratorReport(t, primary, oldLive)
	authority := primary.selectedCore.MissionAuthority[key].(ObjectInitialState)
	authority.Generation++
	primary.selectedCore.MissionAuthority[key] = authority
	priorRetirement := reports[1]
	priorRetirement.Sequence = 81
	sendPlagueGeneratorReport(t, primary, priorRetirement)
	if len(trial.activity.game.Snapshot().State["stageProofs"].(map[string]any)) != 0 {
		t.Fatal("old terminal earned a replacement generator")
	}
	for _, sample := range reports {
		sample.State = authority.Generation
		sendPlagueGeneratorReport(t, primary, sample)
	}
	state := trial.activity.game.Snapshot().State
	if state["stageProofs"].(map[string]any)["bound-object-dead/generator-one"] != true ||
		state["plagueDestructibleRetirements"].(map[string]any)["generator-one"].(map[string]any)["generation"] != float64(authority.Generation) {
		t.Fatal("replacement's true native sequence did not qualify", state)
	}
}

func sendPlagueGeneratorReport(t *testing.T, primary *Session, record StorySenseRecord) {
	t.Helper()
	inputPlagueNativeSense(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(record), 0))
}

func TestROIPlagueGeneratorsEarnIndependentlyFromQualifiedF4Withdrawal(t *testing.T) {
	trial, templates := plagueGeneratorRetirementTrial(t)
	primary := trial.sessions[1]
	barrierKey := StorySensorKey{roiPlagueBunker, 4, 1}
	deviceKey := StorySensorKey{roiPlagueBunker, 22, 37}
	barrier, ok := primary.selectedCore.MissionAuthority[barrierKey].(ObjectInitialState)
	if !ok || !barrier.Enabled || barrier.Generation <= 0 {
		t.Fatal("Bunker barrier placement was not allocated", barrier)
	}
	motion := func() DeviceControllerChannel {
		t.Helper()
		state, ok := primary.selectedCore.MissionAuthority[deviceKey].(DeviceControllerState)
		if !ok {
			t.Fatal("missing authored Bunker barrier device")
		}
		return state.Channels[deviceControllerMotionChannel]
	}
	closed := motion()
	if closed.Target != 0 || closed.Revision <= 0 {
		t.Fatal("Bunker shield did not receive its closed motion target", closed)
	}
	first := plagueGeneratorReports(t, trial, templates, 39)
	second := plagueGeneratorReports(t, trial, templates, 40)
	sendPlagueGeneratorReport(t, primary, first[0])
	inputPlagueNativeSense(t, primary, roiCampaignNativePlayerFeedback(t, primary, 4, 2, true))
	sendPlagueGeneratorReport(t, primary, first[1])
	state := trial.activity.game.Snapshot().State
	proofs := state["stageProofs"].(map[string]any)
	if proofs["bound-object-dead/generator-one"] != true || proofs["bound-object-dead/generator-two"] == true {
		t.Fatal("first removal earned incorrect generators", proofs)
	}
	if got := motion(); got != closed {
		t.Fatal("one generator changed the closed Bunker barrier motion", got)
	}
	object := state["objects"].(map[string]any)["generator-one"].(map[string]any)
	if object["boundDead"] != false {
		t.Fatal("withdrawal changed generic bound death semantics", object)
	}
	proof := state["plagueDestructibleRetirements"].(map[string]any)["generator-one"]
	sendPlagueGeneratorReport(t, primary, first[1])
	if !reflect.DeepEqual(trial.activity.game.Snapshot().State["plagueDestructibleRetirements"].(map[string]any)["generator-one"], proof) {
		t.Fatal("duplicate report replaced earned proof")
	}
	sendPlagueGeneratorReport(t, primary, second[0])
	sendPlagueGeneratorReport(t, primary, second[1])
	state = trial.activity.game.Snapshot().State
	if state["phase"] != "reach-trenches" || state["earnedStages"].(map[string]any)["destroy-shield-generators"] != true ||
		state["completed"] == true || len(trial.activity.game.Snapshot().Pending) != 0 {
		t.Fatal("two distinct retirements did not unlock the next traversal", state)
	}
	open := motion()
	if open.Target != 1 || open.Revision != closed.Revision+1 {
		t.Fatal("earned generators did not advance F22:37 to the open endpoint", open)
	}
	if err := trial.activity.activityAdapter().Project(t.Context(), trial.activity,
		game.Command{Type: "encounter.activate", Objective: "current"}, state); err != nil {
		t.Fatal(err)
	}
	if got := motion(); got != open {
		t.Fatal("reprojecting the earned stage restarted barrier motion", got)
	}
	if demand := primary.selectedCore.MissionAuthority[barrierKey]; !reflect.DeepEqual(demand, barrier) {
		t.Fatal("barrier motion replaced its bound F4 placement", demand)
	}
}

func TestROIPlagueGeneratorRetirementRejectsUnqualifiedReports(t *testing.T) {
	for _, control := range []string{"first-absence", "unbound-live", "different-admission", "different-generation", "dead-player",
		"respawn", "wrong-sensor", "no-bound-request", "replacement-allocation", "duplicate-sequence"} {
		t.Run(control, func(t *testing.T) {
			trial, templates := plagueGeneratorRetirementTrial(t)
			primary := trial.sessions[1]
			reports := plagueGeneratorReports(t, trial, templates, 39)
			key := reports[1].Sensor
			if control != "first-absence" {
				if control == "unbound-live" {
					reports[0].Values = nil
				}
				sendPlagueGeneratorReport(t, primary, reports[0])
			}
			switch control {
			case "different-admission":
				primary.selectedCore.combatAdmissionIdentity[0] ^= 1
			case "different-generation":
				reports[1].State++
			case "dead-player":
				primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown0A = true
			case "respawn":
				trial.activity.checkpointLife.deathID = "qualified-test-death/new-player"
			case "wrong-sensor":
				reports[1].Sensor.Index++
			case "no-bound-request":
				authority := primary.selectedCore.MissionAuthority[key].(ObjectInitialState)
				authority.Arguments = nil
				primary.selectedCore.MissionAuthority[key] = authority
			case "replacement-allocation":
				authority := primary.selectedCore.MissionAuthority[key].(ObjectInitialState)
				authority.Generation++
				primary.selectedCore.MissionAuthority[key] = authority
				reports[1].State = authority.Generation
			case "duplicate-sequence":
				reports[1].Sequence = reports[0].Sequence
			}
			sendPlagueGeneratorReport(t, primary, reports[1])
			state := trial.activity.game.Snapshot().State
			if len(state["stageProofs"].(map[string]any)) != 0 || state["plagueDestructibleRetirements"] != nil {
				t.Fatal("unqualified withdrawal earned a generator", control, state["stageProofs"])
			}
		})
	}
}

func TestROIPlagueGeneratorKeepsExplicitBoundDeadPath(t *testing.T) {
	trial, templates := plagueGeneratorRetirementTrial(t)
	primary := trial.sessions[1]
	reports := plagueGeneratorReports(t, trial, templates, 39)
	sendPlagueGeneratorReport(t, primary, reports[0])
	reports[1].Values = reports[0].Values
	sendPlagueGeneratorReport(t, primary, reports[1])
	state := trial.activity.game.Snapshot().State
	if state["stageProofs"].(map[string]any)["bound-object-dead/generator-one"] != true || state["plagueDestructibleRetirements"] != nil {
		t.Fatal("valid bound death no longer follows the ordinary reducer", state["stageProofs"])
	}
}

func TestROIPlagueGeneratorAcceptsOrderedWithdrawalInSameNativePacket(t *testing.T) {
	trial, templates := plagueGeneratorRetirementTrial(t)
	primary := trial.sessions[1]
	reports := plagueGeneratorReports(t, trial, templates, 39)
	inputPlagueNativeSense(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(reports[:]...), 0))
	state := trial.activity.game.Snapshot().State
	if state["stageProofs"].(map[string]any)["bound-object-dead/generator-one"] != true {
		t.Fatal("the committed living row in the same packet was discarded", state["stageProofs"])
	}
}
