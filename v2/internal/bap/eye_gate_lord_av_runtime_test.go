package bap

import (
	"context"
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type gateLordAVTrial struct {
	*retailPresentationTrial
	serial uint32
}

func newGateLordAVTrial(t *testing.T, cutoff map[string]any, current int32) *gateLordAVTrial {
	t.Helper()
	trial := &gateLordAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "eye-of-a-gate-lord", Selection: eyeGateLordSelection, Scenes: map[int]int32{1: current, 2: 32},
		CutoffState: cutoff, OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffEvidence: []string{"Registered earned policy; declared decoder-boundary stimuli are not original Eye capture packets"},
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
	return trial
}

func (trial *gateLordAVTrial) send(t *testing.T, kind string, values map[string]any) {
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
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("gate-lord-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *gateLordAVTrial) enter(t *testing.T, id string, current int32) {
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

func (trial *gateLordAVTrial) input(t *testing.T, request SelectedAccountRequest) {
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
// comes from an independent captured trigger; these are not original188 bytes.
func (trial *gateLordAVTrial) trigger(t *testing.T, registry uint32, index int16) {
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

func gateLordAVKey(t *testing.T, registry uint32, family int, name string) StorySensorKey {
	t.Helper()
	key, err := (storySensorCommand{Role: 1, Registry: registry, Family: family, Name: name}).sensorKey("eye-of-a-gate-lord")
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func (trial *gateLordAVTrial) music(t *testing.T, index int) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{gateLordNarrative, 5, index}) {
			return row.State
		}
	}
	t.Fatal("actual selected writer omitted music authority", index)
	return SequenceSensorState{}
}

func (trial *gateLordAVTrial) active(t *testing.T, mark, index int) {
	t.Helper()
	for _, row := range trial.Observations()[mark:] {
		if !row.Refresh && row.Key == (StorySensorKey{gateLordNarrative, 5, index}) && row.State.Marker == 0 && row.State.StartTick >= 0 {
			return
		}
	}
	t.Fatal("no successful live writer activation", index)
}

func (trial *gateLordAVTrial) quota(t *testing.T, registry uint32, name string, consumed []int) {
	t.Helper()
	key := gateLordAVKey(t, registry, 1, name)
	role := 1
	if registry == gateLordCitadel {
		role = 2
	}
	value, ok := trial.sessions[role].selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok || value.Generation == nil || *value.Generation == 0 || value.DesiredMemberCounts == nil {
		t.Fatal("quota lacks current actual allocation", name, value)
	}
	quota := make([]int, len(*value.DesiredMemberCounts))
	positive := false
	for index, count := range *value.DesiredMemberCounts {
		quota[index] = int(count)
		positive = positive || count > 0
	}
	if !positive {
		return
	}
	if consumed == nil {
		consumed = quota
	}
	id := "optional:" + name
	if registry == gateLordCitadel {
		id = "conflux-guards"
	} else if name == "sq_north_tides_hydra" {
		id = "hydra"
	}
	trial.send(t, "strike.squad", map[string]any{"name": id, "generation": *value.Generation,
		"authorityGeneration": *value.Generation, "quota": quota, "consumedByTemplate": consumed})
}

func (trial *gateLordAVTrial) gates(t *testing.T) {
	t.Helper()
	actors := map[string]any{}
	var generation uint32
	for _, actor := range gateLordActors[:6] {
		key := gateLordAVKey(t, actor.Registry, 2, actor.Name)
		state := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		if !state.Enabled || state.Generation == nil || *state.Generation == 0 {
			t.Fatal("gate lacks an actual current allocation", actor.ID, state)
		}
		if generation != 0 && generation != *state.Generation {
			t.Fatal("finite gate proof must bind one current generation")
		}
		generation = *state.Generation
		actors[actor.ID] = map[string]any{"generation": generation, "liveSequence": 2, "retiredZeroSequence": 3}
	}
	// This is the declared complete decoder-boundary group proof. Existing
	// gate-object native fixtures independently cover its actual input codec.
	trial.send(t, "strike.actor.cohort.dead", map[string]any{"id": "transfer-gates", "trusted": true,
		"authorityGeneration": generation, "terminalSerials": []int{20, 21, 22, 23, 24, 25}, "actors": actors})
}

func gateLordAVEarnedCampus(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, eyeGateLordDefinition(), eyeGateLordSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "citadel"})
	trial.send("strike.squad", map[string]any{"name": "conflux-guards", "generation": 4, "authorityGeneration": 4,
		"quota": []int{1, 2}, "consumedByTemplate": []int{1, 2}})
	trial.send("strike.interaction", map[string]any{"name": "scan-node", "token": gateLordScanToken, "serial": 2, "authorityGeneration": 4})
	return trial
}

func gateLordAVEarnedSteps(t *testing.T) map[string]any {
	t.Helper()
	trial := gateLordAVEarnedCampus(t)
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	actors := map[string]any{}
	for _, actor := range gateLordActors[:6] {
		actors[actor.ID] = map[string]any{"generation": 4, "liveSequence": 2, "retiredZeroSequence": 3}
	}
	trial.send("strike.actor.cohort.dead", map[string]any{"id": "transfer-gates", "trusted": true,
		"authorityGeneration": 4, "terminalSerials": []int{20, 21, 22, 23, 24, 25}, "actors": actors})
	trial.send("strike.squad", map[string]any{"name": "hydra", "generation": 4, "authorityGeneration": 4,
		"quota": []int{1}, "consumedByTemplate": []int{1}})
	state := trial.runtime.Snapshot().State
	if state["campusCleared"] != true {
		t.Fatal("bounded prior policy did not earn Campus")
	}
	state["scene"] = ""
	return state
}

func TestEyeGateLordAVFullWriterFlowPreservesIndependentGates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newGateLordAVTrial(t, nil, 24)
		trial.send(t, "activity.ready", nil)
		mark := trial.Mark()
		trial.send(t, "strike.scene.ready", map[string]any{"id": "headlands"})
		trial.active(t, mark, 4)
		if intro := trial.music(t, 0); intro.Marker != 0 || intro.StartTick < 0 {
			t.Fatal("fresh landing omitted finite intro", intro)
		}
		trial.enter(t, "ember-caves", 72)
		if intro := trial.music(t, 0); intro.Marker != SequenceStoppedMarker {
			t.Fatal("committed travel retained the finite intro owner", intro)
		}
		trial.enter(t, "citadel", 32)
		trial.active(t, mark, 7)
		trial.quota(t, gateLordCitadel, "simple_south_minotaurs._squad[0]", nil)
		trial.send(t, "strike.interaction", map[string]any{"name": "scan-node", "token": gateLordScanToken,
			"serial": 50, "authorityGeneration": 1})
		trial.active(t, mark, 8)
		trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 9})
		trial.enter(t, "waking-ruins", 224)
		trial.trigger(t, gateLordNarrative, 23)
		trial.active(t, mark, 10)
		trial.enter(t, "campus", 168)
		campus := trial.music(t, 1)
		if campus.Marker != 0 || !reflect.DeepEqual(campus.Arguments, []uint32{2}) {
			t.Fatal("Campus did not select its source active choice", campus)
		}
		trial.trigger(t, gateLordNarrative, 24)
		trial.active(t, mark, 11)
		trial.quota(t, gateLordCampus, "sq_north_tides_hydra", nil)
		if trial.activity.game.Snapshot().State["campusCleared"] == true {
			t.Fatal("Hydra alone skipped six distinct current gate terminals")
		}
		trial.gates(t)
		if campus := trial.music(t, 1); campus.Marker != SequenceStoppedMarker {
			t.Fatal("earned finite Campus failed native secondary release", campus)
		}
		trial.trigger(t, gateLordNarrative, 26)
		trial.active(t, mark, 15)
		trial.enter(t, "steps", 104)
		ascent := trial.music(t, 2)
		if ascent.Marker != 0 || !reflect.DeepEqual(ascent.Arguments, []uint32{2}) {
			t.Fatal("ascent lost its explicit source silent choice", ascent)
		}
		trial.trigger(t, gateLordNarrative, 25)
		trial.active(t, mark, 16)
		trial.trigger(t, gateLordMission, 20)
		// The summit source identity is resolved independently rather than
		// borrowing a display-name index from a different mission.
		if trial.activity.game.Snapshot().State["topReached"] != true {
			t.Fatal("actual summit incident did not earn ring instruction")
		}
		trial.active(t, mark, 19)
		trial.send(t, "strike.monitor", map[string]any{"name": "pillar", "count": 0, "all": true})
		trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 17})
		trial.send(t, "strike.monitor", map[string]any{"name": "pillar", "count": 1})
		trial.active(t, mark, 17)
		boss := trial.music(t, 2)
		if boss.StartTick != ascent.StartTick || !reflect.DeepEqual(boss.Arguments, []uint32{4}) {
			t.Fatal("positive pillar changed music age or failed active boss choice", ascent, boss)
		}
		mark = trial.Mark()
		trial.send(t, "strike.actor", map[string]any{"name": "zydron", "generation": 999, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
		trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 21})
		key := gateLordAVKey(t, gateLordSteps, 2, gateLordActors[6].Name)
		actor := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		trial.send(t, "strike.actor", map[string]any{"name": "zydron", "generation": *actor.Generation, "authorityGeneration": *actor.Generation, "bodyVitality": 12})
		trial.send(t, "strike.actor.killed", map[string]any{"name": "zydron", "authorityGeneration": *actor.Generation, "killed": true,
			"requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
		trial.send(t, "strike.actor", map[string]any{"name": "zydron", "generation": *actor.Generation, "authorityGeneration": *actor.Generation, "bodyVitality": 0, "retired": true})
		trial.active(t, mark, 21)
		trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 22})
		if state := trial.music(t, 2); state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
			t.Fatal("qualified death omitted native secondary ending", state)
		}
		trial.send(t, "mission.countdown.elapsed", nil)
		if trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("actual registered completion/results failed")
		}
	})
}

