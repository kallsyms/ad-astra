package bap

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This fixture authenticates C03 and supplies only ordinary Current/load/F12
// stimuli. It does not seed Current, readiness, script state or F4 authority.
type lastRitesInputTrial struct {
	main     *Session
	primary  *Session
	activity *activityInstance
	core     *selectedAccountCore
	advance  func(SelectedAccountRequest)
	current  func(int32, int32)
	join     SelectedAccountRequest
}

func newLastRitesAbyssInputTrial(t *testing.T) lastRitesInputTrial {
	t.Helper()
	return newLastRitesAbyssAdmissionTrial(t, true)
}

func newLastRitesAbyssAdmissionTrial(t *testing.T, started bool, observe ...func(*Session, *activityInstance)) lastRitesInputTrial {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := main.server.Store.UpdateCharacterProgression(t.Context(), character.ID, map[string]any{"guardian_intro": false}); err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, main, account, character)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(lastRitesSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, lastRitesSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "souvenir-primary", 2651)
	for _, attach := range observe {
		attach(primary, activity)
	}
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, primary, request)
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	if core.Catalog != "last-rites" || core.Startup == nil || core.Startup.CinematicKey != nil {
		t.Fatal("authenticated startup substituted a cinematic or another mission")
	}
	player := core.primaryPlayerSensorKey()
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
	current(0, 0)
	advance(startupPlayerSensorRequest(t, join, player, 0, 1, true, false))
	if core.Story.Started || activity.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("Ready-only acquired gameplay")
	}
	records, err := core.Startup.records(false)
	if err != nil {
		t.Fatal(err)
	}
	ready, err := readActivityLifetimeRecord(records[core.Startup.lifetimeKey])
	if err != nil || ready.Phase != ActivityLifetimeReady || ready.MapBubble != 0 || ready.PhaseIndex != 0 {
		t.Fatal("ordinary successful writer never advertised correct Ready lifetime", ready, err)
	}
	if started {
		advance(startupPlayerSensorRequest(t, join, player, 0, 2, true, true))
		if !core.Story.Started || !core.Startup.Complete || activity.game.Snapshot().State["scene"] != "abyss" {
			t.Fatal("actual Started failed Abyss admission", activity.game.Snapshot())
		}
	}
	return lastRitesInputTrial{main: main, primary: primary, activity: activity, core: core, advance: advance, current: current, join: join}
}

func newLastRitesInputTrial(t *testing.T) lastRitesInputTrial {
	t.Helper()
	trial := newLastRitesAbyssInputTrial(t)
	core, activity := trial.core, trial.activity
	player := core.primaryPlayerSensorKey()
	trial.current(32, 4)
	trial.advance(startupPlayerSensorRequest(t, trial.join, player, 4, 3, true, false))
	if activity.game.Snapshot().State["scene"] == "lens" {
		t.Fatal("new Lens Ready-only allocated gameplay")
	}
	trial.advance(startupPlayerSensorRequest(t, trial.join, player, 4, 4, true, true))
	if state := activity.game.Snapshot().State; state["scene"] != "lens" || state["phase"] != "key" ||
		state["lensEntered"] != true || state["huskDelivered"] == true || state["coffinScanned"] == true {
		t.Fatal("actual Lens admission failed Husk stage or manufactured future credit", state)
	}
	husk := core.MissionAuthority[StorySensorKey{lastRitesMission, 4, 30}].(ObjectInitialState)
	cloak := core.MissionAuthority[StorySensorKey{lastRitesLens, 24, 3}].(HolderSensorState)
	if !husk.Enabled || husk.Generation <= 0 || cloak.Targets == nil ||
		core.MissionAuthority[StorySensorKey{lastRitesMission, 63, 35}].(GhostLinkState).Enabled {
		t.Fatal("Started omitted source Husk/cloak or armed future coffin scan", husk, cloak)
	}
	return trial
}

func TestLastRitesActualStartupAdvertisesReadyBeforeLensCloakAndHusk(t *testing.T) {
	t.Parallel()
	newLastRitesInputTrial(t)
}

func lastRitesMonitorRequest(t *testing.T, session *Session, sequence uint32, echo int32, count int32) SelectedAccountRequest {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{lastRitesMission, 28, 46}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	any := uint64(0)
	if count > 0 {
		any = 1
	}
	record := bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[28]), Fields: bapwire.SchemaFields{
		0: {Scalar: any}, 1: {Scalar: 1}, 2: {Scalar: uint64(uint32(count) ^ 0x80000000)},
		3: {Scalar: uint64(uint32(echo) ^ 0x80000000)},
	}}
	if err := record.WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	body := writer.Bytes()
	decoded, err := DecodeStorySense(body)
	if err != nil || len(decoded.Records) != 1 || decoded.Records[0].Sensor != key {
		t.Fatal("complete encoded extraction monitor lost exact source identity", err)
	}
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0)
}

