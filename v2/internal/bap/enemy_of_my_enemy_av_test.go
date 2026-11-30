package bap

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type enemyOfMyEnemyAVServing struct {
	*retailPresentationTrial
	serial int
}

func newEnemyOfMyEnemyAVServing(t *testing.T, state map[string]any, scene int32) *enemyOfMyEnemyAVServing {
	t.Helper()
	options := retailPresentationOptions{Kind: "enemy-of-my-enemy", Selection: enemyOfMyEnemySelection, Scenes: map[int]int32{1: scene}}
	if state != nil {
		options.CutoffState = state
		options.CutoffEvidence = []string{"Registered Enemy route/scan/actor contract, no injected controller authority"}
	}
	trial := &enemyOfMyEnemyAVServing{retailPresentationTrial: newRetailPresentationTrial(t, options)}
	trial.activity.startedAt = trial.origin
	if trial.activity.game.Snapshot().ActivityHash != enemyOfMyEnemySelection.ActivityHash {
		t.Fatal("normal251 fixture lost persisted selection identity")
	}
	return trial
}

func (trial *enemyOfMyEnemyAVServing) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("enemy-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *enemyOfMyEnemyAVServing) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[1]
	request.ServiceToken = session.serviceToken
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, session, request)
	if err == nil {
		err = trial.activity.drain(trial.ctx)
	}
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("registered native input", err)
	}
}

func (trial *enemyOfMyEnemyAVServing) admit(t *testing.T) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	core := session.selectedCore
	request := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0),
		core.primaryPlayerSensorKey(), session.restorationWire().current.Index>>3, uint32(10000+trial.serial), true, true)
	trial.input(t, request)
}

func (trial *enemyOfMyEnemyAVServing) scene(t *testing.T, index int32, name string) {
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
// These generated inputs are not Enemy retail packets or observed coordinates.
func enemyOfMyEnemyAVTriggerRequest(t *testing.T, primary *Session, key StorySensorKey, serial uint32, foreign ...bool) SelectedAccountRequest {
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

func (trial *enemyOfMyEnemyAVServing) trigger(t *testing.T, key StorySensorKey) {
	t.Helper()
	trial.serial++
	trial.input(t, enemyOfMyEnemyAVTriggerRequest(t, trial.sessions[1], key, uint32(20000+trial.serial)))
}

func (trial *enemyOfMyEnemyAVServing) music(t *testing.T, mask uint32) {
	t.Helper()
	mark := trial.MusicMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key == (StorySensorKey{enemyOfMyEnemyMission, 11, 4}) {
			found = true
			if !row.Refresh || !slices.Equal(row.State.Arguments, []uint32{mask}) {
				t.Fatal("actual writer changed the complete F11 mask", row, mask)
			}
		}
	}
	if !found {
		t.Fatal("actual writer omitted Enemy F11", mask)
	}
	if trial.activity.game.Snapshot().State["phase"] != "loading" {
		trial.admit(t)
	}
}

func (trial *enemyOfMyEnemyAVServing) clear(t *testing.T, registry uint32, name string) {
	t.Helper()
	key := earnedCheckpointSensor(t, "enemy-of-my-enemy", registry, name, 1)
	state := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
	if state.Generation == nil || state.DesiredMemberCounts == nil {
		t.Fatal("native clear precedes actual demand", name, state)
	}
	trial.serial++
	trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06,
		enemyOfMyEnemyQuotaBody(t, key, uint32(30000+trial.serial), *state.Generation, *state.DesiredMemberCounts), 0))
}

func (trial *enemyOfMyEnemyAVServing) population(t *testing.T, registry uint32, name string, counts []int16) SquadSensorState {
	t.Helper()
	key := earnedCheckpointSensor(t, "enemy-of-my-enemy", registry, name, 1)
	mark := trial.PopulationMark()
	trial.Refresh(t, 1)
	found := false
	for _, row := range trial.PopulationObservations()[mark:] {
		if row.Key == key {
			found = true
			if !row.Refresh || !slices.Equal(feedbackSquadCounts(t, row.Record), counts) {
				t.Fatal("successfully written F1 demand differs", name, counts, row)
			}
		}
	}
	if !found {
		t.Fatal("selected writer omitted cohort", name)
	}
	trial.admit(t)
	return trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
}

