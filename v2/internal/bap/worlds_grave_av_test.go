package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The complete registered policy, projection and selected writer run below.
// Gameplay events are admitted decoder-boundary premises, not retail packets
// or a claim that the client traversed the physical room.
type worldsGraveAVTrial struct {
	*retailPresentationTrial
	serial           int
	publishedCohorts map[string][2]uint64
	publishedRoutes  map[string][2]uint64
}

func newWorldsGraveAVTrial(t *testing.T, owners ...uint64) *worldsGraveAVTrial {
	t.Helper()
	var owner uint64
	if len(owners) != 0 {
		owner = owners[0]
	}
	trial := &worldsGraveAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "worlds-grave", OwnerCharacterKey: owner, Selection: worldsGraveSelection, Scenes: map[int]int32{1: 8, 2: 8},
	})}
	trial.activity.startedAt = time.Now()
	// Full completion needs the normal persisted launch identity, which the
	// bounded presentation fixture ordinarily omits.
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	snapshot.ActivityHash = worldsGraveSelection.ActivityHash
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
	trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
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

func (trial *worldsGraveAVTrial) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.activity.game.Snapshot().State
	for key, stateKey := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, exists := data[key]; !exists {
			data[key] = state[stateKey]
		}
	}
	if _, exists := data["sequence"]; !exists {
		data["sequence"] = trial.serial
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("grave-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *worldsGraveAVTrial) enter(t *testing.T, name string, index int32) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	request := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0), core.primaryPlayerSensorKey(), index>>3, uint32(10001+trial.serial), true, true)
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, session, request)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("fresh Started did not admit source scene", name, trial.activity.game.Snapshot().State)
	}
}

func (trial *worldsGraveAVTrial) clear(t *testing.T, name string, counts []int) {
	t.Helper()
	trial.send(t, "strike.squad", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "quota": counts, "consumedByTemplate": counts})
}

