package bap

import (
	"context"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func rulingHousePrimary(t *testing.T) (*activityInstance, *Session, SelectedAccountRequest) {
	t.Helper()
	rulingHouseRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(rulingHouseSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, rulingHouseSelection); err != nil {
		t.Fatal(err)
	}
	a := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "ruling-primary", 2131)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	return a, primary, join
}

// The independently captured2665 record supplies native header/player/unknown
// fields. Only213 test serial, exact source controller and selected owner are
// encoded below; this is not a captured213 gameplay event.
func rulingHouseTriggerInput(t *testing.T, primary *Session, index int16, serial uint32, foreign bool) SelectedAccountRequest {
	t.Helper()
	_, body, _ := loadAuthoredTriggerReportFixture(t)
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	owner := primary.selectedCore.Join.Identity.CharacterKey
	if foreign {
		owner++
	}
	trigger.Header.Serial, trigger.Header.Subject.Key, trigger.Player.CharacterKey = serial, owner, owner
	trigger.Sensor = SensorReference{rulingHouseMission, 29, index}
	var w SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := write(&w); err != nil {
			t.Fatal(err)
		}
	}
	w.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = w.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
}

func rulingHouseAdvance(t *testing.T, primary *Session, request SelectedAccountRequest) {
	t.Helper()
	runTriggerAdmissionRequest(t, primary, request)
	if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
		t.Fatal("normal whole publication", err)
	}
}

func rulingHouseAdmission(t *testing.T, started bool) (*activityInstance, *Session, SelectedAccountRequest) {
	t.Helper()
	a, primary, join := rulingHousePrimary(t)
	core := primary.selectedCore
	goal := core.Startup.Playable
	if goal.Index != 120 || core.Startup.CinematicKey != nil {
		t.Fatal("normal213 opening borrowed cinematic/foreign insertion")
	}
	rulingHouseAdvance(t, primary, movieCurrentRequest(join, 120, goal.Hash))
	rulingHouseAdvance(t, primary, startupLoadRequest(join, 3, goal))
	rulingHouseAdvance(t, primary, startupLoadRequest(join, 0, goal))
	rulingHouseAdvance(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 15, 1, true, false))
	life, ok := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	if !ok || life.Phase != ActivityLifetimeReady || life.MapBubble != 15 || core.Story.Started || a.game.Snapshot().State["scene"] == "grottos" {
		t.Fatal("actualReady-only omitted Ready or earned Started", life, a.game.Snapshot().State)
	}
	if started {
		rulingHouseAdvance(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 15, 2, true, true))
	}
	return a, primary, join
}

func TestRulingHouseActualOuterAdmissionAndOwnedTrigger(t *testing.T) {
	a, primary, join := rulingHouseAdmission(t, false)
	initial := primary.selectedCore.MissionAuthority[StorySensorKey{rulingHouseMission, 5, 0}].(SequenceSensorState)
	if initial.Marker != 255 || initial.StartTick != -1 {
		t.Fatal("Ready-only admission armed music before Playing", initial)
	}
	// A genuine never-Started request may be refused by the existing scene scope.
	// That exact refusal is acceptable; the progress/authority assertions below
	// still discriminate an accidental preadmission publication.
	request := rulingHouseTriggerInput(t, primary, 40, 101, false)
	err := primary.handleGeneratedStory(context.Background(), request)
	if err != nil && err.Error() != "destination observation outside current authored resource scope" {
		t.Fatal(err)
	}
	if a.game.Snapshot().State["grottosReached"] == true {
		t.Fatal("neverStarted trigger earned opening")
	}
	core := primary.selectedCore
	rulingHouseAdvance(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 15, 2, true, true))
	state := a.game.Snapshot().State
	if !core.Story.Started || state["scene"] != "grottos" || state["phase"] != "reach-grottos" || len(a.game.Snapshot().Pending) != 0 {
		t.Fatal("normalStarted did not settle own opening", state)
	}
	music := core.MissionAuthority[StorySensorKey{rulingHouseMission, 5, 0}].(SequenceSensorState)
	if music.Marker != 0 || len(music.Arguments) != 1 || music.Arguments[0] != 3 || music.StartTick < 0 {
		t.Fatal("actual Playing admission omitted source music policy", music)
	}
	rulingHouseAdvance(t, primary, rulingHouseTriggerInput(t, primary, 47, 102, false))
	rulingHouseAdvance(t, primary, rulingHouseTriggerInput(t, primary, 40, 103, true))
	if a.game.Snapshot().State["grottosReached"] == true {
		t.Fatal("future controller/foreign owner earned opening")
	}
	rulingHouseAdvance(t, primary, rulingHouseTriggerInput(t, primary, 40, 104, false))
	if a.game.Snapshot().State["phase"] != "servitor-a" {
		t.Fatal("real source-bound trigger failed to activate first Servitor")
	}
	revision := a.game.Snapshot().Revision
	rulingHouseAdvance(t, primary, rulingHouseTriggerInput(t, primary, 40, 104, false))
	if a.game.Snapshot().Revision != revision {
		t.Fatal("duplicate trigger made a new earned occurrence")
	}
}

