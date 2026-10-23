package bap

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type blackGardenAVTrial struct {
	*retailPresentationTrial
	serial uint32
}

func newBlackGardenAVTrial(t *testing.T, cutoff map[string]any, current int32) *blackGardenAVTrial {
	t.Helper()
	trial := &blackGardenAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "black-garden", Selection: marsBlackGardenActivity, Scenes: map[int]int32{1: current, 2: 208},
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

func (trial *blackGardenAVTrial) send(t *testing.T, kind string, values map[string]any) {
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
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("black-garden-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *blackGardenAVTrial) enter(t *testing.T, id string, current int32) {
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

func (trial *blackGardenAVTrial) input(t *testing.T, request SelectedAccountRequest) {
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
func (trial *blackGardenAVTrial) trigger(t *testing.T, registry uint32, index int16) {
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
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, raw, 0))
}

func blackGardenAVKey(t *testing.T, registry uint32, family int, name string) StorySensorKey {
	t.Helper()
	key, err := (storySensorCommand{Role: 1, Registry: registry, Family: family, Name: name}).sensorKey("black-garden")
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func (trial *blackGardenAVTrial) music(t *testing.T, index int) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{blackGardenNarrative, 5, index}) {
			return row.State
		}
	}
	t.Fatal("actual selected writer omitted music authority", index)
	return SequenceSensorState{}
}

func (trial *blackGardenAVTrial) active(t *testing.T, mark, index int) {
	t.Helper()
	for _, row := range trial.Observations()[mark:] {
		if !row.Refresh && row.Key == (StorySensorKey{blackGardenNarrative, 5, index}) && row.State.Marker == 0 && row.State.StartTick >= 0 {
			return
		}
	}
	t.Fatal("no successful live writer activation", index)
}