func (trial *worldsGraveAVTrial) destroy(t *testing.T, name string) {
	t.Helper()
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func (trial *worldsGraveAVTrial) publication(t *testing.T, index int32) (map[string]bool, map[string][]int16) {
	t.Helper()
	session := trial.sessions[1]
	rows, err := session.destinationCoreSensorSnapshot(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	messages := selectedAccountResponseBatch(rows)
	if err := session.writeMessages(messages); err != nil {
		t.Fatal(err)
	}
	if err := trial.record(1, messages); err != nil {
		t.Fatal(err)
	}
	actors, groups := map[string]bool{}, map[string][]int16{}
	trial.publishedCohorts = map[string][2]uint64{}
	trial.publishedRoutes = map[string][2]uint64{}
	scene, err := destinationPackageScene("worlds-grave", index)
	if err != nil {
		t.Fatal(err)
	}
	actorNames := map[StorySensorKey]string{}
	for _, actor := range worldsGraveFixedActors {
		if actor.Map != index>>3 {
			continue
		}
		binding, err := scene.sensorNamed(fmt.Sprintf("%08x", actor.Registry), actor.Name, 2)
		if err != nil {
			t.Fatal(err)
		}
		actorNames[StorySensorKey{actor.Registry, 2, binding.Index}] = actor.ID
	}
	for _, message := range messages {
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if (record.Key.Key != worldsGraveRoom && record.Key.Key != worldsGraveCircle && record.Key.Key != worldsGraveHall) || record.Bits <= 2 {
				continue
			}
			if record.Key.Variant == 2 && actorNames[record.Key] != "" {
				r := newBubbleReader(record.Data)
				r.bit()
				if !r.bit() {
					actors[actorNames[record.Key]] = false
					continue
				}
				// Read the independently recovered80800868 authority prefix:
				// optional31-bit generation, biased2/3-bit enums, Enabled.
				// The existing actor fixture reader validates the whole body.
				if _, err := readDevilsLairActorAuthority(record.initialSensorRecord); err != nil {
					t.Fatal(err)
				}
				if r.bit() {
					r.u(31)
				}
				r.u(2)
				r.u(3)
				actors[actorNames[record.Key]] = r.bit()
			}
			if record.Key.Variant == 1 {
				r := newBubbleReader(record.Data)
				r.bit()
				if !r.bit() {
					continue
				}
				fields, err := scanSelectedSchemaState(r, 0x8080071e, -1, 0, true)
				if err != nil {
					t.Fatal("independent squad schema scan", err)
				}
				if !fields[3].Present {
					continue
				}
				for _, sensor := range scene.Sensors {
					if sensor.Key == fmt.Sprintf("%08x", record.Key.Key) && sensor.Variant == 1 && sensor.Index == record.Key.Index {
						groups[sensor.Name] = feedbackSquadCounts(t, record.initialSensorRecord)
						if fields[5].Present && fields[6].Present {
							trial.publishedCohorts[sensor.Name] = [2]uint64{fields[5].Value, fields[6].Value}
						}
						if fields[12].Present && fields[13].Present {
							trial.publishedRoutes[sensor.Name] = [2]uint64{fields[12].Value, fields[13].Value}
						}
						break
					}
				}
			}
		}
	}
	return actors, groups
}

func TestWorldsGraveAVRuntimeLedger(t *testing.T) {
	trial := newWorldsGraveAVTrial(t)
	var steps []map[string]any
	record := func(label string, index int32) {
		t.Helper()
		actors, groups := trial.publication(t, index)
		state := trial.activity.game.Snapshot().State
		steps = append(steps, map[string]any{"id": label, "phase": state["phase"], "actors": actors, "groups": groups, "step_index": trial.serial})
	}
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "route-1", 8)
	trial.enter(t, "wisdom", 104)
	trial.send(t, "strike.trigger", map[string]any{"name": "wisdom-landing"})
	record("hall-first-room", 104)
	trial.send(t, "strike.trigger", map[string]any{"name": "wisdom-bridge"})
	record("hall-bridge", 104)
	trial.enter(t, "circle", 40)
	trial.send(t, "strike.trigger", map[string]any{"name": "knight-near"})
	record("circle-before-key", 40)
	trial.destroy(t, "kranox")
	trial.send(t, "strike.pickup", map[string]any{"name": "key", "trusted": true, "target": worldsGraveKeyToken, "mapBubble": 5, "serial": 41})
	trial.enter(t, "grave", 88)
	trial.send(t, "strike.trigger", map[string]any{"name": "entry-thrall"})
	trial.clear(t, "sq_m3_thrall_intro", []int{1, 1, 1, 0, 0, 0, 0, 0})
	trial.send(t, "strike.trigger", map[string]any{"name": "grave-objective"})
	trial.send(t, "strike.trigger", map[string]any{"name": "strength-music"})
	record("grave-before-console", 88)
	trial.send(t, "strike.interaction", map[string]any{"name": "console"})
	record("defense-one", 88)
	// Keep both old and newly source-qualified inputs in the frozen driver.
	trial.clear(t, "sq_m3_thrall_intro", []int{1, 1, 1, 0, 0, 0, 0, 0})
	for _, name := range []string{"pool-thrall-a", "pool-thrall-b", "pool-thrall-c", "pool-thrall-d"} {
		trial.destroy(t, name)
	}
	record("defense-two", 88)
	trial.clear(t, "sq_m3_push_a_c", []int{2, 1})
	record("defense-three", 88)
	trial.clear(t, "sq_m3_push_b_a", []int{1})
	trial.clear(t, "sq_m3_push_b_c", []int{1})
	for _, name := range []string{"late-cleaver-1", "late-cleaver-2"} {
		trial.destroy(t, name)
	}
	record("terminal", 88)
	if trial.activity.game.Snapshot().State["completed"] != true {
		t.Fatal("qualified full-flow inputs did not complete", trial.activity.game.Snapshot().State)
	}
	var emissions []map[string]any
	for _, row := range trial.Observations() {
		if row.Key.Key != worldsGraveHelper {
			continue
		}
		emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", row.Key.Key, row.Key.Index), "marker": row.State.Marker, "arguments": row.State.Arguments, "start_tick": row.State.StartTick, "refresh": row.Refresh, "clock_kind": "unregistered_contract_clock"})
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "registered_script_projector_selected_writer", "steps": steps, "presentation_emissions": emissions, "limits": []string{"Admitted decoder-boundary gameplay premises; no native movement or audible acceptance", "Contract steps have no source-video clock registration"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
}

func worldsGraveAVConsole(t *testing.T, owners ...uint64) *worldsGraveAVTrial {
	t.Helper()
	trial := newWorldsGraveAVTrial(t, owners...)
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "route-1", 8)
	trial.enter(t, "circle", 40)
	trial.destroyCurrent(t, "kranox")
	trial.send(t, "strike.pickup", map[string]any{"name": "key", "trusted": true, "target": worldsGraveKeyToken, "mapBubble": 5, "serial": 17})
	trial.enter(t, "grave", 88)
	return trial
}

func (trial *worldsGraveAVTrial) actor(t *testing.T, name string) ActorSensorState {
	t.Helper()
	for _, actor := range worldsGraveFixedActors {
		if actor.ID != name {
			continue
		}
		scene, err := destinationPackageScene("worlds-grave", actor.Map*8)
		if err != nil {
			t.Fatal(err)
		}
		sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", actor.Registry), actor.Name, 2)
		if err != nil {
			t.Fatal(err)
		}
		state, ok := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{actor.Registry, 2, sensor.Index}].(ActorSensorState)
		if !ok || state.Generation == nil || *state.Generation == 0 {
			t.Fatal("fixed actor lacks a published allocation", name, state)
		}
		return state
	}
	t.Fatal("unknown fixed actor", name)
	return ActorSensorState{}
}

