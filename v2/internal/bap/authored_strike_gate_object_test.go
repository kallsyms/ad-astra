package bap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type gateObjectNativeFrame struct {
	Frame  int
	Kind   string
	Body   string `json:"inner_body_hex"`
	SHA256 string `json:"body_sha256"`
}

func gateObjectNativeFrames(t *testing.T) map[int]gateObjectNativeFrame {
	t.Helper()
	blob, err := os.ReadFile("testdata/gate-lord-object-terminals-native.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Frames []gateObjectNativeFrame }
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	frames := map[int]gateObjectNativeFrame{}
	for _, frame := range fixture.Frames {
		body, err := hex.DecodeString(frame.Body)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != frame.SHA256 {
			t.Fatal("native body hash", frame.Frame, err)
		}
		frames[frame.Frame] = frame
	}
	if len(frames) != 7 || frames[16029].SHA256 != "d390769a7fdd7dcfee02b2ef43b9180ec22a733137b6cbf0f60089dae5475b34" ||
		frames[16986].SHA256 != "d31fb5632e56e53692ca6bd535cb69a0a631f494903e16b9d6c3a8e29edc84a2" {
		t.Fatal("independent two-object chronology changed")
	}
	return frames
}

func (frame gateObjectNativeFrame) body(t *testing.T) []byte {
	t.Helper()
	body, err := hex.DecodeString(frame.Body)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

type gateObjectTrial struct {
	activity *activityInstance
	primary  *Session
	scene    resolvedStrikeScene
	frames   map[int]gateObjectNativeFrame
}

func newGateObjectTrial(t *testing.T) *gateObjectTrial {
	t.Helper()
	gateLordTestDefinition(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.resourceActivity = activityResourceState{}
	_, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Bind only the disposable DB character fixture to the captured player.
	// The complete native C12 and C06 bytes below are never identity-rewritten.
	if _, err := main.server.Store.DB().ExecContext(t.Context(), "UPDATE characters SET runtime_key_hex=? WHERE id=?",
		"2000000011f35ec8", character.ID); err != nil {
		t.Fatal(err)
	}
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(eyeGateLordSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, eyeGateLordSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	t.Cleanup(activity.cancelMissionDeadline)
	primary, join := admitTriggerReporter(t, main, "gate-object-primary", 190)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	current := func(index int32, sequence uint32) {
		// Actual native Current carries the slice ordinal; F12 independently
		// carries its map ordinal. Do not synthesize Current.Ordinal=index>>3.
		var writer SchemaBitWriter
		writer.WriteBit(true)
		writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
			Ordinal: index, Index: index, Hash: EmptyDefinitionHash, Kind: 1, Mode: 0,
		}}})
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
		runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), index>>3, sequence, true, true))
	}
	current(24, 1)
	world, worldJoin := admitTriggerReporter(t, main, "gate-object-citadel-world", 191)
	runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	var worldCurrent SchemaBitWriter
	worldCurrent.WriteBit(true)
	writeWorldDelta(&worldCurrent, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Ordinal: 32, Index: 32, Hash: EmptyDefinitionHash, Kind: 1, Mode: 0,
	}}})
	runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(worldJoin.ServiceToken, SAClientAuthoritativeDataUpdate, worldCurrent.Bytes(), 0))
	current(32, 2)
	// These two labelled mission-policy setup events isolate the gate producer
	// from the already separately tested public quota/scan. They are not native
	// travel or an earned scan in this test; all following requests use the
	// ordinary authenticated selected-account and actual activity input path.
	state := activity.game.Snapshot().State
	data := map[string]any{"name": "conflux-guards", "scene": state["scene"], "epoch": state["sceneEpoch"],
		"observationEpoch": state["observationEpoch"], "sequence": 1, "generation": 1, "authorityGeneration": 1,
		"quota": []int{1, 2}, "consumedByTemplate": []int{1, 2}}
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "policy-fixture-conflux", Type: "strike.squad", Data: data}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "policy-fixture-scan", Type: "strike.interaction", Data: map[string]any{
		"name": "scan-node", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"token": gateLordScanToken, "serial": 1, "authorityGeneration": 1,
	}}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	current(168, 3)
	scenes, err := eyeGateLordSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	if state := activity.game.Snapshot().State; state["phase"] != "clear-campus" || state["scanned"] != true {
		t.Fatal("policy setup did not arm Campus", state["phase"])
	}
	if primary.restorationWire().current.Ordinal != 168 || primary.selectedCore.Senses[primary.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.ContentOrdinal != 21 {
		t.Fatal("current and F12 ordinals conflated")
	}
	return &gateObjectTrial{activity, primary, scenes[168], gateObjectNativeFrames(t)}
}