func blackGardenAVCutoff(t *testing.T, target string) map[string]any {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, blackGardenDefinition(), blackGardenSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "valley"})
	trial.send("strike.trigger", map[string]any{"name": "valley"})
	for _, group := range blackGardenCohorts["gate"].Groups {
		trial.send("strike.squad", map[string]any{"name": group.Name, "generation": 4, "authorityGeneration": 4,
			"quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	trial.send("strike.trigger", map[string]any{"name": "gate"})
	trial.send("strike.scene.ready", map[string]any{"id": "catacombs"})
	trial.send("strike.trigger", map[string]any{"name": "catacombs"})
	trial.send("strike.scene.ready", map[string]any{"id": "upper"})
	trial.send("strike.trigger", map[string]any{"name": "upper"})
	if target == "upper" {
		return trial.runtime.Snapshot().State
	}
	trial.killFixed(200, "cyclops")
	trial.send("strike.trigger", map[string]any{"name": "pit"})
	trial.killFixed(200, "hydra")
	trial.send("strike.scene.ready", map[string]any{"id": "lower"})
	trial.send("strike.trigger", map[string]any{"name": "lower"})
	if target == "lower" {
		return trial.runtime.Snapshot().State
	}
	trial.send("strike.interaction", map[string]any{"name": "west"})
	trial.send("strike.trigger", map[string]any{"name": "narrative-spire"})
	trial.send("strike.interaction", map[string]any{"name": "east"})
	trial.send("strike.interaction", map[string]any{"name": "conflux"})
	trial.send("strike.trigger", map[string]any{"name": "heart"})
	trial.send("black-garden.heart.retired", map[string]any{"id": "heart"})
	return trial.runtime.Snapshot().State
}

func (trial *blackGardenAVTrial) clear(t *testing.T, stage string) {
	t.Helper()
	for _, group := range blackGardenCohorts[stage].Groups {
		role := 1
		if stage == "gate" {
			role = 2
		}
		key := blackGardenAVKey(t, blackGardenCohorts[stage].Registry, 1, group.Name)
		state, ok := trial.sessions[role].selectedCore.MissionAuthority[key].(SquadSensorState)
		if !ok || state.Generation == nil {
			t.Fatal("current allocation absent", stage, group.Name)
		}
		trial.send(t, "strike.squad", map[string]any{"name": group.Name, "generation": *state.Generation,
			"authorityGeneration": *state.Generation, "quota": group.Counts, "consumedByTemplate": group.Counts})
	}
}

func (trial *blackGardenAVTrial) kill(t *testing.T, id string) {
	t.Helper()
	for _, actor := range blackGardenFixedActors {
		if actor.ID != id || !actor.Required {
			continue
		}
		key := blackGardenAVKey(t, actor.Registry, 2, actor.Name)
		state, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		if !ok || state.Generation == nil || !state.Enabled {
			t.Fatal("current fixed allocation absent", id, state)
		}
		trial.send(t, "strike.actor", map[string]any{"name": id, "generation": *state.Generation,
			"authorityGeneration": *state.Generation, "bodyVitality": 15, "retired": false})
		liveSequence := trial.serial
		trial.send(t, "strike.actor.killed", map[string]any{"name": id, "authorityGeneration": *state.Generation,
			"killed": true, "requiresDeathWitness": true, "terminalSerial": trial.serial + 1, "currentLifetimeSequence": liveSequence})
		trial.send(t, "strike.actor", map[string]any{"name": id, "generation": *state.Generation,
			"authorityGeneration": *state.Generation, "bodyVitality": 0, "retired": true})
		return
	}
	t.Fatal("unknown source actor", id)
}

func (trial *blackGardenAVTrial) exclusiveMusic(t *testing.T, index int, mask []uint32) SequenceSensorState {
	t.Helper()
	var selected SequenceSensorState
	for _, owner := range []int{0, 1, 4} {
		state := trial.music(t, owner)
		if owner == index {
			selected = state
			if state.Marker != 0 || state.StartTick < 0 || !reflect.DeepEqual(state.Arguments, mask) {
				t.Fatal("actual selected writer omitted expected owner/vector", index, state, mask)
			}
		} else if state.Marker != SequenceStoppedMarker {
			t.Fatal("competing sustained music owner", owner, state)
		}
	}
	return selected
}

func TestBlackGardenAVFreshArrivalAndPortalSpeechUseDistinctEarnedEvents(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newBlackGardenAVTrial(t, nil, 144)
		trial.send(t, "activity.ready", nil)
		mark := trial.Mark()
		trial.send(t, "strike.scene.ready", map[string]any{"id": "barrens"})
		trial.active(t, mark, 7)
		trial.exclusiveMusic(t, 0, nil)
		trial.enter(t, "route-3", 24)
		trial.enter(t, "valley", 208)
		trial.active(t, mark, 8)
		garden := trial.exclusiveMusic(t, 1, []uint32{15})
		trial.send(t, "strike.trigger", map[string]any{"name": "valley"})
		trial.clear(t, "gate")
		trial.active(t, mark, 10)
		trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, 11})
		mark = trial.Mark()
		trial.send(t, "strike.trigger", map[string]any{"name": "gate"})
		trial.active(t, mark, 11)
		trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, 10})
		trial.enter(t, "catacombs", 32)
		if actual := trial.exclusiveMusic(t, 1, []uint32{15}); actual.StartTick != garden.StartTick {
			t.Fatal("Garden arrival restarted native music age", garden, actual)
		}
		trial.send(t, "strike.trigger", map[string]any{"name": "catacombs"})
		trial.enter(t, "upper", 200)
		trial.send(t, "strike.trigger", map[string]any{"name": "upper"})
		trial.active(t, mark, 13)
		trial.kill(t, "cyclops")
		trial.send(t, "strike.trigger", map[string]any{"name": "pit"})
		trial.active(t, mark, 14)
		trial.kill(t, "hydra")
		trial.active(t, mark, 15)
		trial.enter(t, "lower", 104)
		trial.send(t, "strike.trigger", map[string]any{"name": "lower"})
		trial.active(t, mark, 16)
		if actual := trial.exclusiveMusic(t, 1, []uint32{15}); actual.StartTick != garden.StartTick {
			t.Fatal("whole-Garden source volume lost lower travel ownership", garden, actual)
		}
	})
}

func TestBlackGardenAVSpireRequiresOwnPublishedTriggerAfterAScan(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newBlackGardenAVTrial(t, blackGardenAVCutoff(t, "lower"), 104)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "lower"})
		mark := trial.Mark()
		trial.trigger(t, blackGardenLower, 95)
		trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, 19})
		trial.send(t, "strike.interaction", map[string]any{"name": "west"})
		trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, 19})
		populationKey := blackGardenAVKey(t, blackGardenLower, 1, "sq_foyer_goblin_a")
		population := trial.sessions[1].selectedCore.MissionAuthority[populationKey]
		trial.trigger(t, blackGardenLower, 95)
		trial.active(t, mark, 19)
		if !reflect.DeepEqual(population, trial.sessions[1].selectedCore.MissionAuthority[populationKey]) {
			t.Fatal("narrative trigger restarted surviving cluster attackers")
		}
		mark = trial.Mark()
		trial.trigger(t, blackGardenLower, 95)
		trial.send(t, "strike.observation.restarted", nil)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "lower"})
		trial.trigger(t, blackGardenLower, 95)
		trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, 19})
	})
}