func (trial *worldsGraveAVTrial) destroyCurrent(t *testing.T, name string) {
	t.Helper()
	state := trial.actor(t, name)
	if !state.Enabled {
		t.Fatal("cannot destroy an unearned actor", name)
	}
	generation := *state.Generation
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": generation, "authorityGeneration": generation, "bodyVitality": 14, "retired": false})
	trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": generation, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": generation, "authorityGeneration": generation, "bodyVitality": 0, "retired": true})
}

func (trial *worldsGraveAVTrial) clearPublished(t *testing.T, name string) {
	t.Helper()
	scene, err := destinationPackageScene("worlds-grave", 88)
	if err != nil {
		t.Fatal(err)
	}
	sensor, err := scene.sensorNamed("7da1d578", name, 1)
	if err != nil {
		t.Fatal(err)
	}
	state := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{worldsGraveRoom, 1, sensor.Index}].(SquadSensorState)
	if state.Generation == nil || *state.Generation == 0 || state.DesiredMemberCounts == nil {
		t.Fatal("missing allocated source cohort", name, state)
	}
	counts := make([]int, len(*state.DesiredMemberCounts))
	for i, count := range *state.DesiredMemberCounts {
		counts[i] = int(count)
	}
	trial.send(t, "strike.squad", map[string]any{"name": name, "generation": *state.Generation, "authorityGeneration": *state.Generation, "quota": counts, "consumedByTemplate": counts})
}

func (trial *worldsGraveAVTrial) sequence(t *testing.T, index int, marker uint8, mask uint32, previous *SequenceSensorState) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.publication(t, trial.sessions[1].restorationWire().current.Index)
	for _, row := range trial.Observations()[mark:] {
		if row.Key != (StorySensorKey{worldsGraveHelper, 5, index}) {
			continue
		}
		state := row.State
		if state.Marker != marker || marker == 0 && state.StartTick < 0 || index == 1 && marker == 0 && !reflect.DeepEqual(state.Arguments, []uint32{mask}) || marker == SequenceStoppedMarker && state.StartTick != -1 {
			t.Fatal("wrong actual presentation authority", row)
		}
		if previous != nil && state.StartTick != previous.StartTick {
			t.Fatal("retained presentation changed activation age", previous, state)
		}
		return state
	}
	t.Fatal("actual writer omitted presentation controller", index)
	return SequenceSensorState{}
}

func worldsGraveAVResume(t *testing.T, trial *worldsGraveAVTrial) {
	t.Helper()
	trial.activity.mu.Lock()
	err := trial.activity.policy.Mission.Resume(trial.ctx, trial.activity, "worlds-grave-av-resume")
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("real mission resume", err)
	}
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = worldsGraveSelection.ActivityHash
	runtime, err := game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	trial.activity.game = runtime
	trial.enter(t, "grave", 88)
}

