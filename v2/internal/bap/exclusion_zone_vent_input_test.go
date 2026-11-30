package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// This is the actual first normal193 Ghost input, without its outer service or
// authentication envelope. Publication uses the normal adapter and write path;
// it does not substitute an inventory of commands for applying those commands.
func TestExclusionZoneNativeVentInputPublishesOpenAndControl(t *testing.T) {
	t.Parallel()
	blob, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261012-exclusion-zone-native-vent-error/first-vent-input.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Frames []struct {
			Frame          int
			RequestBodyHex string `json:"request_body_hex"`
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil || len(fixture.Frames) != 2 {
		t.Fatal("missing native Ghost/interaction pair", err)
	}
	requests := make([]SelectedAccountRequest, len(fixture.Frames))
	for index, frame := range fixture.Frames {
		body, err := hex.DecodeString(frame.RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		requests[index] = SelectedAccountRequest{Kind: SAIncident, Body: body}
	}
	incident, err := DecodeStoryIncident(requests[1].Body)
	if err != nil {
		t.Fatal(err)
	}
	interaction, err := DecodeInteractionIncident(incident)
	if err != nil || interaction.Target != 0x5f62cc37 || !interaction.ownedBy(interaction.Player.CharacterKey) ||
		interaction.Header.Serial != 853577623 || fixture.Frames[1].Frame != 10476 {
		t.Fatal("native fixture lost the actual first vent identity", err)
	}
	definition := exclusionZoneDefinition()
	trial := newEarnedCheckpointTrial(t, definition, exclusionZoneSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "bunker"})
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: marsExclusionZoneActivity,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream,
		Join:               SelectedAccountJoin{ServiceToken: 1931, Identity: SelectedAccountJoinIdentity{CharacterKey: interaction.Player.CharacterKey}},
		PlayerCharacterKey: interaction.Player.CharacterKey, Story: &storyMissionState{Ready: true, Started: true}}
	scene, err := destinationPackageScene(definition.Catalog, 144)
	if err != nil {
		t.Fatal(err)
	}
	if err := definition.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	core.ClientSceneInitialized, core.Published = true, true
	playerRequest := startupPlayerSensorRequest(t, SelectedAccountRequest{}, core.primaryPlayerSensorKey(), 18, 1, true, true)
	playerUpdate, err := DecodeStorySense(playerRequest.Body)
	if err != nil || len(playerUpdate.Records) != 1 {
		t.Fatal("owned admitted player fixture", err)
	}
	core.Senses = map[StorySensorKey]StorySenseRecord{core.primaryPlayerSensorKey(): playerUpdate.Records[0]}
	primary := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1,
		resourceJoinGeneration: 1, outbound: make(chan outboundBatch, 8)}
	activity := &activityInstance{id: t.Name(), owner: "guardian", kind: definition.Kind,
		selection: marsExclusionZoneActivity, policy: &definition, game: trial.runtime, sockets: [4]*Session{primary}}
	primary.activity = activity
	primary.towerBubble.active, primary.towerBubble.purgeReceived = true, true
	primary.towerBubble.current = &bubbleReference{Index: 144, Ordinal: 18, Hash: 0x4398aad3}
	// The captured input starts after admission; explicitly retain that
	// Current/newer player/playing-clock boundary in this local cutoff.
	admitStrikePresentationSceneForTest(t, primary)
	startTriggerAdmissionWriter(t, primary)
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal("normal first-vent publication", err)
	}
	ventKey := StorySensorKey{exclusionZoneBunker, 4, 24}
	before := core.MissionAuthority[ventKey].(ObjectInitialState)
	if !before.Enabled || trial.runtime.Snapshot().State["phase"] != "vent" {
		t.Fatal("admitted fixture did not publish the first vent")
	}
	written := primary.conn.(*storyPartialWriteConn).writes
	for _, request := range requests {
		if err := definition.Adapter.Input(t.Context(), activity, primary, request); err != nil {
			t.Fatal("actual Ghost input failed its serving effect", err)
		}
	}
	snapshot := trial.runtime.Snapshot()
	if snapshot.State["ventOpened"] != true || snapshot.State["phase"] != "control" ||
		snapshot.State["controlHacked"] == true || len(snapshot.Pending) != 0 ||
		primary.conn.(*storyPartialWriteConn).writes <= written {
		t.Fatal("owned vent did not commit its complete open/control publication", snapshot)
	}
	vent := core.MissionAuthority[ventKey].(ObjectInitialState)
	if !vent.Enabled || vent.Generation != before.Generation {
		t.Fatal("consumed interaction retired or replaced the physical vent authority", vent)
	}
	fieldsFound := false
	for _, argument := range vent.Arguments {
		if argument.Fields == nil {
			continue
		}
		fieldsFound = true
		fields := argument.Fields
		if fields.Channel0Target != 0 || fields.Channel0Revision <= 0 || fields.Channel2Target != 1 || fields.Channel2Revision <= 0 {
			t.Fatal("published vent did not disable interaction and open only motion channel2", fields)
		}
	}
	if !fieldsFound || !reflect.DeepEqual(core.currentMissionPlayer(core.primaryPlayerSensorKey()).ObjectTokens, []uint32{0x8ed9f019}) {
		t.Fatal("consumed vent retained its interaction token or omitted its physical motion")
	}
	control, err := scene.sensorNamed("c1799e02", "phase_plains_intro.sp_objective_control._player_objective", 32)
	if err != nil {
		t.Fatal(err)
	}
	controlKey, err := control.sensorKey()
	if err != nil || core.MissionAuthority[controlKey].(PlayerObjectiveState).Phase != 3 {
		t.Fatal("normal publication omitted the next control objective", err)
	}
	// Exact retransmission and a later occurrence of the consumed vent must not
	// publish again or advance the still-unearned communications console.
	written = primary.conn.(*storyPartialWriteConn).writes
	late := incident
	late.Payload = append([]byte(nil), incident.Payload...)
	binary.BigEndian.PutUint32(late.Payload, interaction.Header.Serial+1)
	lateBody, err := late.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, request := range []SelectedAccountRequest{requests[1], {Kind: SAIncident, Body: lateBody}} {
		if err := definition.Adapter.Input(t.Context(), activity, primary, request); err != nil {
			t.Fatal(err)
		}
		if next := trial.runtime.Snapshot(); !reflect.DeepEqual(next.State, snapshot.State) || len(next.Pending) != 0 ||
			primary.conn.(*storyPartialWriteConn).writes != written || !reflect.DeepEqual(core.MissionAuthority[ventKey], vent) {
			t.Fatal("duplicate or late consumed vent changed progress or published a new motion", next)
		}
	}
}
