package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Inputs are explicit test stimuli encoded with the retained native schemas.
// Ordinary C03/heartbeat/current/load/player handlers construct and qualify the
// real definition; this fixture never seeds a core, lifetime, authority or phase.
func TestEnemyOfMyEnemyActualStartupAndTerminalInputLifecycle(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(enemyOfMyEnemySelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, enemyOfMyEnemySelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "omen-primary", 2511)
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, primary, request)
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	narrative := StorySensorKey{enemyOfMyEnemyNarrative, 5, 7}
	if core.Catalog != "enemy-of-my-enemy" || core.Startup == nil || core.Startup.CinematicKey != nil {
		t.Fatal("normal constructor selected another startup")
	}
	current := func(index, ordinal int32) {
		t.Helper()
		var body SchemaBitWriter
		body.WriteBit(true)
		writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: index, Hash: EmptyDefinitionHash, Ordinal: ordinal, Kind: 1, Mode: 0}}})
		advance(NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0))
	}
	if state := activity.game.Snapshot().State; state["phase"] != "loading" || state["hullCleared"] == true {
		t.Fatal("cold constructor manufactured gameplay", state)
	}
	current(8, 1)
	advance(startupLoadRequest(join, 3, core.Load.Goal))
	advance(startupLoadRequest(join, 0, core.Load.Goal))
	player := core.primaryPlayerSensorKey()
	advance(startupPlayerSensorRequest(t, join, player, 1, 1, true, false))
	if core.Story.Started || activity.game.Snapshot().State["scene"] == "hull" {
		t.Fatal("Ready-only allocated Hull population")
	}
	if music := core.MissionAuthority[StorySensorKey{enemyOfMyEnemyMission, 11, 4}].(MusicSensorState); len(music.Arguments) != 1 || music.Arguments[0] != 0 {
		t.Fatal("Ready-only started music or omitted its configured word", music)
	}
	// The ordinary whole-write handler returned successfully. Decode the exact
	// generated lifetime beside its player feedback, rather than checking only
	// the incoming acknowledgment or an inferred readiness boolean.
	readyRecords, err := core.Startup.records(false)
	if err != nil {
		t.Fatal(err)
	}
	ready, err := readActivityLifetimeRecord(readyRecords[core.Startup.lifetimeKey])
	if err != nil || ready.Phase != ActivityLifetimeReady || ready.MapBubble != 1 || ready.PhaseIndex != 0 {
		t.Fatal("ordinary producer never advertised the correct Ready lifetime", ready, err)
	}
	for key, authority := range core.MissionAuthority {
		if squad, ok := authority.(SquadSensorState); ok && key.Key == enemyOfMyEnemyHull && enemyOfMyEnemyHasDemand(squad) {
			t.Fatal("quota allocated before native Started")
		}
	}
	advance(startupPlayerSensorRequest(t, join, player, 1, 2, true, true))
	if !core.VisitedSensors[narrative] {
		t.Fatal("cold serving constructor omitted the installed narrative controller")
	}
	if sequence, ok := core.MissionAuthority[narrative].(SequenceSensorState); !ok || sequence.Marker != SequenceStoppedMarker || sequence.StartTick != -1 {
		t.Fatal("cold serving constructor started terminal dialogue before its scan", core.MissionAuthority[narrative])
	}
	if !core.Published || !core.Story.Started || !core.Startup.Complete || activity.game.Snapshot().State["scene"] != "hull" || activity.game.Snapshot().State["phase"] != "weaken" {
		t.Fatal("actual Started failed to admit first mission scene", activity.game.Snapshot())
	}
	if music := core.MissionAuthority[StorySensorKey{enemyOfMyEnemyMission, 11, 4}].(MusicSensorState); len(music.Arguments) != 1 || music.Arguments[0] != 1 {
		t.Fatal("first actual playable admission lost the finite music choice", music)
	}
	before := activity.game.Snapshot()
	advance(startupPlayerSensorRequest(t, join, player, 1, 3, true, true))
	if !reflect.DeepEqual(before.State, activity.game.Snapshot().State) {
		t.Fatal("duplicate Started replayed opening progress")
	}
	for _, group := range enemyOfMyEnemyEncounters["hull"].Groups {
		key := earnedCheckpointSensor(t, "enemy-of-my-enemy", enemyOfMyEnemyHull, group.Name, 1)
		state := core.MissionAuthority[key].(SquadSensorState)
		advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, enemyOfMyEnemyQuotaBody(t, key, 1, *state.Generation, group.Counts), 0))
	}
	if activity.game.Snapshot().State["phase"] != "enter-hold" {
		t.Fatal("ordinary current-generation quota reports failed to earn Hull clear")
	}
	current(96, 12)
	advance(startupLoadRequest(join, 3, core.Load.Goal))
	advance(startupLoadRequest(join, 0, core.Load.Goal))
	// Seamless travel retains the primary player controller's sequence. Only
	// separate movie/readmission manager lifetimes reset that sequence.
	advance(startupPlayerSensorRequest(t, join, player, 12, 4, true, false))
	observed := core.Senses[player]
	if observed.PlayerState == nil || observed.PlayerState.Core.ContentOrdinal != 12 || !observed.PlayerState.Core.Ready() || observed.PlayerState.Core.Started() {
		t.Fatal("Hold Ready-only observation was not actually admitted", observed)
	}
	if activity.game.Snapshot().State["scene"] == "hold" {
		t.Fatal("Hold Ready-only allocated terminal encounter")
	}
	advance(startupPlayerSensorRequest(t, join, player, 12, 5, true, true))
	if activity.game.Snapshot().State["scene"] != "hold" || activity.game.Snapshot().State["phase"] != "hold" {
		t.Fatal("fresh Hold Started lost phase reconciliation", activity.game.Snapshot())
	}
	if coreState, ok := core.MissionAuthority[StorySensorKey{enemyOfMyEnemyHold, 1, 10}].(SquadSensorState); ok && enemyOfMyEnemyHasDemand(coreState) {
		t.Fatal("first Hold admission allocated the distant terminal core")
	}
	// The terminal cohort belongs to its actual authored room trigger rather
	// than the first blue-room scene admission.
	advance(enemyOfMyEnemyAVTriggerRequest(t, primary, StorySensorKey{enemyOfMyEnemyHold, 29, 17}, 200))
	for _, group := range enemyOfMyEnemyEncounters["hold"].Groups {
		key := earnedCheckpointSensor(t, "enemy-of-my-enemy", enemyOfMyEnemyHold, group.Name, 1)
		state := core.MissionAuthority[key].(SquadSensorState)
		advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, enemyOfMyEnemyQuotaBody(t, key, 1, *state.Generation, group.Counts), 0))
	}
	key := StorySensorKey{enemyOfMyEnemyHold, 63, 14}
	demand := core.MissionAuthority[key].(GhostLinkState)
	if !demand.Enabled || demand.RestartRevision != 1 || activity.game.Snapshot().State["phase"] != "terminal" {
		t.Fatal("earned Hold quota did not arm exact terminal scan", demand)
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, saberShoreSenseBody(key, 1, 0, 1.05), 0))
	if activity.game.Snapshot().State["terminalScanned"] == true {
		t.Fatal("old revision earned terminal interaction")
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, saberShoreSenseBody(key, 2, demand.RestartRevision, 0.5), 0))
	if activity.game.Snapshot().State["terminalScanned"] == true {
		t.Fatal("partial scan earned terminal interaction")
	}
	if sequence := core.MissionAuthority[narrative].(SequenceSensorState); sequence.Marker != SequenceStoppedMarker {
		t.Fatal("stale/partial native scan started dialogue", sequence)
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, saberShoreSenseBody(key, 3, demand.RestartRevision, 1.05), 0))
	state := activity.game.Snapshot().State
	if state["terminalScanned"] != true || state["phase"] != "wall" || state["scene"] != "hold" || state["completed"] == true || state["firstStatueScanned"] == true {
		t.Fatal("actual leased scan lost effect or credited future gameplay", state)
	}
	if core.MissionAuthority[key].(GhostLinkState).Enabled {
		t.Fatal("completed terminal remained enabled")
	}
	started, ok := core.MissionAuthority[narrative].(SequenceSensorState)
	if !ok || started.Marker != 0 || started.StartTick < 0 || started.Source != nullSensorReference() {
		t.Fatal("actual leased scan failed to publish its installed narrative sequence", started)
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, saberShoreSenseBody(key, 4, demand.RestartRevision, 1.05), 0))
	if sequence := core.MissionAuthority[narrative].(SequenceSensorState); !reflect.DeepEqual(sequence, started) {
		t.Fatal("duplicate native scan restarted authored dialogue", sequence, started)
	}
}

func enemyOfMyEnemyHasDemand(state SquadSensorState) bool {
	if state.DesiredMemberCounts == nil {
		return false
	}
	for _, count := range *state.DesiredMemberCounts {
		if count > 0 {
			return true
		}
	}
	return false
}

func enemyOfMyEnemyQuotaBody(t *testing.T, key StorySensorKey, sequence, generation uint32, counts []int16) []byte {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	entries := map[int]bapwire.SchemaFields{}
	for index, count := range counts {
		entries[index] = bapwire.SchemaFields{0: {Scalar: uint64(uint32(count) ^ 0x80000000)}}
	}
	fields := bapwire.SchemaFields{
		0: {Scalar: uint64(generation)}, 3: {Scalar: 1}, 6: {}, 7: {}, 8: {}, 9: {},
		10: {Fields: bapwire.SchemaFields{0: {Scalar: uint64(len(counts))}, 1: {Array: &bapwire.SchemaArray{Count: len(counts), Entries: entries}}}},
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