func TestWorldsGraveAVRetailBubbleRearmChangesMaskAtRetainedAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		retail := loadRetailPresentationSegment(t, "earth-moon-july-brackets.json", "worlds-grave-terminal")
		player := laterEarthMoonRetailInput(t, retail, "s0:c1:f8397:i5436:o624369")
		interact := laterEarthMoonRetailInput(t, retail, "s0:c1:f8465:i5453:o632422")
		bubble := laterEarthMoonRetailInput(t, retail, "s0:c1:f8487:i5460:o633190")
		before := laterEarthMoonRetailAnchor(t, retail, worldsGraveHelper, 1, 8409)
		after := laterEarthMoonRetailAnchor(t, retail, worldsGraveHelper, 1, 8496)
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "worlds-grave", Selection: worldsGraveSelection, Scenes: map[int]int32{1: 88, 2: 88}, SensorEpochs: map[int]byte{1: 1},
			OwnerCharacterKey: laterEarthMoonRetailOwner(t, interact),
			CutoffState:       map[string]any{"phase": "console", "keyEarned": true, "scene": "", "sceneEpoch": 1, "needsRestore": true, "sceneToRestore": "grave"},
			CutoffEvidence:    []string{player.ID, "Original map11 player and enabled console; independent original15-to31 music bracket"}, OriginUS: player.TimestampUS,
		})
		trial.Input(t, 1, player)
		trial.AdvanceTo(t, before.TimestampUS)
		prior := trial.PriorSequence(t, 1, before)
		triggerKey := StorySensorKey{worldsGraveRoom, 29, 69}
		initial := trial.sessions[1].selectedCore.MissionAuthority[triggerKey].(TriggerInitialState)
		if !initial.Enabled {
			t.Fatal("native already-enabled bubble trigger became cold-disabled")
		}
		mark := trial.Mark()
		trial.Input(t, 1, interact)
		for _, row := range trial.Observations()[mark:] {
			if row.Key == prior.Key && !row.Refresh {
				t.Fatal("Ghost ACK prematurely changed music", row)
			}
		}
		rearmed := trial.sessions[1].selectedCore.MissionAuthority[triggerKey].(TriggerInitialState)
		if !rearmed.Enabled || rearmed.ActivationTick <= initial.ActivationTick {
			t.Fatal("fresh defense admission did not rearm the enabled trigger", initial, rearmed)
		}
		mark = trial.Mark()
		trial.Input(t, 2, bubble)
		trial.AssertNone(t, mark, prior.Key)
		trial.Input(t, 1, bubble)
		trial.Assert(t, mark, []StorySensorKey{prior.Key}, after)
		for _, row := range trial.Observations()[mark:] {
			if row.Key == prior.Key {
				assertRetailPresentationRetainedAge(t, prior, row)
			}
		}
		mark = trial.Mark()
		trial.Input(t, 1, bubble)
		trial.AssertNone(t, mark, prior.Key)
		// The independent announcement is a different controller and source:
		// F5:16 sourced by F44:35 precedes this report. It is not helper17.
		announcement := laterEarthMoonRetailAnchor(t, retail, worldsGraveMission, 16, 8485)
		if announcement.Authority.Source != (retailPresentationResource{"952f313e", 44, 35}) || announcement.FrameOrder >= bubble.FrameOrder || before.Authority.StartTick != after.Authority.StartTick {
			t.Fatal("original announcement/order/retained clock evidence changed")
		}
		// Continue the original native stream into the source pool cohort. The
		// recorded generation1 matches the freshly published actor allocation;
		// these sparse C06 bodies are neither rewritten nor script substitutes.
		formation := laterEarthMoonRetailInput(t, retail, "s0:c1:f8502:i5464:o633510")
		vitality := laterEarthMoonRetailInput(t, retail, "s0:c1:f8502:i5465:o633619")
		trial.Input(t, 1, formation)
		trial.Input(t, 1, vitality)
		actors, _ := trial.activity.game.Snapshot().State["actors"].(map[string]any)
		actor, _ := actors["pool-thrall-a"].(map[string]any)
		if actor["generation"] != float64(1) || actor["authorityGeneration"] != float64(1) || actor["bodyVitality"] != nil || actor["retired"] != false || actor["sequence"] != float64(3) {
			t.Fatal("original sparse formation failed admission or invented an absent BODY", actor)
		}
		trial.Input(t, 1, vitality)
		if trial.activity.game.Snapshot().State["defenseWave"] != float64(1) {
			t.Fatal("positive/duplicate native vitality skipped the pool lifecycle")
		}
	})
}

