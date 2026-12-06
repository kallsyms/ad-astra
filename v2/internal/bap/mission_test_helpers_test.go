package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func gateLordOptionalTriggerRequest(t *testing.T, primary *Session, key StorySensorKey, serial uint32) SelectedAccountRequest {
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
	trigger.Header.Serial, trigger.Header.Subject.Key, trigger.Player.CharacterKey = serial, owner, owner
	trigger.Sensor = SensorReference{key.Key, int8(key.Variant), int16(key.Index)}
	var writer SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := write(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
}

func restorationArchonAdapterTrialAtInitialWave(t *testing.T, supportsCleared bool) (*activityInstance, *Session, map[string]StorySensorKey) {
	t.Helper()
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.RestorationDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		serial++
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.ready", nil)
	ghost := func() {
		for _, data := range []map[string]any{{"incident": 2934}, {"incident": 2805}, {"sensor": true}} {
			send("interaction.evidence", data)
		}
	}
	ghost()
	send("restoration.scan.elapsed", map[string]any{"stage": "return", "atUnixMilli": 28000})
	send("restoration.scan.elapsed", map[string]any{"stage": "network", "atUnixMilli": 30000})
	ghost()
	send("sensor.signal", map[string]any{"sensor": "dock_entry"})
	groups := []string{"dock_5", "dock_6"}
	if supportsCleared {
		groups = append(groups, "archon_4", "archon_6", "archon_8")
	}
	for _, name := range groups {
		send("encounter.state", map[string]any{"group": name, "state": 4, "sequence": 1, "initialConstructor": true})
		send("encounter.state", map[string]any{"group": name, "state": 2, "sequence": 2, "initialConstructor": true})
	}
	bindings, err := restorationBindings()
	if err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene("restoration", 104)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{
		Catalog: "restoration", Selection: restorationActivity, Role: SelectedAccountPrimaryStream,
		Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Kind: "restoration", Started: true}, Admission: &layout,
		Definition: activityDefinitions[restorationActivity].Global, MissionAuthority: map[StorySensorKey]missionSensorState{},
	}
	if err := core.initializeStoryScene(scene); err != nil {
		t.Fatal("actual Restoration Dock InitializeScene", err)
	}
	if _, err := core.destinationSensorSnapshot(104, true); err != nil {
		t.Fatal("actual cold Dock snapshot", err)
	}
	for _, effect := range []string{"restoration_archon", "restoration_archon_wave"} {
		commands, err := storyEffectCommands("encounter.activate/" + effect)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Family != 1 && command.Family != 2 {
				continue
			}
			key, err := command.sensorKey("restoration")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
				t.Fatal(err)
			}
		}
	}
	ready := startupPlayerSensorRequest(t, SelectedAccountRequest{}, core.primaryPlayerSensorKey(), 13, 1, true, true)
	player, err := DecodeStorySense(ready.Body)
	if err != nil {
		t.Fatal(err)
	}
	core.Senses = map[StorySensorKey]StorySenseRecord{core.primaryPlayerSensorKey(): player.Records[0]}
	session := &Session{id: t.Name() + "/primary", selectedCoreOwned: true, selectedCore: core, restorationSocket: 1, resourceJoinGeneration: 1}
	session.restorationWire().current = &bubbleReference{Index: 104, Ordinal: 13}
	session.restorationWire().active = true
	activity := &activityInstance{id: t.Name(), owner: "owner", kind: "restoration", game: runtime, sockets: [4]*Session{session}}
	session.activity = activity
	return activity, session, bindings
}

func restorationCommitArchonRecords(core *selectedAccountCore, update StorySenseUpdate) {
	core.freshActorSenseGenerations, core.freshSquadSenseGenerations = nil, nil
	for index, record := range update.Records {
		if core.MissionAuthority[record.Sensor] == nil || !core.admitSenseSequence(record) {
			continue
		}
		core.Senses[record.Sensor] = record
		core.noteCommittedActorSense(record, index)
		core.noteCommittedSquadSense(record, index)
	}
}

