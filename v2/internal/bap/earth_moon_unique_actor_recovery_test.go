package bap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These use the accepted mission routes and actual native-shaped C06 actor
// getters. A retired zero without a terminal is deliberately not a kill.
// Observation invalidation must permit the required actor to be fought again.
type moonUniqueActorTrial struct {
	*retailPresentationTrial
	name          string
	key           StorySensorKey
	resume        func(*testing.T)
	index         int32
	readySequence uint32
}

func moonUniqueActorRecoveryTrial(t *testing.T, kind, target string, owners ...uint64) *moonUniqueActorTrial {
	t.Helper()
	var result moonUniqueActorTrial
	var sceneIndex int32
	var registry uint32
	var actorName string
	var enter func(*testing.T)
	switch kind {
	case "sword-crota":
		trial := swordCrotaAVIntro(t, owners...)
		trial.claim(t)
		trial.clear(t, "sq_chainroom_wave0_melee3", []int{1, 1})
		trial.clear(t, "sq_chainroom_wave0_support2", []int{1, 1})
		for stage, name := range []string{"prince-1", "prince-2", "prince-3"} {
			if name == target {
				break
			}
			if stage < 2 {
				trial.destroyCurrent(t, name)
			}
		}
		result.retailPresentationTrial, result.name = trial.retailPresentationTrial, target
		sceneIndex, registry = 96, swordCrotaRoom
		for _, actor := range swordCrotaFixedActors {
			if actor.ID == target {
				actorName = actor.Name
			}
		}
		enter = func(t *testing.T) { trial.serial++; trial.enter(t, "gatehouse", sceneIndex) }
	case "worlds-grave":
		trial := worldsGraveAVConsole(t, owners...)
		trial.send(t, "strike.interaction", map[string]any{"name": "console"})
		if strings.HasPrefix(target, "late-") {
			for _, name := range []string{"pool-thrall-a", "pool-thrall-b", "pool-thrall-c", "pool-thrall-d"} {
				trial.destroyCurrent(t, name)
			}
			trial.clearPublished(t, "sq_m3_push_a_c")
		}
		result.retailPresentationTrial, result.name = trial.retailPresentationTrial, target
		sceneIndex, registry = 88, worldsGraveRoom
		for _, actor := range worldsGraveFixedActors {
			if actor.ID == target {
				actorName = actor.Name
			}
		}
		enter = func(t *testing.T) { trial.enter(t, "grave", sceneIndex) }
	case "chamber-night":
		trial := chamberNightAVGrave(t, owners...)
		trial.send(t, "strike.trigger", map[string]any{"name": "ritual-approach"})
		result.retailPresentationTrial, result.name = trial.retailPresentationTrial, target
		sceneIndex, registry = 88, chamberNightRitual
		for _, actor := range chamberNightWitches {
			if actor.ID == target {
				actorName = actor.Name
			}
		}
		enter = func(t *testing.T) { trial.enter(t, "grave", sceneIndex) }
	case "shrine-oryx":
		var trial *shrineOryxAVTrial
		sceneName := "gatehouse"
		sceneIndex, registry = 96, shrineOryxGatehouse
		if target == "frigoris" {
			trial = newShrineOryxAVTrial(t, owners...)
			trial.start(t)
			trial.enter(t, "gatehouse", 96)
		} else {
			trial = shrineOryxAVGhost(t, owners...)
			trial.send(t, "strike.interaction", map[string]any{"name": "ghost"})
			sceneName, sceneIndex, registry = "shrine", 72, shrineOryxReactor
		}
		result.retailPresentationTrial, result.name = trial.retailPresentationTrial, target
		actorName = shrineOryxFixedActors[target].Actor
		enter = func(t *testing.T) { trial.enter(t, sceneName, sceneIndex) }
	default:
		t.Fatal("unknown accepted mission", kind)
	}
	scene, err := destinationPackageScene(kind, sceneIndex)
	if err != nil {
		t.Fatal(err)
	}
	actor, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), actorName, 2)
	if err != nil {
		t.Fatal(err)
	}
	result.key = StorySensorKey{registry, 2, actor.Index}
	result.index = sceneIndex
	resumes := 0
	result.resume = func(t *testing.T) {
		t.Helper()
		result.activity.mu.Lock()
		resumes++
		err := result.activity.policy.Adapter.Resume(result.ctx, result.activity, fmt.Sprintf("unique-actor-observer-proof-loss/%d", resumes))
		result.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		enter(t)
	}
	return &result
}