func TestWorldsGraveAVWriterSeparatesEntryPoolAndLateFixedPair(t *testing.T) {
	trial := worldsGraveAVConsole(t)
	actors, groups := trial.publication(t, 88)
	if actors["pool-thrall-a"] || actors["late-cleaver-1"] || len(groups["sq_m3_thrall_intro"]) != 0 && groups["sq_m3_thrall_intro"][0] != 0 {
		t.Fatal("arrival borrowed a future defense or tunnel cohort", actors, groups)
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "entry-thrall", "epoch": -1})
	trial.send(t, "strike.trigger", map[string]any{"name": "defense-music"})
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "entry-thrall"})
	_, groups = trial.publication(t, 88)
	if !reflect.DeepEqual(groups["sq_m3_thrall_intro"], []int16{1, 1, 1, 0, 0, 0, 0, 0}) {
		t.Fatal("owned tunnel approach did not allocate its own demand", groups)
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "strength-music"})
	started := trial.sequence(t, 1, 0, 15, nil)
	trial.send(t, "strike.interaction", map[string]any{"name": "console"})
	trial.sequence(t, 1, 0, 15, &started)
	_, groups = trial.publication(t, 88)
	if !reflect.DeepEqual(groups["sq_m3_rear"], []int16{3, 1}) {
		t.Fatal("fresh Ghost ACK omitted source-captured concurrent rear demand", groups)
	}
	rearIdentity := trial.publishedCohorts["sq_m3_rear"]
	trial.destroy(t, "late-cleaver-1") // Future source identity earns no terminal.
	trial.clearPublished(t, "sq_m3_thrall_intro")
	if trial.activity.game.Snapshot().State["defenseWave"] != float64(1) {
		t.Fatal("optional tunnel quota advanced pool defense")
	}
	actors, _ = trial.publication(t, 88)
	for _, name := range []string{"pool-thrall-a", "pool-thrall-b", "pool-thrall-c", "pool-thrall-d"} {
		if !actors[name] {
			t.Fatal("pool fixed actor missing", name)
		}
		trial.destroyCurrent(t, name)
	}
	if trial.activity.game.Snapshot().State["defenseWave"] != float64(2) {
		t.Fatal("current pool terminal set did not advance defense")
	}
	_, groups = trial.publication(t, 88)
	if !reflect.DeepEqual(groups["sq_m3_rear"], []int16{3, 1}) {
		t.Fatal("pool progression retired optional rear survivors")
	}
	trial.clearPublished(t, "sq_m3_push_a_c")
	actors, _ = trial.publication(t, 88)
	if !actors["late-cleaver-1"] || !actors["late-cleaver-2"] {
		t.Fatal("third defense omitted the distinct side-stair Cleavers", actors)
	}
	trial.clearPublished(t, "sq_m3_push_b_a")
	trial.clearPublished(t, "sq_m3_push_b_c")
	trial.destroyCurrent(t, "late-cleaver-1")
	if trial.activity.game.Snapshot().State["completed"] == true {
		t.Fatal("single Cleaver/old future report skipped the remaining fixed actor")
	}
	trial.destroyCurrent(t, "late-cleaver-2")
	if trial.activity.game.Snapshot().State["completed"] != true {
		t.Fatal("earned final defense did not complete")
	}
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
	_, groups = trial.publication(t, 88)
	if !reflect.DeepEqual(groups["sq_m3_rear"], []int16{0, 0}) || trial.publishedCohorts["sq_m3_rear"] != rearIdentity {
		t.Fatal("completion did not stop rear demand without replacing allocation", groups, rearIdentity, trial.publishedCohorts)
	}
	_, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	receipt, found, err := trial.main.server.Store.ActivityAwardReceipt(t.Context(), trial.activity.id, "mission-complete", character.ID)
	if err != nil || !found || receipt.ActivityHash != worldsGraveSelection.ActivityHash || len(receipt.Items) != 0 || !reflect.DeepEqual(receipt.CompletedHistory, []int{57}) {
		t.Fatal("actual completion drain lost normal identity/history/no-item reward", receipt, found, err)
	}
	if len(receipt.Progressions) != 2 || receipt.Progressions[0].Slot != 3 || receipt.Progressions[0].Amount != 2000 || receipt.Progressions[1].Slot != 5 || receipt.Progressions[1].Amount != 2000 {
		t.Fatal("completion changed independently preserved normal XP policy", receipt.Progressions)
	}
	if len(trial.activity.game.Snapshot().Pending) != 0 {
		t.Fatal("completion stopped before pending reward/quest commands drained")
	}
}