func (trial *enemyOfMyEnemyAVServing) resume(t *testing.T, scene int32, name string) {
	t.Helper()
	trial.serial++
	trial.activity.mu.Lock()
	err := trial.activity.activityAdapter().Resume(trial.ctx, trial.activity, fmt.Sprintf("enemy-resume/%d", trial.serial))
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("actual observer restoration", err)
	}
	trial.scene(t, scene, name)
}

func (trial *enemyOfMyEnemyAVServing) scan(t *testing.T, key StorySensorKey) {
	t.Helper()
	state := trial.sessions[1].selectedCore.MissionAuthority[key].(GhostLinkState)
	if !state.Enabled {
		t.Fatal("native scan precedes earned scanner", key)
	}
	trial.serial++
	trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, saberShoreSenseBody(key, uint32(40000+trial.serial), state.RestartRevision, 1.05), 0))
}

func (trial *enemyOfMyEnemyAVServing) prepareCompletion(t *testing.T) {
	t.Helper()
	if _, err := trial.main.resourceActivity.selectActivity(enemyOfMyEnemySelection); err != nil {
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

func TestEnemyOfMyEnemyAVActualWriterFullEarnedRoute(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newEnemyOfMyEnemyAVServing(t, nil, 8)
		trial.music(t, 0)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 8, "hull")
		trial.music(t, 1)
		trial.population(t, enemyOfMyEnemyHull, "sq_hive_initial_center_left", []int16{2})
		trial.population(t, enemyOfMyEnemyHull, "sq_hive_initial_center_right", []int16{2, 1})
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyMission, 29, 56})
		trial.music(t, 2)
		for _, name := range []string{"sq_cabal_initial_center", "sq_cabal_initial_left", "sq_cabal_initial_right"} {
			trial.clear(t, enemyOfMyEnemyHull, name)
		}
		core := trial.sessions[1].selectedCore
		boss := core.MissionAuthority[StorySensorKey{enemyOfMyEnemyHull, 1, 19}].(SquadSensorState)
		if trial.activity.game.Snapshot().State["phase"] != "enter-hold" || !enemyOfMyEnemyHasDemand(boss) {
			t.Fatal("door still waited for the living reinforcement Centurion")
		}
		trial.population(t, enemyOfMyEnemyHull, "sq_cabal_miniboss", []int16{1})
		trial.scene(t, 96, "hold")
		trial.music(t, 4)
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyHold, 29, 15})
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyHold, 29, 16})
		trial.clear(t, enemyOfMyEnemyHold, "_sq_front_room_floor_fodder")
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyHold, 29, 17})
		trial.population(t, enemyOfMyEnemyHold, "_sq_final_room_terminal_core", []int16{1, 1})
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyHold, 29, 18})
		trial.clear(t, enemyOfMyEnemyHold, "_sq_final_room_terminal_core")
		trial.scan(t, StorySensorKey{enemyOfMyEnemyHold, 63, 14})
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyMission, 29, 61})
		trial.music(t, 8)
		trial.scene(t, 152, "mausoleum")
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyWall, 29, 96})
		trial.music(t, 16)
		trial.population(t, enemyOfMyEnemyWall, "_sq_rocksteady_fodder_front", []int16{2})
		trial.population(t, enemyOfMyEnemyWall, "_sq_hive_range_vs_rocksteady_a", []int16{2})
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyMission, 29, 63})
		trial.music(t, 32)
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyMission, 29, 65})
		trial.scan(t, earnedCheckpointSensor(t, "enemy-of-my-enemy", enemyOfMyEnemyWall, "gl_first_statue", 63))
		trial.scan(t, earnedCheckpointSensor(t, "enemy-of-my-enemy", enemyOfMyEnemyWall, "gl_statues[0]", 63))
		trial.scan(t, earnedCheckpointSensor(t, "enemy-of-my-enemy", enemyOfMyEnemyWall, "gl_statues[1]", 63))
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyMission, 29, 66})
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyMission, 29, 64})
		trial.music(t, 64)
		trial.population(t, enemyOfMyEnemyWall, "_sq_hive_portal_thrall_bot", []int16{4})
		entry := StorySensorKey{enemyOfMyEnemyMission, 29, 67}
		trial.trigger(t, entry) // Already inside before the next phase is earned.
		beforeArm := core.MissionAuthority[entry].(TriggerInitialState)
		for _, name := range []string{"_sq_hive_portal_thrall_bot", "_sq_hive_portal_thrall_mid", "_sq_hive_portal_thrall_top"} {
			trial.clear(t, enemyOfMyEnemyWall, name)
		}
		if trial.activity.game.Snapshot().State["phase"] != "enter-rupture" {
			t.Fatal("native Thrall clears skipped the second approach")
		}
		afterArm := core.MissionAuthority[entry].(TriggerInitialState)
		if !afterArm.Enabled || afterArm.ActivationTick < beforeArm.ActivationTick {
			t.Fatal("earned second entry lost its native rearm", beforeArm, afterArm)
		}
		trial.trigger(t, entry) // A fresh report may come from an occupied volume.
		actorKey := StorySensorKey{enemyOfMyEnemyWall, 2, 37}
		actor := core.MissionAuthority[actorKey].(ActorSensorState)
		if !actor.Enabled || actor.Generation == nil {
			t.Fatal("second native entry did not allocate fixed Echo")
		}
		generation := *actor.Generation
		trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, aKellRisingActorSense(t, actorKey, generation, 900, 8, false), 0))
		trial.clear(t, enemyOfMyEnemyWall, "_sq_hive_boss_fodder_taken_thrall_1")
		earned := trial.activity.game.Snapshot().State
		trial.resume(t, 152, "mausoleum")
		retained := core.MissionAuthority[actorKey].(ActorSensorState)
		if retained.Generation == nil || *retained.Generation != generation {
			t.Fatal("retained observer recreated the living Echo", actor, retained)
		}
		trial.population(t, enemyOfMyEnemyWall, "_sq_hive_boss_fodder_taken_thrall_1", []int16{0})
		cold := newEnemyOfMyEnemyAVServing(t, earned, 152)
		cold.resume(t, 152, "mausoleum")
		cold.music(t, 64)
		coldActor := cold.sessions[1].selectedCore.MissionAuthority[actorKey].(ActorSensorState)
		parent := cold.population(t, enemyOfMyEnemyWall, "_sq_echo", []int16{0})
		if !coldActor.Enabled || coldActor.Generation == nil || *coldActor.Generation != 1 || parent.Generation == nil || *parent.Generation != 1 {
			t.Fatal("cold fixed actor/zero-demand parent did not allocate once", coldActor, parent)
		}
		cold.population(t, enemyOfMyEnemyWall, "_sq_hive_boss_fodder_taken_thrall_1", []int16{0})
		cold.population(t, enemyOfMyEnemyWall, "_sq_hive_boss_fodder_taken_thrall_2", []int16{1})
		for _, row := range cold.Observations() {
			if row.Key == (StorySensorKey{enemyOfMyEnemyNarrative, 5, 22}) && row.State.Marker == 0 {
				t.Fatal("cold restoration replayed historical Echo arrival")
			}
		}
		trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, aKellRisingActorSense(t, actorKey, generation, 901, 8, false), 0))
		mark := trial.MusicMark()
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		for _, row := range trial.MusicObservations()[mark:] {
			if slices.Equal(row.State.Arguments, []uint32{0}) {
				t.Fatal("pending/cancelled wipe stopped actual F11")
			}
		}
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
		var vectors []uint32
		for _, row := range trial.MusicObservations()[mark:] {
			if !row.Refresh && row.Key == (StorySensorKey{enemyOfMyEnemyMission, 11, 4}) && len(row.State.Arguments) == 1 {
				vectors = append(vectors, row.State.Arguments[0])
			}
		}
		if !slices.Equal(vectors, []uint32{0, 64}) {
			t.Fatal("committed retry lost stop-before-restore ordering", vectors)
		}
		actor = core.MissionAuthority[actorKey].(ActorSensorState)
		if actor.Generation == nil || *actor.Generation <= generation {
			t.Fatal("committed retry retained the previous Echo allocation", actor)
		}
		generation = *actor.Generation
		trial.admit(t)
		trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, aKellRisingActorSense(t, actorKey, generation, 902, 8, false), 0))
		trial.prepareCompletion(t)
		// This death witness is an explicit source/member-qualified contract
		// event. The live and terminal getters use actual native C06 admission.
		trial.send(t, "strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": generation, "killed": true, "requiresDeathWitness": true})
		trial.input(t, NewSelectedAccountRequest([8]byte{}, SAKind06, aKellRisingActorSense(t, actorKey, generation, 903, 0, false), 0))
		trial.music(t, 128)
		ending := core.MissionAuthority[StorySensorKey{enemyOfMyEnemyNarrative, 5, 23}].(SequenceSensorState)
		time.Sleep(31 * time.Second) // Virtual completion deadline, unrelated to video time.
		synctest.Wait()
		if trial.activity.game.Snapshot().State["phase"] != "postgame" || !trial.activity.resultsDelivered {
			t.Fatal("actual completion deadline did not drain Results")
		}
		if final := core.MissionAuthority[StorySensorKey{enemyOfMyEnemyNarrative, 5, 23}].(SequenceSensorState); final.StartTick != ending.StartTick || final.Marker != 0 {
			t.Fatal("Results restarted or stopped the preserved ending sequence", ending, final)
		}
		if music := core.MissionAuthority[StorySensorKey{enemyOfMyEnemyMission, 11, 4}].(MusicSensorState); !slices.Equal(music.Arguments, []uint32{128}) {
			t.Fatal("Results replayed or lost the finite F11 ending intent", music)
		}
		clock, world := core.publicationGameplayClock()
		if !clock.started || !clock.stopped || world == 0 {
			t.Fatal("Results fixture lacks the committed terminal gameplay clock", clock, world)
		}
		guard := missionPresentationGuard{selection: enemyOfMyEnemySelection, seed: core.MissionSeed,
			scene: 152, occurrence: core.PhaseScenes.occurrence, epoch: trial.sessions[1].restorationWire().sensorEpoch}
		if err := guard.validateStoryPublication(trial.sessions[1], core); err != errStoryStreamPending {
			t.Fatal("late new presentation bypassed the actual stopped-clock preflight", err)
		}
		if len(trial.PopulationObservations()) == 0 {
			t.Fatal("full route lacks actual F1/F2 wire evidence")
		}
		var emissions []map[string]any
		for _, row := range trial.Observations() {
			if row.Refresh || row.State.Marker == SequenceStoppedMarker {
				continue
			}
			emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index),
				"marker": row.State.Marker, "arguments": row.State.Arguments, "start_tick": row.State.StartTick,
				"time_us": row.At.Microseconds(), "clock_kind": "synthetic_virtual_writer_time_not_retail"})
		}
		for _, row := range trial.MusicObservations() {
			if !row.Refresh {
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index),
					"arguments": row.State.Arguments, "time_us": row.At.Microseconds(), "clock_kind": "synthetic_virtual_writer_time_not_retail"})
			}
		}
		body, err := json.Marshal(map[string]any{"runtime_kind": "registered_enemy_full_flow_actual_selected_writer",
			"presentation_emissions": emissions, "population_observations": trial.PopulationObservations(),
			"results_delivered": trial.activity.resultsDelivered, "results_gameplay_clock_stopped": clock.stopped,
			"late_presentation_preflight": "errStoryStreamPending",
			"limits":                      []string{"Generated C06/C12 stimuli and explicitly qualified death witness are not a retail replay", "Writer clock is unregistered to either recording", "F11 publication is separate from audible playback"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_ENEMY_WRITER_JSON=%s", body)
	})
}