func restorationDispatchArchon(t *testing.T, activity *activityInstance, session *Session, bindings map[string]StorySensorKey, update StorySenseUpdate) []game.Event {
	t.Helper()
	restorationCommitArchonRecords(session.selectedCore, update)
	events, err := activity.restorationArchonSenseEvents(t.Context(), session, update, bindings)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if err := activity.game.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	return events
}

type dustMusicTrial struct {
	*retailPresentationTrial
	serial int
}

func newDustMusicTrialForOwner(t *testing.T, characterKey uint64) *dustMusicTrial {
	t.Helper()
	trial := &dustMusicTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "dust-palace", Selection: installedStrikeActivities[301].Selection, Scenes: map[int]int32{1: 48},
		OwnerCharacterKey: characterKey,
	})}
	trial.activity.selection = installedStrikeActivities[301].Selection
	trial.activity.startedAt = time.Now()
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	snapshot.ActivityHash = trial.activity.selection.ActivityHash
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = snapshot.ActivityHash
	launch, err := game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.DefinitionHash = launch.Snapshot().DefinitionHash
	snapshot.Revision++
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.main.server.Store.CommitGameState(t.Context(), trial.activity.id, prior, encoded, []byte(`{"type":"test.normal-director-launch"}`)); err != nil {
		t.Fatal(err)
	}
	trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	primary := trial.sessions[1]
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	trial.main.cryptoReady = true
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-trial.main.outbound:
				err := trial.main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	return trial
}

func (trial *dustMusicTrial) send(t *testing.T, kind string, data map[string]any) {
	t.Helper()
	trial.serial++
	if data == nil {
		data = map[string]any{}
	}
	state := trial.activity.game.Snapshot().State
	for _, key := range []string{"scene", "epoch", "observationEpoch"} {
		if _, exists := data[key]; exists {
			continue
		}
		stateKey := key
		if key == "epoch" {
			stateKey = "sceneEpoch"
		}
		data[key] = state[stateKey]
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("music/%d", trial.serial), Type: kind, Data: data})
}

func (trial *dustMusicTrial) scene(t *testing.T, index int32, name string) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	ready := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0), core.primaryPlayerSensorKey(), index>>3, uint32(10001+trial.serial), true, true)
	if _, err := session.destinationCoreSensorFeedback(ready); err != nil {
		t.Fatal("admitted native-shaped Started", err)
	}
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, session, ready)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("real Started scene admission", err)
	}
	if trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("native-shaped admission did not commit expected scene", name, trial.activity.game.Snapshot().State)
	}
}

func (trial *dustMusicTrial) clear(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		trial.send(t, "strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func (trial *dustMusicTrial) console(t *testing.T, number int) {
	t.Helper()
	trial.send(t, "strike.interaction", map[string]any{"name": fmt.Sprintf("console-%d", number)})
}

func (trial *dustMusicTrial) toCortex(t *testing.T) {
	t.Helper()
	trial.console(t, 1)
	trial.clear(t, "sq_gate01_cabal01a", "sq_gate01_cabal01b", "sq_gate01_cabal02", "sq_gate01_cabal03a", "sq_gate01_cabal03b", "sq_gate01_miniboss")
	trial.clear(t, "sq_atriumlower_cabal01a", "sq_atriumlower_cabal01b", "sq_atriumlower_cabal02a", "sq_atriumlower_cabal02b", "sq_atriumupper_cabal01", "sq_atriumupper_cabal02")
	trial.console(t, 2)
	trial.clear(t, "sq_gate02_cabal01", "sq_gate02_cabal02a", "sq_gate02_cabal02b", "sq_gate02_cabal03", "sq_gate02_cabal04", "sq_gate02_miniboss")
	trial.scene(t, 136, "overwatch")
	trial.clear(t, "sq_foyer_psion01", "sq_foyer_psion02", "sq_foyer_cabal03", "sq_foyer_cabal04", "sq_foyer_cabal05")
	trial.console(t, 3)
	trial.clear(t, "sq_gate03_cabal01", "sq_gate03_cabal02", "sq_gate03_psion03", "sq_gate03_psion04", "sq_gate03_miniboss")
	trial.scene(t, 40, "cortex")
}

func (trial *dustMusicTrial) cortexClear(t *testing.T) {
	t.Helper()
	trial.clear(t, "sq_courtyard_cabal01a", "sq_courtyard_cabal01b", "sq_courtyard_cabal02")
}

func dustSecondTryInput(t *testing.T, trial *dustMusicTrial, request SelectedAccountRequest) error {
	t.Helper()
	session := trial.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			return fmt.Errorf("native-schema feedback admission: %w", err)
		}
	}
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, session, request)
	trial.activity.mu.Unlock()
	return err
}

