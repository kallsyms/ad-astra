package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// The owner focus supplies its definition explicitly; the independent central
// registration test separately proves the final production197 registry row.
// This fixture exercises actual C03/heartbeat/Current/load/Ready/Started outer
// handlers, not a historical197 native admission capture.
func TestGardensSpireActualOuterAdmissionWaitsForCurrentLoadAndStarted(t *testing.T) {
	previous, existed := activityDefinitions[marsGardensSpireActivity]
	activityDefinitions[marsGardensSpireActivity] = gardensSpireDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[marsGardensSpireActivity] = previous
		} else {
			delete(activityDefinitions, marsGardensSpireActivity)
		}
	})
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(marsGardensSpireActivity); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, marsGardensSpireActivity); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "gardens-spire-primary", 1971)
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		runTriggerAdmissionRequest(t, primary, request)
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal("normal publication boundary", err)
		}
	}
	advance(NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	if core.Catalog != "gardens-spire" || core.Startup == nil || core.Startup.Playable.Index != 144 || core.Startup.CinematicKey != nil {
		t.Fatal("ordinary197 C03 did not construct its reconstructed Barrens entry", core.Catalog, core.Startup)
	}
	assertUnearned := func() {
		t.Helper()
		state := activity.game.Snapshot().State
		if state["rubiconReached"] == true || state["towerScanned"] == true || state["prebossCleared"] == true || state["completed"] == true {
			t.Fatal("admission manufactured gameplay", state)
		}
	}
	assertUnearned()
	goal := core.Startup.Playable
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{
		Index: goal.Index, Hash: goal.Hash, Ordinal: 18, Kind: 1, Mode: 0,
	}}})
	advance(NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	advance(startupLoadRequest(join, 3, goal))
	advance(startupLoadRequest(join, 0, goal))
	player := core.primaryPlayerSensorKey()
	advance(startupPlayerSensorRequest(t, join, player, 18, 1, true, false))
	assertUnearned()
	if core.Story == nil || core.Story.Started || activity.game.Snapshot().State["scene"] == "barrens" {
		t.Fatal("Ready-only admitted the actual Barrens gameplay scene")
	}
	advance(startupPlayerSensorRequest(t, join, player, 18, 2, true, true))
	assertUnearned()
	snapshot := activity.game.Snapshot()
	if !core.Published || !core.ClientSceneInitialized || !core.Story.Started || snapshot.State["scene"] != "barrens" ||
		snapshot.State["phase"] != "travel" || len(snapshot.Pending) != 0 {
		t.Fatal("actual Started did not publish only the initial travel objective", snapshot)
	}
	advance(startupPlayerSensorRequest(t, join, player, 18, 3, true, true))
	if next := activity.game.Snapshot(); !reflect.DeepEqual(snapshot.State, next.State) || len(next.Pending) != 0 {
		t.Fatal("duplicate Started changed progress or repeated the constructor", next)
	}
}

