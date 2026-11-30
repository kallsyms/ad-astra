package bap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"

	"testing"

	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The complete registered policy, projection and selected writer run below.
// Gameplay events are admitted decoder-boundary premises, not retail packets
// or a claim that the client traversed the physical room.
type darkBeyondAVTrial struct {
	*retailPresentationTrial
	serial           int
	publishedCohorts map[string][2]uint64
	publishedRoutes  map[string][2]uint64
}

func newDarkBeyondAVTrial(t *testing.T, owners ...uint64) *darkBeyondAVTrial {
	t.Helper()
	var owner uint64
	if len(owners) != 0 {
		owner = owners[0]
	}
	trial := &darkBeyondAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "dark-beyond", Selection: moonDarkBeyondActivity, OwnerCharacterKey: owner, Scenes: map[int]int32{1: 8, 2: 48},
	})}
	trial.activity.startedAt = time.Now()
	// Original retired488 + playable constructor535 establish this post-intro
	// boundary. The separate unchanged startup regression runs original554/561/576.
	if startup := trial.sessions[1].selectedCore.Startup; startup != nil {
		startup.Complete = true
	}
	// Full completion needs the normal persisted launch identity, which the
	// bounded presentation fixture ordinarily omits.
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	snapshot.ActivityHash = moonDarkBeyondActivity.ActivityHash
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