func (trial *moonUniqueActorTrial) actor(t *testing.T) ActorSensorState {
	t.Helper()
	state, ok := trial.sessions[1].selectedCore.MissionAuthority[trial.key].(ActorSensorState)
	if !ok || !state.Enabled || state.Generation == nil || *state.Generation == 0 {
		t.Fatal("required fixed actor has no positive published allocation", trial.name, state)
	}
	return state
}

func (trial *moonUniqueActorTrial) sense(t *testing.T, sequence uint32, retired bool) {
	t.Helper()
	session := trial.sessions[1]
	actor := trial.actor(t)
	vitality := uint64(14)
	if retired {
		vitality = 0
	}
	request := NewSelectedAccountRequest(session.serviceToken, SAKind06,
		aKellRisingActorSense(t, trial.key, *actor.Generation, sequence, vitality, retired), 0)
	if err := session.handleSelectedAccount(trial.ctx, Plaintext{Payload: request.Marshal()}); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal("native-shaped actor getter", err)
	}
	if err := session.flushSelectedAccountPublication(trial.ctx, session.selectedCore); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

func TestEarthMoonRequiredUniqueActorRetiredProofLossRecovery(t *testing.T) {
	t.Parallel()
	for kind, targets := range moonRequiredActorTargets {
		for _, target := range targets {
			t.Run(kind+"/"+target, func(t *testing.T) {
				trial := moonUniqueActorRecoveryTrial(t, kind, target)
				before := trial.actor(t)
				cohorts := moonUniquePublishedCohorts(t, trial.retailPresentationTrial)
				trial.sense(t, 800, false)
				trial.sense(t, 801, true)
				state := trial.activity.game.Snapshot().State
				actors, _ := state["actors"].(map[string]any)
				actor, _ := actors[trial.name].(map[string]any)
				if actor["retired"] != true || actor["bodyVitality"] != float64(0) || actor["generation"] != float64(*before.Generation) || actor["authorityGeneration"] != float64(*before.Generation) {
					t.Fatal("fixture did not admit a current retired-zero getter", actor)
				}
				if cleared := state["clearedActors"].(map[string]any); cleared[trial.name] == true || state["completed"] == true {
					t.Fatal("retirement without terminal invented completion")
				}
				clearsBefore, statsBefore := state["clearedActors"], state["stats"]
				trial.resume(t)
				after := trial.actor(t)
				restoredState := trial.activity.game.Snapshot().State
				if !reflect.DeepEqual(clearsBefore, restoredState["clearedActors"]) || !reflect.DeepEqual(statsBefore, restoredState["stats"]) {
					t.Fatal("recovery changed earned deaths or personal statistics")
				}
				if *after.Generation != *before.Generation+1 {
					t.Fatal("required retired actor retained an unprovable lifetime after real Resume", trial.name, *before.Generation, *after.Generation)
				}
				if !reflect.DeepEqual(before.Commands, after.Commands) || !reflect.DeepEqual(before.Route, after.Route) || !reflect.DeepEqual(before.Passengers, after.Passengers) {
					t.Fatal("recovery lost the published actor command/route/passenger vector")
				}
				if !reflect.DeepEqual(cohorts, moonUniquePublishedCohorts(t, trial.retailPresentationTrial)) {
					t.Fatal("F2 recovery changed a parent/support generation or seed", cohorts, moonUniquePublishedCohorts(t, trial.retailPresentationTrial))
				}
				trial.resume(t)
				if again := trial.actor(t); !reflect.DeepEqual(after, again) {
					t.Fatal("retained old retired boolean repeated recovery without a current getter", after, again)
				}
				trial.Refresh(t, 1)
				generation := uint32(0)
				for _, row := range trial.PopulationObservations() {
					if row.Key != trial.key {
						continue
					}
					reader := newBubbleReader(row.Record.Data)
					reader.bit()
					if !reader.bit() {
						continue
					}
					if reader.bit() {
						generation = uint32(reader.u(31))
					}
				}
				if generation != *after.Generation {
					t.Fatal("actual encoded writer did not publish the recovered generation", generation, *after.Generation)
				}
				t.Logf("D1_REQUIRED_ACTOR_RECOVERY_JSON={\"mission\":%q,\"actor\":%q,\"before_generation\":%d,\"after_generation\":%d,\"commands_nil\":%t,\"live_parent_support_cohorts\":%d}", kind, target, *before.Generation, *after.Generation, before.Commands == nil, len(cohorts))
			})
		}
	}
}

