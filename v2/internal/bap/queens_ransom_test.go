package bap

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type queensRansomFixture struct {
	Scenes        []packageSceneDefinition `json:"full_scene_rosters"`
	Candidates    []missionCandidateScene  `json:"full_candidates"`
	CatalogSHA    string                   `json:"sensor_catalog_sha256"`
	CandidatesSHA string                   `json:"candidates_sha256"`
	AI            []struct {
		Key      string `json:"key"`
		Index    int    `json:"index"`
		Policies struct {
			Selectors []string `json:"selectors"`
			Policies  []struct {
				Row      int `json:"row"`
				Selector int `json:"selector"`
			} `json:"policies"`
		} `json:"policies"`
	} `json:"ai_objectives"`
	Controllers []struct {
		Binding struct {
			Key    string `json:"key"`
			Family int    `json:"variant"`
			Index  int    `json:"index"`
			Root   int    `json:"descriptor_offset"`
			Tag    string `json:"config_tag"`
		} `json:"binding"`
		Span struct {
			Offset int    `json:"offset"`
			Hex    string `json:"hex"`
		} `json:"span"`
	} `json:"critical_controller_spans"`
}

func queensRansomSourceFixture(t *testing.T) queensRansomFixture {
	t.Helper()
	file, err := os.Open("testdata/queens-ransom-source-contract.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var fixture queensRansomFixture
	if err := json.NewDecoder(reader).Decode(&fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func queensRansomRegisterForTest(t *testing.T) {
	t.Helper()
	prior, existed := activityDefinitions[queensRansomSelection]
	activityDefinitions[queensRansomSelection] = queensRansomDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[queensRansomSelection] = prior
		} else {
			delete(activityDefinitions, queensRansomSelection)
		}
	})
}

func TestQueensRansomFullOwnSourceRegistrationAndCandidates(t *testing.T) {
	fixture := queensRansomSourceFixture(t)
	if len(fixture.Scenes) != 27 || len(fixture.Candidates) != 2 {
		t.Fatal("missing complete own scene or mission roster fixture")
	}
	rows := 0
	for _, expected := range fixture.Scenes {
		scene, err := destinationPackageScene("queens-ransom", expected.MapBubble*8)
		if err != nil || scene.StateHash != expected.StateHash || scene.EntryTag != expected.EntryTag ||
			!reflect.DeepEqual(scene.Public, expected.Public) || !reflect.DeepEqual(scene.Sensors, expected.Sensors) {
			t.Fatal("raw required scene registrations differ from serving", expected.MapBubble, err)
		}
		rows += len(scene.Sensors)
	}
	if rows != 3189 {
		t.Fatal("required runtime row count changed", rows)
	}
	for _, expected := range fixture.Candidates {
		scene, err := destinationPackageScene("queens-ransom", expected.MapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		for _, squad := range expected.Squads {
			var registry uint32
			if _, err := fmt.Sscanf(squad.Key, "%x", &registry); err != nil {
				t.Fatal(err)
			}
			members, err := missionSquadMembers("queens-ransom", scene, registry, squad.Name)
			if err != nil || !reflect.DeepEqual(members, squad.Members) {
				t.Fatal("source category/three-tier alternatives changed", squad.Name, err)
			}
		}
	}
}

func TestQueensRansomSourceArtifactPins(t *testing.T) {
	fixture := queensRansomSourceFixture(t)
	for name, expected := range map[string]string{
		"content/queens-ransom_sensor_catalog.json":     fixture.CatalogSHA,
		"content/queens-ransom_mission_candidates.json": fixture.CandidatesSHA,
	} {
		blob, err := os.ReadFile(name)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != expected {
			t.Fatal("serving source changed", name, err)
		}
	}
}

func TestQueensRansomOwnCaptureControllerBindsExactSkolas(t *testing.T) {
	fixture := queensRansomSourceFixture(t)
	found := false
	for _, row := range fixture.Controllers {
		if row.Binding.Family != 40 || row.Binding.Index != 91 {
			continue
		}
		raw, err := hex.DecodeString(row.Span.Hex)
		if err != nil || len(raw) != 80 || row.Binding.Tag != "80fe77b3" || row.Span.Offset != 376 ||
			hex.EncodeToString(raw[0x44:0x4c]) != "8a59580002000015" {
			t.Fatal("capture's own typed bound F2 reference changed", err)
		}
		found = true
	}
	scenes, err := queensRansomSpec().resolve()
	if err != nil || len(scenes) != 27 || !found {
		t.Fatal("source scene/binding resolution", err)
	}
	for _, binding := range scenes[192].bindings {
		if binding.ID == "skolas" && (binding.MemberNameHash != 0x2deffd64 || binding.CombatantHash != 0x48aaa134) {
			t.Fatal("own fixed member/combat identity changed")
		}
	}
	commands, err := queensRansomCapture(map[string]any{"sceneEpoch": float64(3)})
	if err != nil || len(commands) != 1 {
		t.Fatal(err)
	}
	state := commands[0].State.(PerformanceSensorState)
	if commands[0].Registry != queensRansomTop || commands[0].Name != "boss_capture_performance" ||
		state.Command.Task != 0xd5b8056c || state.Command.State != 0x9a5f60c9 || state.Command.Generation != 3 {
		t.Fatal("typed own capture command changed", commands)
	}
	if _, err := queensRansomCapture(map[string]any{"sceneEpoch": float64(0)}); err == nil {
		t.Fatal("capture accepted an absent scene generation")
	}
}

func TestQueensRansomAllColdConstructorsKeepOwnMapAndInactiveActors(t *testing.T) {
	d := queensRansomDefinition()
	scenes, err := queensRansomSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for index := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			scene, err := destinationPackageScene(d.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: queensRansomSelection,
				Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Mission.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			body, err := core.destinationSensorSnapshot(index, true)
			if err != nil {
				t.Fatal(err)
			}
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			lifetimes := 0
			for _, record := range stream.Records {
				if record.Key != (StorySensorKey{queensRansomCommon, 16, 3}) {
					continue
				}
				life, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil || life.MapBubble != scene.MapBubble || life.Phase != ActivityLifetimeInitial {
					t.Fatal("cold constructor advanced or named another map", life, err)
				}
				lifetimes++
			}
			if lifetimes != 1 {
				t.Fatal("cold lifetime missing or duplicated", lifetimes)
			}
			for _, authority := range core.MissionAuthority {
				if actor, ok := authority.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("cold scene enabled a future fixed actor")
				}
			}
		})
	}
}

