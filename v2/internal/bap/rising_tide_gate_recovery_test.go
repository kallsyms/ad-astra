package bap

import (
	"fmt"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func risingTideGateRecoveryEvent(t *testing.T, outer *gateObjectTrial, id, kind string, values map[string]any) {
	t.Helper()
	state := outer.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}
	for key, value := range values {
		data[key] = value
	}
	outer.activity.mu.Lock()
	defer outer.activity.mu.Unlock()
	if err := outer.activity.game.Dispatch(t.Context(), game.Event{ID: id, Type: kind, Data: data}); err != nil {
		t.Fatal(err)
	}
	if err := outer.activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
}

// Use the independently typed native F2 schema and the actual outer receiver.
// Generation, sequence and vitality are declared test values. C12 below retains
// the independently captured gate tuple, with only map and serial rebased.
func risingTideGateRecoverySense(t *testing.T, outer *gateObjectTrial, key StorySensorKey, generation, sequence uint32, retired bool) {
	t.Helper()
	vitality := uint64(15)
	if retired {
		vitality = 0
	}
	body := aKellRisingActorSense(t, key, generation, sequence, vitality, retired)
	writeMSBUintBits(body, 0, 10, uint64(outer.primary.restorationWire().sensorEpoch)<<1)
	runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, SAKind06, body, 0))
}

func risingTideGateRecoveryGeneration(t *testing.T, outer *gateObjectTrial, keys []StorySensorKey) uint32 {
	t.Helper()
	var generation uint32
	for _, key := range keys {
		state, ok := outer.activity.publishedStrikeCaptureAuthority(outer.primary, outer.primary.selectedCore, key).(ActorSensorState)
		if !ok || !state.Enabled || state.Generation == nil || *state.Generation == 0 {
			t.Fatal("gate lacks successfully published enabled lifetime", key, state)
		}
		if generation == 0 {
			generation = *state.Generation
		} else if generation != *state.Generation {
			t.Fatal("finite gate cohort has mixed lifetimes", generation, *state.Generation)
		}
	}
	return generation
}

func TestRisingTideEarlyGateTerminalBeforeLaterSupportVolumesIsAccepted(t *testing.T) {
	outer, direct, _ := risingTideNativeInputSetup(t, true, false)
	generation := risingTideGateRecoveryGeneration(t, outer, direct.keys)
	for _, key := range direct.keys {
		risingTideGateRecoverySense(t, outer, key, generation, 100, false)
	}
	request := risingTideGateTerminal(t, 0x0f7ed233)
	runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, request.Kind, request.Body, 0))
	risingTideGateRecoverySense(t, outer, direct.keys[0], generation, 101, true)
	collected := outer.collector()
	state := outer.activity.game.Snapshot().State
	if risingTideStageEarned(state, "gate-resident") || risingTideStageEarned(state, "gate-final") ||
		collected == nil || len(collected.serials) != 1 || len(collected.retired) != 1 || state["gatesCleared"] == true ||
		len(state["clearedActors"].(map[string]any)) != 1 { // Only the earlier Cyclops milestone.
		t.Fatal("early gate kill was rejected or assigned an invented individual death", collected, state)
	}
}