var moonRequiredActorTargets = map[string][]string{
	"sword-crota":   {"prince-1", "prince-2", "prince-3"},
	"worlds-grave":  {"pool-thrall-a", "pool-thrall-b", "pool-thrall-c", "pool-thrall-d", "late-cleaver-1", "late-cleaver-2"},
	"chamber-night": {"witch-a", "witch-b", "witch-c"},
	"shrine-oryx":   {"frigoris", "sardok"},
}

// Compare allocations that can still own live members. Already-cleared zero
// cohorts retain their accepted retirement/reset policy and no longer supply.
func moonUniquePublishedCohorts(t *testing.T, trial *retailPresentationTrial) map[StorySensorKey][2]uint32 {
	t.Helper()
	core := trial.sessions[1].selectedCore
	scene, err := destinationPackageScene(core.Catalog, trial.sessions[1].restorationWire().current.Index)
	if err != nil {
		t.Fatal(err)
	}
	names := map[StorySensorKey]SensorInitialDefinition{}
	for _, def := range scene.Sensors {
		key, err := def.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		names[key] = def
	}
	result := map[StorySensorKey][2]uint32{}
	for key, value := range core.MissionAuthority {
		state, ok := value.(SquadSensorState)
		if !ok || state.Generation == nil || *state.Generation == 0 {
			continue
		}
		live := false
		if state.DesiredMemberCounts != nil {
			for _, count := range *state.DesiredMemberCounts {
				live = live || count > 0
			}
		}
		squad := names[key]
		for actorKey, actorValue := range core.MissionAuthority {
			actor, ok := actorValue.(ActorSensorState)
			if ok && actor.Enabled && actorKey.Key == key.Key && squad.Name != "" && strings.HasPrefix(names[actorKey].Name, squad.Name+"__") {
				live = true
			}
		}
		if !live {
			continue
		}
		seed := uint32(0)
		if state.SpawnSeed != nil {
			seed = *state.SpawnSeed
		}
		result[key] = [2]uint32{*state.Generation, seed}
	}
	return result
}

func TestEarthMoonRequiredUniqueActorRecoveryRejectsUnqualifiedLoss(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"sword-crota", "worlds-grave", "chamber-night", "shrine-oryx"} {
		for _, condition := range []string{"live", "wrong-generation", "stale-sequence", "nonretired-zero"} {
			t.Run(kind+"/"+condition, func(t *testing.T) {
				target := moonRequiredActorTargets[kind][0]
				trial := moonUniqueActorRecoveryTrial(t, kind, target)
				before := trial.actor(t)
				trial.sense(t, 800, false)
				session := trial.sessions[1]
				generation, sequence, vitality, retired := *before.Generation, uint32(801), uint64(0), true
				switch condition {
				case "live":
					vitality, retired = 9, false
				case "wrong-generation":
					generation++
				case "stale-sequence":
					sequence = 799
				case "nonretired-zero":
					retired = false
				}
				request := NewSelectedAccountRequest(session.serviceToken, SAKind06, aKellRisingActorSense(t, trial.key, generation, sequence, vitality, retired), 0)
				if err := session.handleSelectedAccount(trial.ctx, Plaintext{Payload: request.Marshal()}); err != nil && !errors.Is(err, errStoryStreamPending) {
					t.Fatal(err)
				}
				trial.resume(t)
				if after := trial.actor(t); !reflect.DeepEqual(before, after) {
					t.Fatal("unqualified loss recreated a live/unproven actor", before, after)
				}
				if trial.activity.game.Snapshot().State["completed"] == true {
					t.Fatal("recovery negative invented mission completion")
				}
			})
		}
	}
}

// Readiness and frozen-write controls use the same native-shaped player input
// as the accepted route helpers, allowing the test to inspect an expected error.
func (trial *moonUniqueActorTrial) readyInput(t *testing.T) error {
	t.Helper()
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: trial.index, Ordinal: trial.index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(trial.index, true, true); err != nil {
		return err
	}
	trial.readySequence++
	request := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0), core.primaryPlayerSensorKey(), trial.index>>3, 100000+trial.readySequence, true, true)
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		return err
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if core.Story != nil {
		if err := trial.activity.advanceRetainedStoryStartup(trial.ctx, session, core); err != nil {
			return err
		}
	}
	return trial.activity.input(trial.ctx, session, request)
}