// This retained normal193 interaction supplies the independent native2805
// layout. Only its target token is encoded for197; this is an offline serving
// regression, not a claim of a historical197 native scan.
func gardensSpireEncodedTowerInput(t *testing.T) (SelectedAccountRequest, StoryIncident, InteractionIncident) {
	t.Helper()
	blob, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261012-exclusion-zone-native-vent-error/first-vent-input.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Frames []struct {
			RequestBodyHex string `json:"request_body_hex"`
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Frames) != 2 {
		t.Fatal("independent native Ghost/interaction pair", err)
	}
	body, err := hex.DecodeString(fixture.Frames[1].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	original, err := DecodeInteractionIncident(incident)
	if err != nil || original.Target != 0x5f62cc37 || !original.ownedBy(original.Player.CharacterKey) {
		t.Fatal("retained native interaction layout or owner changed", err)
	}
	reader := newBubbleReader(incident.Payload)
	readIncidentHeader(reader)
	readIncidentPlayer(reader)
	offset := reader.Position
	if uint32(reader.u(32)) != original.Target || reader.err != nil {
		t.Fatal("native token field span", reader.err)
	}
	for index := 0; index < 32; index++ {
		bit := offset + index
		mask := byte(1 << (7 - bit%8))
		incident.Payload[bit/8] &^= mask
		if uint32(0x481977e3)&(1<<uint(31-index)) != 0 {
			incident.Payload[bit/8] |= mask
		}
	}
	updated, err := DecodeInteractionIncident(incident)
	original.Target = 0x481977e3
	if err != nil || !reflect.DeepEqual(original, updated) {
		t.Fatal("encoded token changed another native interaction field", err)
	}
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return SelectedAccountRequest{Kind: SAIncident, Body: body}, incident, updated
}

func TestGardensSpireActualTowerInputPublishesOwnedWorldMotionAndConsumesOnlyInteraction(t *testing.T) {
	request, incident, interaction := gardensSpireEncodedTowerInput(t)
	definition := gardensSpireDefinition()
	trial := newEarnedCheckpointTrial(t, definition, gardensSpireSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "rubicon"})
	trial.send("strike.trigger", map[string]any{"name": "rubicon"})
	trial.send("strike.scene.ready", map[string]any{"id": "mesa"})
	trial.send("strike.trigger", map[string]any{"name": "mesa"})
	join := SelectedAccountJoin{ServiceToken: 1971, Identity: SelectedAccountJoinIdentity{CharacterKey: interaction.Player.CharacterKey}}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: marsGardensSpireActivity,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream, Join: join,
		PlayerCharacterKey: join.Identity.CharacterKey, Story: &storyMissionState{Ready: true, Started: true}}
	scene, err := destinationPackageScene(definition.Catalog, 112)
	if err != nil {
		t.Fatal(err)
	}
	if err := definition.Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	core.ClientSceneInitialized, core.Published = true, true
	playerRequest := startupPlayerSensorRequest(t, SelectedAccountRequest{}, core.primaryPlayerSensorKey(), 14, 1, true, true)
	playerUpdate, err := DecodeStorySense(playerRequest.Body)
	if err != nil || len(playerUpdate.Records) != 1 {
		t.Fatal("admitted primary player", err)
	}
	core.Senses = map[StorySensorKey]StorySenseRecord{core.primaryPlayerSensorKey(): playerUpdate.Records[0]}
	primary := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1,
		resourceJoinGeneration: 1, outbound: make(chan outboundBatch, 8)}
	worldCore := &selectedAccountCore{Catalog: definition.WorldCatalog, Selection: marsGardensSpireActivity,
		Definition: definition.Global, Role: SelectedAccountCurrentWorldStream, Join: join,
		ClientSceneInitialized: true, Published: true}
	world := &Session{selectedCore: worldCore, selectedCoreOwned: true, restorationSocket: 2,
		resourceJoinGeneration: 1, outbound: make(chan outboundBatch, 8)}
	activity := &activityInstance{id: t.Name(), owner: "guardian", kind: definition.Kind,
		selection: marsGardensSpireActivity, policy: &definition, game: trial.runtime, sockets: [4]*Session{primary, world}}
	for _, session := range []*Session{primary, world} {
		session.activity = activity
		session.restorationWire().active, session.restorationWire().purgeReceived = true, true
		session.restorationWire().current = &bubbleReference{Index: 112, Ordinal: 14}
		startTriggerAdmissionWriter(t, session)
	}
	// This tower-input cutoff assumes the primary is already admitted. Keep
	// the public-world ownership and duplicate-input controls below intact.
	admitStrikePresentationSceneForTest(t, primary)
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal("normal tower publication", err)
	}
	key := StorySensorKey{gardensSpireMesa, 4, 54}
	before := worldCore.MissionAuthority[key].(ObjectInitialState)
	if !before.Enabled || trial.runtime.Snapshot().State["phase"] != "tower" {
		t.Fatal("tower was not offered")
	}
	if _, present := core.MissionAuthority[key]; present {
		t.Fatal("public tower was allocated by the primary service")
	}
	if err := definition.Mission.Input(t.Context(), activity, primary, request); err != nil {
		t.Fatal(err)
	}
	if trial.runtime.Snapshot().State["towerScanned"] == true {
		t.Fatal("primary report consumed the public-world tower")
	}
	written := world.conn.(*storyPartialWriteConn).writes
	if err := definition.Mission.Input(t.Context(), activity, world, request); err != nil {
		t.Fatal("actual Input publication", err)
	}
	snapshot := trial.runtime.Snapshot()
	if snapshot.State["towerScanned"] != true || snapshot.State["prebossCleared"] == true || snapshot.State["completed"] == true ||
		len(snapshot.Pending) != 0 || world.conn.(*storyPartialWriteConn).writes <= written {
		t.Fatal("tower did not publish only its earned travel transition", snapshot)
	}
	tower := worldCore.MissionAuthority[key].(ObjectInitialState)
	if !tower.Enabled || tower.Generation != before.Generation || len(core.currentMissionPlayer(core.primaryPlayerSensorKey()).ObjectTokens) != 0 {
		t.Fatal("consumed tower lost physical authority or retained the token", tower)
	}
	fieldsFound := false
	for _, argument := range tower.Arguments {
		if argument.Fields == nil {
			continue
		}
		fieldsFound = true
		fields := argument.Fields
		if fields.Channel0Target != 0 || fields.Channel0Revision <= 0 || fields.Channel2Target != 1 || fields.Channel2Revision <= 0 {
			t.Fatal("consumed tower did not disable interaction and open motion channel2", fields)
		}
	}
	if !fieldsFound {
		t.Fatal("tower omitted its typed device channels")
	}
	objective, err := scene.sensorNamed("33ccb0f0", "phase_5_gatehouse_goto.pf_objective_goto._player_objective", 32)
	if err != nil {
		t.Fatal(err)
	}
	objectiveKey, err := objective.sensorKey()
	if err != nil || core.MissionAuthority[objectiveKey].(PlayerObjectiveState).Phase != 3 {
		t.Fatal("next travel objective was not published", err)
	}
	primaryWrites := primary.conn.(*storyPartialWriteConn).writes
	written = world.conn.(*storyPartialWriteConn).writes
	late := incident
	late.Payload = append([]byte(nil), incident.Payload...)
	binary.BigEndian.PutUint32(late.Payload, interaction.Header.Serial+1)
	lateBody, err := late.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, repeat := range []SelectedAccountRequest{request, {Kind: SAIncident, Body: lateBody}} {
		if err := definition.Mission.Input(t.Context(), activity, world, repeat); err != nil {
			t.Fatal(err)
		}
		if next := trial.runtime.Snapshot(); !reflect.DeepEqual(next.State, snapshot.State) || len(next.Pending) != 0 ||
			primary.conn.(*storyPartialWriteConn).writes != primaryWrites || world.conn.(*storyPartialWriteConn).writes != written ||
			!reflect.DeepEqual(worldCore.MissionAuthority[key], tower) {
			t.Fatal("repeat or late tower input changed progress or reissued motion", next)
		}
	}
}