func TestEnemyOfMyEnemyAVFreshRetainedAndLegacyArrival(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newEnemyOfMyEnemyAVServing(t, nil, 8)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 8, "hull")
		trial.music(t, 1)
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyMission, 29, 56})
		first := trial.population(t, enemyOfMyEnemyHull, "sq_hive_initial_center_left", []int16{2})
		if first.Generation == nil || *first.Generation == 0 {
			t.Fatal("fresh optional cohort has no published generation", first)
		}
		for range 2 {
			trial.resume(t, 8, "hull")
			trial.music(t, 2)
			again := trial.population(t, enemyOfMyEnemyHull, "sq_hive_initial_center_left", []int16{2})
			if again.Generation == nil || *again.Generation != *first.Generation {
				t.Fatal("same live cohort gained a generation on observer replacement", first, again)
			}
		}
		state := trial.activity.game.Snapshot().State
		legacy := newEnemyOfMyEnemyAVServing(t, state, 8)
		// CutoffState merges into created defaults. Reopen a genuinely older
		// persisted snapshot rather than silently retaining the new fresh flag.
		snapshot := legacy.activity.game.Snapshot()
		prior := snapshot.Revision
		delete(snapshot.State, "hullAdmitted")
		delete(snapshot.State, "musicStage")
		delete(snapshot.State, "populationWaves")
		snapshot.Revision++
		body, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		if err := legacy.main.server.Store.CommitGameState(t.Context(), legacy.activity.id, prior, body, []byte(`{"type":"test.legacy-fields-absent"}`)); err != nil {
			t.Fatal(err)
		}
		definition := game.EnemyOfMyEnemyDefinition()
		definition.ActivityHash = enemyOfMyEnemySelection.ActivityHash
		legacy.activity.game, err = game.OpenDefinition(t.Context(), legacy.activity.id, legacy.activity.owner, definition, legacy.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		legacy.resume(t, 8, "hull")
		legacy.music(t, 2)
		for _, row := range legacy.Observations() {
			if row.Key == (StorySensorKey{enemyOfMyEnemyNarrative, 5, 0}) && row.State.Marker == 0 {
				t.Fatal("legacy observer invented a fresh landing briefing")
			}
		}
	})
}