func TestEarthMoonRequiredActorRecoveryFrozenWholeWrite(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"sword-crota", "worlds-grave", "chamber-night", "shrine-oryx"} {
		t.Run(kind, func(t *testing.T) {
			trial := moonUniqueActorRecoveryTrial(t, kind, moonRequiredActorTargets[kind][0])
			before := trial.actor(t)
			trial.sense(t, 800, false)
			trial.sense(t, 801, true)
			trial.activity.mu.Lock()
			err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "frozen-actor-recovery")
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			trial.connections[1].fail.Store(true)
			if err := trial.readyInput(t); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("expected failed recovery write", err)
			}
			session := trial.sessions[1]
			trial.activity.mu.Lock()
			session.mu.Lock()
			published, ok := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, trial.key).(ActorSensorState)
			session.mu.Unlock()
			trial.activity.mu.Unlock()
			if !ok || published.Generation == nil || *published.Generation != *before.Generation {
				t.Fatal("unwritten recovery became published earning", published)
			}
			if len(trial.activity.storyPending) != 1 || len(trial.activity.game.Snapshot().Pending) == 0 {
				t.Fatal("failed recovery lost immutable plan or durable outbox")
			}
			var frozen initialSensorRecord
			for _, plan := range trial.activity.storyPending {
				for _, batch := range plan.batches {
					for _, row := range batch.rows {
						if row.RowKind != SASensorAuthUpdate {
							continue
						}
						stream, _, _, _ := admissionStreamForTest(t, row.Body)
						for _, record := range stream.Records {
							if record.Key == trial.key {
								frozen = record.initialSensorRecord
							}
						}
					}
				}
			}
			if frozen.Bits == 0 {
				t.Fatal("immutable failed plan omitted required actor")
			}
			mark := trial.PopulationMark()
			trial.connections[1].fail.Store(false)
			trial.activity.mu.Lock()
			err = trial.activity.drain(trial.ctx)
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, row := range trial.PopulationObservations()[mark:] {
				if row.Key == trial.key && row.Record.Bits == frozen.Bits && bytes.Equal(row.Record.Data, frozen.Data) {
					found = true
				}
			}
			if !found {
				t.Fatal("retry recomputed frozen actor bytes")
			}
			after := trial.actor(t)
			if *after.Generation != *before.Generation+1 || !reflect.DeepEqual(before.Commands, after.Commands) {
				t.Fatal("retry allocated twice or lost source vector", before, after)
			}
			if len(trial.activity.storyPending) != 0 || len(trial.activity.game.Snapshot().Pending) != 0 {
				t.Fatal("successful recovery left pending work")
			}
		})
	}
}

