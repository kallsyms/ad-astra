package bap

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type queensRansomAVTrial struct {
	*retailPresentationTrial
	serial uint32
}

func newQueensRansomAVTrial(t *testing.T, cutoff map[string]any, current int32) *queensRansomAVTrial {
	t.Helper()
	trial := &queensRansomAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "queens-ransom", Selection: queensRansomSelection, Scenes: map[int]int32{1: current, 2: 224},
		CutoffState: cutoff, OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffEvidence: []string{"Registered earned policy; declared decoder-boundary stimuli are not original201 capture packets"},
	}), serial: 1000}
	trial.activity.startedAt = time.Now()
	primary := trial.sessions[1]
	clock := primary.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(t, primary)
	primary.restorationWire().restoreSensorClock(clock)
	// Normal selected-service and successful world-rank publication premises.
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
	if len(cutoff) != 0 {
		// An earned-state replacement has fresh observation ownership and no
		// old outbox. Production emits this event when opening that observer.
		trial.send(t, "strike.observation.restarted", nil)
	}
	return trial
}

func (trial *queensRansomAVTrial) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, exists := data[key]; !exists {
			data[key] = state[field]
		}
	}
	data["sequence"] = trial.serial
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("queens-ransom-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *queensRansomAVTrial) enter(t *testing.T, id string, current int32) {
	t.Helper()
	primary := trial.sessions[1]
	wire := primary.restorationWire()
	wire.current = &bubbleReference{Index: current, Ordinal: current, Kind: 1}
	primary.selectedCore.PhaseScenes.observeCurrent(*wire.current)
	if _, err := primary.selectedCore.buildDestinationSensorSnapshot(current, true, true); err != nil {
		t.Fatal(err)
	}
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(t, primary)
	wire.restoreSensorClock(clock)
	trial.send(t, "strike.scene.ready", map[string]any{"id": id})
}

func (trial *queensRansomAVTrial) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.input(trial.ctx, session, request); err != nil {
		t.Fatal("actual registered native-input adapter", err)
	}
}

// Source-identity relocation through the real incident codec. The native layout
// comes from an independent captured trigger; these are not original201 bytes.
func (trial *queensRansomAVTrial) triggerRequest(t *testing.T, registry uint32, index int16) SelectedAccountRequest {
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
	trial.serial++
	trigger.Header.Serial = trial.serial
	trigger.Sensor = SensorReference{registry, 29, index}
	var writer SchemaBitWriter
	for _, encode := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := encode(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, raw, 0)
}

func (trial *queensRansomAVTrial) trigger(t *testing.T, registry uint32, index int16) {
	t.Helper()
	trial.input(t, trial.triggerRequest(t, registry, index))
}

func queensRansomAVKey(t *testing.T, registry uint32, family int, name string) StorySensorKey {
	t.Helper()
	key, err := (storySensorCommand{Role: 1, Registry: registry, Family: family, Name: name}).sensorKey("queens-ransom")
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func (trial *queensRansomAVTrial) music(t *testing.T, index int) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{queensRansomMission, 5, index}) {
			return row.State
		}
	}
	t.Fatal("actual selected writer omitted music authority", index)
	return SequenceSensorState{}
}

func (trial *queensRansomAVTrial) active(t *testing.T, mark, index int) {
	t.Helper()
	for _, row := range trial.Observations()[mark:] {
		if !row.Refresh && row.Key == (StorySensorKey{queensRansomMission, 5, index}) && row.State.Marker == 0 && row.State.StartTick >= 0 {
			return
		}
	}
	t.Fatal("no successful live writer activation", index)
}