func TestEyeGateLordAVRestoreKeepsSurvivorsAndMusicAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newGateLordAVTrial(t, gateLordAVEarnedSteps(t), 104)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "steps"})
		music := trial.music(t, 2)
		key := gateLordAVKey(t, gateLordSteps, 1, "sq_btm_hill")
		trial.quota(t, gateLordSteps, "sq_btm_hill", []int{1, 0})
		before := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		mark := trial.Mark()
		populationMark := trial.PopulationMark()
		trial.send(t, "strike.observation.restarted", nil)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "steps"})
		after := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		if !reflect.DeepEqual(before.Generation, after.Generation) || !reflect.DeepEqual(before.SpawnSeed, after.SpawnSeed) {
			t.Fatal("observation restore restarted live ascent cohort", before, after)
		}
		found := false
		for _, row := range trial.PopulationObservations()[populationMark:] {
			if row.Key != key || row.Refresh {
				continue
			}
			generation, seed, _ := wolvesGambitSquadWireIdentity(t, row.Record)
			if generation != nil || seed != nil {
				t.Fatal("actual restore writer reissued generation/seed", generation, seed)
			}
			found = true
		}
		if !found {
			t.Fatal("actual restore writer omitted surviving cohort")
		}
		if actual := trial.music(t, 2); !equalRetailPresentationState(music, actual, true) {
			t.Fatal("restore changed retained music age/vector", music, actual)
		}
		trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 15}, StorySensorKey{gateLordNarrative, 5, 16}, StorySensorKey{gateLordNarrative, 5, 19})
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 700, "character": "guardian"})
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		if actual := trial.music(t, 2); !equalRetailPresentationState(music, actual, true) {
			t.Fatal("cancelled checkpoint proposal restarted music", actual)
		}
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 701, "character": "guardian"})
		state := trial.activity.game.Snapshot().State
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		retry := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		if *retry.Generation <= *before.Generation || reflect.DeepEqual(retry.SpawnSeed, before.SpawnSeed) {
			t.Fatal("committed retry did not create a fresh actor attempt", before, retry)
		}
		if actual := trial.music(t, 2); actual.StartTick <= music.StartTick || actual.Marker != 0 {
			t.Fatal("committed retry omitted release/new music age", actual)
		}
	})
}