func (trial *gateObjectTrial) input(t *testing.T, frame int) {
	t.Helper()
	x := trial.frames[frame]
	kind := SAKind06
	if x.Kind == "C12" {
		kind = SAIncident
	}
	runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, kind, x.body(t), 0))
}

func (trial *gateObjectTrial) collector() *authoredStrikeActorCohortState {
	return trial.activity.actorCohorts["transfer-gates"]
}

func TestAuthoredGateObjectCapturedReportsThroughNormalHandler(t *testing.T) {
	trial := newGateObjectTrial(t)
	stats := trial.activity.game.Snapshot().State["stats"]
	for _, frame := range []int{14932, 16028, 16029, 16031, 16985, 16986, 16988} {
		trial.input(t, frame)
	}
	collected := trial.collector()
	if collected == nil || !slices.Equal(collected.serials, []uint32{0x0f7ed233, 0x0f7ed234}) || len(collected.baselines) != 6 ||
		collected.retired["gate-02"] != 18 || collected.retired["gate-05"] != 17 || collected.emitted {
		t.Fatal("two exact reports did not produce only a partial finite proof", collected)
	}
	state := trial.activity.game.Snapshot().State
	if state["gatesCleared"] != false || state["campusCleared"] != false || state["completed"] != false ||
		!reflect.DeepEqual(state["stats"], stats) || len(state["clearedActors"].(map[string]any)) != 0 {
		t.Fatal("object class invented personal kills, individual identity or completion")
	}
	trial.input(t, 16029)
	trial.input(t, 16986)
	if len(trial.collector().serials) != 2 {
		t.Fatal("duplicate producer serial was admitted")
	}
}

func TestAuthoredGateObjectWrongSourceTupleCannotConsumeSerial(t *testing.T) {
	trial := newGateObjectTrial(t)
	trial.input(t, 14932)
	incident, err := DecodeStoryIncident(trial.frames[16029].body(t))
	if err != nil {
		t.Fatal(err)
	}
	reader := newBubbleReader(incident.Payload)
	readCombatContext(reader)
	readCombatActor(reader)
	victimStart := reader.Position
	victimPrefix := [4]bool{reader.bit(), reader.bit(), reader.bit(), reader.bit()}
	if victimPrefix != ([4]bool{true, true, false, true}) {
		t.Fatal("captured victim prefix no longer has its exact source hash")
	}
	// This labelled negative changes only the victim combatant hash. The
	// captured owned serial and gate-object class remain byte-for-bit intact.
	incident.Payload = slices.Clone(incident.Payload)
	writeMSBUintBits(incident.Payload, victimStart+4, 32, 0xdeadbeef)
	body, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAIncident, body, 0))
	if len(trial.collector().serials) != 0 {
		t.Fatal("foreign source tuple acquired finite proof")
	}
	trial.input(t, 16029)
	if !slices.Equal(trial.collector().serials, []uint32{0x0f7ed233}) {
		t.Fatal("foreign source tuple consumed the captured owned occurrence")
	}
}