func queensRansomAVCutoff(t *testing.T, target string) map[string]any {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, queensRansomDefinition(), queensRansomSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "ruins"})
	trial.send("strike.scene.ready", map[string]any{"id": "juncture"})
	trial.send("strike.trigger", map[string]any{"name": "lower"})
	if target == "lower" {
		return trial.runtime.Snapshot().State
	}
	for _, group := range queensRansomEncounters[0].Groups {
		trial.send("strike.squad", map[string]any{"name": group.Name, "generation": 4, "authorityGeneration": 4,
			"quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	if target == "lift" {
		return trial.runtime.Snapshot().State
	}
	trial.send("strike.object", map[string]any{"name": "lift", "generation": 4, "authorityGeneration": 4,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	trial.send("strike.scene.ready", map[string]any{"id": "terminus"})
	trial.send("strike.trigger", map[string]any{"name": "ascend"})
	if target == "chasm" {
		return trial.runtime.Snapshot().State
	}
	trial.send("strike.trigger", map[string]any{"name": "chasm"})
	if target == "upper" {
		return trial.runtime.Snapshot().State
	}
	for _, group := range queensRansomEncounters[1].Groups {
		trial.send("strike.squad", map[string]any{"name": group.Name, "generation": 4, "authorityGeneration": 4,
			"quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	trial.send("strike.trigger", map[string]any{"name": "boss"})
	for _, group := range queensRansomEncounters[2].Groups {
		trial.send("strike.squad", map[string]any{"name": group.Name, "generation": 4, "authorityGeneration": 4,
			"quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	return trial.runtime.Snapshot().State
}

func (trial *queensRansomAVTrial) squad(t *testing.T, registry uint32, name string) SquadSensorState {
	t.Helper()
	state, ok := trial.sessions[1].selectedCore.MissionAuthority[queensRansomAVKey(t, registry, 1, name)].(SquadSensorState)
	if !ok || state.Generation == nil {
		t.Fatal("no whole-written squad", name, state)
	}
	return state
}

func (trial *queensRansomAVTrial) clear(t *testing.T, stage int) {
	t.Helper()
	cohort := queensRansomEncounters[stage]
	for _, group := range cohort.Groups {
		state := trial.squad(t, cohort.Registry, group.Name)
		trial.send(t, "strike.squad", map[string]any{"name": group.Name, "generation": *state.Generation,
			"authorityGeneration": *state.Generation, "quota": group.Counts, "consumedByTemplate": group.Counts})
	}
}

func TestQueensRansomAVFreshIntroDepartureReturnAndLegacy(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprint("legacy=", legacy), func(t *testing.T) {
			var cutoff map[string]any
			if legacy {
				cutoff = queensRansomAVCutoff(t, "lower")
				delete(cutoff, "presentationFresh")
				delete(cutoff, "presentationCues")
			}
			trial := newQueensRansomAVTrial(t, cutoff, 224)
			mark := trial.Mark()
			trial.send(t, "strike.scene.ready", map[string]any{"id": "ruins"})
			if legacy {
				trial.AssertNone(t, mark, StorySensorKey{queensRansomMission, 5, 3})
				trial.noActivation(t, mark, 0)
			} else {
				trial.active(t, mark, 0)
				trial.active(t, mark, 3)
			}
			trial.enter(t, "citadel", 32)
			mark = trial.Mark()
			trial.enter(t, "ruins", 224)
			trial.AssertNone(t, mark, StorySensorKey{queensRansomMission, 5, 3})
			trial.noActivation(t, mark, 0)
		})
	}
}

func TestQueensRansomAVActualSourceVolumesAndCaptureOrder(t *testing.T) {
	trial := newQueensRansomAVTrial(t, queensRansomAVCutoff(t, "lower"), 96)
	trial.send(t, "strike.scene.ready", map[string]any{"id": "juncture"})
	lower := trial.music(t, 1)
	if trial.music(t, 0).Marker != SequenceStoppedMarker {
		t.Fatal("intro competes with sustained C1")
	}
	if len(lower.Arguments) != 1 || lower.Arguments[0] != 2 || lower.Marker != 0 {
		t.Fatal("lower source branch2", lower)
	}
	mark := trial.Mark()
	trial.trigger(t, queensRansomLower, 40)
	trial.trigger(t, queensRansomLower, 39)
	trial.active(t, mark, 6)
	if trial.activity.game.Snapshot().State["lowerView"] != true {
		t.Fatal("source F29:39 did not reach registered mission")
	}
	before := trial.squad(t, queensRansomLower, "sq_fallen_sniper")
	mark = trial.Mark()
	trial.trigger(t, queensRansomLower, 39)
	trial.send(t, "strike.observation.restarted", nil)
	trial.send(t, "strike.scene.ready", map[string]any{"id": "juncture"})
	trial.AssertNone(t, mark, StorySensorKey{queensRansomMission, 5, 6})
	after := trial.squad(t, queensRansomLower, "sq_fallen_sniper")
	if !reflect.DeepEqual(before, after) {
		t.Fatal("observer restarted living optional sniper", before, after)
	}
	// Optional actors stay alive; only the unchanged five required groups own
	// this gate. The console acknowledgement remains independently earned.
	trial.clear(t, 0)
	if trial.activity.game.Snapshot().State["phase"] != "lift" {
		t.Fatal("optional ground became a new prerequisite")
	}
	mark = trial.Mark()
	trial.send(t, "strike.object", map[string]any{"name": "lift", "generation": 4, "authorityGeneration": 4,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	trial.active(t, mark, 7)
	beam := trial.music(t, 1)
	if beam.Arguments[0] != 4 || beam.StartTick != lower.StartTick {
		t.Fatal("earned beam choice changed playlist age", lower, beam)
	}
	trial.enter(t, "terminus", 192)
	mark = trial.Mark()
	trial.trigger(t, queensRansomMission, 40)
	trial.active(t, mark, 8)
	trial.AssertNone(t, mark, StorySensorKey{queensRansomMission, 5, 7})
	top := trial.music(t, 1)
	if top.Arguments[0] != 8 || top.StartTick != lower.StartTick {
		t.Fatal("top source branch8 did not retain C1", top)
	}
	for _, input := range []struct {
		registry uint32
		index    int16
		voice    int
	}{
		{queensRansomMission, 45, 9}, {queensRansomTop, 79, 10}, {queensRansomMission, 41, 11},
	} {
		mark = trial.Mark()
		trial.trigger(t, input.registry, input.index)
		trial.active(t, mark, input.voice)
	}
	trial.trigger(t, queensRansomTop, 80)
	trial.trigger(t, queensRansomTop, 82)
	trial.clear(t, 1)
	trial.trigger(t, queensRansomMission, 43)
	trial.clear(t, 2)
	key := StorySensorKey{queensRansomTop, 2, 21}
	actor := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
	if actor.Generation == nil {
		t.Fatal("no Skolas authority")
	}
	mark = trial.Mark()
	// This complete native F2 layout enters the actual input adapter and
	// selected writer. The owned capture F40 remains distinct from VO13/14.
	for i, body := range []uint64{6, 3} {
		trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06,
			aKellRisingActorSense(t, key, *actor.Generation, uint32(i+1), body, false), 0))
	}
	trial.active(t, mark, 13)
	trial.AssertNone(t, mark, StorySensorKey{queensRansomMission, 5, 14})
	if trial.activity.game.Snapshot().State["completed"] == true || trial.music(t, 1).Marker != SequenceStoppedMarker {
		t.Fatal("capture request bypassed native retirement or retained active C1")
	}
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06,
		aKellRisingActorSense(t, key, *actor.Generation, 3, 0, true), 0))
	trial.active(t, mark, 14)
	if trial.activity.game.Snapshot().State["completed"] != true {
		t.Fatal("native capture retirement did not complete")
	}
}

func (trial *queensRansomAVTrial) noActivation(t *testing.T, mark, index int) {
	t.Helper()
	for _, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{queensRansomMission, 5, index}) && row.State.Marker != SequenceStoppedMarker {
			t.Fatal("unexpected active authority", index, row)
		}
	}
}

func TestQueensRansomAVMusicCancellationCommittedRetryAndFiniteOwnership(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newQueensRansomAVTrial(t, queensRansomAVCutoff(t, "lower"), 96)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "juncture"})
		trial.trigger(t, queensRansomLower, 39)
		before := trial.squad(t, queensRansomLower, "sq_fallen_sniper")
		bed := trial.music(t, 1)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 700, "character": "guardian"})
		if trial.activity.game.Snapshot().State["interrupted"] != true {
			t.Fatal("wipe did not establish cancellable proposal")
		}
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		if actual := trial.music(t, 1); actual.StartTick != bed.StartTick || actual.Marker != 0 {
			t.Fatal("cancelled proposal reset music", bed, actual)
		}
		if !reflect.DeepEqual(before, trial.squad(t, queensRansomLower, "sq_fallen_sniper")) {
			t.Fatal("cancelled proposal reset optional actor allocation")
		}
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 701, "character": "guardian"})
		state := trial.activity.game.Snapshot().State
		mark := trial.Mark()
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		after := trial.squad(t, queensRansomLower, "sq_fallen_sniper")
		if *after.Generation <= *before.Generation || reflect.DeepEqual(before.SpawnSeed, after.SpawnSeed) {
			t.Fatal("committed retry retained exhausted attempt", before, after)
		}
		if actual := trial.music(t, 1); actual.StartTick <= bed.StartTick || actual.Arguments[0] != 2 {
			t.Fatal("committed retry lacked new earned music age", bed, actual)
		}
		trial.AssertNone(t, mark, StorySensorKey{queensRansomMission, 5, 6})
		trial.noActivation(t, mark, 0)
	})
}