func TestEnemyOfMyEnemyAVActualTriggerAdmissionNegatives(t *testing.T) {
	for _, test := range []struct {
		name    string
		mutate  func(*enemyOfMyEnemyAVServing)
		foreign bool
	}{
		{name: "unpublished", mutate: func(trial *enemyOfMyEnemyAVServing) { trial.sessions[1].selectedCore.Published = false }},
		{name: "not-started", mutate: func(trial *enemyOfMyEnemyAVServing) { trial.sessions[1].selectedCore.Story.Started = false }},
		{name: "foreign-selection", mutate: func(trial *enemyOfMyEnemyAVServing) { trial.sessions[1].selectedCore.Selection.ActivityHash++ }},
		{name: "stale-player-load", mutate: func(trial *enemyOfMyEnemyAVServing) {
			core := trial.sessions[1].selectedCore
			key := core.primaryPlayerSensorKey()
			player := core.Senses[key]
			player.LoadEpoch++
			core.Senses[key] = player
		}},
		{name: "pending-load", mutate: func(trial *enemyOfMyEnemyAVServing) {
			trial.sessions[1].selectedCore.Load.GoalPhase = 2
		}},
		{name: "foreign-player", foreign: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newEnemyOfMyEnemyAVServing(t, nil, 8)
				trial.send(t, "activity.ready", nil)
				trial.scene(t, 8, "hull")
				if test.mutate != nil {
					test.mutate(trial)
				}
				trial.input(t, enemyOfMyEnemyAVTriggerRequest(t, trial.sessions[1], StorySensorKey{enemyOfMyEnemyMission, 29, 56}, 501, test.foreign))
				if trial.activity.game.Snapshot().State["musicStage"] != "arrival" {
					t.Fatal("unqualified native source trigger changed music/presentation", trial.activity.game.Snapshot().State)
				}
			})
		})
	}
}

