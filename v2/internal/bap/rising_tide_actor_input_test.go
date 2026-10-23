package bap

import (
	"encoding/hex"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Prerequisites below are labelled offline policy fixtures. Admission/current/
// readiness and the following complete native Input requests use production
// handlers; none of this is claimed as historical199 native gameplay.
func risingTideNativeInputTrial(t *testing.T, subway bool) (*gateObjectTrial, *actorCohortTrial) {
	outer, direct, _ := risingTideNativeInputSetup(t, subway, true)
	return outer, direct
}

func risingTideNativeInputSetup(t *testing.T, subway, laterStages bool) (*gateObjectTrial, *actorCohortTrial, *Session) {
	t.Helper()
	previous, existed := activityDefinitions[marsRisingTideActivity]
	activityDefinitions[marsRisingTideActivity] = risingTideDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[marsRisingTideActivity] = previous
		} else {
			delete(activityDefinitions, marsRisingTideActivity)
		}
	})
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.resourceActivity = activityResourceState{}
	_, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := main.server.Store.DB().ExecContext(t.Context(), "UPDATE characters SET runtime_key_hex=? WHERE id=?", "2000000011f35ec8", character.ID); err != nil {
		t.Fatal(err)
	}
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(marsRisingTideActivity); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, marsRisingTideActivity); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	t.Cleanup(activity.cancelMissionDeadline)
	primary, join := admitTriggerReporter(t, main, "rising-tide-native-primary", 19901)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	current := func(index int32, sequence uint32) {
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: index, Index: index, Hash: EmptyDefinitionHash, Kind: 1, Mode: 0}}})
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
		runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), index>>3, sequence, true, true))
	}
	current(144, 1)
	world, worldJoin := admitTriggerReporter(t, main, "rising-tide-native-world", 19902)
	runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	var worldCurrent SchemaBitWriter
	worldCurrent.WriteBit(true)
	writeWorldDelta(&worldCurrent, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 8, Index: 8, Hash: EmptyDefinitionHash, Kind: 1, Mode: 0}}})
	runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(worldJoin.ServiceToken, SAClientAuthoritativeDataUpdate, worldCurrent.Bytes(), 0))
	current(8, 2)
	serial := 0
	send := func(kind string, data map[string]any) {
		serial++
		state := activity.game.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("offline-rising-prerequisite/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	send("strike.trigger", map[string]any{"name": "battleground"})
	send("strike.squad", map[string]any{"name": "cloud_d_dropship_encounter._squad[0]", "sequence": 1, "generation": 1, "authorityGeneration": 1, "quota": []int{3, 1}, "consumedByTemplate": []int{3, 1}})
	send("strike.interaction", map[string]any{"name": "scan"})
	current(96, 3)
	for _, name := range []string{"lobby", "south", "north-platform", "north-entered", "north-pit", "north-mid", "north"} {
		send("strike.trigger", map[string]any{"name": name})
	}
	for _, group := range risingTideCohorts["north"].Groups {
		send("strike.squad", map[string]any{"name": group.Name, "sequence": 1, "generation": 1, "authorityGeneration": 1, "quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	if subway {
		send("strike.actor", map[string]any{"name": "cyclops", "sequence": 10, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
		send("strike.actor.killed", map[string]any{"name": "cyclops", "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true, "terminalSerial": 501, "currentLifetimeSequence": 10})
		send("strike.actor", map[string]any{"name": "cyclops", "sequence": 11, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
		current(176, 4)
		send("strike.trigger", map[string]any{"name": "subway"})
		for _, stage := range []string{"platform", "tracks", "gate-two", "gate-resident", "gate-final"} {
			if !laterStages {
				continue
			}
			send("strike.trigger", map[string]any{"name": stage})
		}
	}
	scenes, err := risingTideSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	index := int32(96)
	if subway {
		index = 176
	}
	scene := scenes[index]
	frames := gateObjectNativeFrames(t)
	outer := &gateObjectTrial{activity: activity, primary: primary, scene: scene, frames: frames}
	direct := &actorCohortTrial{activity: activity, primary: primary, scene: scene, scenes: scenes}
	if subway {
		for _, actor := range scene.actorCohorts[0].Actors {
			direct.keys = append(direct.keys, actor.key)
		}
		if activity.game.Snapshot().State["phase"] != "subway" || len(direct.keys) != 5 {
			t.Fatal("offline prerequisites did not arm exactly five source gates")
		}
	} else {
		direct.keys = []StorySensorKey{{risingTideLobby, 2, 30}}
		if activity.game.Snapshot().State["phase"] != "north" || activity.game.Snapshot().State["cyclopsDefeated"] == true {
			t.Fatal("offline prerequisites invented Cyclops terminal")
		}
	}
	return outer, direct, main
}

// Explicitly encode only the current199 map and test serial. Complete
// independent decoding verifies that all other captured fields stay intact.
func risingTideEncodeTerminalContext(t *testing.T, body []byte, mapBubble int32, serial uint32) SelectedAccountRequest {
	t.Helper()
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	incident.Payload = slices.Clone(incident.Payload)
	original, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	reader := newBubbleReader(incident.Payload)
	readIncidentHeader(reader)
	if reader.bit() {
		reader.u(8)
	}
	if reader.bit() {
		reader.u(8)
	}
	for range original.Context.Unknown20 {
		reader.u(32)
	}
	if reader.bit() {
		reader.u(16)
	}
	if reader.bit() {
		reader.u(32)
	}
	reader.u(32)
	offset := reader.Position
	if int32(uint32(reader.u(32))^0x80000000) != original.Context.Unknown3C || reader.err != nil {
		t.Fatal("combat context map field span", reader.err)
	}
	writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
	writeMSBUintBits(incident.Payload, offset, 32, uint64(uint32(mapBubble)^0x80000000))
	updated, err := DecodeCombatIncident(incident)
	original.Context.Header.Serial = serial
	original.Context.Unknown3C = mapBubble
	if err != nil || !reflect.DeepEqual(original, updated) {
		t.Fatal("encoded199 map/serial changed another captured combat field", err)
	}
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return SelectedAccountRequest{Kind: SAIncident, Body: raw}
}

func risingTideGateTerminal(t *testing.T, serial uint32) SelectedAccountRequest {
	t.Helper()
	body := gateObjectNativeFrames(t)[16029].body(t)
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Context.Unknown3C != 21 {
		t.Fatal("independent source190 gate context", err)
	}
	return risingTideEncodeTerminalContext(t, body, 22, serial)
}

func TestRisingTideActualFiveGateInputRequiresEveryDistinctSerialAndNewerZero(t *testing.T) {
	outer, direct := risingTideNativeInputTrial(t, true)
	source := StorySensorKey{gateLordCampus, 2, 27}
	direct.nativeSenseBody(t, outer.frames[14932].body(t), source, 10, resourcePointer(uint64(15)), direct.keys...)
	for index := range 5 {
		request := risingTideGateTerminal(t, uint32(0x0f7ed233+index))
		runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, request.Kind, request.Body, 0))
		runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, request.Kind, request.Body, 0))
	}
	if collector := outer.collector(); collector == nil || len(collector.serials) != 5 || len(collector.baselines) != 5 || collector.emitted {
		t.Fatal("duplicate receipts or terminal-only completed five gates", collector)
	}
	outer.encodedRetiredZeros(t, direct.keys[:4], 20)
	outer.encodedRetiredZeros(t, direct.keys[4:], 1)
	if outer.activity.game.Snapshot().State["gatesCleared"] == true {
		t.Fatal("partial/non-newer retirement completed gates")
	}
	outer.encodedRetiredZeros(t, direct.keys[4:], 21)
	state := outer.activity.game.Snapshot().State
	if state["gatesCleared"] != true || state["subwayCleared"] == true || state["completed"] == true || state["phase"] != "clear-vex" {
		t.Fatal("five source-owned terminals/retirements failed or substituted for remaining Vex", state)
	}
}

func TestRisingTideActualCyclopsInputRequiresBoundTerminalAndRetirement(t *testing.T) {
	for _, terminal := range []bool{false, true} {
		t.Run(map[bool]string{false: "zero_without_terminal", true: "complete_native_special_lifetime"}[terminal], func(t *testing.T) {
			_, direct := risingTideNativeInputTrial(t, false)
			fixture := loadCyclopsTerminalFixture(t)
			for _, frame := range fixture.Frames {
				body, err := hex.DecodeString(frame.RequestBodyHex)
				if err != nil {
					t.Fatal(err)
				}
				if frame.RequestKind == SAIncident {
					if terminal {
						incident, err := DecodeStoryIncident(body)
						if err != nil {
							t.Fatal(err)
						}
						report, err := DecodeCombatIncident(incident)
						if err != nil {
							t.Fatal(err)
						}
						direct.input(t, risingTideEncodeTerminalContext(t, body, 12, report.Context.Header.Serial))
					}
				} else {
					direct.nativeSense(t, body, StorySensorKey{0x66dc83e1, 2, 9}, frame.ActorSequence, direct.keys...)
				}
			}
			state := direct.activity.game.Snapshot().State
			if state["cyclopsDefeated"] != terminal || state["subwayReached"] == true || state["completed"] == true {
				t.Fatal("Cyclops special current lifetime or independent passage gate", state)
			}
		})
	}
}

func TestRisingTideGateDeclarationRejectsForeignOrIncompleteSourceSets(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*authoredStrikeSpec)
	}{
		{"order", func(s *authoredStrikeSpec) {
			s.ActorCohorts[0].Actors[0], s.ActorCohorts[0].Actors[1] = s.ActorCohorts[0].Actors[1], s.ActorCohorts[0].Actors[0]
		}},
		{"missing gate", func(s *authoredStrikeSpec) { s.ActorCohorts[0].Actors = s.ActorCohorts[0].Actors[:4] }},
		{"foreign ID", func(s *authoredStrikeSpec) { s.ActorCohorts[0].Actors[0] = "gate-pocket" }},
		{"foreign catalog", func(s *authoredStrikeSpec) { s.Catalog = "gardens-spire" }},
		{"foreign scene", func(s *authoredStrikeSpec) { s.ActorCohorts[0].Scene = "lobby" }},
		{"foreign combatant", func(s *authoredStrikeSpec) {
			for i := range s.Scenes {
				for j := range s.Scenes[i].Bindings {
					if s.Scenes[i].Bindings[j].ID == "gate-1" {
						s.Scenes[i].Bindings[j].CombatantHash++
					}
				}
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			spec := risingTideSpec()
			test.change(&spec)
			if _, err := spec.resolve(); err == nil {
				t.Fatal("foreign/incomplete gate source opt-in accepted")
			}
		})
	}
}