func TestQueensRansomAVColdReplacementRetainsClearsAndLiveOptionalGroups(t *testing.T) {
	for _, stage := range []string{"lower", "upper", "skolas"} {
		t.Run(stage, func(t *testing.T) {
			state := queensRansomAVCutoff(t, stage)
			scene, current, registry, live, dead := "juncture", int32(96), queensRansomLower, "sq_fallen_sniper", "sq_fallen_reinf_left"
			if stage == "lower" {
				state["lowerView"] = true
			} else {
				scene, current, registry, live, dead = "terminus", 192, queensRansomTop, "sq_top_anchor", "sq_shanks_btm"
			}
			state["clearedGroups"].(map[string]any)[dead] = true
			trial := newQueensRansomAVTrial(t, state, current)
			trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
			before := trial.squad(t, registry, live)
			if *before.Generation == 0 {
				t.Fatal("cold restore failed positive allocation", before)
			}
			deadState := trial.sessions[1].selectedCore.MissionAuthority[queensRansomAVKey(t, registry, 1, dead)].(SquadSensorState)
			for _, count := range *deadState.DesiredMemberCounts {
				if count != 0 {
					t.Fatal("cold restore resurrected durable clear")
				}
			}
			trial.send(t, "strike.observation.restarted", nil)
			trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
			if !reflect.DeepEqual(before, trial.squad(t, registry, live)) {
				t.Fatal("observer changed surviving optional allocation")
			}
		})
	}
}

