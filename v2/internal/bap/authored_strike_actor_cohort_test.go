package bap

import (
	"encoding/hex"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

// This isolated four-key fixture uses independently captured Darkblade C06/C12
// layouts. Relocated sensor keys and changed producer serials are explicitly
// encoded test stimuli, not a native Wakening allocation or per-Waker identity.
type actorCohortTrial struct {
	activity   *activityInstance
	primary    *Session
	scene      resolvedStrikeScene
	scenes     map[int32]resolvedStrikeScene
	fixture    darkbladeTerminalFixture
	keys       []StorySensorKey
	terminal   StoryIncident
	definition game.Definition
}

func newActorCohortTrial(t *testing.T, stores ...*db.Store) *actorCohortTrial {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	raw, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	terminal, err := DecodeStoryIncident(raw)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(terminal)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(terminal, report) {
		t.Fatal("independent ordinary native terminal", err)
	}
	selection := installedStrikeActivities[288].Selection
	policy := activityDefinitions[selection]
	scenes, err := sunlessCellSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	scene := scenes[24]
	template := scene.bindings[StorySensorKey{sunlessCrypts, 2, 7}]
	scene.bindings = map[StorySensorKey]resolvedStrikeBinding{}
	cohort := resolvedStrikeActorCohort{ID: "four-source-keys", Catalog: policy.Catalog}
	var keys []StorySensorKey
	for index := range 4 {
		binding := template
		binding.ID = fmt.Sprintf("member-%d", index)
		binding.key = StorySensorKey{sunlessCrypts, 2, 100 + index}
		scene.bindings[binding.key] = binding
		cohort.Actors = append(cohort.Actors, binding)
		keys = append(keys, binding.key)
	}
	scene.actorCohorts = []resolvedStrikeActorCohort{cohort}
	definition := game.Definition{Activity: policy.Kind, Source: game.AuthoredStrikeScript(`(function(ctx) {
		ctx.on("activity.created", function() {
			AuthoredStrikeCommon.initialize(ctx.state);
			AuthoredStrikeCommon.enterScene(ctx.state, "crypts");
			ctx.state.cohorts = 0; ctx.state.individualDeaths = 0; ctx.state.receipts = 0;
		});
		ctx.on("strike.actor", function(event) { AuthoredStrikeCommon.observeActor(ctx.state, event); });
		ctx.on("strike.actor.killed", function() { ctx.state.individualDeaths++; });
		ctx.on("strike.actor.cohort.terminal-receipt", function() { ctx.state.receipts++; });
		ctx.on("strike.actor.cohort.dead", function(event) {
			if (event.trusted && event.id === "four-source-keys" &&
				event.scene === ctx.state.scene && event.epoch === ctx.state.sceneEpoch &&
				event.observationEpoch === ctx.state.observationEpoch &&
				event.terminalSerials.length === 4) {
					ctx.state.cohorts++;
					ctx.state.lastCohortSerials = event.terminalSerials;
				}
		});
		ctx.on("test.observation", function() { AuthoredStrikeCommon.restartObservations(ctx.state); });
		ctx.on("test.scene", function() { AuthoredStrikeCommon.retry(ctx.state); });
		ctx.on("test.interrupt", function() { ctx.state.interrupted = true; });
	})`)}
	var store game.Store
	if len(stores) != 0 {
		store = stores[0]
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "isolated-owned-fixture", definition, store)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: report.Context.Header.Subject.Key}}
	core := &selectedAccountCore{Catalog: policy.Catalog, Selection: selection, Definition: policy.Global,
		Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true, Published: true,
		Join: join, PlayerCharacterKey: join.Identity.CharacterKey, Story: &storyMissionState{Started: true},
		MissionAuthority: map[StorySensorKey]missionSensorState{}}
	for _, key := range keys {
		core.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
	}
	core.MissionAuthority[core.lifetimeSensorKey()] = initialActivityLifetimeState(ActivityLifetimePlaying)
	player := initialPlayerSensorState(join.Identity.CharacterKey)
	core.MissionAuthority[core.primaryPlayerSensorKey()] = missionPlayerState{player}
	request := startupPlayerSensorRequest(t, SelectedAccountRequest{}, core.primaryPlayerSensorKey(), 3, 1, true, true)
	update, err := DecodeStorySense(request.Body)
	if err != nil || len(update.Records) != 1 {
		t.Fatal("encoded current player fixture", err)
	}
	core.Senses = map[StorySensorKey]StorySenseRecord{core.primaryPlayerSensorKey(): update.Records[0]}
	primary := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1, resourceJoin: &join, resourceJoinGeneration: 1}
	a := &activityInstance{id: t.Name(), owner: "isolated-owned-fixture", kind: policy.Kind,
		selection: selection, game: runtime, sockets: [4]*Session{primary}}
	primary.activity = a
	if len(stores) != 0 {
		primary.server = &Server{Store: stores[0]}
	}
	primary.restorationWire().current = &bubbleReference{Ordinal: 3, Index: 24}
	primary.restorationWire().active, primary.restorationWire().purgeReceived = true, true
	return &actorCohortTrial{a, primary, scene, map[int32]resolvedStrikeScene{24: scene}, fixture, keys, terminal, definition}
}