func TestEnemyOfMyEnemyAVPreparedTriggerCannotBorrowFailedWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newEnemyOfMyEnemyAVServing(t, nil, 8)
		trial.send(t, "activity.ready", nil)
		trial.scene(t, 8, "hull")
		activity, session := trial.activity, trial.sessions[1]
		commands := func(enabled bool) []storySensorCommand {
			return []storySensorCommand{primarySensorCommand(enemyOfMyEnemyMission, "goto_hold_phase.pt_approach_cabal_ship_sequence", 29, TriggerInitialState{Enabled: enabled})}
		}
		if err := activity.projectStoryCommands(trial.ctx, "enemy-approach-disabled", commands(false)); err != nil {
			t.Fatal(err)
		}
		trial.connections[1].fail.Store(true)
		if err := activity.projectStoryCommands(trial.ctx, "enemy-approach-unwritten", commands(true)); err == nil {
			t.Fatal("negative control did not fail selected write")
		}
		scenes, err := enemyOfMyEnemySpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		request := enemyOfMyEnemyAVTriggerRequest(t, session, StorySensorKey{enemyOfMyEnemyMission, 29, 56}, 700)
		activity.mu.Lock()
		inputErr := activity.authoredStrikeInput(trial.ctx, session, request, scenes)
		activity.cancelMissionDeadline()
		activity.mu.Unlock()
		if inputErr != nil || activity.game.Snapshot().State["musicStage"] != "arrival" {
			t.Fatal("prepared enable acquired uncommitted authority", inputErr)
		}
		trial.connections[1].fail.Store(false)
		if err := activity.projectStoryCommands(trial.ctx, "enemy-approach-unwritten", commands(true)); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		activity.cancelMissionDeadline()
		trial.trigger(t, StorySensorKey{enemyOfMyEnemyMission, 29, 56})
		trial.music(t, 2)
	})
}

