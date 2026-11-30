package bap

import (
	"reflect"
	"testing"
)

// Ordinary authenticated C03/current/load/C06 input constructs this definition.
// The fixture supplies protocol stimuli, not manually assigned Current, player
// readiness, mission state or authority. It checks the emitted Ready lifetime.
func TestPrometheanCodeActualPublicStartupPrivateAdmissionAndFinalScanInput(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// The peer helper bypasses main login. Supply its ordinary successful-write
	// rank baseline using the existing award fixture, and use a character past
	// the Guardian intro as this campaign mission requires.
	if _, err := main.server.Store.UpdateCharacterProgression(t.Context(), character.ID, map[string]any{"guardian_intro": false}); err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, main, account, character)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(prometheanCodeSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, prometheanCodeSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "turing-primary", 2741)
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, primary, request)
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	if core.Catalog != "promethean-code" || core.Startup == nil || core.Startup.CinematicKey != nil || core.Role != SelectedAccountPrimaryStream {
		t.Fatal("authenticated admission selected another definition/startup")
	}
	player := core.primaryPlayerSensorKey()
	if player != (StorySensorKey{storyCommonRegistry, 12, 5}) {
		t.Fatal("primary selected public world player token", player)
	}
	current := func(index, ordinal int32) {
		t.Helper()
		var body SchemaBitWriter
		body.WriteBit(true)
		writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
			Index: index, Hash: EmptyDefinitionHash, Ordinal: ordinal, Kind: 1, Mode: 0}}})
		advance(NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0))
		advance(startupLoadRequest(join, 3, core.Load.Goal))
		advance(startupLoadRequest(join, 0, core.Load.Goal))
	}
	if state := activity.game.Snapshot().State; state["phase"] != "loading" || state["bunkerCleared"] == true {
		t.Fatal("cold admission credited gameplay", state)
	}
	current(88, 11)
	advance(startupPlayerSensorRequest(t, join, player, 11, 1, true, false))
	if core.Story.Started || activity.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("public Ready-only acquired Started/gameplay")
	}
	for _, index := range []int{0, 1, 4, 6, 9} {
		if state := core.MissionAuthority[StorySensorKey{prometheanCodeAudio, 5, index}].(SequenceSensorState); state.Marker != 255 {
			t.Fatal("Ready-only armed first-person speech", index, state)
		}
	}
	records, err := core.Startup.records(false)
	if err != nil {
		t.Fatal(err)
	}
	ready, err := readActivityLifetimeRecord(records[core.Startup.lifetimeKey])
	if err != nil || ready.Phase != ActivityLifetimeReady || ready.MapBubble != 11 || ready.PhaseIndex != 0 {
		t.Fatal("ordinary whole-write never advertised the declared Ready map", ready, err)
	}
	advance(startupPlayerSensorRequest(t, join, player, 11, 2, true, true))
	if !core.Published || !core.Story.Started || !core.Startup.Complete || activity.game.Snapshot().State["scene"] != "route-11" {
		t.Fatal("real Started omitted public mission admission", activity.game.Snapshot())
	}
	if state := core.MissionAuthority[StorySensorKey{prometheanCodeAudio, 5, 0}].(SequenceSensorState); state.Marker == 255 {
		t.Fatal("accepted first playable omitted arrival speech")
	}
	for key, authority := range core.MissionAuthority {
		if squad, ok := authority.(SquadSensorState); ok && enemyOfMyEnemyHasDemand(squad) {
			t.Fatal("public arrival allocated a private future encounter", key)
		}
	}
	before := activity.game.Snapshot()
	advance(startupPlayerSensorRequest(t, join, player, 11, 3, true, true))
	if !reflect.DeepEqual(before.State, activity.game.Snapshot().State) {
		t.Fatal("duplicate Started replayed opening progress")
	}
	current(40, 5)
	advance(startupPlayerSensorRequest(t, join, player, 5, 4, true, false))
	if activity.game.Snapshot().State["scene"] == "bunker" {
		t.Fatal("private Ready-only acquired encounter eligibility")
	}
	advance(startupPlayerSensorRequest(t, join, player, 5, 5, true, true))
	if activity.game.Snapshot().State["phase"] != "bunker" || activity.game.Snapshot().State["scene"] != "bunker" {
		t.Fatal("ordinary private Started did not allocate WAR4", activity.game.Snapshot())
	}
	quotaSequence := uint32(0)
	clear := func(stage string) {
		t.Helper()
		for _, group := range prometheanCodeEncounters[stage].Groups {
			quotaSequence++
			key := earnedCheckpointSensor(t, "promethean-code", prometheanCodeEncounters[stage].Registry, group.Name, 1)
			demand := core.MissionAuthority[key].(SquadSensorState)
			advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, enemyOfMyEnemyQuotaBody(t, key, quotaSequence, *demand.Generation, group.Counts), 0))
		}
	}
	clear("bunker")
	if activity.game.Snapshot().State["phase"] != "enter-mine" {
		t.Fatal("exact three Psion categories and Centurion failed to earn WAR4 clear")
	}
	current(128, 16)
	advance(startupPlayerSensorRequest(t, join, player, 16, 6, true, false))
	if activity.game.Snapshot().State["scene"] == "mine" {
		t.Fatal("Mine Ready-only acquired scanner eligibility")
	}
	advance(startupPlayerSensorRequest(t, join, player, 16, 7, true, true))
	if activity.game.Snapshot().State["phase"] != "entry" || activity.game.Snapshot().State["scene"] != "mine" {
		t.Fatal("fresh Mine Started failed ordinary reconciliation", activity.game.Snapshot())
	}
	key := StorySensorKey{prometheanCodeMission, 63, 16}
	if core.MissionAuthority[key].(GhostLinkState).Enabled {
		t.Fatal("initial Mine admission armed future code acquisition")
	}
	clear("entry")
	clear("hall")
	clear("depths")
	demand := core.MissionAuthority[key].(GhostLinkState)
	if !demand.Enabled || demand.RestartRevision <= 1 || activity.game.Snapshot().State["phase"] != "codes" {
		t.Fatal("earned finite stages omitted the real code scanner", demand)
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, saberShoreSenseBody(key, 1, demand.RestartRevision-1, 1.05), 0))
	advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, saberShoreSenseBody(key, 2, demand.RestartRevision, 0.5), 0))
	if activity.game.Snapshot().State["completed"] == true {
		t.Fatal("old or partial scan manufactured completion")
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SAKind06, saberShoreSenseBody(key, 3, demand.RestartRevision, 1.05), 0))
	if state := activity.game.Snapshot().State; state["completed"] != true || state["codesScanned"] != true || state["monitorScanned"] == true {
		t.Fatal("actual Input wrapper lost final scan or invented optional scan", state)
	}
}