func (trial *darkBeyondAVTrial) send(t *testing.T, kind string, values map[string]any) {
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
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: fmt.Sprintf("dark-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.drain(trial.ctx); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

func (trial *darkBeyondAVTrial) enter(t *testing.T, name string, index int32) {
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
	if trial.activity.game.Snapshot().State["scene"] != name && trial.activity.game.Snapshot().State["completed"] != true {
		t.Fatal("fresh Started did not admit source scene", name, trial.activity.game.Snapshot().State)
	}
}

func (trial *darkBeyondAVTrial) clear(t *testing.T, name string, counts []int) {
	t.Helper()
	trial.send(t, "strike.squad", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "quota": counts, "consumedByTemplate": counts})
}

func (trial *darkBeyondAVTrial) destroy(t *testing.T, name string) {
	t.Helper()
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func (trial *darkBeyondAVTrial) publication(t *testing.T, index int32) (map[string]bool, map[string][]int16) {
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
	scene, err := destinationPackageScene("moon", index)
	if err != nil {
		t.Fatal(err)
	}
	actorNames := map[StorySensorKey]string{}
	for _, actor := range darkBeyondFixedActors {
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
			if (record.Key.Key != darkBeyondAccelerator && record.Key.Key != darkBeyondTemple) || record.Bits <= 2 {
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

const darkBeyondHelper uint32 = 0xd66ce681

func (trial *darkBeyondAVTrial) native(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	s := trial.sessions[1]
	if err := s.handleSelectedAccount(trial.ctx, Plaintext{Payload: request.Marshal()}); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal("native movie input", err)
	}
	if err := s.flushSelectedAccountPublication(trial.ctx, s.selectedCore); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

func (trial *darkBeyondAVTrial) guardianMovie(t *testing.T) {
	t.Helper()
	s := trial.sessions[1]
	join := NewSelectedAccountRequest(s.serviceToken, SAKind06, nil, 0)
	state := trial.activity.cinematic
	if state == nil || state.playing || trial.activity.game.Snapshot().State["guardianMovieRetired"] == true {
		t.Fatal("Guardian movie bypassed its own admission", state)
	}
	admit := func(target WorldLoadReference) {
		trial.native(t, movieCurrentRequest(join, target.Index, target.Hash))
		trial.native(t, startupPlayerRequest(t, join, target.Index>>3, 1, true, true))
		trial.native(t, startupLoadRequest(join, 3, target))
		trial.native(t, startupLoadRequest(join, 0, target))
		trial.activity.mu.Lock()
		err := trial.activity.drain(trial.ctx)
		trial.activity.mu.Unlock()
		if err != nil && !errors.Is(err, errStoryStreamPending) {
			t.Fatal(err)
		}
	}
	admit(state.definition.Scene)
	if !state.playing || state.movie.Revision != cinematicStartRevision {
		t.Fatal("movie never activated", state)
	}
	trial.native(t, cinematicRequest(t, join, IncidentCinematicRetired, 31, state.owner, state.key))
	if state.completed {
		t.Fatal("movie retirement skipped playable return admission")
	}
	admit(*state.definition.Return)
	trial.native(t, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
	if !state.completed || trial.activity.game.Snapshot().State["guardianMovieRetired"] != true {
		t.Fatal("qualified movie return did not reach Hive", state, trial.activity.game.Snapshot().State)
	}
}

func TestDarkBeyondAVRuntimeLedger(t *testing.T) {
	trial := newDarkBeyondAVTrial(t)
	var steps []map[string]any
	record := func(label string, index int32) {
		t.Helper()
		actors, groups := trial.publication(t, index)
		steps = append(steps, map[string]any{"id": label, "phase": trial.activity.game.Snapshot().State["phase"], "actors": actors, "groups": groups, "step_index": trial.serial})
	}
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "accelerator", 8)
	trial.send(t, "strike.trigger", map[string]any{"name": "accelerator-objective"})
	trial.send(t, "strike.trigger", map[string]any{"name": "accelerator-enter"})
	record("before-accelerator-scan", 8)
	trial.send(t, "strike.interaction", map[string]any{"name": "accelerator-scan"})
	record("defense-one", 8)
	trial.clear(t, "sq_drop_initial", []int{3, 1})
	record("defense-two", 8)
	trial.clear(t, "sq_drop_d", []int{3, 1, 1, 1})
	trial.send(t, "strike.trigger", map[string]any{"name": "accelerator-exit"})
	record("accelerator-complete", 8)
	trial.enter(t, "anchor", 48)
	trial.send(t, "strike.interaction", map[string]any{"name": "anchor-scan"})
	record("anchor-complete", 48)
	trial.enter(t, "temple", 24)
	trial.send(t, "strike.trigger", map[string]any{"name": "temple-approach"})
	trial.send(t, "strike.trigger", map[string]any{"name": "temple-objective"})
	trial.send(t, "strike.trigger", map[string]any{"name": "guardian-down"})
	record("before-guardian", 24)
	trial.send(t, "strike.interaction", map[string]any{"name": "dead-guardian"})
	trial.guardianMovie(t)
	record("earned-hive", 24)
	for _, name := range []string{"gate-knight", "gate-acolyte-a", "gate-acolyte-b", "gate-acolyte-c", "gate-thrall-a", "gate-thrall-b", "gate-thrall-c"} {
		trial.destroy(t, name)
	}
	record("earned-wizard", 24)
	trial.send(t, "strike.trigger", map[string]any{"name": "wizard-near"})
	trial.clear(t, "sq_court_low_b", []int{3, 1})
	trial.destroy(t, "vurok")
	record("wizard-cleared", 24)
	trial.send(t, "strike.interaction", map[string]any{"name": "final-ghost"})
	record("completed", 24)
	if trial.activity.game.Snapshot().State["completed"] != true {
		t.Fatal("full flow did not complete", trial.activity.game.Snapshot().State)
	}
	var emissions []map[string]any
	for _, row := range trial.Observations() {
		if row.Key.Key != darkBeyondHelper {
			continue
		}
		emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", row.Key.Key, row.Key.Index), "marker": row.State.Marker, "arguments": row.State.Arguments, "start_tick": row.State.StartTick, "refresh": row.Refresh, "clock_kind": "unregistered_contract_clock"})
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "registered_script_projector_selected_writer", "steps": steps, "presentation_emissions": emissions, "limits": []string{"Post-intro native cutoff retired488/constructor535; unchanged separate startup regression covers9to8 and25ticks", "Typed decoder-boundary combat/interaction premises; real native middle movie Current/load/retirement/return", "Synthetic contract clock is not registered to either video; no audible acceptance"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
}

func (trial *darkBeyondAVTrial) sequence(t *testing.T, index int, marker uint8, mask uint32, previous *SequenceSensorState) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.publication(t, trial.sessions[1].restorationWire().current.Index)
	for _, row := range trial.Observations()[mark:] {
		if row.Key != (StorySensorKey{darkBeyondHelper, 5, index}) {
			continue
		}
		state := row.State
		if state.Marker != marker || marker == 0 && state.StartTick < 0 || marker == 0 && (index == 1 || index == 2) && !reflect.DeepEqual(state.Arguments, []uint32{mask}) || marker == SequenceStoppedMarker && state.StartTick != -1 {
			t.Fatal("wrong actual sequence authority", row)
		}
		if previous != nil && state.StartTick != previous.StartTick {
			t.Fatal("restoration changed activation age", previous, state)
		}
		return state
	}
	t.Fatal("actual writer omitted expected sequence", index)
	return SequenceSensorState{}
}

func (trial *darkBeyondAVTrial) actor(t *testing.T, name string) ActorSensorState {
	t.Helper()
	for _, actor := range darkBeyondFixedActors {
		if actor.ID != name {
			continue
		}
		key, err := (storySensorCommand{Registry: actor.Registry, Family: 2, Name: actor.Name}).sensorKey("moon")
		if err != nil {
			t.Fatal(err)
		}
		state, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		if !ok || state.Generation == nil || *state.Generation == 0 {
			t.Fatal("actor has no current allocation", name, state)
		}
		return state
	}
	t.Fatal("unknown actor", name)
	return ActorSensorState{}
}

func darkBeyondAVResume(t *testing.T, trial *darkBeyondAVTrial, scene string, index int32) {
	t.Helper()
	trial.serial++
	trial.activity.mu.Lock()
	err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, fmt.Sprintf("dark-av-resume/%d", trial.serial))
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = moonDarkBeyondActivity.ActivityHash
	trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	trial.enter(t, scene, index)
}

func darkBeyondAVRewriteSnapshot(t *testing.T, trial *darkBeyondAVTrial, mutate func(map[string]any)) {
	t.Helper()
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	mutate(snapshot.State)
	snapshot.Revision++
	body, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.main.server.Store.CommitGameState(t.Context(), trial.activity.id, prior, body, []byte(`{"type":"test.legacy-state"}`)); err != nil {
		t.Fatal(err)
	}
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = moonDarkBeyondActivity.ActivityHash
	trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
}

func darkBeyondAVTemple(t *testing.T, owners ...uint64) *darkBeyondAVTrial {
	t.Helper()
	trial := newDarkBeyondAVTrial(t, owners...)
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "accelerator", 8)
	trial.send(t, "strike.interaction", map[string]any{"name": "accelerator-scan"})
	trial.clear(t, "sq_drop_initial", []int{3, 1})
	trial.clear(t, "sq_drop_d", []int{3, 1, 1, 1})
	trial.enter(t, "anchor", 48)
	trial.send(t, "strike.interaction", map[string]any{"name": "anchor-scan"})
	trial.enter(t, "temple", 24)
	return trial
}

func TestDarkBeyondAVOriginalDisabledRoomConstructor(t *testing.T) {
	retail := loadRetailPresentationSegment(t, "dark-beyond-brackets.json", "dark-beyond-startup")
	actors, parents := 0, 0
	for _, output := range retail.OriginalOutputs {
		if output.FrameOrder != 535 {
			continue
		}
		body := retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID)
		stream, err := parseSensorInitializationRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key.Key != darkBeyondAccelerator {
				continue
			}
			if record.Key.Variant == 2 && record.Key.Index >= 12 && record.Key.Index <= 21 {
				r := newBubbleReader(record.Data)
				reset, authorityPresent := r.bit(), r.bit()
				if !reset || !authorityPresent {
					t.Fatal("original full actor constructor missing")
				}
				if r.bit() && r.u(31) != 0 {
					t.Fatal("original cold actor already allocated")
				}
				r.u(2)
				r.u(3)
				if r.bit() {
					t.Fatal("original actor enabled before scan")
				}
				actors++
			}
			if record.Key.Variant == 1 && (record.Key.Index == 11 || record.Key.Index == 15 || record.Key.Index == 17) {
				for _, count := range feedbackSquadCounts(t, record.initialSensorRecord) {
					if count != 0 {
						t.Fatal("original fixed parent has dynamic quota")
					}
				}
				parents++
			}
		}
	}
	if actors != 8 || parents != 3 {
		t.Fatal("lost independent original room scope", actors, parents)
	}
}

func TestDarkBeyondAVWriterScanResumeAndLegacyAllocation(t *testing.T) {
	trial := newDarkBeyondAVTrial(t)
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "accelerator", 8)
	actors, groups := trial.publication(t, 8)
	for name, enabled := range actors {
		if enabled {
			t.Fatal("arrival enabled post-scan actor", name)
		}
	}
	for _, counts := range groups {
		for _, count := range counts {
			if count != 0 {
				t.Fatal("pre-scan dynamic demand", groups)
			}
		}
	}
	retail := loadRetailPresentationSegment(t, "dark-beyond-brackets.json", "dark-beyond-startup")
	var captured *retailPresentationAnchor
	for _, anchor := range earthMoonRetailAnchors(t, retail, 561, darkBeyondHelper) {
		if anchor.Resource.Index == 1 {
			copy := anchor
			captured = &copy
		}
	}
	if captured == nil {
		t.Fatal("lost independently captured startup music1")
	}
	prior := trial.PriorSequence(t, 1, *captured)
	trial.sequence(t, 1, 0, 1, &prior.State)
	trial.destroy(t, "interior-back-1")
	if len(trial.activity.game.Snapshot().State["clearedActors"].(map[string]any)) != 0 {
		t.Fatal("unallocated actor report earned a death")
	}
	trial.send(t, "strike.interaction", map[string]any{"name": "accelerator-scan"})
	actors, groups = trial.publication(t, 8)
	if len(actors) != 8 || !reflect.DeepEqual(groups["sq_drop_initial"], []int16{3, 1}) {
		t.Fatal("scan did not admit exact current population", actors, groups)
	}
	for _, enabled := range actors {
		if !enabled {
			t.Fatal("scan omitted a fixed actor")
		}
	}
	survivor := trial.actor(t, "interior-back-2")
	cohorts := maps.Clone(trial.publishedCohorts)
	music := trial.sequence(t, 1, 0, 2, &prior.State)
	trial.destroy(t, "interior-back-1")
	darkBeyondAVResume(t, trial, "accelerator", 8)
	actors, _ = trial.publication(t, 8)
	if actors["interior-back-1"] || !actors["interior-back-2"] || !reflect.DeepEqual(survivor, trial.actor(t, "interior-back-2")) {
		t.Fatal("Resume replaced survivor or resurrected death", actors)
	}
	if trial.publishedCohorts["sq_drop_initial"] != cohorts["sq_drop_initial"] {
		t.Fatal("Resume replaced dynamic generation/seed", cohorts, trial.publishedCohorts)
	}
	trial.sequence(t, 1, 0, 2, &music)
	// Old journals retain earned scan/wave/deaths but lack the new field. A cold
	// actor authority must allocate; retained nonzero generations remain stable.
	darkBeyondAVRewriteSnapshot(t, trial, func(state map[string]any) { delete(state, "acceleratorScanned"); delete(state, "travelCues") })
	core := trial.sessions[1].selectedCore
	for _, actor := range darkBeyondFixedActors {
		if actor.Map == 1 {
			key, _ := (storySensorCommand{Registry: actor.Registry, Family: 2, Name: actor.Name}).sensorKey("moon")
			delete(core.MissionAuthority, key)
		}
	}
	darkBeyondAVResume(t, trial, "accelerator", 8)
	actors, _ = trial.publication(t, 8)
	if actors["interior-back-1"] || !actors["interior-back-2"] || trial.activity.game.Snapshot().State["acceleratorScanned"] != true {
		t.Fatal("legacy scanned journal cannot resume current earned encounter", actors)
	}
}

func TestDarkBeyondAVWriterMovieMusicAndEarnedEnding(t *testing.T) {
	trial := darkBeyondAVTemple(t)
	trial.sequence(t, 2, SequenceStoppedMarker, 0, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "temple-approach"})
	approach := trial.sequence(t, 2, 0, 2, nil)
	darkBeyondAVResume(t, trial, "temple", 24)
	trial.sequence(t, 2, 0, 2, &approach)
	trial.send(t, "strike.interaction", map[string]any{"name": "dead-guardian"})
	trial.guardianMovie(t)
	fight := trial.sequence(t, 2, 0, 8, &approach)
	trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	trial.sequence(t, 2, 0, 8, &fight)
	state := trial.activity.game.Snapshot().State
	trial.send(t, "player.respawned", map[string]any{"scene": "temple", "epoch": state["sceneEpoch"], "checkpointCancelled": true})
	trial.sequence(t, 2, 0, 8, &fight)
	for _, name := range []string{"gate-knight", "gate-acolyte-a", "gate-acolyte-b", "gate-acolyte-c", "gate-thrall-a", "gate-thrall-b", "gate-thrall-c"} {
		trial.destroy(t, name)
	}
	trial.clear(t, "sq_court_low_b", []int{3, 1})
	trial.destroy(t, "vurok")
	ending := trial.sequence(t, 2, 0, 64, &fight)
	darkBeyondAVResume(t, trial, "temple", 24)
	trial.sequence(t, 2, 0, 64, &ending)
	trial.send(t, "strike.interaction", map[string]any{"name": "final-ghost"})
	trial.sequence(t, 2, SequenceStoppedMarker, 0, nil)
	darkBeyondAVResume(t, trial, "temple", 24)
	trial.sequence(t, 2, SequenceStoppedMarker, 0, nil)
}