func (trial *actorCohortTrial) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	commitActorInputForTest(t, trial.primary.selectedCore, request)
	if err := trial.activity.authoredStrikeInput(t.Context(), trial.primary, request, trial.scenes); err != nil {
		t.Fatal(err)
	}
}

func (trial *actorCohortTrial) sense(t *testing.T, frame int, sequence uint32, keys ...StorySensorKey) {
	t.Helper()
	body, err := hex.DecodeString(trial.fixture.Frames[frame].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	trial.nativeSense(t, body, StorySensorKey{sunlessCrypts, 2, 7}, sequence, keys...)
}

func (trial *actorCohortTrial) nativeSense(t *testing.T, body []byte, source StorySensorKey, sequence uint32, keys ...StorySensorKey) {
	trial.nativeSenseBody(t, body, source, sequence, nil, keys...)
}

func (trial *actorCohortTrial) nativeSenseBody(t *testing.T, body []byte, source StorySensorKey, sequence uint32, bodyOverride *uint64, keys ...StorySensorKey) {
	t.Helper()
	// Copy only the independently typed native sensed state. Framing, keys
	// and sequences below are labelled encoded cohort test values.
	reader := newBubbleReader(body)
	reader.u(10)
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var state []byte
	var bits int
	for reader.bit() && reader.err == nil {
		key := StorySensorKey{uint32(reader.u(32)), int(reader.u(7)) - 1, int(reader.u(16)) - 32768}
		if !reader.bit() {
			t.Fatal("native fixture has absent state")
		}
		start := reader.Position
		fields, err := scanSelectedSchemaState(reader, schemas[key.Variant], -1, 0, true)
		if err != nil {
			t.Fatal(err)
		}
		end := reader.Position
		reader.u(32)
		if key == source {
			copyReader := newBubbleReader(body)
			copyReader.Position = start
			bits, state = end-start, readOpaqueBits(copyReader, end-start)
			if bodyOverride != nil {
				// The full-health case explicitly encodes BODY15 into the
				// independent native schema; it is not a captured BODY value.
				field := selectedSchemas[schemas[key.Variant]].Fields[8]
				if key.Variant != 2 || !field.Presence || field.Width != 4 || field.Nested != 0 || field.Dynamic || len(fields) <= 8 {
					t.Fatal("native actor BODY schema changed")
				}
				span := fields[8]
				var full SchemaBitWriter
				copySchemaBits(&full, state, 0, span.Start-start)
				full.WriteBit(true)
				full.WriteUint(*bodyOverride, field.Width)
				copySchemaBits(&full, state, span.End-start, bits)
				bits += 1 + field.Width - (span.End - span.Start)
				state = full.Bytes()
			}
		}
	}
	if reader.err != nil || state == nil || !reader.padding() {
		t.Fatal("native getter extent", reader.err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	for _, key := range keys {
		writer.WriteBit(true)
		writer.WriteUint(uint64(key.Key), 32)
		writer.WriteUint(uint64(key.Variant+1), 7)
		writer.WriteUint(uint64(key.Index+32768), 16)
		writer.WriteBit(true)
		writeOpaqueBits(&writer, state, bits)
		writer.WriteUint(uint64(sequence), 32)
	}
	writer.WriteBit(false)
	trial.input(t, SelectedAccountRequest{Kind: SAKind06, Body: writer.Bytes()})
}

func (trial *actorCohortTrial) live(t *testing.T) {
	t.Helper()
	trial.sense(t, 0, 10, trial.keys...)
	trial.sense(t, 3, 11, trial.keys...)
}

func (trial *actorCohortTrial) kill(t *testing.T, serialDelta uint32) {
	t.Helper()
	incident := trial.terminal
	incident.Payload = slices.Clone(incident.Payload)
	serial := uint32(readMSBUintBits(incident.Payload, 0, 32)) + serialDelta
	writeMSBUintBits(incident.Payload, 0, 32, uint64(serial))
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	trial.input(t, SelectedAccountRequest{Kind: SAIncident, Body: raw})
}

func (trial *actorCohortTrial) assert(t *testing.T, cohorts, receipts float64) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	if state["cohorts"] != cohorts || state["receipts"] != receipts || state["individualDeaths"] != float64(0) {
		t.Fatal("cohort proof invented individual deaths or changed receipt count", state)
	}
}

func TestAuthoredActorCohortInterleavedNativeLayouts(t *testing.T) {
	t.Parallel()
	trial := newActorCohortTrial(t)
	trial.live(t)
	for index, key := range trial.keys {
		trial.kill(t, uint32(index))
		trial.sense(t, 6, 12, key)
		if index < 3 {
			trial.assert(t, 0, float64(index+1))
		}
	}
	trial.assert(t, 1, 4)
	for index := range 4 {
		trial.kill(t, uint32(index))
	}
	trial.sense(t, 6, 13, trial.keys...)
	trial.assert(t, 1, 4)
}

func TestAuthoredActorCohortBaselineAndRejectedSerial(t *testing.T) {
	t.Parallel()
	trial := newActorCohortTrial(t)
	trial.sense(t, 0, 10, trial.keys[:3]...)
	trial.sense(t, 3, 11, trial.keys[:3]...)
	trial.kill(t, 0) // Fourth source actor has no current-generation getter.
	trial.assert(t, 0, 1)
	trial.sense(t, 0, 10, trial.keys[3])
	trial.sense(t, 3, 11, trial.keys[3])
	trial.kill(t, 0) // Same admitted rejected occurrence cannot be upgraded.
	trial.assert(t, 0, 1)
	for index, key := range trial.keys {
		trial.kill(t, uint32(index+1))
		trial.sense(t, 6, 12, key)
	}
	trial.assert(t, 1, 5)
	serials, ok := trial.activity.game.Snapshot().State["lastCohortSerials"].([]any)
	if !ok || len(serials) != 4 {
		t.Fatal("cohort event did not retain its four terminal receipts", serials)
	}
	report, err := DecodeCombatIncident(trial.terminal)
	if err != nil {
		t.Fatal("independent terminal receipt context", err)
	}
	for index, serial := range serials {
		if serial != float64(report.Context.Header.Serial+uint32(index+1)) {
			t.Fatal("rejected initial receipt entered the cohort event", serials)
		}
	}
}

func TestAuthoredActorCohortCapturedOneShotOrdering(t *testing.T) {
	t.Parallel()
	fixture := loadActorLifecycleFixture(t)
	var captured actorLifecycleCase
	for _, candidate := range fixture.Cases {
		if candidate.Name == "gate-knight" {
			captured = candidate
		}
	}
	if captured.Name == "" || captured.PriorIntermediate {
		t.Fatal("independent one-shot terminal fixture is missing")
	}
	scenes, err := darkBeyondSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	var source StorySensorKey
	for key, binding := range scenes[24].bindings {
		if binding.ID == captured.Name {
			source = key
		}
	}
	if source.Variant != 2 {
		t.Fatal("independent one-shot fixture has no fixed source key")
	}
	terminal, err := DecodeStoryIncident(actorLifecycleRequest(t, captured.Terminal).Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(terminal)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(terminal, report) {
		t.Fatal("independent one-shot fixture is not an owned ordinary terminal", err)
	}
	for _, test := range []struct {
		name       string
		fullBody   bool
		interleave bool
	}{
		{"captured sparse sequential first kill", false, true},
		{"captured sparse all terminals before retirement", false, false},
		{"encoded full BODY15 sequential first kill", true, true},
		{"encoded full BODY15 all terminals before retirement", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newActorCohortTrial(t)
			trial.terminal = terminal
			// The captured Knight's complete native getter/terminal layout is
			// relocated to four explicitly encoded test source keys. This tests
			// group ordering, not four captured Knights or Waker identities.
			for index, key := range trial.keys {
				binding := trial.scene.bindings[key]
				binding.CombatantHash = *report.Victim.Identity.CombatantNameHash
				binding.MemberNameHash = *report.Victim.Unknown10
				trial.scene.bindings[key] = binding
				trial.scene.actorCohorts[0].Actors[index] = binding
			}
			trial.scenes[24] = trial.scene
			var bodyOverride *uint64
			if test.fullBody {
				bodyOverride = resourcePointer(uint64(15))
			}
			trial.nativeSenseBody(t, actorLifecycleRequest(t, captured.Initial).Body, source, 10, bodyOverride, trial.keys...)
			for _, key := range trial.keys {
				actor, _, valid := authoredStrikeCohortActor(trial.activity.game.Snapshot().State, trial.scene.bindings[key], 1)
				if !valid || actor["retired"] != false || actor["boundWitness"] == true {
					t.Fatal("one-shot baseline lost its current generation or invented intermediate damage", actor)
				}
				if test.fullBody && actor["bodyVitality"] != float64(15) {
					t.Fatal("full-health regression did not admit its encoded BODY15", actor)
				}
				if !test.fullBody && actor["bodyVitality"] != nil {
					t.Fatal("captured sparse baseline invented a BODY value", actor)
				}
			}
			for index, key := range trial.keys {
				trial.nativeSense(t, actorLifecycleRequest(t, captured.Before).Body, source, 11, key)
				trial.kill(t, uint32(index))
				if test.interleave {
					trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 12, key)
				}
				if index < 3 || !test.interleave {
					trial.assert(t, 0, float64(index+1))
				}
			}
			if !test.interleave {
				trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 12, trial.keys...)
			}
			trial.assert(t, 1, 4)
			for index := range 4 {
				trial.kill(t, uint32(index))
			}
			trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 13, trial.keys...)
			trial.assert(t, 1, 4)
		})
	}
}

