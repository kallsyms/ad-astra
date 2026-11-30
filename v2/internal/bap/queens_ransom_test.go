package bap

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type queensRansomFixture struct {
	Scenes        []packageSceneDefinition `json:"full_scene_rosters"`
	Candidates    []missionCandidateScene  `json:"full_candidates"`
	CatalogSHA    string                   `json:"sensor_catalog_sha256"`
	CandidatesSHA string                   `json:"candidates_sha256"`
	Resources     []struct {
		Tag   string `json:"tag"`
		Spans []struct {
			Offset int    `json:"offset"`
			Hex    string `json:"hex"`
		} `json:"spans"`
	} `json:"resources"`
	AI []struct {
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
		blob, err := readDiskContentJSON(name)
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
			if err := d.Adapter.InitializeScene(core, scene); err != nil {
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
				if record.Key != (StorySensorKey{storyCommonRegistry, 16, 3}) {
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

func TestQueensRansomLowerHydraUsesIndependentSourceCategory(t *testing.T) {
	fixture := queensRansomSourceFixture(t)
	spanWord := func(tag string, offset int) uint32 {
		t.Helper()
		for _, resource := range fixture.Resources {
			if resource.Tag != tag {
				continue
			}
			for _, span := range resource.Spans {
				blob, err := hex.DecodeString(span.Hex)
				if err != nil {
					t.Fatal(err)
				}
				if offset >= span.Offset && offset+4 <= span.Offset+len(blob) {
					return binary.BigEndian.Uint32(blob[offset-span.Offset : offset-span.Offset+4])
				}
			}
		}
		t.Fatalf("independent source span missing: %s+%d", tag, offset)
		return 0
	}
	hash := fnv.New32()
	_, _ = hash.Write([]byte("hydra"))
	if spanWord("80fe7684", 80) != hash.Sum32() || spanWord("80fe7684", 176) != 0x80ff50a7 ||
		spanWord("80fe7684", 304) != 0x80801333 || spanWord("80fe7684", 312) != 32 ||
		spanWord("80ffb05e", 3732) != 0x80ffb05f || spanWord("80ffb05f", 4) != 0xbafc73b7 {
		t.Fatal("literal Hydra category lost its typed AI/combatant source join")
	}
	hash.Reset()
	_, _ = hash.Write([]byte("cloud"))
	if spanWord("80fe7685", 80) != hash.Sum32() || spanWord("80fe7685", 144) != 0x80ffa2bd {
		t.Fatal("independent cloud category changed")
	}
	commands, err := queensRansomPopulation("lower-clear", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, command := range commands {
		if command.Name == "sq_cloud" {
			t.Fatal("cloud demand substituted for the source Hydra encounter")
		}
		if command.Name == "sq_vex_btm03" {
			state, ok := command.State.(SquadSensorState)
			if !ok || state.DesiredMemberCounts == nil ||
				!reflect.DeepEqual(*state.DesiredMemberCounts, []int16{1, 0}) {
				t.Fatal("Hydra-only finite reconstruction lost its source category shape")
			}
			found = true
		}
	}
	if !found {
		t.Fatal("the literal source Hydra was never requested")
	}
}

// This constructs native-schema C06 fields for an adversarial ingress test.
// It is not a captured Hydra kill or a native gameplay completion claim.
func queensRansomHydraQuotaRequest(t *testing.T, key StorySensorKey, generation, sequence uint32, consumed []int32) []byte {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	entries := make(map[int]bapwire.SchemaFields, len(consumed))
	for index, count := range consumed {
		entries[index] = bapwire.SchemaFields{0: {Scalar: uint64(uint32(count) ^ 0x80000000)}}
	}
	fields := bapwire.SchemaFields{
		0: {Scalar: uint64(generation)},
		3: {Scalar: 0}, 6: {}, 7: {}, 8: {}, 9: {},
		10: {Fields: bapwire.SchemaFields{
			0: {Scalar: uint64(len(consumed))},
			1: {Array: &bapwire.SchemaArray{Count: len(consumed), Entries: entries}},
		}},
	}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return writer.Bytes()
}

func TestQueensRansomActualHydraQuotaIngressAfterFourEarnedClears(t *testing.T) {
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
	primary, join := admitTriggerReporter(t, main, "ransom-hydra-primary", 215)
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	current := func(index int32, content int32, sequence uint32) {
		t.Helper()
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, worldAuthority{
			Current:   &worldReference{bubbleReference: bubbleReference{Index: index, Ordinal: index, Hash: EmptyDefinitionHash, Kind: 1}},
			Requested: &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}},
			State:     resourcePointer(int8(0)),
		})
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
		runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), content, sequence, true, false))
		runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), content, sequence+1, true, true))
	}
	current(224, 28, 1)
	current(96, 12, 3)
	if !core.Story.Started || activity.game.Snapshot().State["scene"] != "juncture" {
		t.Fatal("ordinary Current96/Ready12/Started did not admit the Hydra scene")
	}
	send := func(kind string, data map[string]any) {
		t.Helper()
		state := activity.game.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("earned/%d/%s", activity.game.Snapshot().Revision, kind), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	// Prior trigger/four earned clears are explicit test prerequisites. Only
	// the remaining Hydra reports below exercise authenticated native ingress.
	send("strike.trigger", map[string]any{"name": "lower"})
	for _, prior := range []struct {
		name   string
		counts []int16
	}{{"sq_fallen_entrance", []int16{1}}, {"sq_fallen_btm01", []int16{1}},
		{"sq_major_vandal_blade", []int16{1}}, {"sq_vex_btm01", []int16{1, 1}}} {
		send("strike.squad", map[string]any{"name": prior.name, "generation": 1, "authorityGeneration": 1,
			"sequence": 1, "quota": prior.counts, "consumedByTemplate": prior.counts})
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{queensRansomLower, 1, 14}
	demand, ok := core.MissionAuthority[key].(SquadSensorState)
	if !ok || demand.Generation == nil || demand.DesiredMemberCounts == nil ||
		!reflect.DeepEqual(*demand.DesiredMemberCounts, []int16{1, 0}) {
		t.Fatal("whole-written source Hydra demand is missing", demand)
	}
	stats := activity.game.Snapshot().State["stats"]
	for index, consumed := range [][]int32{{0, 0}, {1, 0}} {
		body := queensRansomHydraQuotaRequest(t, key, *demand.Generation, uint32(index+1), consumed)
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
		if index == 0 && activity.game.Snapshot().State["lowerCleared"] == true {
			t.Fatal("unconsumed Hydra seed armed the lift")
		}
	}
	state := activity.game.Snapshot().State
	lift, ok := core.MissionAuthority[StorySensorKey{queensRansomLower, 4, 17}].(ObjectInitialState)
	if state["lowerCleared"] != true || state["phase"] != "lift" || state["liftActivated"] == true ||
		state["completed"] == true || !reflect.DeepEqual(state["stats"], stats) || !ok || !lift.Enabled {
		t.Fatal("authenticated Hydra quota did not publish only the pending lift", state, lift)
	}
}