// Use the same ordinary encoded carry, acknowledgement and owned trigger
// sequence in the scan and publication fixtures; never seed funeral state.
func earnLastRitesFuneralInput(t *testing.T, trial lastRitesInputTrial, beforeBridge ...func()) {
	t.Helper()
	core, activity := trial.core, trial.activity
	pickup := StorySensorKey{lastRitesMission, 4, 30}
	demand := core.MissionAuthority[pickup].(ObjectInitialState)
	body := carryRecoverySenseBatch(StorySenseRecord{Sensor: pickup, State: demand.Generation, Enabled: true, Sequence: 1,
		Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{
			HasParent: true, ParentCharacterKey: core.Join.Identity.CharacterKey,
		}}}})
	trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body, 0))
	deposit := StorySensorKey{lastRitesMission, 4, 31}
	issued := core.MissionAuthority[deposit].(ObjectInitialState)
	filter := core.MissionAuthority[StorySensorKey{lastRitesMission, 33, 40}].(ObjectFilterState)
	if !issued.Enabled || len(filter.Predicates) != 1 || activity.game.Snapshot().State["phase"] != "deposit" {
		t.Fatal("actual bound parent did not publish its holder-only deposit", issued, filter)
	}
	body = carryRecoverySenseBatch(StorySenseRecord{Sensor: deposit, State: issued.Generation, Enabled: true, Sequence: 1,
		Values: []StoryValue{{Schema: 0x80802021, Bool: true, Integers: []int32{issued.Arguments[0].Filter.Field2}}}})
	trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, body, 0))
	if activity.game.Snapshot().State["huskDelivered"] != true {
		t.Fatal("actual acknowledged deposit did not retain earned Husk")
	}
	for _, observe := range beforeBridge {
		observe()
	}
	trigger := func(index int, serial uint32) {
		t.Helper()
		var payload SchemaBitWriter
		character := core.Join.Identity.CharacterKey
		if err := (SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: character}}).write(&payload); err != nil {
			t.Fatal(err)
		}
		if err := (SensorIncidentPlayer{CharacterKey: character}).write(&payload); err != nil {
			t.Fatal(err)
		}
		if err := (SensorReference{lastRitesMission, 29, int16(index)}).write(&payload); err != nil {
			t.Fatal(err)
		}
		payload.WriteUint(0, 32)
		body, err := (StoryIncident{Events: []uint16{2665}, Payload: payload.Bytes()}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAIncident, body, 0))
	}
	trigger(44, 101)
	trigger(45, 102)
}

