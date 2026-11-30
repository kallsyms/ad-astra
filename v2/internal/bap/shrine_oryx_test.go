package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func shrineOryxRegisterForTest(t *testing.T) {
	t.Helper()
	prior, existed := activityDefinitions[shrineOryxSelection]
	activityDefinitions[shrineOryxSelection] = shrineOryxDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[shrineOryxSelection] = prior
		} else {
			delete(activityDefinitions, shrineOryxSelection)
		}
	})
}

func TestShrineOryxExactSourceIdentityAndTerminalBoundary(t *testing.T) {
	raw, err := os.ReadFile("testdata/shrine-oryx-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source worldsGraveSourceContract
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	d := shrineOryxDefinition()
	if d.Global.ActivityIndex != 179 || shrineOryxSelection.ActivityHash != 0xdd37b123 ||
		d.Global.ActivityIdentifier != "act_moon_m6_reactor" || d.Global.PrimaryChecksum != 0x170aa185 ||
		d.MissionLevel != 9 || d.Global.InitialInsertion != 8 || !d.Completes || len(d.RewardItems) != 0 || len(source.Phases) != 6 {
		t.Fatal("ordinary identity or the final diagnostic boundary changed")
	}
	for i, phase := range source.Phases {
		if phase.Index != i || fmt.Sprintf("%08x", shrineOryxLifetime(int32(i)).PhaseHash) != phase.Hash {
			t.Fatal("authored phase differs", i)
		}
	}
	if source.word(t, "80d4cf81", 820+0x34) != shrineOryxGhostToken ||
		source.word(t, "80d4cf84", 820+0x34) != 0x811c9dc5 {
		t.Fatal("Ghost token or unnamed core descriptor changed")
	}
	scenes, err := shrineOryxSpec().resolve()
	if err != nil || len(scenes) != 13 {
		t.Fatal("finite scene resolution", len(scenes), err)
	}
	for _, row := range []struct {
		index     int32
		name      string
		member    uint32
		combatant uint32
	}{
		{96, "frigoris", 0x3f823af5, 0x7dbd1475},
		{72, "sardok", 0xe135ad95, 0x56f0f92a},
	} {
		matched := false
		for _, b := range scenes[row.index].bindings {
			if b.ID == row.name {
				matched = b.RequireDeathWitness && b.MemberNameHash == row.member && b.CombatantHash == row.combatant
			}
		}
		if !matched {
			t.Fatal("named actor lost its exact pair/current death witness", row.name)
		}
	}
	for _, b := range scenes[72].bindings {
		if b.ID == "core" && b.ObjectDestructionReport {
			t.Fatal("unnamed core was opted into a named terminal path")
		}
	}
}

func TestShrineOryxAllThirteenActualConstructorsUseOwnMapAndAuthority(t *testing.T) {
	shrineOryxRegisterForTest(t)
	d := shrineOryxDefinition()
	scenes, err := shrineOryxSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for index := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			scene, err := destinationPackageScene(d.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: shrineOryxSelection,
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
			count := 0
			for _, r := range stream.Records {
				if r.Key == (StorySensorKey{storyCommonRegistry, 16, 3}) {
					count++
					life, err := readActivityLifetimeRecord(r.initialSensorRecord)
					if err != nil || life.MapBubble != scene.MapBubble || life.Phase != ActivityLifetimeInitial || life.PhaseHash != shrineOryxPhases[0] {
						t.Fatal("cold constructor published another scene's map or advanced admission", life, err)
					}
				}
			}
			if count != 1 {
				t.Fatal("missing or duplicate Initial lifetime", count)
			}
			for _, s := range scene.Sensors {
				key, err := s.sensorKey()
				if err != nil {
					t.Fatal(err)
				}
				if core.MissionAuthority[key] != nil && !core.ownsSensorResource(s) {
					t.Fatal("primary constructor acquired foreign authority", key)
				}
				if actor, ok := core.MissionAuthority[key].(ActorSensorState); ok && actor.Enabled {
					t.Fatal("constructor enabled a boss before fresh admission", key)
				}
			}
		})
	}
}

func TestShrineOryxOrdinaryC03ReadyOnlyBeforeStarted(t *testing.T) {
	shrineOryxRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(shrineOryxSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, shrineOryxSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "shrine-primary", 179)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 8, EmptyDefinitionHash))
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 1, true, false))
	if core.Story.Started || activity.game.Snapshot().State["phase"] != "loading" ||
		core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).Phase != ActivityLifetimeReady {
		t.Fatal("ordinary Ready-only was bypassed or could not publish Ready")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 2, true, true))
	if !core.Story.Started || activity.game.Snapshot().State["scene"] != "route-1" ||
		activity.game.Snapshot().State["phase"] != "enter-hellmouth" {
		t.Fatal("actual normal startup did not settle through Started")
	}
}