func TestDarkBeyondAVWriterCommittedRetryAndLegacyEnding(t *testing.T) {
	t.Run("committed-retry", func(t *testing.T) {
		trial := darkBeyondAVTemple(t)
		trial.send(t, "strike.trigger", map[string]any{"name": "temple-approach"})
		trial.send(t, "strike.interaction", map[string]any{"name": "dead-guardian"})
		trial.guardianMovie(t)
		before := trial.sequence(t, 2, 0, 8, nil)
		actor := trial.actor(t, "gate-knight")
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		state := trial.activity.game.Snapshot().State
		time.Sleep(50 * time.Millisecond) // Separate source clock samples, never mission scheduling.
		trial.send(t, "strike.checkpoint.retry", map[string]any{"scene": "temple", "epoch": state["sceneEpoch"].(float64) + 1})
		after := trial.sequence(t, 2, 0, 8, nil)
		next := trial.actor(t, "gate-knight")
		if after.StartTick <= before.StartTick || *next.Generation <= *actor.Generation || trial.activity.game.Snapshot().State["guardianMovieRetired"] != true {
			t.Fatal("committed retry did not create a fresh earned Hive occurrence", before, after, actor, next)
		}
	})
	t.Run("legacy-finite-ending", func(t *testing.T) {
		trial := darkBeyondAVTemple(t)
		trial.send(t, "strike.interaction", map[string]any{"name": "dead-guardian"})
		trial.guardianMovie(t)
		for _, name := range []string{"gate-knight", "gate-acolyte-a", "gate-acolyte-b", "gate-acolyte-c", "gate-thrall-a", "gate-thrall-b", "gate-thrall-c"} {
			trial.destroy(t, name)
		}
		trial.clear(t, "sq_court_low_b", []int{3, 1})
		trial.destroy(t, "vurok")
		trial.sequence(t, 2, 0, 64, nil)
		darkBeyondAVRewriteSnapshot(t, trial, func(state map[string]any) {
			delete(state, "templeEndingEarned")
			delete(state, "templeMusicMask")
			delete(state, "templeMusicEarned")
		})
		trial.activity.mu.Lock()
		err := trial.activity.projectStoryCommands(trial.ctx, "dark-legacy-stop", []storySensorCommand{stopSequenceCommand(darkBeyondHelper, "seq_music_launchtubes")})
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		darkBeyondAVResume(t, trial, "temple", 24)
		trial.sequence(t, 2, SequenceStoppedMarker, 0, nil)
		if trial.activity.game.Snapshot().State["phase"] != "collect-ghost" {
			t.Fatal("presentation guard lost earned gameplay")
		}
		darkBeyondAVRewriteSnapshot(t, trial, func(state map[string]any) { state["completed"] = true; state["phase"] = "mission_complete" })
		darkBeyondAVResume(t, trial, "temple", 24)
		trial.sequence(t, 2, SequenceStoppedMarker, 0, nil)
	})
}
