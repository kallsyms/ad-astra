package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type lostToLightAVServing struct {
	*retailPresentationTrial
	serial int
}

func newLostToLightAVServing(t *testing.T, state map[string]any, scene int32) *lostToLightAVServing {
	t.Helper()
	options := retailPresentationOptions{Kind: "lost-to-light", Selection: lostToLightSelection, Scenes: map[int]int32{1: scene}}
	if state != nil {
		options.CutoffState = state
		options.CutoffEvidence = []string{"Registered Lost route/crystal/six-deposit contract, no injected controller authority"}
	}
	trial := &lostToLightAVServing{retailPresentationTrial: newRetailPresentationTrial(t, options)}
	trial.activity.startedAt = trial.origin
	if trial.activity.game.Snapshot().ActivityHash != lostToLightSelection.ActivityHash {
		t.Fatal("normal235 fixture lost persisted selection identity")
	}
	if state == nil {
		// This presentation harness starts after the separately tested native
		// Current/Ready-only/Started admission. Supply that labelled policy
		// boundary; following triggers/actors/scans/objects use real ingress.
		trial.send(t, "activity.ready", nil)
		trial.scene(t, scene, map[int32]string{40: "circle", 88: "grave", 80: "chamber", 24: "temple"}[scene])
	}
	return trial
}

func (trial *lostToLightAVServing) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("lost-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *lostToLightAVServing) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[1]
	request.ServiceToken = session.serviceToken
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	trial.activity.mu.Lock()
	var err error
	if request.Kind == SAKind06 {
		err = trial.activity.advanceRetainedStoryStartup(trial.ctx, session, session.selectedCore)
	}
	if err == nil {
		err = trial.activity.input(trial.ctx, session, request)
	}
	if err == nil {
		err = trial.activity.drain(trial.ctx)
	}
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("registered native input", err)
	}
}

func (trial *lostToLightAVServing) admit(t *testing.T) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	core := session.selectedCore
	request := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0),
		core.primaryPlayerSensorKey(), session.restorationWire().current.Index>>3, uint32(10000+trial.serial), true, true)
	trial.input(t, request)
}

func (trial *lostToLightAVServing) scene(t *testing.T, index int32, name string) {
	t.Helper()
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	trial.admit(t)
	if trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("actual Current/Started admission", name, trial.activity.game.Snapshot().State)
	}
}

// Original generic C12 framing, explicitly substituting an owned source key.
// These generated inputs are not Lost retail packets or observed coordinates.
func lostToLightAVTriggerRequest(t *testing.T, primary *Session, key StorySensorKey, serial uint32, foreign ...bool) SelectedAccountRequest {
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
	if len(foreign) > 0 && foreign[0] {
		trigger.Player.CharacterKey++
	}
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

func (trial *lostToLightAVServing) trigger(t *testing.T, key StorySensorKey) {
	t.Helper()
	trial.serial++
	trial.input(t, lostToLightAVTriggerRequest(t, trial.sessions[1], key, uint32(20000+trial.serial)))
}

func (trial *lostToLightAVServing) prepareCompletion(t *testing.T) {
	t.Helper()
	if _, err := trial.main.resourceActivity.selectActivity(lostToLightSelection); err != nil {
		t.Fatal(err)
	}
	primary := trial.sessions[1]
	primary.resourceJoinGeneration = trial.main.resourceActivity.Generation
	trial.main.resourceActivity.admit(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken, primary.selectedCore.Join.Identity.ConnectionIdentity)
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	ctx, cancel := context.WithCancel(trial.ctx)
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
}

func (trial *lostToLightAVServing) music(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key == (StorySensorKey{lostLightMission, 11, 7}) {
			found = true
			if !slices.Equal(row.State.Arguments, []uint32{mask}) {
				t.Fatal("complete F11 word changed in selected writer", row, mask)
			}
		}
	}
	if !found {
		t.Fatal("selected writer omitted Lost music", mask)
	}
	trial.admit(t)
}

func (trial *lostToLightAVServing) clear(t *testing.T, registry uint32, name string) {
	t.Helper()
	key := earnedCheckpointSensor(t, "lost-to-light", registry, name, 1)
	state, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok {
		t.Fatal("source cohort absent from actual publication", name, trial.activity.game.Snapshot().State)
	}
	if state.Generation == nil || state.DesiredMemberCounts == nil {
		t.Fatal("unallocated current quota", name, state)
	}
	trial.serial++
	trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06,
		enemyOfMyEnemyQuotaBody(t, key, uint32(30000+trial.serial), *state.Generation, *state.DesiredMemberCounts), 0))
}