func dustSecondInput(t *testing.T, trial *dustMusicTrial, request SelectedAccountRequest) {
	t.Helper()
	if err := dustSecondTryInput(t, trial, request); err != nil {
		t.Fatal("registered Dust input", err)
	}
}

func dustSecondFlayerTrial(t *testing.T) *dustMusicTrial {
	t.Helper()
	trial := newDustMusicTrialForOwner(t, 0x2000000011f35ec8)
	trial.send(t, "activity.ready", nil)
	trial.scene(t, 0, "palace")
	trial.toCortex(t)
	trial.cortexClear(t)
	trial.console(t, 4)
	return trial
}

func dustSecondActorRequest(t *testing.T, trial *dustMusicTrial, number int, body uint64, retired bool) SelectedAccountRequest {
	t.Helper()
	actor := dustPalaceFlayers[number]
	key, err := (storySensorCommand{Registry: dustPalaceCortex, Family: 2, Name: actor.Actor}).sensorKey("dust-palace")
	if err != nil {
		t.Fatal(err)
	}
	session := trial.sessions[1]
	state := session.selectedCore.MissionAuthority[key].(ActorSensorState)
	trial.serial++
	data := aKellRisingActorSense(t, key, *state.Generation, uint32(trial.serial+30000), body, retired)
	writeMSBUintBits(data, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, data, 0)
}

func dustSecondActor(t *testing.T, trial *dustMusicTrial, number int, body uint64, retired bool) {
	t.Helper()
	dustSecondInput(t, trial, dustSecondActorRequest(t, trial, number, body, retired))
}

func dustSecondTerminal(t *testing.T, trial *dustMusicTrial, number int) SelectedAccountRequest {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	raw, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	actor := dustPalaceFlayers[number]
	trial.serial++
	request := gateLordAVNativeTerminal(t, raw, gateLordFixedActor{Member: actor.Member, Combatant: actor.Combatant, Map: 5}, uint32(trial.serial+40000))
	request.ServiceToken = trial.sessions[1].serviceToken
	dustSecondInput(t, trial, request)
	return request
}

func shadowMusicSend(t *testing.T, trial *retailPresentationTrial, kind string, data map[string]any) {
	t.Helper()
	if data == nil {
		data = map[string]any{}
	}
	state := trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, exists := data[key]; !exists {
			data[key] = state[field]
		}
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("music/%d", trial.activity.game.Snapshot().Revision), Type: kind, Data: data})
}

func shadowSecondInput(t *testing.T, trial *retailPresentationTrial, request SelectedAccountRequest) error {
	t.Helper()
	session := trial.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			return err
		}
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	return trial.activity.input(trial.ctx, session, request)
}

func shadowSecondPlayer(t *testing.T, trial *retailPresentationTrial) {
	t.Helper()
	session := trial.sessions[1]
	key := session.selectedCore.primaryPlayerSensorKey()
	request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, key,
		session.restorationWire().current.Index/8, session.selectedCore.Senses[key].Sequence+1, true, true)
	writeMSBUintBits(request.Body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
	if err := shadowSecondInput(t, trial, request); err != nil {
		t.Fatal("current-player ingress", err)
	}
}

func shadowSecondRequest(t *testing.T, trial *retailPresentationTrial, key StorySensorKey, fields bapwire.SchemaFields) SelectedAccountRequest {
	t.Helper()
	session := trial.sessions[1]
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(session.restorationWire().sensorEpoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[key.Variant]), Fields: fields}).WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(max(uint32(100), session.selectedCore.Senses[key].Sequence+1)), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
}