func TestEyeGateLordAVNativeTriggerAdmissionRejectsUncommittedAndForeignInputs(t *testing.T) {
	for _, name := range []string{"unpublished", "foreign selection", "pending load", "old player load", "prepared enable"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newGateLordAVTrial(t, gateLordAVEarnedCampus(t).runtime.Snapshot().State, 224)
				trial.send(t, "strike.scene.ready", map[string]any{"id": "waking-ruins"})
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
					commands := []storySensorCommand{primarySensorCommand(gateLordNarrative, "pt_vn07_020_10", 29, TriggerInitialState{})}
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
				trial.trigger(t, gateLordNarrative, 23)
				trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 10})
				restore()
				trial.trigger(t, gateLordNarrative, 23)
				trial.active(t, mark, 10)
			})
		})
	}
}

func TestEyeGateLordAVLegacyAndReturnCannotReplayFinitePresentation(t *testing.T) {
	for _, phase := range []string{"arrival", "citadel", "summit", "historical-victory"} {
		t.Run(phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cutoff := gateLordAVEarnedSteps(t)
				current, scene := int32(104), "steps"
				switch phase {
				case "arrival":
					current, scene = 24, "headlands"
				case "citadel":
					current, scene = 32, "citadel"
					cutoff["scanned"] = false
					cutoff["campusCleared"] = false
				case "summit":
					cutoff["topReached"] = true
				case "historical-victory":
					cutoff["summoned"] = true
					cutoff["clearedActors"].(map[string]any)["zydron"] = true
				}
				for key := range cutoff {
					if strings.HasPrefix(key, "presentation") || strings.HasPrefix(key, "music") {
						cutoff[key] = nil
					}
				}
				trial := newGateLordAVTrial(t, cutoff, current)
				mark := trial.Mark()
				trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
				if phase == "summit" {
					trial.trigger(t, gateLordMission, 20)
				}
				if phase == "historical-victory" {
					trial.send(t, "strike.actor", map[string]any{"name": "zydron", "generation": 99, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
				}
				trial.send(t, "strike.observation.restarted", nil)
				trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
				for _, index := range []int{4, 7, 10, 11, 15, 16, 19, 21, 22} {
					trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, index})
				}
				for _, row := range trial.Observations()[mark:] {
					if row.Key == (StorySensorKey{gateLordNarrative, 5, 0}) && row.State.Marker == 0 {
						t.Fatal("legacy reconciliation introduced finite intro", row)
					}
				}
			})
		})
	}
	synctest.Test(t, func(t *testing.T) {
		trial := newGateLordAVTrial(t, nil, 24)
		trial.send(t, "activity.ready", nil)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "headlands"})
		trial.enter(t, "ember-caves", 72)
		mark := trial.Mark()
		trial.enter(t, "headlands", 24)
		trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 0}, StorySensorKey{gateLordNarrative, 5, 4})
		if state := trial.music(t, 0); state.Marker != SequenceStoppedMarker {
			t.Fatal("return reintroduced stopped finite intro", state)
		}
	})
}