func TestQueensRansomActualOuterHandlerReadyAndStartedUseDistinctOrdinals(t *testing.T) {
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
	primary, join := admitTriggerReporter(t, main, "ransom-primary", 215)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	var writer SchemaBitWriter
	writer.WriteBit(true)
	// This is a constructed source-opening request, not captured215 wire.
	// World ordinal is the native Current index; content ordinal is map28.
	writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 224, Index: 224, Hash: EmptyDefinitionHash, Kind: 1, Mode: 0,
	}}})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 28, 1, true, false))
	current := primary.towerBubble.current
	if core.Story.Started || current == nil || current.Index != 224 || current.Ordinal != 224 ||
		core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).Phase != ActivityLifetimeReady {
		t.Fatal("constructed Current224/Ready28 bypassed Started or conflated ordinals")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 28, 2, true, true))
	if !core.Story.Started || main.missionInstance().game.Snapshot().State["scene"] != "ruins" {
		t.Fatal("full ordinary handler failed to admit reconstructed Waking Ruins")
	}
}

func TestQueensRansomEveryDeclaredEffectResolvesTypedOwnSource(t *testing.T) {
	source := queensRansomSourceFixture(t)
	for _, objective := range queensRansomObjectives {
		commands, err := queensRansomObjectiveCommands(objective.ID)
		if err != nil || len(commands) != 8 {
			t.Fatal("objective projection", objective.ID, err)
		}
	}
	for _, encounter := range queensRansomEncounters {
		for _, group := range encounter.Groups {
			found := false
			for _, ai := range source.AI {
				if ai.Key != fmt.Sprintf("%08x", encounter.Registry) {
					continue
				}
				for _, policy := range ai.Policies.Policies {
					found = found || policy.Row == int(group.Attachment) && policy.Selector == int(group.Selector)
				}
			}
			if !found {
				t.Fatal("selected AI selector/attachment is absent from own source", group.Name)
			}
		}
		commands, err := queensRansomPopulation(encounter.ID, map[string]any{})
		if err != nil || len(commands) == 0 {
			t.Fatal("source selector/attachment/category population", encounter.ID, err)
		}
	}
	commands, err := queensRansomSkolas(false)
	if err != nil || len(commands) == 0 {
		t.Fatal("source fixed Skolas allocation", err)
	}
	for _, enabled := range []bool{false, true} {
		lift := queensRansomLift(enabled).State.(ObjectInitialState)
		filter := lift.Arguments[0].Filter
		if lift.Enabled != enabled || filter.Field0 != ObjectFilterRequireExternal || filter.Field2 != 1 || filter.Field3 ||
			filter.Reference == nil || *filter.Reference != (StorySensorKey{queensRansomLower, 33, 42}) {
			t.Fatal("lift lost authored external filter or forced interaction active")
		}
	}
}