func TestAuthoredActorCohortForeignProducerCannotConsume(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		change func(*actorCohortTrial)
	}{
		{"foreign account", func(x *actorCohortTrial) { x.primary.selectedCore.Join.Identity.AccountKey++ }},
		{"foreign player", func(x *actorCohortTrial) { x.primary.selectedCore.PlayerCharacterKey++ }},
		{"foreign catalog", func(x *actorCohortTrial) { x.primary.selectedCore.Catalog = "last-array" }},
		{"foreign selection", func(x *actorCohortTrial) { x.primary.selectedCore.Selection = lastArraySelection }},
		{"foreign socket", func(x *actorCohortTrial) { x.activity.sockets[0] = &Session{} }},
		{"unowned core", func(x *actorCohortTrial) { x.primary.selectedCoreOwned = false }},
		{"foreign instance", func(x *actorCohortTrial) { x.activity.owner = "foreign-owner" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newActorCohortTrial(t)
			trial.live(t)
			original := *trial.primary.selectedCore
			test.change(trial)
			trial.kill(t, 0)
			trial.assert(t, 0, 0)
			*trial.primary.selectedCore = original
			trial.primary.selectedCoreOwned = true
			trial.activity.sockets[0] = trial.primary
			trial.activity.owner = "isolated-owned-fixture"
			trial.kill(t, 0)
			trial.assert(t, 0, 1)
			if got := len(trial.activity.actorCohorts["four-source-keys"].serials); got != 1 {
				t.Fatal("foreign producer poisoned owned serial", got)
			}
		})
	}
}