func TestEnemyOfMyEnemyAVInstalledMusicTriggersAndNativeOwner(t *testing.T) {
	var fixture struct {
		Music struct {
			ConfigSHA256 string `json:"config_sha256"`
		}
		RawMusic struct {
			SHA256 string
			RawHex string `json:"raw_hex"`
		} `json:"raw_music"`
		Triggers []struct {
			Registry              string
			Index                 int
			Name                  string
			SHA256                string
			RawHex                string `json:"raw_hex"`
			VolumeReferenceOffset int    `json:"volume_reference_offset"`
			TargetRegistry        string `json:"target_registry"`
			TargetFamily          int    `json:"target_family"`
			TargetIndex           int    `json:"target_index"`
		}
		Performance struct {
			SHA256        string
			RawHex        string `json:"raw_hex"`
			BoundOffset   int    `json:"bound_offset"`
			BoundResource string `json:"bound_resource"`
		}
	}
	body, err := os.ReadFile("testdata/enemy-of-my-enemy-av-source.json")
	if err != nil || json.Unmarshal(body, &fixture) != nil {
		t.Fatal("missing independent source fixture", err)
	}
	decode := func(raw, want string) []byte {
		t.Helper()
		blob, err := hex.DecodeString(raw)
		hash := sha256.Sum256(blob)
		if err != nil || hex.EncodeToString(hash[:]) != want || binary.BigEndian.Uint32(blob) != uint32(len(blob)) {
			t.Fatal("installed raw resource integrity changed", err)
		}
		return blob
	}
	raw := decode(fixture.RawMusic.RawHex, fixture.RawMusic.SHA256)
	if fixture.Music.ConfigSHA256 != fixture.RawMusic.SHA256 || len(raw) != 882 ||
		binary.BigEndian.Uint32(raw[376:]) != 0x8080307e || binary.BigEndian.Uint32(raw[464:]) != 254 ||
		binary.BigEndian.Uint32(raw[468:]) != 0xd72f1b3f || binary.BigEndian.Uint32(raw[472:]) != 0x6277173e {
		t.Fatal("music initializer or selected-State classification changed")
	}
	for index := range 8 {
		choice, action := 528+12*index, 656+12*index
		if binary.BigEndian.Uint32(raw[choice+4:]) != EmptyDefinitionHash || binary.BigEndian.Uint32(raw[choice+8:]) != 0xff00ffff ||
			binary.BigEndian.Uint32(raw[action:]) != 0x81276321 {
			t.Fatal("source row lost its null predicate or exact descriptor", index)
		}
	}
	if len(fixture.Triggers) != 12 {
		t.Fatal("incomplete independent F29 source closure")
	}
	for _, row := range fixture.Triggers {
		blob := decode(row.RawHex, row.SHA256)
		offset := row.VolumeReferenceOffset
		packed := binary.BigEndian.Uint32(blob[offset+4:])
		if hex.EncodeToString(blob[offset:offset+4]) != row.TargetRegistry || int(packed>>24) != row.TargetFamily || int(packed&0xffff) != row.TargetIndex {
			t.Fatal("source F29 volume/bubble join changed", row.Name)
		}
	}
	performance := decode(fixture.Performance.RawHex, fixture.Performance.SHA256)
	offset := fixture.Performance.BoundOffset
	if fixture.Performance.BoundResource != "14d44d70:2:40" || binary.BigEndian.Uint32(performance[offset:]) != enemyOfMyEnemyWall ||
		binary.BigEndian.Uint32(performance[offset+4:]) != 0x02000028 {
		t.Fatal("Ta’aun performance was substituted for Echo")
	}
	field := selectedSchemas[0x808005d9].Fields[8]
	if !field.Presence || field.Width != 4 {
		t.Fatal("native actor vitality no longer has its independent four-bit bound")
	}
	_ = aKellRisingActorSense(t, StorySensorKey{enemyOfMyEnemyWall, 2, 37}, 1, 1, 8, false)
}