func TestShrineOryxEarnedDoorProjectionPreservesUnrelatedObjects(t *testing.T) {
	for _, scene := range []struct {
		id       string
		registry uint32
	}{{"gatehouse", shrineOryxGatehouse}, {"wisdom", shrineOryxWisdom}, {"shrine", shrineOryxReactor}} {
		if got := shrineOryxEarnedDoors(map[string]any{"scene": scene.id}); len(got) != 0 {
			t.Fatal("cold baseline force-opened an unearned door")
		}
		got := shrineOryxEarnedDoors(map[string]any{"scene": scene.id, "frigorisDefeated": true})
		if len(got) != 1 || got[0].Registry != scene.registry || got[0].Name != "o_door" ||
			!reflect.DeepEqual(got[0].DeviceTargets, []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}) {
			t.Fatal("earned door selected another source object", scene.id, got)
		}
	}
}

func TestShrineOryxSourceRostersAndAllLoadedAlternativesEqual(t *testing.T) {
	raw, err := os.ReadFile("testdata/shrine-oryx-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected struct {
		Scenes     []packageSceneDefinition `json:"full_scene_rosters"`
		Candidates []struct {
			MapBubble int32 `json:"map_bubble"`
			Squads    []struct {
				Key     string              `json:"key"`
				Name    string              `json:"name"`
				Members []publicSquadMember `json:"members"`
			} `json:"squads"`
		} `json:"full_candidates"`
	}
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	if len(expected.Scenes) != 13 || len(expected.Candidates) != 13 {
		t.Fatal("incomplete declared serving equality fixture")
	}
	for _, row := range expected.Scenes {
		scene, err := destinationPackageScene("shrine-oryx", row.MapBubble*8)
		if err != nil || !reflect.DeepEqual(row.Sensors, scene.Sensors) || row.StateHash != scene.StateHash {
			t.Fatal("serving roster differs from the complete source scene", row.MapBubble, err)
		}
	}
	for _, row := range expected.Candidates {
		scene, err := destinationPackageScene("shrine-oryx", row.MapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		for _, squad := range row.Squads {
			var registry uint32
			if _, err := fmt.Sscanf(squad.Key, "%x", &registry); err != nil {
				t.Fatal(err)
			}
			loaded, err := missionSquadMembers("shrine-oryx", scene, registry, squad.Name)
			if err != nil || !reflect.DeepEqual(loaded, squad.Members) {
				t.Fatal("loaded candidate alternatives differ from source", squad.Name, err)
			}
		}
	}
}

// The earlier mission steps use trusted policy events in this fixture. The
// primary, scene publication, readiness and final F4 reports use normal session
// handlers; no authority, socket or readiness field is assigned by the test.
func TestShrineOryxEncodedCoreRemovalIsDiagnosticAfterNormalAdmission(t *testing.T) {
	shrineOryxRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(shrineOryxSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, shrineOryxSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "shrine-core-primary", 179)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 8, EmptyDefinitionHash))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 2, true, true))

	send := func(kind string, data map[string]any) {
		t.Helper()
		state := activity.game.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := activity.game.Dispatch(t.Context(), game.Event{
			ID: fmt.Sprintf("earned/%d/%s", activity.game.Snapshot().Revision, kind), Type: kind, Data: data,
		}); err != nil {
			t.Fatal(err)
		}
	}
	destroy := func(name string) {
		t.Helper()
		send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "bodyVitality": 14, "retired": false})
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1,
			"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
		send("strike.actor", map[string]any{"name": name, "sequence": 2, "generation": 1,
			"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	}
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	destroy("frigoris")
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var requested SchemaBitWriter
	requested.WriteBit(true)
	writeWorldDelta(&requested, worldAuthority{Requested: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 72, Index: 72, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(2))})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, requested.Bytes(), 0))
	var arrived SchemaBitWriter
	arrived.WriteBit(true)
	writeWorldDelta(&arrived, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 72, Index: 72, Hash: EmptyDefinitionHash}}, Requested: &worldReference{bubbleReference: bubbleReference{
		Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}, State: resourcePointer(int8(0))})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, arrived.Bytes(), 0))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 9, 3, true, false))
	if activity.game.Snapshot().State["scene"] == "shrine" {
		t.Fatal("Shrine Ready-only acquired Started eligibility")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 9, 4, true, true))
	if activity.game.Snapshot().State["scene"] != "shrine" {
		t.Fatal("normal Current72/Ready9/Started did not admit Shrine")
	}
	send("strike.trigger", map[string]any{"name": "shrine-approach"})
	for _, name := range []string{"sq_chamber_trooper_a", "sq_chamber_trooper_b"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "quota": []int{1, 1, 1}, "consumedByTemplate": []int{1, 1, 1}})
	}
	send("strike.interaction", map[string]any{"name": "ghost"})
	destroy("sardok")
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	if activity.game.Snapshot().State["phase"] != "destroy-shrine" {
		t.Fatal("trusted earlier policy did not reach the final diagnostic")
	}
	key := StorySensorKey{shrineOryxReactor, 4, 44}
	demand := core.MissionAuthority[key].(ObjectInitialState)
	if !demand.Enabled || demand.Generation <= 0 || len(demand.Arguments) != 1 || !demand.Arguments[0].ReportBoundEntity {
		t.Fatal("normal constructor did not request the core's bound-entity report")
	}
	if machine := core.MissionAuthority[StorySensorKey{shrineOryxReactor, 4, 43}].(ObjectInitialState); len(machine.Arguments) != 0 {
		t.Fatal("core diagnostic changed the unrelated machine authority")
	}
	sequence := uint32(0)
	input := func(generation int32, live bool, values []StoryValue) {
		t.Helper()
		sequence++
		body := carryRecoverySenseBatch(StorySenseRecord{Sensor: key, State: generation,
			Enabled: live, Sequence: sequence, Values: values})
		decoded, err := DecodeStorySense(body)
		if err != nil || len(decoded.Records) != 1 || decoded.Records[0].Sensor != key {
			t.Fatal("encoded core report lost its native F4 identity", err)
		}
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
	}
	getter := []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}
	input(demand.Generation, false, getter)
	if activity.game.Snapshot().State["coreRemovalObserved"] == true {
		t.Fatal("dead-first report invented a prior live core")
	}
	input(demand.Generation, true, getter)
	input(demand.Generation+1, false, getter)
	input(demand.Generation, false, nil)
	input(demand.Generation, false, append(getter, getter...))
	if activity.game.Snapshot().State["coreRemovalObserved"] == true {
		t.Fatal("wrong generation, missing or duplicate getter became core removal")
	}
	input(demand.Generation, false, getter)
	state := activity.game.Snapshot().State
	if state["coreRemovalObserved"] != true || state["completed"] == true || state["phase"] != "destroy-shrine" {
		t.Fatal("normal F4 ingress did not retain only diagnostic removal", state)
	}
	for _, command := range activity.game.Snapshot().Pending {
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "strike.quest.credit" {
			t.Fatal("diagnostic core report emitted a completion or award", command.Type)
		}
	}
}