func TestQueensRansomAVNativeSourceTriggersRejectUnpublishedAndForeignPremises(t *testing.T) {
	for _, premise := range []string{"unpublished", "no Started", "foreign selection", "foreign Current", "pending load", "old player load", "prepared enable"} {
		t.Run(premise, func(t *testing.T) {
			trial := newQueensRansomAVTrial(t, queensRansomAVCutoff(t, "lower"), 96)
			trial.send(t, "strike.scene.ready", map[string]any{"id": "juncture"})
			primary := trial.sessions[1]
			core := primary.selectedCore
			wire := primary.restorationWire()
			restore := func() {}
			switch premise {
			case "unpublished":
				prior := core.Published
				core.Published = false
				restore = func() { core.Published = prior }
			case "no Started":
				prior := core.Story.Started
				core.Story.Started = false
				restore = func() { core.Story.Started = prior }
			case "foreign selection":
				prior := trial.activity.selection
				trial.activity.selection = DirectorSelection{}
				restore = func() { trial.activity.selection = prior }
			case "foreign Current":
				prior := wire.current
				wire.current = &bubbleReference{Index: 192, Ordinal: 192, Kind: 1}
				restore = func() { wire.current = prior }
			case "pending load":
				prior := core.Load.GoalPhase
				core.Load.GoalPhase = 2
				restore = func() { core.Load.GoalPhase = prior }
			case "old player load":
				key := core.primaryPlayerSensorKey()
				prior := core.Senses[key]
				stale := prior
				stale.LoadEpoch ^= 1
				core.Senses[key] = stale
				restore = func() { core.Senses[key] = prior }
			case "prepared enable":
				commands := []storySensorCommand{primarySensorCommand(queensRansomLower, "pt_cloud", 29, TriggerInitialState{})}
				if err := trial.activity.projectStoryCommands(trial.ctx, "published-disable", commands); err != nil {
					t.Fatal(err)
				}
				commands[0].State = TriggerInitialState{Enabled: true}
				trial.connections[1].fail.Store(true)
				if err := trial.activity.projectStoryCommands(trial.ctx, "unwritten-enable", commands); err == nil {
					t.Fatal("selected writer failure control did not fail")
				}
				restore = func() {
					trial.connections[1].fail.Store(false)
					if err := trial.activity.projectStoryCommands(trial.ctx, "unwritten-enable", commands); err != nil {
						t.Fatal(err)
					}
				}
			}
			mark := trial.Mark()
			if premise == "foreign selection" {
				request := trial.triggerRequest(t, queensRansomLower, 39)
				trial.activity.mu.Lock()
				err := trial.activity.input(trial.ctx, primary, request)
				trial.activity.mu.Unlock()
				if err != nil {
					t.Log("foreign selection rejected unavailable service:", err)
				}
			} else {
				trial.trigger(t, queensRansomLower, 39)
			}
			trial.AssertNone(t, mark, StorySensorKey{queensRansomMission, 5, 6})
			if trial.activity.game.Snapshot().State["lowerView"] == true {
				t.Fatal("invalid source input earned optional stage")
			}
			restore()
			trial.trigger(t, queensRansomLower, 39)
			trial.active(t, mark, 6)
		})
	}
}

