package bap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This retained normal193 interaction supplies the independent native2805
// layout. Only its target token is encoded for201; this is an offline serving
// regression, not a claim of a historical201 native scan.
func blackGardenEncodedInteractionInput(t *testing.T, token uint32) (SelectedAccountRequest, StoryIncident, InteractionIncident) {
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
		if token&(1<<uint(31-index)) != 0 {
			incident.Payload[bit/8] |= mask
		}
	}
	updated, err := DecodeInteractionIncident(incident)
	original.Target = token
	if err != nil || !reflect.DeepEqual(original, updated) {
		t.Fatal("encoded token changed another native interaction field", err)
	}
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return SelectedAccountRequest{Kind: SAIncident, Body: body}, incident, updated
}

// These are explicitly offline policy prerequisites. The test below then
// applies the complete native193 interaction layout through201 Input and the
// normal serving writer; it does not claim a historical201 capture.
func blackGardenLowerInputTrial(t *testing.T) (*earnedCheckpointTrial, *activityInstance, *Session) {
	t.Helper()
	definition := blackGardenDefinition()
	trial := newEarnedCheckpointTrial(t, definition, blackGardenSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "valley"})
	trial.send("strike.trigger", map[string]any{"name": "valley"})
	for _, group := range blackGardenCohorts["gate"].Groups {
		trial.send("strike.squad", map[string]any{"name": group.Name, "generation": 1, "authorityGeneration": 1, "quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	trial.send("strike.trigger", map[string]any{"name": "gate"})
	trial.send("strike.scene.ready", map[string]any{"id": "catacombs"})
	trial.send("strike.trigger", map[string]any{"name": "catacombs"})
	trial.send("strike.scene.ready", map[string]any{"id": "upper"})
	trial.send("strike.trigger", map[string]any{"name": "upper"})
	trial.killFixed(200, "cyclops")
	trial.send("strike.trigger", map[string]any{"name": "pit"})
	trial.killFixed(200, "hydra")
	// Earlier-scene command delivery is outside this explicitly local Input
	// fixture. The independent startup case exercises the actual outer path.
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "lower"})
	trial.send("strike.trigger", map[string]any{"name": "lower"})
	_, _, interaction := blackGardenEncodedInteractionInput(t, 0x2d8f17df)
	join := SelectedAccountJoin{ServiceToken: 2011, Identity: SelectedAccountJoinIdentity{CharacterKey: interaction.Player.CharacterKey}}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: marsBlackGardenActivity, Definition: definition.Global,
		Role: SelectedAccountPrimaryStream, Join: join, PlayerCharacterKey: join.Identity.CharacterKey, Story: &storyMissionState{Ready: true, Started: true}}
	scene, err := destinationPackageScene(definition.Catalog, 104)
	if err != nil {
		t.Fatal(err)
	}
	if err := definition.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	core.ClientSceneInitialized, core.Published = true, true
	player := startupPlayerSensorRequest(t, SelectedAccountRequest{}, core.primaryPlayerSensorKey(), 13, 1, true, true)
	sense, err := DecodeStorySense(player.Body)
	if err != nil || len(sense.Records) != 1 {
		t.Fatal("owned ready player", err)
	}
	core.Senses = map[StorySensorKey]StorySenseRecord{core.primaryPlayerSensorKey(): sense.Records[0]}
	primary := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1, resourceJoinGeneration: 1, outbound: make(chan outboundBatch, 8)}
	activity := &activityInstance{id: t.Name(), owner: "guardian", kind: definition.Kind, selection: marsBlackGardenActivity,
		policy: &definition, game: trial.runtime, sockets: [4]*Session{primary}}
	primary.activity = activity
	primary.restorationWire().active, primary.restorationWire().purgeReceived = true, true
	primary.restorationWire().current = &bubbleReference{Index: 104, Ordinal: 13}
	// This local Input fixture starts after admission; supply its omitted
	// Current/newer player/playing-clock boundary before publishing narration.
	admitStrikePresentationSceneForTest(t, primary)
	startTriggerAdmissionWriter(t, primary)
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal("actual current cluster publication", err)
	}
	return trial, activity, primary
}

func TestBlackGardenActualEncodedScansConsumeOnlyOwnedTokensAndOpenPhysicalDoor(t *testing.T) {
	t.Parallel()
	trial, activity, primary := blackGardenLowerInputTrial(t)
	core := primary.selectedCore
	definition := activity.policy
	if trial.runtime.Snapshot().State["phase"] != "clusters" {
		t.Fatal("offline prerequisites failed to reach clusters")
	}
	for _, id := range []string{"west", "east", "conflux"} {
		var interaction blackGardenInteraction
		for _, candidate := range blackGardenInteractions {
			if candidate.ID == id {
				interaction = candidate
			}
		}
		request, incident, decoded := blackGardenEncodedInteractionInput(t, interaction.Token)
		key := StorySensorKey{blackGardenLower, 4, interaction.Index}
		before := core.MissionAuthority[key].(ObjectInitialState)
		if !before.Enabled {
			t.Fatal("actual interaction was not offered", id)
		}
		if err := definition.Adapter.Input(t.Context(), activity, primary, request); err != nil {
			t.Fatal(id, err)
		}
		if trial.runtime.Snapshot().State[id+"Scanned"] != true {
			t.Fatal("complete native-layout input did not earn only its scan", id)
		}
		object := core.MissionAuthority[key].(ObjectInitialState)
		if !object.Enabled || object.Generation != before.Generation {
			t.Fatal("consumed interaction removed physical authority", id)
		}
		fields := false
		for _, argument := range object.Arguments {
			if argument.Fields != nil {
				fields = true
				if argument.Fields.Channel0Target != 0 || argument.Fields.Channel2Target != 1 || argument.Fields.Channel2Revision <= 0 {
					t.Fatal("consumed interaction channel/motion", id, argument.Fields)
				}
			}
		}
		if !fields {
			t.Fatal("physical interaction omitted typed channels", id)
		}
		snapshot := trial.runtime.Snapshot()
		writes := primary.conn.(*storyPartialWriteConn).writes
		late := incident
		late.Payload = append([]byte(nil), incident.Payload...)
		binary.BigEndian.PutUint32(late.Payload, decoded.Header.Serial+1)
		body, err := late.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		for _, repeat := range []SelectedAccountRequest{request, {Kind: SAIncident, Body: body}} {
			if err := definition.Adapter.Input(t.Context(), activity, primary, repeat); err != nil {
				t.Fatal(err)
			}
			after := trial.runtime.Snapshot()
			if !reflect.DeepEqual(snapshot.State, after.State) || len(after.Pending) != 0 || writes != primary.conn.(*storyPartialWriteConn).writes {
				t.Fatal("repeat/late scan republished progress", id)
			}
		}
	}
	if state := trial.runtime.Snapshot().State; state["phase"] != "heart" || state["movieRequested"] == true || state["completed"] == true {
		t.Fatal("scans bypassed actual threshold/movie", state)
	}
	if len(core.currentMissionPlayer(core.primaryPlayerSensorKey()).ObjectTokens) != 0 {
		t.Fatal("consumed central scan retained tokens")
	}
	door := core.MissionAuthority[StorySensorKey{blackGardenLower, 4, 69}].(ObjectInitialState)
	found := false
	for _, argument := range door.Arguments {
		if argument.Fields != nil && argument.Fields.Channel2Target == 1 && argument.Fields.Channel2Revision > 0 {
			found = true
		}
	}
	if !door.Enabled || !found {
		t.Fatal("actual earned conflux did not open the source physical heart door", door)
	}
}