func shadowSecondActor(t *testing.T, trial *retailPresentationTrial, actor shadowFixedActor, body uint64, retired bool) {
	t.Helper()
	key := StorySensorKey{actor.Registry, 2, actor.ActorIndex}
	session := trial.sessions[1]
	state, ok := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(ActorSensorState)
	if !ok || state.Generation == nil || !state.Enabled {
		t.Fatal("required actor lacks published allocation", key, state)
	}
	fields := bapwire.SchemaFields{0: {Scalar: uint64(*state.Generation)}, 8: {Scalar: body}, 9: {Scalar: 15}, 10: {Scalar: 0}}
	if retired {
		fields[10] = bapwire.SchemaValue{Scalar: 1}
	}
	if err := shadowSecondInput(t, trial, shadowSecondRequest(t, trial, key, fields)); err != nil {
		t.Fatal("published actor feedback", err)
	}
}

func shadowSecondWalkerTrial(t *testing.T) *retailPresentationTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "shadow-thief", Selection: installedStrikeActivities[305].Selection, Scenes: map[int]int32{1: 56},
		OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffState: map[string]any{"scene": "warrens", "phase": "board", "sceneEpoch": 2,
			"boardingEarned": true, "eyeComplete": true},
		CutoffEvidence: []string{"Declared earned boarding and Eye cutoff"},
	})
	shadowSecondPlayer(t, trial)
	if trial.activity.game.Snapshot().State["phase"] != "walker" {
		t.Fatal("actual player ingress did not admit earned Walker", trial.activity.game.Snapshot().State)
	}
	return trial
}

func shadowSecondResume(t *testing.T, trial *retailPresentationTrial, id string) {
	t.Helper()
	trial.activity.mu.Lock()
	err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, id)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("actual observer resume", err)
	}
	shadowSecondPlayer(t, trial)
}

func shadowSecondClear(t *testing.T, trial *retailPresentationTrial, name string) {
	t.Helper()
	registry := shadowKetch
	if trial.sessions[1].restorationWire().current.Index == 64 {
		registry = shadowWarrens
	}
	key, err := (storySensorCommand{Registry: registry, Name: name, Family: 1}).sensorKey("shadow-thief")
	if err != nil {
		t.Fatal(err)
	}
	session := trial.sessions[1]
	demand := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(SquadSensorState)
	for _, consumed := range []bool{false, true} {
		entries := map[int]bapwire.SchemaFields{}
		for index, count := range *demand.DesiredMemberCounts {
			if !consumed {
				count = 0
			}
			entries[index] = bapwire.SchemaFields{0: {Scalar: uint64(uint32(int32(count)) ^ 0x80000000)}}
		}
		fields := bapwire.SchemaFields{0: {Scalar: uint64(*demand.Generation)},
			10: {Fields: bapwire.SchemaFields{0: {Scalar: uint64(len(entries))},
				1: {Array: &bapwire.SchemaArray{Count: len(entries), Entries: entries}}}}}
		if err := shadowSecondInput(t, trial, shadowSecondRequest(t, trial, key, fields)); err != nil {
			t.Fatal("published Eye cohort feedback", name, err)
		}
	}
}

func shadowSecondRequiredActorTrial(t *testing.T, actor shadowFixedActor) *retailPresentationTrial {
	t.Helper()
	if actor.ID == "warrens-taniks" || actor.ID == "eye-taniks" {
		index, scene, phase := int32(64), "launch-tubes", "approach"
		if actor.ID == "eye-taniks" {
			index, scene, phase = 56, "warrens", "board"
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "shadow-thief",
			Selection: installedStrikeActivities[305].Selection, Scenes: map[int]int32{1: index},
			CutoffState:    map[string]any{"scene": scene, "phase": phase, "sceneEpoch": 2, "boardingEarned": actor.ID == "eye-taniks"},
			CutoffEvidence: []string{"Declared prior route cutoff"}})
		shadowSecondPlayer(t, trial)
		if actor.ID == "warrens-taniks" {
			for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right"} {
				shadowSecondClear(t, trial, name)
			}
		}
		return trial
	}
	trial := shadowSecondWalkerTrial(t)
	if actor.ID == "walker" {
		return trial
	}
	fixture := loadShadowWalkerTerminalFixture(t)
	for index := range fixture.Frames {
		request := shadowWalkerFixtureRequest(t, fixture, index)
		request.ServiceToken = trial.sessions[1].serviceToken
		if err := shadowSecondInput(t, trial, request); err != nil {
			t.Fatal("earned Walker native continuation", err)
		}
	}
	if actor.ID == "final-taniks" {
		shadowSecondActor(t, trial, shadowFixedActors[3], 14, false)
		shadowSecondActor(t, trial, shadowFixedActors[3], 6, false)
		session := trial.sessions[1]
		body := triggerIncidentBody(t, session.selectedCore.Join.Identity.CharacterKey, StorySensorKey{shadowKetch, 29, 187})
		body = authoredTriggerNewSerial(t, body, 7500)
		if err := shadowSecondInput(t, trial, NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0)); err != nil {
			t.Fatal("earned final-room ingress", err)
		}
	}
	return trial
}