func TestEarthMoonRequiredActorRecoveryValidatedPrimaryReplacement(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"sword-crota", "worlds-grave", "chamber-night", "shrine-oryx"} {
		t.Run(kind, func(t *testing.T) {
			trial := moonUniqueActorRecoveryTrial(t, kind, moonRequiredActorTargets[kind][0])
			before := trial.actor(t)
			trial.sense(t, 800, false)
			trial.sense(t, 801, true)
			old := trial.sessions[1]
			old.closed.Store(true)
			next, request := admitGeneratedMissionForTest(t, trial.main, "unique-actor-replacement", trial.activity.selection, old.selectedCore.Join.Identity.ConnectionIdentity+1)
			if err := next.attachGeneratedMission(kind); err != nil {
				t.Fatal(err)
			}
			next.lifetime = trial.ctx
			connection := &retailPresentationConn{}
			next.conn, next.outbound = connection, make(chan outboundBatch, 8)
			next.crypto, next.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
			writerCtx, cancel := context.WithCancel(trial.ctx)
			done := make(chan struct{})
			go func() {
				defer close(done)
				for {
					select {
					case <-writerCtx.Done():
						return
					case batch := <-next.outbound:
						err := next.writeMessages(batch.messages)
						if err == nil {
							err = trial.record(1, batch.messages)
						}
						if batch.done != nil {
							batch.done <- err
						}
					}
				}
			}()
			t.Cleanup(func() { cancel(); <-done })
			trial.sessions[1], trial.connections[1] = next, connection
			if state := trial.actor(t); *state.Generation != *before.Generation {
				t.Fatal("unpublished replacement invented a renewed allocation", before, state)
			}
			rows, err := next.publishSelectedAccountCore(request)
			if err != nil {
				t.Fatal(err)
			}
			if err := next.writeMessages(selectedAccountResponseBatch(rows)); err != nil {
				t.Fatal("replacement baseline", err)
			}
			if state := trial.actor(t); *state.Generation != *before.Generation {
				t.Fatal("baseline alone renewed the actor before fresh Playing")
			}
			core := next.selectedCore
			current := movieCurrentRequest(request, trial.index, core.Load.Goal.Hash)
			if err := next.handleSelectedAccount(trial.ctx, Plaintext{Payload: current.Marshal()}); err != nil {
				t.Fatal("replacement Current constructor", err)
			}
			startupLoad(t, next, request, trial.ctx, 3, core.Load.Goal)
			if _, err := next.handleSelectedAccountCore(trial.ctx, startupLoadRequest(request, 0, core.Load.Goal)); err != nil {
				t.Fatal(err)
			}
			if err := next.flushSelectedAccountPublication(trial.ctx, core); err != nil {
				t.Fatal(err)
			}
			if err := trial.readyInput(t); err != nil {
				t.Fatal("replacement fresh Started", err)
			}
			after := trial.actor(t)
			if *after.Generation != *before.Generation+1 || !reflect.DeepEqual(before.Commands, after.Commands) {
				t.Fatal("new primary lost or repeated the required recovery", *before.Generation, *after.Generation, core.Published, core.ClientSceneInitialized, core.Story.Started, core.Load, trial.activity.game.Snapshot().State["needsRestore"], trial.activity.game.Snapshot().State["scene"])
			}
			stale := NewSelectedAccountRequest(old.serviceToken, SAKind06, aKellRisingActorSense(t, trial.key, *before.Generation, 900, 0, true), 0)
			_ = old.handleSelectedAccount(trial.ctx, Plaintext{Payload: stale.Marshal()})
			if current := trial.actor(t); !reflect.DeepEqual(after, current) {
				t.Fatal("retired old primary changed replacement allocation", after, current)
			}
		})
	}
}

// The original Crota C12 shape is rebound only to installed normal victim
// identities. The owner fixture matches its original canonical character.
func TestEarthMoonRequiredActorRecoveryNeedsFreshNativeTerminal(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"sword-crota", "worlds-grave", "chamber-night", "shrine-oryx"} {
		t.Run(kind, func(t *testing.T) {
			target := moonRequiredActorTargets[kind][0]
			trial := moonUniqueActorRecoveryTrial(t, kind, target, 0x2000000011f35ec8)
			combatant, member := uint32(0), uint32(0)
			switch kind {
			case "sword-crota":
				for _, actor := range swordCrotaFixedActors {
					if actor.ID == target {
						combatant, member = actor.Combatant, actor.Member
					}
				}
			case "worlds-grave":
				for _, actor := range worldsGraveFixedActors {
					if actor.ID == target {
						combatant, member = actor.Combatant, actor.Member
					}
				}
			case "chamber-night":
				combatant, member = 0x5c8cc608, chamberNightWitches[0].Member
			case "shrine-oryx":
				combatant, member = 0x7dbd1475, shrineOryxFixedActors[target].Member
			}
			terminal := func(serial uint32) SelectedAccountRequest {
				return shrineOryxAVTerminal(t, &shrineOryxAVTrial{retailPresentationTrial: trial.retailPresentationTrial}, combatant, member, serial)
			}
			native := func(request SelectedAccountRequest) {
				t.Helper()
				session := trial.sessions[1]
				if err := session.handleSelectedAccount(trial.ctx, Plaintext{Payload: request.Marshal()}); err != nil && !errors.Is(err, errStoryStreamPending) {
					t.Fatal(err)
				}
			}
			trial.sense(t, 800, false)
			trial.sense(t, 801, true)
			rejected := terminal(20000)
			native(rejected) // A late terminal cannot qualify an already retired life.
			trial.resume(t)
			renewed := trial.actor(t)
			trial.sense(t, 900, false)
			native(rejected) // Same old transport occurrence cannot become a new kill.
			state := trial.activity.game.Snapshot().State
			if state["clearedActors"].(map[string]any)[target] == true || kind == "shrine-oryx" && state["frigorisDefeated"] == true {
				t.Fatal("old terminal completed the renewed actor")
			}
			native(terminal(20001))
			trial.sense(t, 901, true)
			state = trial.activity.game.Snapshot().State
			if state["clearedActors"].(map[string]any)[target] != true && !(kind == "shrine-oryx" && state["frigorisDefeated"] == true) {
				t.Fatal("fresh current native terminal/getter could not complete required actor", state)
			}
			// Existing earned retirement may advance a disabled generation. It
			// must never become a new enabled life through the recovery policy.
			retired := trial.sessions[1].selectedCore.MissionAuthority[trial.key].(ActorSensorState)
			trial.resume(t)
			retained := trial.sessions[1].selectedCore.MissionAuthority[trial.key].(ActorSensorState)
			if retained.Generation == nil || *retained.Generation != *retired.Generation || retained.Enabled {
				t.Fatal("earned native death was refought", *renewed.Generation, retired, retained)
			}
		})
	}
}