func (trial *lostToLightAVServing) object(t *testing.T, key StorySensorKey, parent bool) {
	t.Helper()
	core := trial.sessions[1].selectedCore
	state := core.MissionAuthority[key].(ObjectInitialState)
	if !state.Enabled || state.Generation <= 0 {
		t.Fatal("object input before current earned authority", key, state)
	}
	trial.serial++
	record := StorySenseRecord{Sensor: key, State: state.Generation, Enabled: true, Sequence: uint32(40000 + trial.serial)}
	if parent {
		record.Values = []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{HasParent: true, ParentCharacterKey: core.Join.Identity.CharacterKey}}}
	} else {
		for _, argument := range state.Arguments {
			if argument.Filter != nil {
				record.Values = []StoryValue{{Schema: 0x80802021, Bool: true, Integers: []int32{argument.Filter.Field2}}}
			}
		}
		if len(record.Values) == 0 {
			t.Fatal("interaction has no published revision", key)
		}
	}
	trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, carryRecoverySenseBatch(record), 0))
}

func (trial *lostToLightAVServing) resume(t *testing.T, scene int32, name string) {
	t.Helper()
	trial.serial++
	trial.activity.mu.Lock()
	err := trial.activity.activityAdapter().Resume(trial.ctx, trial.activity, fmt.Sprintf("lost-resume/%d", trial.serial))
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("observer replacement", err)
	}
	trial.scene(t, scene, name)
}

func TestLostToLightAVActualWriterFullEarnedRoute(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newLostToLightAVServing(t, nil, 40)
		trial.admit(t)
		trial.clear(t, 0xf9ce1750, "ambient_squads[0]")
		trial.scene(t, 88, "grave")
		trial.music(t, 2)
		trial.trigger(t, StorySensorKey{lostLightGrave, 29, 61})
		trial.trigger(t, StorySensorKey{lostLightGrave, 29, 62})
		trial.scene(t, 80, "chamber")
		trial.music(t, 4)
		trial.clear(t, lostLightChamber, "ambient_squads[1]")
		trial.clear(t, lostLightChamber, "ambient_squads[3]")
		trial.trigger(t, StorySensorKey{lostLightChamber, 29, 53})
		core := trial.sessions[1].selectedCore
		actorKey := StorySensorKey{lostLightChamber, 2, 8}
		actor := core.MissionAuthority[actorKey].(ActorSensorState)
		if !actor.Enabled || actor.Generation == nil {
			t.Fatal("Baxx not allocated by earned approach")
		}
		for index, vitality := range []uint64{14, 3} {
			trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, aKellRisingActorSense(t, actorKey, *actor.Generation, uint32(50000+index), vitality, false), 0))
		}
		trial.object(t, earnedCheckpointSensor(t, "lost-to-light", lostLightChamber, "crystal_object", 4), false)
		if trial.activity.game.Snapshot().State["crystalCollected"] != true {
			t.Fatal("native crystal acknowledgement not earned")
		}
		trial.scene(t, 88, "grave")
		trial.trigger(t, StorySensorKey{lostLightLocks, 29, 30})
		scanKey := StorySensorKey{lostLightGrave, 63, 39}
		scan := core.MissionAuthority[scanKey].(GhostLinkState)
		if !scan.Enabled || scan.RestartRevision <= 0 {
			t.Fatal("optional first-door scanner not armed", scan)
		}
		trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, saberShoreSenseBody(scanKey, 60000, scan.RestartRevision, 1.05), 0))
		if trial.activity.game.Snapshot().State["firstDoorScanned"] != true {
			t.Fatal("native scan did not earn Toland explanation")
		}
		for _, relic := range lostToLightRelics {
			if relic.ID == "husk-2-0" {
				trial.trigger(t, StorySensorKey{lostLightLocks, 29, 31})
			}
			if relic.ID == "husk-3-0" {
				trial.scene(t, 24, "temple")
				trial.trigger(t, StorySensorKey{lostLightLocks, 29, 32})
				trial.music(t, 1024)
			}
			trial.object(t, earnedCheckpointSensor(t, "lost-to-light", relic.Registry, relic.Prefix+".key_object", 4), true)
			trial.object(t, earnedCheckpointSensor(t, "lost-to-light", relic.Registry, relic.Prefix+".interact_object", 4), false)
		}
		trial.music(t, 16384)
		trial.trigger(t, StorySensorKey{lostLightTemple, 29, 59})
		trial.prepareCompletion(t)
		trial.trigger(t, StorySensorKey{lostLightMission, 29, 39})
		ending := core.MissionAuthority[StorySensorKey{lostLightLocks, 5, 24}].(SequenceSensorState)
		time.Sleep(31 * time.Second)
		synctest.Wait()
		if trial.activity.game.Snapshot().State["phase"] != "postgame" || !trial.activity.resultsDelivered {
			t.Fatal("actual completion/results drain did not finish")
		}
		if final := core.MissionAuthority[StorySensorKey{lostLightLocks, 5, 24}].(SequenceSensorState); final.StartTick != ending.StartTick || final.Marker != 0 {
			t.Fatal("Results lost existing ending", ending, final)
		}
		if music := core.MissionAuthority[StorySensorKey{lostLightMission, 11, 7}].(MusicSensorState); !slices.Equal(music.Arguments, []uint32{0}) {
			t.Fatal("completion failed explicit native release", music)
		}
		var emissions []map[string]any
		for _, row := range trial.Observations() {
			if !row.Refresh {
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index), "marker": row.State.Marker, "arguments": row.State.Arguments, "time_us": row.At.Microseconds(), "source": "actual_selected_writer"})
			}
		}
		for _, row := range trial.MusicObservations() {
			if !row.Refresh {
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index), "arguments": row.State.Arguments, "source": "actual_selected_writer_family11_ungraded"})
			}
		}
		body, err := json.Marshal(map[string]any{"runtime_kind": "registered_lost_native_collectors_projector_selected_writer", "presentation_emissions": emissions, "limits": []string{"Generated source-key inputs, not original Lost packets; no recording clock alignment or audible playback claim", "F11 output remains separately ungraded"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_LOST_WRITER_JSON=%s", body)
	})
}