func TestBlackGardenAVProgenyMusicUsesCurrentTerminalsAndRetainsPlaylistAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newBlackGardenAVTrial(t, blackGardenAVCutoff(t, "worshippers"), 104)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "lower"})
		bed := trial.exclusiveMusic(t, 4, []uint32{1})
		trial.clear(t, "worshippers")
		mark := trial.Mark()
		trial.send(t, "strike.trigger", map[string]any{"name": "boss"})
		trial.active(t, mark, 24)
		if actual := trial.exclusiveMusic(t, 4, []uint32{2}); actual.StartTick != bed.StartTick {
			t.Fatal("first boss branch restarted music", bed, actual)
		}
		for i, id := range []string{"progeny-a", "progeny-b", "progeny-c"} {
			trial.send(t, "strike.actor", map[string]any{"name": id, "generation": 999, "authorityGeneration": 1,
				"bodyVitality": 0, "retired": true})
			trial.kill(t, id)
			for _, group := range blackGardenCohorts[id].Groups {
				key := blackGardenAVKey(t, blackGardenLower, 1, group.Name)
				demand := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
				for _, count := range *demand.DesiredMemberCounts {
					if count != 0 {
						t.Fatal("boss death retained its own prior support demand", id, group.Name, demand)
					}
				}
				cleared := trial.activity.game.Snapshot().State["clearedGroups"].(map[string]any)
				if cleared[group.Name] == true {
					t.Fatal("phase retirement fabricated a support death/quota", group.Name)
				}
			}
			if actual := trial.exclusiveMusic(t, 4, []uint32{uint32(4 << i)}); actual.StartTick != bed.StartTick {
				t.Fatal("earned next playlist changed original music age", id, bed, actual)
			}
		}
		trial.active(t, mark, 25)
		trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, 26})
		trial.send(t, "mission.countdown.elapsed", nil)
		if trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("real writer flow lost normal Results")
		}
	})
}

func TestBlackGardenAVRestoreRetainsPartialCohortsAndCancelledMusicAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newBlackGardenAVTrial(t, blackGardenAVCutoff(t, "upper"), 200)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "upper"})
		bed := trial.exclusiveMusic(t, 1, []uint32{15})
		key := blackGardenAVKey(t, blackGardenUpper, 1, "sq_overlook_goblin")
		before := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		trial.send(t, "strike.squad", map[string]any{"name": "sq_overlook_goblin", "generation": *before.Generation,
			"authorityGeneration": *before.Generation, "quota": []int{2}, "consumedByTemplate": []int{1}})
		mark := trial.Mark()
		trial.send(t, "strike.observation.restarted", nil)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "upper"})
		after := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		if !reflect.DeepEqual(before.Generation, after.Generation) || !reflect.DeepEqual(before.SpawnSeed, after.SpawnSeed) {
			t.Fatal("observer restore restarted surviving optional cohort", before, after)
		}
		trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, 13}, StorySensorKey{blackGardenNarrative, 5, 14})
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 700, "character": "guardian"})
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		if actual := trial.exclusiveMusic(t, 1, []uint32{15}); actual.StartTick != bed.StartTick {
			t.Fatal("cancelled wipe changed retained music age", bed, actual)
		}
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 701, "character": "guardian"})
		state := trial.activity.game.Snapshot().State
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		retry := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		if *retry.Generation <= *before.Generation || reflect.DeepEqual(retry.SpawnSeed, before.SpawnSeed) {
			t.Fatal("committed retry did not allocate a new attempt", before, retry)
		}
		if actual := trial.exclusiveMusic(t, 1, []uint32{15}); actual.StartTick <= bed.StartTick {
			t.Fatal("committed retry did not start new music age", bed, actual)
		}
	})
}

func TestBlackGardenAVLegacyAndCommittedReturnDoNotInventFiniteSpeech(t *testing.T) {
	for _, stage := range []string{"upper", "lower", "worshippers", "historical-complete"} {
		t.Run(stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				target := stage
				if stage == "historical-complete" {
					target = "worshippers"
				}
				state := blackGardenAVCutoff(t, target)
				if stage == "historical-complete" {
					state["completed"], state["phase"] = true, "mission_complete"
				}
				for key := range state {
					if strings.HasPrefix(key, "presentation") || strings.HasPrefix(key, "music") {
						state[key] = nil
					}
				}
				current, scene := int32(104), "lower"
				if stage == "upper" {
					current, scene = 200, "upper"
				}
				trial := newBlackGardenAVTrial(t, state, current)
				mark := trial.Mark()
				trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
				trial.send(t, "strike.observation.restarted", nil)
				trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
				for _, index := range []int{7, 8, 10, 11, 13, 14, 16, 19, 23, 24, 25, 26} {
					trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, index})
				}
				if stage == "historical-complete" && trial.music(t, 4).Marker != SequenceStoppedMarker {
					t.Fatal("historical completion manufactured finite victory playback")
				}
			})
		})
	}
	synctest.Test(t, func(t *testing.T) {
		trial := newBlackGardenAVTrial(t, nil, 144)
		trial.send(t, "activity.ready", nil)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "barrens"})
		trial.enter(t, "route-1", 8)
		mark := trial.Mark()
		trial.enter(t, "barrens", 144)
		trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, 7}, StorySensorKey{blackGardenNarrative, 5, 0})
	})
}