// Canonical native808004f8 squad fields, with labelled213 identity/count values.
// The independent Sunless sparse-generation fixture remains unchanged; these
// full bodies test213's actual outer ingress/publication/generation policy.
func rulingHouseSquadInput(t *testing.T, primary *Session, key StorySensorKey, generation, sequence uint32, consumed int32) SelectedAccountRequest {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	w.WriteBit(true)
	w.WriteUint(uint64(key.Key), 32)
	w.WriteUint(uint64(key.Variant+1), 7)
	w.WriteUint(uint64(key.Index+32768), 16)
	w.WriteBit(true)
	fields := bapwire.SchemaFields{
		0: {Scalar: uint64(generation)},
		3: {Scalar: 1}, 6: {}, 7: {}, 8: {}, 9: {},
		10: {Fields: bapwire.SchemaFields{
			0: {Scalar: 1},
			1: {Array: &bapwire.SchemaArray{
				Count: 1,
				Entries: map[int]bapwire.SchemaFields{
					0: {0: {Scalar: uint64(uint32(consumed) ^ 0x80000000)}},
				},
			}},
		}},
	}

	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&w); err != nil {
		t.Fatal(err)
	}
	w.WriteUint(uint64(sequence), 32)
	w.WriteBit(false)
	body := w.Bytes()
	decoded, err := DecodeStorySense(body)
	if err != nil || len(decoded.Records) != 1 || decoded.Records[0].Sensor != key {
		t.Fatal("canonical squad fixture framing", err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0)
}

func TestRulingHouseActualSquadIngressCannotCreditFutureOrOldGeneration(t *testing.T) {
	a, primary, _ := rulingHouseAdmission(t, true)
	rulingHouseAdvance(t, primary, rulingHouseTriggerInput(t, primary, 40, 201, false))
	key := StorySensorKey{rulingHouseGrottos, 1, 9}
	demand, ok := primary.selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok || demand.Generation == nil || demand.DesiredMemberCounts == nil || (*demand.DesiredMemberCounts)[0] != 1 {
		t.Fatal("normal whole write did not allocate first source Servitor")
	}
	generation := *demand.Generation
	future := rulingHouseSquadInput(t, primary, StorySensorKey{rulingHouseRefinery, 1, 8}, generation, 1, 1)
	if err := primary.handleGeneratedStory(t.Context(), future); err == nil || err.Error() != "destination observation outside current authored resource scope" {
		t.Fatal("future-scene report did not retain the exact ordinary scope refusal", err)
	}
	rulingHouseAdvance(t, primary, rulingHouseSquadInput(t, primary, key, generation+1, 2, 1))
	if a.game.Snapshot().State["servitorACleared"] == true || a.game.Snapshot().State["servitorBCleared"] == true {
		t.Fatal("future or wrong-generation quota earned Servitor")
	}
	rulingHouseAdvance(t, primary, rulingHouseSquadInput(t, primary, key, generation, 3, 0))
	if a.game.Snapshot().State["servitorACleared"] == true {
		t.Fatal("zero consumption became destruction")
	}
	rulingHouseAdvance(t, primary, rulingHouseSquadInput(t, primary, key, generation, 4, 1))
	state := a.game.Snapshot().State
	if state["servitorACleared"] != true || state["servitorBCleared"] == true || state["phase"] != "reach-refinery" || state["completed"] == true {
		t.Fatal("actual quota did not earn only first Servitor", state)
	}
	before := a.game.Snapshot().Revision
	rulingHouseAdvance(t, primary, rulingHouseSquadInput(t, primary, key, generation, 4, 1))
	if a.game.Snapshot().Revision != before {
		t.Fatal("duplicate actual quota created another occurrence")
	}
	retired := primary.selectedCore.MissionAuthority[key].(SquadSensorState)
	if retired.DesiredMemberCounts == nil || (*retired.DesiredMemberCounts)[0] != 0 {
		t.Fatal("earned Servitor retained spawn demand", fmt.Sprint(retired))
	}
}