func TestWorldsGraveAVWriterResumeRetainsCurrentActorsCohortsAndMusic(t *testing.T) {
	trial := worldsGraveAVConsole(t)
	trial.send(t, "strike.trigger", map[string]any{"name": "entry-thrall"})
	trial.send(t, "strike.trigger", map[string]any{"name": "strength-music"})
	trial.send(t, "strike.interaction", map[string]any{"name": "console"})
	trial.send(t, "strike.trigger", map[string]any{"name": "defense-music"})
	started := trial.sequence(t, 1, 0, 31, nil)
	actor := trial.actor(t, "pool-thrall-a")
	cohort := trial.publishedCohorts["sq_m3_thrall_intro"]
	rear := trial.publishedCohorts["sq_m3_rear"]
	triggerKey := StorySensorKey{worldsGraveRoom, 29, 69}
	trigger := trial.sessions[1].selectedCore.MissionAuthority[triggerKey].(TriggerInitialState)
	trial.destroyCurrent(t, "pool-thrall-b")
	worldsGraveAVResume(t, trial)
	trial.sequence(t, 1, 0, 31, &started)
	if *trial.actor(t, "pool-thrall-a").Generation != *actor.Generation || trial.publishedCohorts["sq_m3_thrall_intro"] != cohort {
		t.Fatal("Resume replaced a surviving actor or cohort allocation")
	}
	if trial.publishedCohorts["sq_m3_rear"] != rear {
		t.Fatal("Resume replaced surviving rear cohort", rear, trial.publishedCohorts)
	}
	if trial.actor(t, "pool-thrall-b").Enabled {
		t.Fatal("Resume resurrected an earned terminal")
	}
	if trial.sessions[1].selectedCore.MissionAuthority[triggerKey].(TriggerInitialState) != trigger {
		t.Fatal("ordinary restoration rearmed the native trigger")
	}
	for _, name := range []string{"pool-thrall-a", "pool-thrall-c", "pool-thrall-d"} {
		trial.destroyCurrent(t, name)
	}
	if trial.activity.game.Snapshot().State["defenseWave"] != float64(2) {
		t.Fatal("resumed encounter could not continue")
	}
	trial.clearPublished(t, "sq_m3_push_a_c")
	trial.sequence(t, 1, 0, 31, &started)
	late := trial.actor(t, "late-cleaver-1")
	worldsGraveAVResume(t, trial)
	trial.sequence(t, 1, 0, 31, &started)
	if *trial.actor(t, "late-cleaver-1").Generation != *late.Generation {
		t.Fatal("later-phase resume replaced the fixed actor")
	}
}

func TestWorldsGraveAVWriterPendingWipeCancellationDepartureAndCommittedRetry(t *testing.T) {
	trial := worldsGraveAVConsole(t)
	trial.send(t, "strike.trigger", map[string]any{"name": "strength-music"})
	trial.send(t, "strike.interaction", map[string]any{"name": "console"})
	trial.send(t, "strike.trigger", map[string]any{"name": "defense-music"})
	started := trial.sequence(t, 1, 0, 31, nil)
	allocated := *trial.actor(t, "pool-thrall-a").Generation
	wipe := func() {
		state := trial.activity.game.Snapshot().State
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "grave", "phase": state["phase"], "index": 88, "epoch": state["sceneEpoch"]}})
	}
	wipe()
	trial.sequence(t, 1, 0, 31, &started)
	trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
	trial.sequence(t, 1, 0, 31, &started)
	trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
	trial.sequence(t, 1, 0, 31, &started)
	if *trial.actor(t, "pool-thrall-a").Generation != allocated {
		t.Fatal("cancelled proposal replaced live population")
	}
	trial.enter(t, "route-1", 8)
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
	trial.enter(t, "grave", 88)
	resumed := trial.sequence(t, 1, 0, 31, nil)
	if resumed.StartTick <= started.StartTick {
		t.Fatal("committed departure failed to release the prior music occurrence")
	}
	wipe()
	trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": trial.activity.game.Snapshot().State["sceneEpoch"].(float64) + 1})
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
	actors, _ := trial.publication(t, 88)
	state := trial.activity.game.Snapshot().State
	if state["phase"] != "console" || state["ghostDeployed"] != false || actors["pool-thrall-a"] || actors["late-cleaver-1"] {
		t.Fatal("committed retry retained a later defense", state, actors)
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "defense-music"})
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
	trial.send(t, "strike.interaction", map[string]any{"name": "console"})
	if *trial.actor(t, "pool-thrall-a").Generation <= allocated {
		t.Fatal("retry did not allocate a new fixed actor generation")
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "defense-music", "epoch": -1})
	trial.sequence(t, 1, SequenceStoppedMarker, 0, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "defense-music"})
	trial.sequence(t, 1, 0, 31, nil)
}