func TestBlackGardenAVHeartRequestReleasesTravelBeforeSeparateMovieRetirement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newBlackGardenAVTrial(t, blackGardenAVCutoff(t, "lower"), 104)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "lower"})
		trial.exclusiveMusic(t, 1, []uint32{15})
		for _, id := range []string{"west", "east", "conflux"} {
			trial.send(t, "strike.interaction", map[string]any{"name": id})
		}
		state := trial.activity.game.Snapshot().State
		mark := trial.Mark()
		trial.activity.mu.Lock()
		err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "earned-heart-threshold", Type: "strike.trigger",
			Data: map[string]any{"name": "heart", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}})
		if err == nil {
			err = trial.activity.drain(trial.ctx)
		}
		trial.activity.mu.Unlock()
		// A movie request can leave a post-dispatch load publication pending.
		// This checks that exact boundary; it does not weaken production errors.
		if err != nil && !errors.Is(err, errStoryStreamPending) {
			t.Fatal(err)
		}
		state = trial.activity.game.Snapshot().State
		if state["movieRequested"] != true || state["movieRetired"] == true {
			t.Fatal("heart request manufactured native retirement", state)
		}
		trial.active(t, mark, 23)
		core := trial.sessions[1].selectedCore
		for _, index := range []int{1, 4} {
			if music := core.MissionAuthority[StorySensorKey{blackGardenNarrative, 5, index}].(SequenceSensorState); music.Marker != SequenceStoppedMarker {
				t.Fatal("movie request retained travel or introduced future worshipper music", index, music)
			}
		}
		for _, group := range blackGardenCohorts["clusters"].Groups {
			key := blackGardenAVKey(t, blackGardenLower, 1, group.Name)
			demand := core.MissionAuthority[key].(SquadSensorState)
			for _, count := range *demand.DesiredMemberCounts {
				if count != 0 {
					t.Fatal("heart boundary did not retire prior cluster demand", group.Name)
				}
			}
			if state["clearedGroups"].(map[string]any)[group.Name] == true {
				t.Fatal("heart retirement invented Vex kills", group.Name)
			}
		}
	})
}

func TestBlackGardenAVNativeTriggerAdmissionRejectsUncommittedAndForeignInputs(t *testing.T) {
	for _, name := range []string{"unpublished", "foreign selection", "foreign Current", "pending load", "old player load", "prepared enable"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newBlackGardenAVTrial(t, blackGardenAVCutoff(t, "lower"), 104)
				trial.send(t, "strike.scene.ready", map[string]any{"id": "lower"})
				trial.send(t, "strike.interaction", map[string]any{"name": "west"})
				core := trial.sessions[1].selectedCore
				var restore func()
				switch name {
				case "unpublished":
					core.Published = false
					restore = func() { core.Published = true }
				case "foreign selection":
					prior := trial.activity.selection
					trial.activity.selection = DirectorSelection{}
					restore = func() { trial.activity.selection = prior }
				case "foreign Current":
					wire := trial.sessions[1].restorationWire()
					prior := wire.current
					wire.current = &bubbleReference{Index: 32, Ordinal: 32, Kind: 1}
					restore = func() { wire.current = prior }
				case "pending load":
					prior := core.Load.GoalPhase
					core.Load.GoalPhase = 2
					restore = func() { core.Load.GoalPhase = prior }
				case "old player load":
					playerKey := core.primaryPlayerSensorKey()
					prior := core.Senses[playerKey]
					stale := prior
					stale.LoadEpoch ^= 1
					core.Senses[playerKey] = stale
					restore = func() { core.Senses[playerKey] = prior }
				case "prepared enable":
					commands := []storySensorCommand{primarySensorCommand(blackGardenLower, "pt_center", 29, TriggerInitialState{})}
					if err := trial.activity.projectStoryCommands(trial.ctx, "published-disable", commands); err != nil {
						t.Fatal(err)
					}
					// Prepare a real immutable enable plan whose selected write
					// fails. Its authority must not replace the written disable.
					commands[0].State = TriggerInitialState{Enabled: true}
					trial.connections[1].fail.Store(true)
					if err := trial.activity.projectStoryCommands(trial.ctx, "unwritten-enable", commands); err == nil {
						t.Fatal("control did not fail the selected enable write")
					}
					restore = func() {
						trial.connections[1].fail.Store(false)
						if err := trial.activity.projectStoryCommands(trial.ctx, "unwritten-enable", commands); err != nil {
							t.Fatal(err)
						}
					}
				}
				mark := trial.Mark()
				trial.trigger(t, blackGardenLower, 95)
				trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, 19})
				restore()
				trial.trigger(t, blackGardenLower, 95)
				trial.active(t, mark, 19)
			})
		})
	}
}