func TestShrineOryxPopulationProjectsAllSourceMemberCategories(t *testing.T) {
	for id, encounter := range shrineOryxEncounters {
		t.Run(id, func(t *testing.T) {
			cleared := map[string]any{}
			for _, group := range encounter.Groups {
				cleared[group.Name] = true
			}
			for _, retired := range []bool{false, true} {
				snapshot := map[string]any{}
				if retired {
					snapshot["clearedGroups"] = cleared
				}
				commands, err := shrineOryxCohort(id, snapshot)
				if err != nil || len(commands) != len(encounter.Groups) {
					t.Fatal("cohort did not produce its complete source demand", id, retired, err)
				}
				scene, err := destinationPackageScene("shrine-oryx", encounter.MapBubble*8)
				if err != nil {
					t.Fatal(err)
				}
				definition := shrineOryxDefinition()
				core := &selectedAccountCore{Catalog: definition.Catalog, Selection: shrineOryxSelection,
					Definition: definition.Global, Role: SelectedAccountPrimaryStream}
				if err := definition.Adapter.InitializeScene(core, scene); err != nil {
					t.Fatal(err)
				}
				for index, command := range commands {
					group := encounter.Groups[index]
					members, err := missionSquadMembers("shrine-oryx", scene, encounter.Registry, group.Name)
					if err != nil {
						t.Fatal(err)
					}
					state, ok := command.State.(SquadSensorState)
					if !ok || state.DesiredMemberCounts == nil || command.Name != group.Name ||
						len(*state.DesiredMemberCounts) != len(members) {
						t.Fatal("projected quota lost an authored member category", group.Name)
					}
					want := group.Counts
					if retired {
						want = make([]int16, len(members))
					}
					if !reflect.DeepEqual(*state.DesiredMemberCounts, want) {
						t.Fatal("projected live or retired quota differs", group.Name, retired)
					}
					key, err := command.sensorKey(definition.Catalog)
					if err != nil {
						t.Fatal(err)
					}
					if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
						t.Fatal("normal authority command application refused", group.Name, err)
					}
					if id == "chamber" && !retired && !reflect.DeepEqual(want, []int16{1, 1, 1}) {
						t.Fatal("chamber reconstruction changed its three source Acolyte categories")
					}
				}
				body, err := core.destinationSensorSnapshot(encounter.MapBubble*8, true)
				if err != nil {
					t.Fatal("normal native cohort publication refused", id, retired, err)
				}
				if _, err := parseSensorInitializationRecords(body); err != nil {
					t.Fatal("whole native cohort publication did not frame", id, retired, err)
				}
			}
		})
	}
}