func TestRisingTidePartialGateRecoveryRefightsUnsatisfiedCohort(t *testing.T) {
	for _, recovery := range []string{"observer", "replacement", "committed-retry", "departure-return", "legacy-respawn"} {
		t.Run(recovery, func(t *testing.T) {
			outer, direct, main := risingTideNativeInputSetup(t, true, false)
			before := risingTideGateRecoveryGeneration(t, outer, direct.keys)
			for _, key := range direct.keys {
				risingTideGateRecoverySense(t, outer, key, before, 100, false)
			}
			first := risingTideGateTerminal(t, 0x0f7ed233)
			runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, first.Kind, first.Body, 0))
			risingTideGateRecoverySense(t, outer, direct.keys[0], before, 101, true)
			if c := outer.collector(); c == nil || len(c.serials) != 1 || len(c.retired) != 1 {
				t.Fatal("control lacks a real admitted partial finite proof", c)
			}
			switch recovery {
			case "observer":
				risingTideGateRecoveryEvent(t, outer, "observer", "strike.observation.restarted", nil)
				risingTideGateRecoveryEvent(t, outer, "restore", "strike.scene.ready", map[string]any{"id": "subway"})
			case "replacement":
				old := outer.primary
				old.closed.Store(true)
				replacement, join := admitTriggerReporter(t, main, t.Name()+"/new-primary", 19903)
				if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
					t.Fatal("test did not construct a supported replacement")
				}
				outer.primary = replacement
				advance := func(request SelectedAccountRequest) {
					t.Helper()
					runTriggerAdmissionRequest(t, replacement, request)
					if err := replacement.flushSelectedAccountPublication(t.Context(), replacement.selectedCore); err != nil {
						t.Fatal("readmission publication boundary", err)
					}
				}
				advance(NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
				goal := replacement.selectedCore.Load.Goal
				if goal.Index != 176 {
					t.Fatal("replacement did not request earned scene", goal)
				}
				var current SchemaBitWriter
				current.WriteBit(true)
				writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 176, Index: 176, Hash: EmptyDefinitionHash, Kind: 1}}})
				advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
				advance(startupLoadRequest(join, 3, goal))
				advance(startupLoadRequest(join, 0, goal))
				advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 22, 200, true, false))
				if replacement.selectedCore.Story.Started || risingTideGateRecoveryGeneration(t, outer, direct.keys) != before {
					t.Fatal("Ready-only readmission started restored encounter or refight")
				}
				advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 22, 201, true, true))
			case "departure-return":
				current := func(index int32, sequence uint32) {
					t.Helper()
					var writer SchemaBitWriter
					writer.WriteBit(true)
					writeWorldDelta(&writer, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: index, Index: index, Hash: EmptyDefinitionHash, Kind: 1}}})
					runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
					runTriggerAdmissionRequest(t, outer.primary, startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: outer.primary.serviceToken}, outer.primary.selectedCore.primaryPlayerSensorKey(), index>>3, sequence, true, true))
				}
				current(96, 200)
				current(176, 201)
			case "legacy-respawn":
				risingTideGateRecoveryEvent(t, outer, "legacy-interruption", "combat.report", map[string]any{"kind": "death", "solo": true})
				risingTideGateRecoveryEvent(t, outer, "legacy-respawn", "player.respawned", nil)
			case "committed-retry":
				risingTideGateRecoveryEvent(t, outer, "wipe", "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
				epoch := outer.activity.game.Snapshot().State["sceneEpoch"].(float64)
				risingTideGateRecoveryEvent(t, outer, "retry", "strike.checkpoint.retry", map[string]any{"scene": "subway", "epoch": epoch + 1})
			}
			after := risingTideGateRecoveryGeneration(t, outer, direct.keys)
			if after <= before {
				t.Fatal("ambiguous partial proof was discarded without a recoverable refight", before, after)
			}
			// The old terminal and old retired getter cannot complete a fresh
			// cohort, including on a different admitted core.
			runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, first.Kind, first.Body, 0))
			for _, key := range direct.keys {
				risingTideGateRecoverySense(t, outer, key, before, 210, true)
			}
			if outer.activity.game.Snapshot().State["gatesCleared"] == true {
				t.Fatal("old lifetime/receipt completed fresh cohort")
			}
			for _, key := range direct.keys {
				risingTideGateRecoverySense(t, outer, key, after, 220, false)
			}
			for index := range 5 {
				request := risingTideGateTerminal(t, uint32(0x0f7ed243+index))
				runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, request.Kind, request.Body, 0))
			}
			for _, key := range direct.keys {
				risingTideGateRecoverySense(t, outer, key, after, 230, true)
			}
			state := outer.activity.game.Snapshot().State
			if state["gatesCleared"] != true || state["subwayCleared"] == true || state["completed"] == true {
				t.Fatal("fresh five-gate native proof did not recover the independent milestone", state, outer.collector())
			}
			risingTideGateRecoveryEvent(t, outer, "completed-observer", "strike.observation.restarted", nil)
			risingTideGateRecoveryEvent(t, outer, "completed-restore", "strike.scene.ready", map[string]any{"id": "subway"})
			risingTideGateRecoveryEvent(t, outer, "completed-wipe", "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
			epoch := outer.activity.game.Snapshot().State["sceneEpoch"].(float64)
			risingTideGateRecoveryEvent(t, outer, "completed-retry", "strike.checkpoint.retry", map[string]any{"scene": "subway", "epoch": epoch + 1})
			for _, key := range direct.keys {
				actor := outer.primary.selectedCore.MissionAuthority[key].(ActorSensorState)
				if actor.Enabled || outer.activity.game.Snapshot().State["gatesCleared"] != true {
					t.Fatal("completed cohort refought on restore", key, actor)
				}
			}
		})
	}
}