func TestQueensRansomEncodedCurrentActorIngressPublishesOwnCapture(t *testing.T) {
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
	primary, join := admitTriggerReporter(t, main, "ransom-capture-primary", 215)
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	current := func(index int32, pending bool) {
		t.Helper()
		var writer SchemaBitWriter
		writer.WriteBit(true)
		ref := &worldReference{bubbleReference: bubbleReference{Index: index, Ordinal: index, Hash: EmptyDefinitionHash, Kind: 1}}
		authority := worldAuthority{Current: ref}
		if pending {
			authority = worldAuthority{Requested: ref, State: resourcePointer(int8(2))}
		} else {
			authority.Requested = &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}}
			authority.State = resourcePointer(int8(0))
		}
		writeWorldDelta(&writer, authority)
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	}
	current(224, false)
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 28, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 28, 2, true, true))
	// Prior lower/lift events are trusted test scaffolding. The next private
	// scene's actual Current/Ready/Started, authenticated F2 ingress and whole
	// written F40 publication use the ordinary handlers.
	send := func(kind string, data map[string]any) {
		t.Helper()
		state := activity.game.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := activity.game.Dispatch(t.Context(), game.Event{
			ID: fmt.Sprintf("prerequisite/%d/%s", activity.game.Snapshot().Revision, kind), Type: kind, Data: data,
		}); err != nil {
			t.Fatal(err)
		}
	}
	current(96, true)
	current(96, false)
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 12, 3, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 12, 4, true, true))
	if activity.game.Snapshot().State["scene"] != "juncture" {
		t.Fatal("ordinary Current96/Ready12/Started did not admit Juncture")
	}
	send("strike.trigger", map[string]any{"name": "lower"})
	for _, group := range queensRansomEncounters[0].Groups {
		send("strike.squad", map[string]any{"name": group.Name, "generation": 1, "authorityGeneration": 1,
			"sequence": 1, "quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	send("strike.object", map[string]any{"name": "lift", "generation": 1, "authorityGeneration": 1, "sequence": 1,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	current(192, true)
	current(192, false)
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 24, 5, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 24, 6, true, true))
	if activity.game.Snapshot().State["scene"] != "terminus" {
		t.Fatal("ordinary Current192/Ready24/Started did not admit Terminus")
	}
	send("strike.trigger", map[string]any{"name": "ascend"})
	send("strike.trigger", map[string]any{"name": "chasm"})
	for _, group := range queensRansomEncounters[1].Groups {
		send("strike.squad", map[string]any{"name": group.Name, "generation": 1, "authorityGeneration": 1,
			"sequence": 1, "quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	send("strike.trigger", map[string]any{"name": "boss"})
	for _, group := range queensRansomEncounters[2].Groups {
		send("strike.squad", map[string]any{"name": group.Name, "generation": 1, "authorityGeneration": 1,
			"sequence": 1, "quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{queensRansomTop, 2, 21}
	demand, ok := core.MissionAuthority[key].(ActorSensorState)
	if !ok || !demand.Enabled || demand.Generation == nil {
		t.Fatal("own Skolas authority was not whole-written")
	}
	for sequence, body := range []uint64{6, 3} {
		encoded := aKellRisingActorSense(t, key, *demand.Generation, uint32(sequence+1), body, false)
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, encoded, 0))
	}
	performance, ok := core.MissionAuthority[StorySensorKey{queensRansomTop, 40, 91}].(PerformanceSensorState)
	if !ok || performance.Command == nil || performance.Command.Task != 0xd5b8056c ||
		activity.game.Snapshot().State["phase"] != "capture" || activity.game.Snapshot().State["completed"] == true {
		t.Fatal("actual encoded current damage did not publish only own capture", performance)
	}
}