func TestWorldsGraveAVWriterTravelUsesOwnedApproachesAndFiniteSpeech(t *testing.T) {
	trial := newWorldsGraveAVTrial(t)
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "route-1", 8)
	// This admitted-cutoff fixture skips the actual native startup. The
	// independent original-input test owns its five positive activations.
	trial.sequence(t, 3, SequenceStoppedMarker, 0, nil)
	trial.enter(t, "wisdom", 104)
	_, groups := trial.publication(t, 104)
	if len(groups["sq_landing_wizard"]) != 0 && groups["sq_landing_wizard"][0] != 0 {
		t.Fatal("Hall population started before its owned approach")
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "wisdom-landing", "epoch": -1})
	trial.sequence(t, 5, SequenceStoppedMarker, 0, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "wisdom-landing"})
	trial.sequence(t, 5, SequenceStoppedMarker, 0, nil)
	identity := trial.publishedCohorts["sq_landing_wizard"]
	trial.send(t, "strike.trigger", map[string]any{"name": "wisdom-landing"})
	trial.sequence(t, 5, SequenceStoppedMarker, 0, nil)
	if trial.publishedCohorts["sq_landing_wizard"] != identity {
		t.Fatal("duplicate approach restarted the finite Hall cohort")
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "wisdom-bridge"})
	trial.sequence(t, 6, SequenceStoppedMarker, 0, nil)
	_, groups = trial.publication(t, 104)
	for _, name := range []string{"sq_landing_wizard", "sq_landing_trooper", "sq_hub_wizard", "sq_hub_trooper", "sq_bridge_wizard", "sq_bridge_thrall", "sq_bridge_trooper", "sq_bridge_nightmask"} {
		if len(groups[name]) == 0 || groups[name][0] != 1 {
			t.Fatal("source-qualified Hall cohort missing", name, groups)
		}
	}
	// No unsupported full-Hall clear gate is imposed on the route onward.
	trial.enter(t, "circle", 40)
	trial.send(t, "strike.trigger", map[string]any{"name": "knight-near"})
	trial.sequence(t, 9, SequenceStoppedMarker, 0, nil)
	trial.destroyCurrent(t, "kranox")
	trial.send(t, "strike.pickup", map[string]any{"name": "key", "trusted": true, "target": worldsGraveKeyToken, "mapBubble": 5, "serial": 19})
	trial.enter(t, "grave", 88)
	trial.sequence(t, 12, 0, 0, nil)
	trial.sequence(t, 13, SequenceStoppedMarker, 0, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "grave-objective", "observationEpoch": -1})
	trial.sequence(t, 13, SequenceStoppedMarker, 0, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "grave-objective"})
	grave := trial.sequence(t, 13, 0, 0, nil)
	worldsGraveAVResume(t, trial)
	trial.sequence(t, 13, 0, 0, &grave)
	trial.sequence(t, 3, SequenceStoppedMarker, 0, nil)
	mark := trial.Mark()
	trial.send(t, "strike.trigger", map[string]any{"name": "grave-objective"})
	for _, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{worldsGraveHelper, 5, 13}) && !row.Refresh {
			t.Fatal("observer replacement replayed finite grave narration")
		}
	}
}

func TestWorldsGraveAVSourceApproachesKeepDistinctSpatialScopes(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261022-worlds-grave-av/source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Controllers []struct {
			Key             string
			Variant, Index  int
			SourceResources []string `json:"source_resources"`
		}
		Definitions map[string]struct {
			Volumes []struct {
				Key              string
				Minimum, Maximum [3]float64
			}
		}
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	wanted := map[string]string{
		"61b7ee6b:20": "61b7ee6b:58:34", "61b7ee6b:21": "61b7ee6b:58:35",
		"7da1d578:69": "7da1d578:55:127", "7da1d578:70": "7da1d578:58:120", "7da1d578:72": "7da1d578:58:122",
	}
	for _, controller := range source.Controllers {
		key := fmt.Sprintf("%s:%d", controller.Key, controller.Index)
		if target, ok := wanted[key]; ok && controller.Variant == 29 {
			if !reflect.DeepEqual(controller.SourceResources, []string{target}) {
				t.Fatal("trigger borrowed another source volume/bubble", key, controller.SourceResources)
			}
			delete(wanted, key)
		}
	}
	if len(wanted) != 0 {
		t.Fatal("independent source supplement omitted approach", wanted)
	}
	volumes := map[string][2][3]float64{}
	for _, definition := range source.Definitions {
		for _, volume := range definition.Volumes {
			volumes[volume.Key] = [2][3]float64{volume.Minimum, volume.Maximum}
		}
	}
	entry, objective := volumes["7da1d578:58:120"], volumes["7da1d578:58:122"]
	first, bridge := volumes["61b7ee6b:58:34"], volumes["61b7ee6b:58:35"]
	if entry[1][0] >= 137 || objective[0][0] <= 222 || first[1][0] >= bridge[0][0] {
		t.Fatal("tunnel/objective or first/bridge Hall approaches lost independent spatial separation", entry, objective, first, bridge)
	}
}