func TestAuthoredGateObjectClassAndDefaultPredicate(t *testing.T) {
	scenes, err := eyeGateLordSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	scene := scenes[168]
	cohort := scene.actorCohorts[0]
	for _, frame := range []int{16029, 16986} {
		incident, err := DecodeStoryIncident(gateObjectNativeFrames(t)[frame].body(t))
		if err != nil {
			t.Fatal(err)
		}
		report, err := DecodeCombatIncident(incident)
		if err != nil || !authoredStrikeActorCohortTerminalReport(cohort, scene, incident, report) ||
			authoredStrikeOrdinaryActorKillReport(incident, report) || authoredStrikeOrdinaryActorDestructionReport(incident, report) ||
			authoredStrikeFixedActorCoalescedTerminal(incident, report) {
			t.Fatal("object report was aliased to another terminal class", err)
		}
		ordinary := cohort
		ordinary.TerminalClass = authoredStrikeActorCohortOrdinaryKill
		if authoredStrikeActorCohortTerminalReport(ordinary, scene, incident, report) {
			t.Fatal("default ordinary cohort accepted object class")
		}
		for _, test := range []struct {
			name   string
			change func(*StoryIncident, *CombatIncident)
		}{
			{"extra event", func(i *StoryIncident, _ *CombatIncident) { i.Events = append(slices.Clone(i.Events), 1484) }},
			{"wrong event", func(i *StoryIncident, _ *CombatIncident) { i.Events = []uint16{606, 1167} }},
			{"arguments", func(i *StoryIncident, _ *CombatIncident) { i.Arguments = []uint32{1} }},
			{"zero serial", func(_ *StoryIncident, r *CombatIncident) { r.Context.Header.Serial = 0 }},
			{"foreign attacker", func(_ *StoryIncident, r *CombatIncident) { r.Attacker.CharacterKey = resourcePointer(uint64(1)) }},
			{"ordinary victim", func(_ *StoryIncident, r *CombatIncident) { r.Victim.Identity.Unknown01 = false }},
			{"missing combatant flag", func(_ *StoryIncident, r *CombatIncident) { r.Victim.Identity.Unknown00 = false }},
			{"third victim flag", func(_ *StoryIncident, r *CombatIncident) { r.Victim.Identity.Unknown02 = true }},
			{"player victim", func(_ *StoryIncident, r *CombatIncident) { r.Victim.CharacterKey = resourcePointer(uint64(1)) }},
			{"wrong context", func(_ *StoryIncident, r *CombatIncident) { r.Context.Unknown18 = resourcePointer(int8(2)) }},
			{"wrong map", func(_ *StoryIncident, r *CombatIncident) { r.Context.Unknown3C = 20 }},
			{"ambiguous tail", func(_ *StoryIncident, r *CombatIncident) {
				r.CompatibleTails = append(slices.Clone(r.CompatibleTails), CombatIncidentTail{Schema: 0x80803023})
			}},
		} {
			t.Run(fmt.Sprintf("%d/%s", frame, test.name), func(t *testing.T) {
				i, r := incident, report
				test.change(&i, &r)
				if authoredStrikeActorCohortTerminalReport(cohort, scene, i, r) {
					t.Fatal("unqualified object class accepted")
				}
			})
		}
	}
}

// Copy the exact captured sparse retired-zero state to labelled source keys
// and sequences. This tests six-member corroboration; it is not six native kills.
func (trial *gateObjectTrial) encodedRetiredZeros(t *testing.T, keys []StorySensorKey, sequence uint32) {
	t.Helper()
	body := trial.frames[16031].body(t)
	reader := newBubbleReader(body)
	reader.u(10)
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var payload []byte
	var bitCount int
	for reader.bit() && reader.err == nil {
		key := StorySensorKey{uint32(reader.u(32)), int(reader.u(7)) - 1, int(reader.u(16)) - 32768}
		if !reader.bit() {
			t.Fatal("absent native getter")
		}
		start := reader.Position
		if _, err := scanSelectedSchemaState(reader, schemas[key.Variant], -1, 0, true); err != nil {
			t.Fatal(err)
		}
		end := reader.Position
		reader.u(32)
		if key == (StorySensorKey{gateLordCampus, 2, 31}) {
			copyReader := newBubbleReader(body)
			copyReader.Position = start
			bitCount = end - start
			payload = readOpaqueBits(copyReader, bitCount)
		}
	}
	if reader.err != nil || !reader.padding() || payload == nil {
		t.Fatal("complete captured getter extent", reader.err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	for _, key := range keys {
		writer.WriteBit(true)
		writer.WriteUint(uint64(key.Key), 32)
		writer.WriteUint(uint64(key.Variant+1), 7)
		writer.WriteUint(uint64(key.Index+32768), 16)
		writer.WriteBit(true)
		writeOpaqueBits(&writer, payload, bitCount)
		writer.WriteUint(uint64(sequence), 32)
	}
	writer.WriteBit(false)
	runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, writer.Bytes(), 0))
}