func gateLordAVNativeTerminal(t *testing.T, source []byte, actor gateLordFixedActor, serial uint32) SelectedAccountRequest {
	t.Helper()
	incident, err := DecodeStoryIncident(source)
	if err != nil {
		t.Fatal(err)
	}
	reader := newBubbleReader(incident.Payload)
	readCombatContext(reader)
	readCombatActor(reader)
	reader.u(3)
	if !reader.bit() {
		t.Fatal("independent victim has no combatant identity")
	}
	combatantOffset := reader.Position
	reader.u(32)
	reader.u(3)
	reader.u(2)
	reader.u(6)
	reader.u(2)
	if reader.bit() {
		reader.u(32)
	}
	if !reader.bit() {
		t.Fatal("independent victim has no member identity")
	}
	memberOffset := reader.Position
	reader.u(32)
	if reader.err != nil {
		t.Fatal(reader.err)
	}
	writeMSBUintBits(incident.Payload, combatantOffset, 32, uint64(actor.Combatant))
	writeMSBUintBits(incident.Payload, memberOffset, 32, uint64(actor.Member))
	report, err := DecodeCombatIncident(incident)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) ||
		*report.Victim.Identity.CombatantNameHash != actor.Combatant || *report.Victim.Unknown10 != actor.Member {
		t.Fatal("source identity failed complete native decoding", err)
	}
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return risingTideEncodeTerminalContext(t, raw, actor.Map, serial)
}

func TestEyeGateLordAVNativeZydronTerminalBindsCurrentPublishedLife(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fixture := loadDarkbladeTerminalFixture(t)
		raw, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		trial := newGateLordAVTrial(t, gateLordAVEarnedSteps(t), 104)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "steps"})
		trial.trigger(t, gateLordMission, 20)
		trial.send(t, "strike.monitor", map[string]any{"name": "pillar", "count": 1})
		source := gateLordActors[6]
		key := gateLordAVKey(t, source.Registry, 2, source.Name)
		actor := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		if !actor.Enabled || actor.Generation == nil || *actor.Generation == 0 {
			t.Fatal("boss lacks actual published currentlife", actor)
		}
		sense := func(sequence uint32, vitality uint64, retired bool) {
			body := aKellRisingActorSense(t, key, *actor.Generation, sequence, vitality, retired)
			writeMSBUintBits(body, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
			trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, body, 0))
		}
		mark := trial.Mark()
		sense(100, 14, false)
		unowned := source
		unowned.Member ^= 1
		trial.input(t, gateLordAVNativeTerminal(t, raw, unowned, 500))
		foreign := source
		foreign.Map = 21
		trial.input(t, gateLordAVNativeTerminal(t, raw, foreign, 501))
		trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 21})
		request := gateLordAVNativeTerminal(t, raw, source, 502)
		trial.input(t, request)
		trial.input(t, request)
		trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 21})
		sense(101, 0, true)
		trial.active(t, mark, 21)
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("qualified C06/native terminal failed completion")
		}
	})
}