func TestBlackGardenAVColdAndReplacementRestoreEarnedOptionalDemand(t *testing.T) {
	for _, stage := range []string{"upper", "lower", "worshippers"} {
		t.Run(stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				state := blackGardenAVCutoff(t, stage)
				current, scene, cohort := int32(104), "lower", "clusters"
				if stage == "upper" {
					current, scene, cohort = 200, "upper", "upper"
				} else if stage == "worshippers" {
					cohort = "worshippers"
				}
				group := blackGardenCohorts[cohort].Groups[2]
				state["clearedGroups"].(map[string]any)[group.Name] = true
				trial := newBlackGardenAVTrial(t, state, current)
				trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
				core := trial.sessions[1].selectedCore
				var retained []StorySensorKey
				for _, source := range blackGardenCohorts[cohort].Groups {
					key := blackGardenAVKey(t, blackGardenCohorts[cohort].Registry, 1, source.Name)
					actual, ok := core.MissionAuthority[key].(SquadSensorState)
					if !ok || actual.DesiredMemberCounts == nil {
						t.Fatal("replacement omitted an earned optional group", cohort, source.Name)
					}
					if source.Name == group.Name {
						for _, count := range *actual.DesiredMemberCounts {
							if count != 0 {
								t.Fatal("durable clear resurrected", actual)
							}
						}
					} else if actual.Generation == nil || *actual.Generation == 0 {
						t.Fatal("cold replacement failed positive allocation", source.Name, actual)
					}
					retained = append(retained, key)
				}
				prior := map[StorySensorKey]missionSensorState{}
				for _, key := range retained {
					prior[key] = core.MissionAuthority[key]
				}
				trial.send(t, "strike.observation.restarted", nil)
				trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
				for _, key := range retained {
					if !reflect.DeepEqual(prior[key], core.MissionAuthority[key]) {
						t.Fatal("same-world restore changed retained allocation or clear", key)
					}
				}
			})
		})
	}
}

func TestBlackGardenAVLegacyRespawnRestoresOnlyEarnedMusic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newBlackGardenAVTrial(t, blackGardenAVCutoff(t, "upper"), 200)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "upper"})
		before := trial.exclusiveMusic(t, 1, []uint32{15})
		key := blackGardenAVKey(t, blackGardenUpper, 1, "sq_overlook_goblin")
		population := trial.sessions[1].selectedCore.MissionAuthority[key]
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "serial": 800, "character": "guardian"})
		if stopped := trial.music(t, 1); stopped.Marker != SequenceStoppedMarker || stopped.StartTick != -1 {
			t.Fatal("historical immediate interruption did not release music", stopped)
		}
		mark := trial.Mark()
		trial.send(t, "player.respawned", map[string]any{"scene": "lower"})
		trial.send(t, "player.respawned", map[string]any{"epoch": -1})
		if stopped := trial.music(t, 1); stopped.Marker != SequenceStoppedMarker {
			t.Fatal("foreign or stale resurrection restored music", stopped)
		}
		phase := trial.activity.game.Snapshot().State["phase"]
		trial.send(t, "player.respawned", nil)
		after := trial.exclusiveMusic(t, 1, []uint32{15})
		if after.StartTick <= before.StartTick || trial.activity.game.Snapshot().State["phase"] != phase {
			t.Fatal("qualified historical resurrection did not restore only earned music", before, after)
		}
		if !reflect.DeepEqual(population, trial.sessions[1].selectedCore.MissionAuthority[key]) {
			t.Fatal("music recovery changed actor allocation")
		}
		trial.AssertNone(t, mark, StorySensorKey{blackGardenNarrative, 5, 13}, StorySensorKey{blackGardenNarrative, 5, 14})
	})
}