func TestLostToLightAVSourceCategoriesMatchIndependentRawArrays(t *testing.T) {
	blob, err := os.ReadFile("testdata/lost-to-light-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		RawSources map[string]struct {
			SHA256 string `json:"sha256"`
			RawHex string `json:"raw_hex"`
		} `json:"raw_sources"`
		Inbound []struct {
			Controller struct {
				Key   string
				Index int
				Name  string
			}
			Definition string `json:"definition_tag"`
		} `json:"inbound_squads"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	raw := map[string][]byte{}
	for tag, row := range fixture.RawSources {
		b, err := hex.DecodeString(row.RawHex)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != row.SHA256 {
			t.Fatal("raw source hash", tag, err)
		}
		raw[tag] = b
	}
	seen := map[string]bool{}
	for _, row := range fixture.Inbound {
		identity := fmt.Sprintf("%s:%d", row.Controller.Key, row.Controller.Index)
		if seen[identity] {
			continue
		}
		seen[identity] = true
		b := raw[row.Definition]
		if len(b) < 0x24 {
			t.Fatal("missing independently extracted squad", row.Definition)
		}
		count := int(binary.BigEndian.Uint32(b[0x1c:]))
		header := 0x20 + int(int32(binary.BigEndian.Uint32(b[0x20:])))
		start := header + 16
		if binary.BigEndian.Uint32(b[header-4:]) != 0x80800184 || binary.BigEndian.Uint32(b[header+4:]) != 0x808014d6 || start+count*28 > len(b) {
			t.Fatal("raw category array", row.Definition)
		}
		mapBubble := map[string]int32{"f9ce1750": 5, "72133705": 10, "63e75cfa": 11}[row.Controller.Key]
		scene, err := destinationPackageScene("lost-to-light", mapBubble*8)
		if err != nil {
			t.Fatal(err)
		}
		var registry uint32
		if _, err := fmt.Sscanf(row.Controller.Key, "%x", &registry); err != nil {
			t.Fatal(err)
		}
		members, err := missionSquadMembers("lost-to-light", scene, registry, row.Controller.Name)
		if err != nil || len(members) != count {
			t.Fatal("raw category width differs", row.Controller.Name, err)
		}
		for i, member := range members {
			if member.NameHash != fmt.Sprintf("%08x", binary.BigEndian.Uint32(b[start+i*28:])) {
				t.Fatal("member identity differs", row.Controller.Name, i)
			}
		}
	}
	if len(seen) != 14 {
		t.Fatal("inbound source scope changed", len(seen))
	}
}

func TestLostToLightAVActualReplacementColdAndCommittedRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newLostToLightAVServing(t, nil, 80)
		trial.admit(t)
		trial.trigger(t, StorySensorKey{lostLightChamber, 29, 53})
		core := trial.sessions[1].selectedCore
		actorKey := StorySensorKey{lostLightChamber, 2, 8}
		before := core.MissionAuthority[actorKey].(ActorSensorState)
		if before.Generation == nil {
			t.Fatal("missing current Baxx")
		}
		generation := *before.Generation
		trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, aKellRisingActorSense(t, actorKey, generation, 70000, 14, false), 0))
		trial.clear(t, lostLightChamber, "boss_thrall_squads[0]")
		earned := trial.activity.game.Snapshot().State
		trial.resume(t, 80, "chamber")
		after := core.MissionAuthority[actorKey].(ActorSensorState)
		if after.Generation == nil || *after.Generation != generation {
			t.Fatal("observer replacement restarted living Baxx", before, after)
		}
		adds := core.MissionAuthority[earnedCheckpointSensor(t, "lost-to-light", lostLightChamber, "boss_thrall_squads[0]", 1)].(SquadSensorState)
		if !slices.Equal(*adds.DesiredMemberCounts, []int16{0, 0, 0}) {
			t.Fatal("observer refilled exhausted optional Thrall", adds)
		}
		cold := newLostToLightAVServing(t, earned, 80)
		cold.resume(t, 80, "chamber")
		coldActor := cold.sessions[1].selectedCore.MissionAuthority[actorKey].(ActorSensorState)
		parent := cold.sessions[1].selectedCore.MissionAuthority[StorySensorKey{lostLightChamber, 1, 7}].(SquadSensorState)
		if coldActor.Generation == nil || *coldActor.Generation != 1 || parent.Generation == nil || *parent.Generation != 1 {
			t.Fatal("cold current fixed actor/zero-demand parent did not allocate", coldActor, parent)
		}
		mark := trial.MusicMark()
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		for _, row := range trial.MusicObservations()[mark:] {
			if slices.Equal(row.State.Arguments, []uint32{0}) {
				t.Fatal("pending cancellation released music")
			}
		}
		if value := core.MissionAuthority[actorKey].(ActorSensorState); value.Generation == nil || *value.Generation != generation {
			t.Fatal("cancelled proposal restarted Baxx")
		}
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
		var masks []uint32
		for _, row := range trial.MusicObservations()[mark:] {
			if !row.Refresh && row.Key == (StorySensorKey{lostLightMission, 11, 7}) {
				masks = append(masks, row.State.Arguments[0])
			}
		}
		if !slices.Equal(masks, []uint32{0, 4}) {
			t.Fatal("committed retry did not release before restoring source stage", masks)
		}
		if value := core.MissionAuthority[actorKey].(ActorSensorState); value.Generation == nil || *value.Generation <= generation {
			t.Fatal("committed retry retained previous life", value)
		}
	})
}

func TestLostToLightAVOptionalScanRejectsStaleAndRetainsOwnership(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := newEarnedCheckpointTrial(t, lostToLightDefinition(), lostToLightSpec())
		earned.send("strike.scene.ready", map[string]any{"id": "chamber"})
		earned.send("strike.trigger", map[string]any{"name": "boss-approach"})
		for _, vitality := range []int{14, 3} {
			earned.send("strike.actor", map[string]any{"name": "baxx", "generation": 1, "authorityGeneration": 1, "bodyVitality": vitality, "retired": false})
		}
		ttkObjectReceipt(earned, "crystal")
		earned.send("strike.scene.ready", map[string]any{"id": "grave"})
		trial := newLostToLightAVServing(t, earned.runtime.Snapshot().State, 88)
		trial.resume(t, 88, "grave")
		key := StorySensorKey{lostLightGrave, 63, 39}
		if trial.sessions[1].selectedCore.MissionAuthority[key].(GhostLinkState).Enabled {
			t.Fatal("scanner armed before earned first door")
		}
		trial.trigger(t, StorySensorKey{lostLightLocks, 29, 30})
		core := trial.sessions[1].selectedCore
		scan := core.MissionAuthority[key].(GhostLinkState)
		for _, revision := range []int32{0, scan.RestartRevision + 1} {
			trial.serial++
			trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, saberShoreSenseBody(key, uint32(80000+trial.serial), revision, 1.05), 0))
			if trial.activity.game.Snapshot().State["firstDoorScanned"] == true {
				t.Fatal("wrong scan revision accepted", revision)
			}
		}
		trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, saberShoreSenseBody(key, 90000, scan.RestartRevision, 1.05), 0))
		voice := core.MissionAuthority[StorySensorKey{lostLightLocks, 5, 13}].(SequenceSensorState)
		if voice.Marker != 0 || trial.activity.game.Snapshot().State["phase"] != "door-1" {
			t.Fatal("optional scan altered mechanics or omitted voice", voice)
		}
		mark := trial.Mark()
		trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, saberShoreSenseBody(key, 90001, scan.RestartRevision, 1.05), 0))
		trial.resume(t, 88, "grave")
		if value := core.MissionAuthority[StorySensorKey{lostLightLocks, 5, 13}].(SequenceSensorState); value.StartTick != voice.StartTick || value.Marker != voice.Marker {
			t.Fatal("restoration replayed Toland", voice, value)
		}
		for _, row := range trial.Observations()[mark:] {
			if !row.Refresh && row.Key == (StorySensorKey{lostLightLocks, 5, 13}) && row.State.Marker == 0 {
				t.Fatal("duplicate/replacement emitted scan speech again", row)
			}
		}
		if core.MissionAuthority[key].(GhostLinkState).Enabled {
			t.Fatal("completed optional scan rearmed")
		}
	})
}

func TestLostToLightAVPreparedTriggerCannotBorrowFailedWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newLostToLightAVServing(t, nil, 88)
		trial.admit(t)
		activity, session := trial.activity, trial.sessions[1]
		commands := func(enabled bool) []storySensorCommand {
			return []storySensorCommand{primarySensorCommand(lostLightGrave, "ambient_first_ambush_trigger", 29, TriggerInitialState{Enabled: enabled})}
		}
		if err := activity.projectStoryCommands(trial.ctx, "lost-trigger-disabled", commands(false)); err != nil {
			t.Fatal(err)
		}
		trial.connections[1].fail.Store(true)
		if err := activity.projectStoryCommands(trial.ctx, "lost-trigger-unwritten", commands(true)); err == nil {
			t.Fatal("negative did not fail write")
		}
		scenes, err := lostToLightSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		activity.mu.Lock()
		err = activity.authoredStrikeInput(trial.ctx, session, lostToLightAVTriggerRequest(t, session, StorySensorKey{lostLightGrave, 29, 61}, 95000), scenes)
		activity.cancelMissionDeadline()
		activity.mu.Unlock()
		waves := activity.game.Snapshot().State["populationWaves"].(map[string]any)
		if err != nil || waves["grave-middle"] == true {
			t.Fatal("unwritten trigger earned wave", err)
		}
		trial.connections[1].fail.Store(false)
		if err := activity.projectStoryCommands(trial.ctx, "lost-trigger-unwritten", commands(true)); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		trial.trigger(t, StorySensorKey{lostLightGrave, 29, 61})
		if activity.game.Snapshot().State["populationWaves"].(map[string]any)["grave-middle"] != true {
			t.Fatal("committed source input did not earn wave")
		}
	})
}

func TestLostToLightAVNativeTriggerAdmissionNegatives(t *testing.T) {
	for _, test := range []struct {
		name    string
		mutate  func(*lostToLightAVServing)
		foreign bool
	}{
		{name: "unpublished", mutate: func(trial *lostToLightAVServing) { trial.sessions[1].selectedCore.Published = false }},
		{name: "unstarted", mutate: func(trial *lostToLightAVServing) { trial.sessions[1].selectedCore.Story.Started = false }},
		{name: "foreign-player", foreign: true},
		{name: "foreign-selection", mutate: func(trial *lostToLightAVServing) { trial.sessions[1].selectedCore.Selection.ActivityHash++ }},
		{name: "stale-load", mutate: func(trial *lostToLightAVServing) { trial.sessions[1].selectedCore.Load.GoalPhase = 2 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newLostToLightAVServing(t, nil, 88)
				trial.admit(t)
				before := trial.activity.game.Snapshot().State
				if test.mutate != nil {
					test.mutate(trial)
				}
				trial.input(t, lostToLightAVTriggerRequest(t, trial.sessions[1], StorySensorKey{lostLightGrave, 29, 61}, 97000, test.foreign))
				if !reflect.DeepEqual(before, trial.activity.game.Snapshot().State) {
					t.Fatal("unqualified trigger changed mission")
				}
			})
		})
	}
}

func TestLostToLightAVMusicUsesOnlyIndependentlyVerifiedVolumeChoices(t *testing.T) {
	blob, err := os.ReadFile("testdata/lost-to-light-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Raw map[string]struct {
			Raw    string `json:"raw_hex"`
			SHA256 string
		} `json:"raw_sources"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	row := fixture.Raw["80d56161"]
	raw, err := hex.DecodeString(row.Raw)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != row.SHA256 || len(raw) != 1158 {
		t.Fatal("music source integrity", err)
	}
	if binary.BigEndian.Uint32(raw[464:]) != 2097150 || binary.BigEndian.Uint32(raw[468:]) != 0xd72f1b3f || binary.BigEndian.Uint32(raw[472:]) != 0x6277173e {
		t.Fatal("selected-State classification changed")
	}
	for _, choice := range []struct {
		stage         string
		index, volume int
		mask          uint32
	}{
		{"grave", 1, 83, 2}, {"arena", 2, 85, 4}, {"third-door", 10, 49, 1024}, {"surface", 14, 72, 16384},
	} {
		field := 528 + 12*choice.index
		action := 800 + 12*choice.index
		if binary.BigEndian.Uint32(raw[field+4:]) != lostLightMission || binary.BigEndian.Uint32(raw[field+8:]) != 0x3a000000|uint32(choice.volume) || binary.BigEndian.Uint32(raw[action:]) != 0x80d561bd || lostToLightMusicMasks[choice.stage] != choice.mask {
			t.Fatal("policy does not select source-qualified predicate/descriptor", choice)
		}
	}
	if len(lostToLightMusicMasks) != 5 {
		t.Fatal("unqualified null-predicate phase added without source review")
	}
	for _, arguments := range [][]uint32{nil, {0x200000}, {1, 2}} {
		if _, err := primaryMusicCommand(lostLightMission, "music", arguments...); err == nil {
			t.Fatal("incomplete/out-of-source F11 vector accepted", arguments)
		}
	}
}