func TestWorldsGraveAVLegacyCompletedAdmissionDoesNotInventPresentation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		retail := loadRetailPresentationSegment(t, "earth-moon-july-brackets.json", "worlds-grave-terminal")
		player := laterEarthMoonRetailInput(t, retail, "s0:c1:f8397:i5436:o624369")
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "worlds-grave", Selection: worldsGraveSelection, Scenes: map[int]int32{1: 88, 2: 88}, SensorEpochs: map[int]byte{1: 1},
			CutoffState:    map[string]any{"phase": "mission_complete", "completed": true, "keyEarned": true, "ghostDeployed": true, "defenseWave": 3},
			CutoffEvidence: []string{"Legacy completed-journal negative; no historical finite cue or new music-mask proof"}, OriginUS: player.TimestampUS,
		})
		mark := trial.Mark()
		trial.Input(t, 1, player)
		trial.Dispatch(t, game.Event{ID: "legacy-grave-observer", Type: "strike.observation.restarted"})
		trial.AssertNone(t, mark, laterEarthMoonRetailScope(worldsGraveHelper, 17)...)
		trial.Refresh(t, 1)
		for _, row := range trial.Observations()[mark:] {
			if row.Key.Key == worldsGraveHelper && (row.State.Marker != SequenceStoppedMarker || row.State.StartTick != -1) {
				t.Fatal("legacy completion gained a new finite ending/travel/music occurrence", row)
			}
		}
	})
}

func TestWorldsGraveAVNativeRearDemandAndPoolRoutingDecodeBias(t *testing.T) {
	retail := loadRetailPresentationSegment(t, "earth-moon-july-brackets.json", "worlds-grave-terminal")
	records := map[int]initialSensorRecord{}
	for _, output := range retail.OriginalOutputs {
		body := retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID)
		stream, err := parseSensorInitializationRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key.Key != worldsGraveRoom || record.Key.Variant != 1 || record.Key.Index != 30 && record.Key.Index != 41 {
				continue
			}
			if output.FrameOrder != 8500 {
				t.Fatal("bounded earliest authority scope changed", output.ID, record.Key)
			}
			records[record.Key.Index] = record.initialSensorRecord
		}
	}
	trial := worldsGraveAVConsole(t)
	trial.send(t, "strike.squad", map[string]any{"name": "sq_m3_rear", "generation": 1, "authorityGeneration": 1, "quota": []int{3, 1}, "consumedByTemplate": []int{3, 1}})
	trial.send(t, "strike.interaction", map[string]any{"name": "console"})
	_, groups := trial.publication(t, 88)
	if !reflect.DeepEqual(groups["sq_m3_rear"], []int16{3, 1}) {
		t.Fatal("pre-Ghost rear report pre-earned an optional clear")
	}
	for _, test := range []struct {
		index                      int
		rawSelector, rawAttachment uint64
	}{{30, 6, 4}, {41, 8, 6}} {
		record, exists := records[test.index]
		if !exists {
			t.Fatal("original full S05 omitted source cohort", test.index)
		}
		r := newBubbleReader(record.Data)
		r.bit()
		if !r.bit() {
			t.Fatal("original authority absent")
		}
		fields, err := scanSelectedSchemaState(r, 0x8080071e, -1, 0, true)
		if err != nil || !fields[12].Present || fields[12].Value != test.rawSelector || !fields[13].Present || fields[13].Value != test.rawAttachment {
			t.Fatal("independent encoded routing changed", fields, err)
		}
		state := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{worldsGraveRoom, 1, test.index}].(SquadSensorState)
		// Both native fields encode -1 as0. Generic schema spans deliberately
		// retain encoded scalars; typed commands must remove this +1 bias.
		if state.Unknown68 == nil || *state.Unknown68 != int32(test.rawSelector)-1 || state.ObjectiveAttachment == nil || *state.ObjectiveAttachment != int32(test.rawAttachment)-1 {
			t.Fatalf("writer did not decode routing bias for F1:%d; expected typed%d/%d", test.index, test.rawSelector-1, test.rawAttachment-1)
		}
		name := "sq_m3_thrall_a"
		if test.index == 30 {
			name = "sq_m3_rear"
		}
		if trial.publishedRoutes[name] != [2]uint64{test.rawSelector, test.rawAttachment} {
			t.Fatal("actual encoded writer differs from native routing fields", name, trial.publishedRoutes[name], test.rawSelector, test.rawAttachment)
		}
		if test.index == 30 {
			if !reflect.DeepEqual(feedbackSquadCounts(t, record), []int16{3, 1}) || !fields[5].Present || fields[5].Value != 1 {
				t.Fatal("original explicit rear demand/generation changed", fields)
			}
		} else if fields[3].Present || fields[5].Present || fields[6].Present {
			t.Fatal("sparse pool update became invented demand/generation/seed", fields)
		}
	}
}