func TestRisingTideGateRefightWritesFreshFiveWithoutResettingSupport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRisingTideAVTrial(t)
		a.finalHall()
		beforeSupport := a.population(risingTideSubway, "sq_warpgate1_support1", []int16{2})
		// The independent source config points each fixed F2 at these F1
		// parents. They supply routing/member context with zero dynamic demand;
		// the fixed actor's allocation lifetime is owned by F2 authority.
		parents := func() map[StorySensorKey]initialSensorRecord {
			mark := a.trial.PopulationMark()
			a.trial.Refresh(t, 1)
			a.admit()
			out := map[StorySensorKey]initialSensorRecord{}
			for _, row := range a.trial.PopulationObservations()[mark:] {
				if row.Role != 1 || row.Key.Key != risingTideSubway || row.Key.Variant != 1 ||
					!slices.Contains([]int{35, 37, 39, 41, 43}, row.Key.Index) {
					continue
				}
				state, ok := a.trial.sessions[1].selectedCore.MissionAuthority[row.Key].(SquadSensorState)
				objective := SensorReference{risingTideSubway, 3, 3}
				if !ok || state.Generation == nil || state.SpawnSeed == nil || state.AIObjective == nil ||
					*state.AIObjective != objective || state.Unknown68 == nil || *state.Unknown68 != 1 ||
					state.ObjectiveAttachment == nil || *state.ObjectiveAttachment != 0 ||
					state.MemberSelection == nil || state.MemberSelection.CandidateSet != 0 ||
					!slices.Equal(feedbackSquadCounts(t, row.Record), []int16{0}) ||
					!sensorPublicationAuthorityMatches(row.Record, state) {
					t.Fatal("written fixed-gate parent lost its complete zero-demand routing authority", row.Key, state)
				}
				out[row.Key] = row.Record
			}
			if len(out) != 5 {
				t.Fatal("expected all five source-owned fixed-gate parents in selected write", out)
			}
			return out
		}
		beforeParents := parents()
		generations := func() map[StorySensorKey]uint32 {
			mark := a.trial.PopulationMark()
			a.trial.Refresh(t, 1)
			a.admit()
			out := map[StorySensorKey]uint32{}
			for _, row := range a.trial.PopulationObservations()[mark:] {
				if row.Key.Key != risingTideSubway || row.Key.Variant != 2 || row.Key.Index < 36 {
					continue
				}
				actor, err := readDevilsLairActorAuthority(row.Record)
				if err != nil || actor.Field0 == nil || !darkWithinAVActorEnabled(t, row.Record) {
					t.Fatal("written gate authority", row.Key, err)
				}
				out[row.Key] = *actor.Field0
			}
			if len(out) != 5 {
				t.Fatal("expected exactly five written fixed gates", out)
			}
			return out
		}
		before := generations()
		a.send("strike.observation.restarted", nil)
		a.scene("subway", 176)
		after := generations()
		for key, generation := range before {
			if after[key] <= generation {
				t.Fatal("actual writer did not renew unsatisfied gate", fmt.Sprint(key), generation, after[key])
			}
		}
		afterParents := parents()
		for key, before := range beforeParents {
			after := afterParents[key]
			if before.Bits != after.Bits || !slices.Equal(before.Data, after.Data) {
				t.Fatal("fixed F2 renewal changed its retained zero-demand F1 parent authority", key)
			}
		}
		a.send("strike.scene.ready", map[string]any{"id": "subway"})
		duplicate := generations()
		for key, generation := range after {
			if duplicate[key] != generation {
				t.Fatal("duplicate restored scene repeated gate refight", key)
			}
		}
		afterSupport := a.population(risingTideSubway, "sq_warpgate1_support1", []int16{2})
		if beforeSupport.Generation == nil || afterSupport.Generation == nil || *beforeSupport.Generation != *afterSupport.Generation ||
			beforeSupport.SpawnSeed == nil || afterSupport.SpawnSeed == nil || *beforeSupport.SpawnSeed != *afterSupport.SpawnSeed {
			t.Fatal("ambiguous fixed-gate refight reset support survivors")
		}
	})
}

func TestRisingTidePendingCancelRetainsPartialGateProofAndLifetime(t *testing.T) {
	outer, direct, _ := risingTideNativeInputSetup(t, true, false)
	generation := risingTideGateRecoveryGeneration(t, outer, direct.keys)
	for _, key := range direct.keys {
		risingTideGateRecoverySense(t, outer, key, generation, 100, false)
	}
	first := risingTideGateTerminal(t, 0x0f7ed233)
	runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, first.Kind, first.Body, 0))
	risingTideGateRecoverySense(t, outer, direct.keys[0], generation, 101, true)
	before := outer.collector()
	if before == nil || len(before.serials) != 1 || len(before.retired) != 1 {
		t.Fatal("pending-cancel control lacks admitted partial proof")
	}
	observation := outer.activity.game.Snapshot().State["observationEpoch"]
	risingTideGateRecoveryEvent(t, outer, "pending", "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	risingTideGateRecoveryEvent(t, outer, "cancel", "player.respawned", map[string]any{"checkpointCancelled": true})
	if after := risingTideGateRecoveryGeneration(t, outer, direct.keys); after != generation ||
		outer.activity.game.Snapshot().State["observationEpoch"] != observation || len(outer.collector().serials) != 1 {
		t.Fatal("pending cancellation refought gates or discarded valid partial proof", generation, after, outer.collector())
	}
	// Four new terminals and the remaining getters must finish this same
	// cohort; a fifth fresh terminal/refight is neither required nor invented.
	for index := 1; index < 5; index++ {
		request := risingTideGateTerminal(t, uint32(0x0f7ed233+index))
		runTriggerAdmissionRequest(t, outer.primary, NewSelectedAccountRequest(outer.primary.serviceToken, request.Kind, request.Body, 0))
		risingTideGateRecoverySense(t, outer, direct.keys[index], generation, 102, true)
	}
	if outer.activity.game.Snapshot().State["gatesCleared"] != true {
		t.Fatal("qualified pending cancellation lost partial progress", outer.collector())
	}
}