func TestLostToLightAVWizardSourceParentAndActualRetention(t *testing.T) {
	blob, err := os.ReadFile("testdata/lost-to-light-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Raw map[string]struct {
			Raw    string `json:"raw_hex"`
			SHA256 string
		} `json:"raw_sources"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	actor, err := hex.DecodeString(fixture.Raw["80d55c79"].Raw)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(actor)) != fixture.Raw["80d55c79"].SHA256 {
		t.Fatal("Wizard config hash", err)
	}
	if binary.BigEndian.Uint32(actor[2660+0x34:]) != 0xbee2e8f0 || binary.BigEndian.Uint32(actor[2660+0x44:]) != lostLightGrave || binary.BigEndian.Uint32(actor[2660+0x48:]) != 0x0100000a {
		t.Fatal("Wizard fixed member/parent source changed")
	}
	squad, err := hex.DecodeString(fixture.Raw["80d55c8c"].Raw)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(squad)) != fixture.Raw["80d55c8c"].SHA256 {
		t.Fatal("Wizard parent hash", err)
	}
	if binary.BigEndian.Uint32(squad[0x1c:]) != 1 {
		t.Fatal("fixed Wizard parent no longer single source category")
	}
	synctest.Test(t, func(t *testing.T) {
		trial := newLostToLightAVServing(t, nil, 88)
		core := trial.sessions[1].selectedCore
		key := StorySensorKey{lostLightGrave, 2, 11}
		first := core.MissionAuthority[key].(ActorSensorState)
		parent := core.MissionAuthority[StorySensorKey{lostLightGrave, 1, 10}].(SquadSensorState)
		if !first.Enabled || first.Generation == nil || *first.Generation != 1 || parent.Generation == nil || !slices.Equal(*parent.DesiredMemberCounts, []int16{0}) {
			t.Fatal("earned inbound fixed Wizard/parent missing", first, parent)
		}
		trial.resume(t, 88, "grave")
		after := core.MissionAuthority[key].(ActorSensorState)
		if !after.Enabled || after.Generation == nil || *after.Generation != *first.Generation {
			t.Fatal("observer respawned optional Wizard", first, after)
		}
	})
}