func TestLastRitesActualInputPublishesCarryScanAndOnlyFreshExtraction(t *testing.T) {
	t.Parallel()
	trial := newLastRitesInputTrial(t)
	core, activity := trial.core, trial.activity
	monitor := StorySensorKey{lastRitesMission, 28, 46}
	// Positive occupancy at the starting Husk region is not future extraction.
	trial.advance(lastRitesMonitorRequest(t, trial.primary, 1, 0, 1))
	if activity.game.Snapshot().State["completed"] == true {
		t.Fatal("pre-scan native occupancy granted completion")
	}
	earnLastRitesFuneralInput(t, trial)
	scanner := StorySensorKey{lastRitesMission, 63, 35}
	scan := core.MissionAuthority[scanner].(GhostLinkState)
	coffin := core.MissionAuthority[StorySensorKey{lastRitesMission, 4, 34}].(ObjectInitialState)
	assertLastRitesCoffinEligibility(t, coffin, true)
	body, err := core.destinationSensorSnapshot(32, false)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, record := range stream.Records {
		if record.Key == (StorySensorKey{lastRitesMission, 4, 34}) {
			assertLastRitesCoffinWire(t, record.initialSensorRecord, true)
			found = true
		}
	}
	if !found {
		t.Fatal("committed whole snapshot omitted coffin eligibility")
	}
	if !scan.Enabled || activity.game.Snapshot().State["phase"] != "funeral" {
		t.Fatal("ordinary owned trigger inputs omitted the source coffin scan", scan)
	}
	trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, saberShoreSenseBody(scanner, 1, scan.RestartRevision-1, 1.05), 0))
	if activity.game.Snapshot().State["coffinScanned"] == true {
		t.Fatal("old scanner acknowledgement acquired coffin credit")
	}
	trial.advance(NewSelectedAccountRequest(trial.primary.serviceToken, SAKind06, saberShoreSenseBody(scanner, 2, scan.RestartRevision, 1.05), 0))
	state := activity.game.Snapshot().State
	if state["phase"] != "survive" || state["coffinScanned"] != true {
		t.Fatal("actual encoded coffin scan omitted survival")
	}
	// Deterministic timer stimulus uses the normal deadline event and writer.
	// It is not a native extraction report or an elapsed-time acceptance claim.
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "fixture-deadline", Type: "last-rites.survival.elapsed",
		Data: map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
			"revision": state["survivalRevision"], "atUnixMilli": state["survivalDeadline"]}}); err != nil {
		t.Fatal(err)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	extraction := core.MissionAuthority[monitor].(PlayerMonitorState)
	if extraction.Unknown08 <= 0 || activity.game.Snapshot().State["phase"] != "extract" ||
		core.MissionAuthority[StorySensorKey{lastRitesFuneral, 24, 55}].(HolderSensorState).Targets == nil {
		t.Fatal("successful whole writer omitted source extraction demand", extraction)
	}
	trial.advance(lastRitesMonitorRequest(t, trial.primary, 2, extraction.Unknown08-1, 1))
	trial.advance(lastRitesMonitorRequest(t, trial.primary, 3, extraction.Unknown08, 0))
	if activity.game.Snapshot().State["completed"] == true {
		t.Fatal("old or empty-volume report manufactured native extraction")
	}
	failed := lastRitesMonitorRequest(t, trial.primary, 4, extraction.Unknown08, 1)
	failedDelivery := lastRitesInput(func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error {
		return io.ErrClosedPipe
	})
	writes := trial.primary.conn.(*storyPartialWriteConn).writes
	if err := failedDelivery(t.Context(), activity, trial.primary, failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("ordinary delivery failure was swallowed", err)
	}
	if trial.primary.conn.(*storyPartialWriteConn).writes != writes || activity.game.Snapshot().State["completed"] == true {
		t.Fatal("rejected occurrence retried a write or granted extraction")
	}
	trial.advance(failed)
	if activity.game.Snapshot().State["completed"] == true {
		t.Fatal("failed-delivery occurrence acquired eligibility on replay")
	}
	player := core.primaryPlayerSensorKey()
	trial.advance(startupPlayerSensorRequest(t, trial.join, player, 4, 5, true, false))
	rejected := lastRitesMonitorRequest(t, trial.primary, 5, extraction.Unknown08, 1)
	trial.advance(rejected)
	trial.advance(startupPlayerSensorRequest(t, trial.join, player, 4, 6, true, true))
	trial.advance(rejected)
	if activity.game.Snapshot().State["completed"] == true {
		t.Fatal("rejected Ready-only occurrence acquired eligibility on replay")
	}
	extraction = core.MissionAuthority[monitor].(PlayerMonitorState)
	trial.advance(lastRitesMonitorRequest(t, trial.primary, 6, extraction.Unknown08, 1))
	if state := activity.game.Snapshot().State; state["completed"] != true || state["extracted"] != true {
		t.Fatal("actual Input wrapper failed fresh owned extraction", state)
	}
}

func TestLastRitesSourceAdmissionAndEligibilityUseActualJoinedIdentity(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		change func(lastRitesInputTrial)
		owned  bool
	}{
		{"foreign runtime owner", func(trial lastRitesInputTrial) { trial.activity.owner += "foreign" }, false},
		{"foreign runtime instance", func(trial lastRitesInputTrial) { trial.activity.id += "foreign" }, false},
		{"foreign runtime kind", func(trial lastRitesInputTrial) { trial.activity.kind = "foreign" }, false},
		{"foreign retained account", func(trial lastRitesInputTrial) { trial.primary.resourceJoin.Identity.AccountKey++ }, false},
		{"foreign retained character", func(trial lastRitesInputTrial) { trial.primary.resourceJoin.Identity.CharacterKey++ }, false},
		{"foreign selected player", func(trial lastRitesInputTrial) { trial.core.PlayerCharacterKey++ }, false},
		{"foreign primary role", func(trial lastRitesInputTrial) { trial.core.Role = SelectedAccountCurrentWorldStream }, false},
		{"foreign activity selection", func(trial lastRitesInputTrial) { trial.core.Selection.ActivityHash++ }, false},
		{"retired activity", func(trial lastRitesInputTrial) { trial.activity.retired = true }, true},
		{"publication pending", func(trial lastRitesInputTrial) { trial.core.MissionPublishing = true }, true},
		{"old current scene", func(trial lastRitesInputTrial) { trial.primary.towerBubble.current.Index = 0 }, true},
		{"unready primary player", func(trial lastRitesInputTrial) {
			trial.advance(startupPlayerSensorRequest(t, trial.join, trial.core.primaryPlayerSensorKey(), 4, 5, true, false))
		}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newLastRitesInputTrial(t)
			trial.primary.mu.Lock()
			owned, eligible := trial.activity.lastRitesSource(trial.primary, trial.activity.game.Snapshot().State)
			trial.primary.mu.Unlock()
			if !owned || !eligible {
				t.Fatal("actual normal joined fixture was not eligible")
			}
			test.change(trial)
			trial.primary.mu.Lock()
			owned, eligible = trial.activity.lastRitesSource(trial.primary, trial.activity.game.Snapshot().State)
			trial.primary.mu.Unlock()
			if owned != test.owned || eligible {
				t.Fatal("ownership and readiness scope were conflated or widened", owned, eligible)
			}
		})
	}
}