var sunlessMusicKey = StorySensorKey{0x822c64ec, 11, 16}

func sunlessAudioEnterCrypts(trial *earnedCheckpointTrial) {
	trial.t.Helper()
	trial.send("strike.scene.ready", map[string]any{"id": "founts"})
	trial.clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
	trial.send("strike.scene.ready", map[string]any{"id": "asylum"})
	for _, name := range []string{"rune_left", "rune_right"} {
		trial.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3,
			"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	}
	trial.clear("sq_terrace_left", "sq_terrace_right")
	trial.clear("sq_suppress_left", "sq_suppress_right")
	trial.clear("sq_stormers_weak", "sq_stormers_strong")
	trial.clear("sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
	trial.send("strike.scene.ready", map[string]any{"id": "crypts"})
	if trial.runtime.Snapshot().State["phase"] != "cell_intro" {
		trial.t.Fatal("source route did not earn Crypts admission")
	}
}

func willAudioDoorTrial(t *testing.T) (*earnedCheckpointTrial, *db.Store) {
	t.Helper()
	store, err := dbfixture.Open(t.Context(), filepath.Join(t.TempDir(), "will-audio.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	spec := willOfCrotaSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", spec.Definition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial := &earnedCheckpointTrial{t: t, runtime: runtime, activity: willOfCrotaDefinition(), spec: spec, scenes: scenes}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "terrestrial"})
	for _, names := range [][]string{
		{"sq_fallen_initial01", "sq_fallen_initial02", "sq_fallen_initial03", "sq_fallen_shanks"},
		{"sq_hive_trash00", "sq_hive_trash01", "sq_hive_trash04", "sq_hive_trash05"},
		{"sq_fallen_captain02", "sq_fallen_stealth", "sq_hive_trash06"},
		{"sq_phase02_initial01", "sq_phase02_initial02", "sq_fallen_sniper01", "sq_fallen_sniper02"},
		{"sq_phase02_reinforce01", "sq_phase02_reinforce01_1", "sq_phase02_reinforce02", "sq_phase02_reinforce02_1"},
		{"sq_objective_endsquad"},
	} {
		trial.clear(names...)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "jovian"})
	if trial.runtime.Snapshot().State["phase"] != "jovian_door" {
		t.Fatal("earned defense route did not reach the Jovian Ghost door")
	}
	return trial, store
}

func willSecondPassCutoff(t *testing.T) map[string]any {
	t.Helper()
	trial, _ := willAudioDoorTrial(t)
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	return trial.runtime.Snapshot().State
}

func willSecondPassActorCase() threeMissionRecoveryCase {
	return threeMissionRecoveryCase{
		kind: "will-of-crota", scene: "jovian", id: "omnigul_final", selection: installedStrikeActivities[300].Selection,
		current: 80, publicCurrent: 0, registry: willJovian,
		actor: "sq_finalboss__boss", parent: "sq_finalboss", support: "sq_acolytes1",
		member: 0x5cfe4c22, combatant: willOmnigulCombatant,
	}
}

func newWillSecondPassServing(t *testing.T) (*threeMissionActorRecoveryTrial, threeMissionRecoveryCase) {
	t.Helper()
	item := willSecondPassActorCase()
	trial := newThreeMissionActorRecoveryTrial(t, item, willSecondPassCutoff(t))
	trial.send(t, "strike.trigger", map[string]any{"name": "final_chamber"})
	return trial, item
}