// These dispatch the existing checkpoint policy boundary, while the actor loss
// itself is collected through the selected native C06 path and read back from
// the real writer authority. Modern cancellation keeps the observation epoch;
// a legacy accepted interruption invalidates it and needs a new required life.
func TestEarthMoonRequiredActorRecoveryCheckpointBoundaries(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"sword-crota", "worlds-grave", "chamber-night", "shrine-oryx"} {
		for _, boundary := range []string{"pending-cancel", "legacy-respawn", "committed-retry"} {
			t.Run(kind+"/"+boundary, func(t *testing.T) {
				target := moonRequiredActorTargets[kind][0]
				if kind == "shrine-oryx" {
					target = "sardok"
				}
				trial := moonUniqueActorRecoveryTrial(t, kind, target)
				trial.sense(t, 800, false)
				trial.sense(t, 801, true)
				before := trial.actor(t)
				state := trial.activity.game.Snapshot().State
				scene, epoch := state["scene"], state["sceneEpoch"]
				dispatch := func(eventType string, values map[string]any) {
					t.Helper()
					data := map[string]any{"scene": scene, "epoch": epoch}
					for key, value := range values {
						data[key] = value
					}
					trial.readySequence++
					trial.Dispatch(t, game.Event{ID: fmt.Sprintf("moon-recovery-checkpoint/%d", trial.readySequence), Type: eventType, Data: data})
				}
				death := map[string]any{"kind": "death", "solo": true, "checkpointWipe": true}
				if boundary != "legacy-respawn" {
					death["checkpointTarget"] = map[string]any{"scene": scene, "phase": state["phase"], "index": trial.index, "epoch": epoch}
				}
				dispatch("combat.report", death)
				if trial.activity.game.Snapshot().State["interrupted"] != true {
					t.Fatal("checkpoint fixture did not interrupt current restricted scene")
				}
				switch boundary {
				case "pending-cancel":
					observation := state["observationEpoch"]
					dispatch("player.respawned", map[string]any{"checkpointCancelled": true})
					if after := trial.actor(t); !reflect.DeepEqual(before, after) {
						t.Fatal("pending cancellation renewed existing lifetime", before, after)
					}
					if current := trial.activity.game.Snapshot().State; current["observationEpoch"] != observation || current["interrupted"] == true {
						t.Fatal("modern cancellation discarded current observation", current)
					}
				case "legacy-respawn":
					dispatch("player.respawned", nil)
					after := trial.actor(t)
					if *after.Generation != *before.Generation+1 {
						t.Fatal("legacy proof loss stranded required actor", *before.Generation, *after.Generation)
					}
					dispatch("player.respawned", nil)
					if again := trial.actor(t); !reflect.DeepEqual(after, again) {
						t.Fatal("duplicate respawn repeated recovery", after, again)
					}
				case "committed-retry":
					dispatch("strike.checkpoint.retry", map[string]any{"epoch": epoch.(float64) + 1})
					current := trial.activity.game.Snapshot().State
					if current["interrupted"] == true || len(current["requiredActorRecoveries"].(map[string]any)) != 0 {
						t.Fatal("committed retry retained former recovery intent", current)
					}
					if current["completed"] == true {
						t.Fatal("retry inferred required death")
					}
				}
			})
		}
	}
}