func TestAuthoredActorCohortRetainsEarnedKillsAcrossPublicationPause(t *testing.T) {
	t.Parallel()
	trial := newActorCohortTrial(t)
	trial.live(t)
	trial.kill(t, 0)
	trial.primary.selectedCore.MissionPublishing = true
	// Accepted same-generation feedback may arrive during a retained snapshot
	// demand. It must not erase the earlier terminal's durable eligibility.
	trial.sense(t, 6, 12, trial.keys[0])
	trial.primary.selectedCore.MissionPublishing = false
	for index := 1; index < len(trial.keys); index++ {
		trial.kill(t, uint32(index))
		trial.sense(t, 6, 12, trial.keys[index])
	}
	trial.assert(t, 1, 4)
}

func TestAuthoredActorCohortReadinessRejectionIsStable(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		change func(*actorCohortTrial)
	}{
		{"before Started", func(x *actorCohortTrial) { x.primary.selectedCore.Story = &storyMissionState{} }},
		{"not active", func(x *actorCohortTrial) { x.primary.restorationWire().active = false }},
		{"publishing", func(x *actorCohortTrial) { x.primary.selectedCore.MissionPublishing = true }},
		{"disabled member", func(x *actorCohortTrial) { x.primary.selectedCore.MissionAuthority[x.keys[3]] = ActorSensorState{} }},
		{"mixed generation", func(x *actorCohortTrial) {
			x.primary.selectedCore.MissionAuthority[x.keys[3]] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(2))}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newActorCohortTrial(t)
			trial.live(t)
			test.change(trial)
			trial.kill(t, 0)
			trial.assert(t, 0, 1)
			trial.primary.selectedCore.Story = &storyMissionState{Started: true}
			trial.primary.selectedCore.MissionPublishing = false
			trial.primary.restorationWire().active = true
			trial.primary.selectedCore.MissionAuthority[trial.keys[3]] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
			trial.kill(t, 0)
			trial.assert(t, 0, 1)
			if got := len(trial.activity.actorCohorts["four-source-keys"].serials); got != 0 {
				t.Fatal("rejected occurrence acquired later eligibility", got)
			}
		})
	}
}