func TestQueensRansomAVPartialNativeQuotaAndFrozenRestore(t *testing.T) {
	trial := newQueensRansomAVTrial(t, queensRansomAVCutoff(t, "upper"), 192)
	trial.send(t, "strike.scene.ready", map[string]any{"id": "terminus"})
	key := queensRansomAVKey(t, queensRansomTop, 1, "sq_top_anchor")
	before := trial.squad(t, queensRansomTop, "sq_top_anchor")
	body := queensRansomHydraQuotaRequest(t, key, *before.Generation, 5001, []int32{1, 0})
	writeMSBUintBits(body, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, body, 0))
	core := trial.sessions[1].selectedCore
	observed, ok := core.Senses[key].SquadState()
	if !ok || !reflect.DeepEqual(observed.ConsumedByTemplate, []int32{1, 0}) ||
		trial.activity.game.Snapshot().State["clearedGroups"].(map[string]any)["sq_top_anchor"] == true {
		t.Fatal("partial optional cohort became a clear", observed)
	}
	trial.send(t, "strike.observation.restarted", nil)
	state := trial.activity.game.Snapshot().State
	if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "failed-optional-restore", Type: "strike.scene.ready", Data: map[string]any{
		"id": "terminus", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
	}}); err != nil {
		t.Fatal(err)
	}
	trial.connections[1].fail.Store(true)
	if err := trial.activity.drain(trial.ctx); err == nil {
		t.Fatal("failure control did not fail selected publication")
	}
	if !reflect.DeepEqual(before, core.MissionAuthority[key]) || len(trial.activity.game.Snapshot().Pending) == 0 {
		t.Fatal("failed publication changed committed allocation or lost durable restore")
	}
	trial.connections[1].fail.Store(false)
	if err := trial.activity.drain(trial.ctx); err != nil {
		t.Fatal(err)
	}
	after := trial.squad(t, queensRansomTop, "sq_top_anchor")
	retained, ok := core.Senses[key].SquadState()
	if !reflect.DeepEqual(before, after) || !ok || !reflect.DeepEqual(observed.ConsumedByTemplate, retained.ConsumedByTemplate) {
		t.Fatal("successful frozen retry reset partial optional lifetime", before, after, observed, retained)
	}
	// A later complete quota may earn only this optional group's durable clear.
	body = queensRansomHydraQuotaRequest(t, key, *after.Generation, 5002, []int32{1, 1})
	writeMSBUintBits(body, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, body, 0))
	if trial.activity.game.Snapshot().State["clearedGroups"].(map[string]any)["sq_top_anchor"] != true ||
		trial.activity.game.Snapshot().State["upperCleared"] == true {
		t.Fatal("optional native quota lost its own clear or completed required upper gate")
	}
}

func TestQueensRansomAVLegacyProgressDoesNotAcquireNewFiniteSpeech(t *testing.T) {
	for _, stage := range []string{"lower", "lift", "chasm", "upper", "skolas", "complete"} {
		t.Run(stage, func(t *testing.T) {
			target := stage
			if stage == "complete" {
				target = "skolas"
			}
			state := queensRansomAVCutoff(t, target)
			delete(state, "presentationFresh")
			delete(state, "presentationCues")
			if stage == "complete" {
				state["completed"], state["phase"] = true, "complete"
			}
			scene, current := "terminus", int32(192)
			if stage == "lower" || stage == "lift" {
				scene, current = "juncture", 96
			}
			trial := newQueensRansomAVTrial(t, state, current)
			mark := trial.Mark()
			trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
			trial.send(t, "strike.observation.restarted", nil)
			trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
			for _, index := range []int{3, 6, 7, 8, 9, 10, 11, 13, 14} {
				trial.AssertNone(t, mark, StorySensorKey{queensRansomMission, 5, index})
			}
			trial.noActivation(t, mark, 0)
		})
	}
}