func TestAuthoredGateObjectAllSixNewerRetiredZeros(t *testing.T) {
	trial := newGateObjectTrial(t)
	trial.input(t, 14932)
	incident, err := DecodeStoryIncident(trial.frames[16029].body(t))
	if err != nil {
		t.Fatal(err)
	}
	for index := range 6 {
		// Only the serial is changed, explicitly encoded for this completion
		// invariant. The two independently captured reports are tested above.
		x := incident
		x.Payload = slices.Clone(incident.Payload)
		writeMSBUintBits(x.Payload, 0, 32, uint64(0x0f7ed233+index))
		body, err := x.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		runTriggerAdmissionRequest(t, trial.primary, NewSelectedAccountRequest(trial.primary.serviceToken, SAIncident, body, 0))
	}
	var keys []StorySensorKey
	for _, actor := range trial.scene.actorCohorts[0].Actors {
		keys = append(keys, actor.key)
	}
	trial.encodedRetiredZeros(t, keys[:5], 20)
	if trial.activity.game.Snapshot().State["gatesCleared"] != false {
		t.Fatal("five retired zeros completed six gates")
	}
	trial.encodedRetiredZeros(t, keys[5:], 1)
	if trial.activity.game.Snapshot().State["gatesCleared"] != false {
		t.Fatal("non-newer retired zero completed cohort")
	}
	trial.encodedRetiredZeros(t, keys[5:], 21)
	if trial.activity.game.Snapshot().State["gatesCleared"] != true || !trial.collector().emitted {
		t.Fatal("six typed receipts and all six newer zeros failed to close")
	}
	if trial.activity.game.Snapshot().State["campusCleared"] != false {
		t.Fatal("gate proof substituted for Hydra quota")
	}
}

func TestAuthoredGateObjectAdmissionAndPreterminalFences(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*testing.T, *gateObjectTrial)
	}{
		{"no baseline", func(_ *testing.T, _ *gateObjectTrial) {}},
		{"unowned reporter", func(_ *testing.T, x *gateObjectTrial) { x.primary.selectedCoreOwned = false }},
		{"before Started", func(_ *testing.T, x *gateObjectTrial) { x.primary.selectedCore.Story.Started = false }},
		{"mixed authority generation", func(_ *testing.T, x *gateObjectTrial) {
			key := x.scene.actorCohorts[0].Actors[0].key
			x.primary.selectedCore.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(2))}
		}},
		{"zero before first terminal", func(t *testing.T, x *gateObjectTrial) { x.input(t, 16031) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newGateObjectTrial(t)
			if test.name != "no baseline" {
				trial.input(t, 14932)
			}
			test.change(t, trial)
			trial.input(t, 16029)
			if c := trial.collector(); c != nil && len(c.serials) != 0 {
				t.Fatal("ineligible occurrence acquired proof", c)
			}
			if trial.activity.game.Snapshot().State["gatesCleared"] != false {
				t.Fatal("ineligible occurrence completed gates")
			}
		})
	}
}

func TestAuthoredGateObjectSourceOptInIsClosed(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*authoredStrikeSpec)
	}{
		{"unknown class", func(s *authoredStrikeSpec) { s.ActorCohorts[0].TerminalClass = 99 }},
		{"foreign catalog", func(s *authoredStrikeSpec) { s.Catalog = "scourge-of-winter" }},
		{"different group", func(s *authoredStrikeSpec) { s.ActorCohorts[0].ID = "other" }},
		{"missing gate", func(s *authoredStrikeSpec) { s.ActorCohorts[0].Actors = s.ActorCohorts[0].Actors[:5] }},
		{"foreign member", func(s *authoredStrikeSpec) { s.ActorCohorts[0].Actors[0] = "zydron" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			spec := eyeGateLordSpec()
			test.change(&spec)
			if _, err := spec.resolve(); err == nil {
				t.Fatal("unqualified source opt-in resolved")
			}
		})
	}
}