func TestAuthoredActorCohortPartialProofInvalidation(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		change func(*testing.T, *actorCohortTrial)
	}{
		{"core replacement", func(_ *testing.T, x *actorCohortTrial) {
			copy := *x.primary.selectedCore
			x.primary.selectedCore = &copy
		}},
		{"join replacement", func(_ *testing.T, x *actorCohortTrial) { x.primary.resourceJoinGeneration++ }},
		{"observation restart", func(t *testing.T, x *actorCohortTrial) {
			if err := x.activity.game.Dispatch(t.Context(), game.Event{ID: "reset", Type: "test.observation"}); err != nil {
				t.Fatal(err)
			}
		}},
		{"scene reentry", func(t *testing.T, x *actorCohortTrial) {
			if err := x.activity.game.Dispatch(t.Context(), game.Event{ID: "reset", Type: "test.scene"}); err != nil {
				t.Fatal(err)
			}
		}},
		{"interruption", func(t *testing.T, x *actorCohortTrial) {
			if err := x.activity.game.Dispatch(t.Context(), game.Event{ID: "reset", Type: "test.interrupt"}); err != nil {
				t.Fatal(err)
			}
		}},
		{"generation replacement", func(_ *testing.T, x *actorCohortTrial) {
			for _, key := range x.keys {
				x.primary.selectedCore.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(2))}
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newActorCohortTrial(t)
			trial.live(t)
			trial.kill(t, 0)
			trial.sense(t, 6, 12, trial.keys[0])
			test.change(t, trial)
			for index := 1; index < 4; index++ {
				trial.kill(t, uint32(index))
				trial.sense(t, 6, 12, trial.keys[index])
			}
			trial.assert(t, 0, 4)
			if trial.activity.actorCohorts["four-source-keys"].emitted {
				t.Fatal("replacement retained partial proof")
			}
		})
	}
}

func TestAuthoredActorCohortDefaultAmbiguityStillRefuses(t *testing.T) {
	t.Parallel()
	trial := newActorCohortTrial(t)
	trial.live(t)
	scene := trial.scene
	scene.actorCohorts = nil
	trial.scenes[24] = scene
	trial.kill(t, 0)
	trial.assert(t, 0, 0)
	if len(trial.activity.actorCohorts["four-source-keys"].serials) != 0 {
		t.Fatal("default ambiguous actor gained cohort credit")
	}
}

func TestAuthoredActorCohortZeroBeforeTerminalIsNotReusable(t *testing.T) {
	t.Parallel()
	trial := newActorCohortTrial(t)
	trial.live(t)
	trial.sense(t, 6, 12, trial.keys[0])
	for index := range 4 {
		trial.kill(t, uint32(index))
	}
	trial.sense(t, 6, 12, trial.keys[1:]...)
	trial.assert(t, 0, 4)
}

func TestAuthoredActorCohortRequiresEveryExplicitRetiredZero(t *testing.T) {
	t.Parallel()
	trial := newActorCohortTrial(t)
	trial.live(t)
	for index := range 4 {
		trial.kill(t, uint32(index))
	}
	trial.sense(t, 6, 12, trial.keys[:3]...)
	trial.assert(t, 0, 4)
	// Unchanged live BODY feedback or a duplicate sequence cannot stand in
	// for the fourth source's fresh explicit retired zero.
	trial.sense(t, 3, 12, trial.keys[3])
	trial.assert(t, 0, 4)
	trial.sense(t, 6, 13, trial.keys[3])
	trial.assert(t, 1, 4)
}

func TestAuthoredActorCohortRejectedReceiptSurvivesReload(t *testing.T) {
	t.Parallel()
	store, err := dbfixture.Open(t.Context(), filepath.Join(t.TempDir(), "cohort.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	trial := newActorCohortTrial(t, store)
	trial.kill(t, 0)
	trial.assert(t, 0, 1)
	report, err := DecodeCombatIncident(trial.terminal)
	if err != nil {
		t.Fatal(err)
	}
	id := fmt.Sprintf("strike/cohort-terminal/%016x/%016x/%08x/%08x/%08x",
		trial.primary.selectedCore.Join.Identity.AccountKey, trial.primary.selectedCore.Join.Identity.CharacterKey,
		*report.Victim.Identity.CombatantNameHash, *report.Victim.Unknown10, report.Context.Header.Serial)
	snapshot := trial.activity.game.Snapshot()
	if seen, err := store.GameEventSeen(t.Context(), snapshot.ID, id, snapshot.Revision); err != nil || !seen {
		t.Fatal("source-qualified rejection was not durably recorded", seen, err)
	}
	reloaded, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, trial.definition, store)
	if err != nil {
		t.Fatal(err)
	}
	trial.activity.game, trial.activity.actorCohorts = reloaded, nil
	trial.live(t)
	trial.kill(t, 0)
	trial.assert(t, 0, 1)
	if got := len(trial.activity.actorCohorts["four-source-keys"].serials); got != 0 {
		t.Fatal("reload upgraded rejected serial", got)
	}
}

func TestAuthoredActorCohortResolverRejectsUnboundedDeclarations(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		change func(*authoredStrikeSpec, map[int32]resolvedStrikeScene)
	}{
		{"single actor", func(s *authoredStrikeSpec, _ map[int32]resolvedStrikeScene) {
			s.ActorCohorts[0].Actors = s.ActorCohorts[0].Actors[:1]
		}},
		{"missing source", func(s *authoredStrikeSpec, _ map[int32]resolvedStrikeScene) { s.ActorCohorts[0].Scene = "absent" }},
		{"repeated key", func(s *authoredStrikeSpec, _ map[int32]resolvedStrikeScene) {
			s.ActorCohorts[0].Actors[1] = s.ActorCohorts[0].Actors[0]
		}},
		{"undeclared fifth match", func(_ *authoredStrikeSpec, scenes map[int32]resolvedStrikeScene) {
			scene := scenes[24]
			actor := scene.actorCohorts[0].Actors[0]
			actor.ID = "outside"
			actor.key.Index++
			actor.key.Index += 10
			scene.bindings[actor.key] = actor
			scenes[24] = scene
		}},
		{"foreign source role", func(_ *authoredStrikeSpec, scenes map[int32]resolvedStrikeScene) {
			scene := scenes[24]
			key := scene.actorCohorts[0].Actors[0].key
			actor := scene.bindings[key]
			actor.Role = 2
			scene.bindings[key] = actor
			scenes[24] = scene
		}},
		{"different tuple", func(_ *authoredStrikeSpec, scenes map[int32]resolvedStrikeScene) {
			scene := scenes[24]
			key := scene.actorCohorts[0].Actors[0].key
			actor := scene.bindings[key]
			actor.MemberNameHash++
			scene.bindings[key] = actor
			scenes[24] = scene
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newActorCohortTrial(t)
			spec := authoredStrikeSpec{Catalog: "sunless-cell", ActorCohorts: []authoredStrikeActorCohort{
				{ID: "bounded", Scene: "crypts", Actors: []string{"member-0", "member-1", "member-2", "member-3"}}}}
			test.change(&spec, trial.scenes)
			if err := resolveAuthoredStrikeActorCohorts(spec, trial.scenes); err == nil {
				t.Fatal("unbounded or ambiguous declaration accepted")
			}
		})
	}
	trial := newActorCohortTrial(t)
	spec := authoredStrikeSpec{Catalog: "sunless-cell", ActorCohorts: []authoredStrikeActorCohort{
		{ID: "bounded", Scene: "crypts", Actors: []string{"member-0", "member-1", "member-2", "member-3"}}}}
	if err := resolveAuthoredStrikeActorCohorts(spec, trial.scenes); err != nil {
		t.Fatal("finite private declaration rejected", err)
	}
}
