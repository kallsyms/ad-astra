package bap

import (
	"encoding/json"
	"fmt"

	"reflect"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The cutoff earns the ordinary preceding gates through the registered script.
// Subsequent C06/C12 inputs are schema-valid decoder-boundary stimuli, not a
// recording of retail Nexus or an emulator execution.
func nexusActorRecoveryCutoff(t *testing.T) map[string]any {
	t.Helper()
	policy := newEarnedCheckpointTrial(t, nexusDefinition(), nexusSpec())
	policy.send("strike.scene.ready", map[string]any{"id": "engineering"})
	policy.clear("servitor_1", "servitor_2", "servitor_3")
	policy.send("strike.scene.ready", map[string]any{"id": "ruins"})
	for i := 1; i <= 5; i++ {
		policy.clear(fmt.Sprintf("guard_%d", i))
	}
	return policy.runtime.Snapshot().State
}

func nexusActorRecoveryCase() threeMissionRecoveryCase {
	return threeMissionRecoveryCase{
		kind: "nexus", scene: "ruins", id: "sekrion", selection: installedStrikeActivities[306].Selection,
		current: nexusRuinsScene, publicCurrent: 120, registry: nexusRegistry,
		actor: "ruins_phase.sq_boss__ultra_hydra", parent: "ruins_phase.sq_boss",
		support: "ruins_phase.sq_strike01_4", member: 0xa1c3e84c, combatant: nexusSekrionCombatant,
	}
}

func TestNexusRequiredActorObserverRecoveryPreservesSurvivors(t *testing.T) {
	t.Parallel()
	item := nexusActorRecoveryCase()
	for _, retired := range []bool{false, true} {
		t.Run(fmt.Sprintf("retired=%v", retired), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newThreeMissionActorRecoveryTrial(t, item, nexusActorRecoveryCutoff(t))
				trial.send(t, "strike.squad", map[string]any{"name": "guard_6", "generation": 4,
					"authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
				core := trial.sessions[1].selectedCore
				key := trial.actorKey(t, item, 2, item.actor)
				before := core.MissionAuthority[key].(ActorSensorState)
				if !before.Enabled || before.Generation == nil || *before.Generation == 0 {
					t.Fatal("earned last guard did not publish a positive required actor", before)
				}
				trial.sense(t, item, *before.Generation, 10, false)
				parent := core.MissionAuthority[trial.actorKey(t, item, 1, item.parent)]
				support := core.MissionAuthority[trial.actorKey(t, item, 1, item.support)]
				if retired {
					trial.sense(t, item, *before.Generation, 0, true)
				}
				actor := trial.activity.game.Snapshot().State["actors"].(map[string]any)["sekrion"].(map[string]any)
				if actor["generation"] != float64(*before.Generation) || actor["retired"] != retired {
					t.Fatal("actual collector did not admit the declared actor life", actor)
				}
				if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "nexus-observer-reset"); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				after := core.MissionAuthority[key].(ActorSensorState)
				if retired && *after.Generation <= *before.Generation || !retired && *after.Generation != *before.Generation {
					t.Fatalf("unproven life unavailable or living survivor restarted: retired=%v beforeG%d afterG%d", retired, *before.Generation, *after.Generation)
				}
				if !reflect.DeepEqual(parent, core.MissionAuthority[trial.actorKey(t, item, 1, item.parent)]) ||
					!reflect.DeepEqual(support, core.MissionAuthority[trial.actorKey(t, item, 1, item.support)]) {
					t.Fatal("required actor recovery changed independent parent or living support")
				}
				// A stale retained retired boolean cannot renew the fresh life twice.
				if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "nexus-observer-reset-again"); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				if got := core.MissionAuthority[key]; !reflect.DeepEqual(got, after) {
					t.Fatal("repeat reset without fresh getter renewed the actor", got)
				}
				trial.sense(t, item, *after.Generation, 10, false)
				trial.input(t, trial.terminal(t, item))
				trial.sense(t, item, *after.Generation, 0, true)
				if trial.activity.game.Snapshot().State["completed"] != true {
					t.Fatal("recovered life did not accept real native terminal", trial.activity.game.Snapshot().State)
				}
				if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "nexus-completed-reset"); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				if got := core.MissionAuthority[key].(ActorSensorState); *got.Generation != *after.Generation {
					t.Fatal("completed actor renewed", got)
				}
				trial.Refresh(t, 1)
				found := false
				for _, row := range trial.PopulationObservations() {
					if row.Key != key {
						continue
					}
					wire, err := readDevilsLairActorAuthority(row.Record)
					if err != nil {
						t.Fatal(err)
					}
					if wire.Field0 != nil && *wire.Field0 == *after.Generation {
						found = true
					}
				}
				if !found {
					t.Fatal("successful selected writer never published the required generation")
				}
				output, err := json.Marshal(map[string]any{"retired": retired, "before_generation": *before.Generation, "after_generation": *after.Generation, "populations": trial.PopulationObservations(), "presentation": trial.Observations(), "final_state": trial.activity.game.Snapshot().State})
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("NEXUS_RECOVERY_WRITER %s", output)
			})
		})
	}
}

func TestNexusRequiredActorRecoveryRetainsFailedWriteAndRejectsObsoleteIntent(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		item := nexusActorRecoveryCase()
		trial := newThreeMissionActorRecoveryTrial(t, item, nexusActorRecoveryCutoff(t))
		trial.send(t, "strike.squad", map[string]any{"name": "guard_6", "generation": 4,
			"authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
		core := trial.sessions[1].selectedCore
		key := trial.actorKey(t, item, 2, item.actor)
		before := core.MissionAuthority[key].(ActorSensorState)
		trial.sense(t, item, *before.Generation, 10, false)
		trial.sense(t, item, *before.Generation, 0, true)
		if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "nexus-failed-recovery"); err != nil {
			t.Fatal(err)
		}
		trial.connections[1].fail.Store(true)
		for attempt := 0; attempt < 2; attempt++ {
			if err := trial.activity.drain(trial.ctx); err == nil {
				t.Fatal("partial selected write did not fail")
			}
			published := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], core, key)
			if !reflect.DeepEqual(before, published) || len(trial.activity.game.Snapshot().Pending) == 0 {
				t.Fatal("partial write changed published generation or consumed durable recovery")
			}
		}
		// The generic collector can see staged authority during this failed
		// same-controller write. It must not acknowledge the recovery request.
		trial.serial++
		staged := aKellRisingActorSense(t, key, *before.Generation+1, trial.serial+5000, 10, false)
		writeMSBUintBits(staged, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
		stagedRequest := NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, staged, 0)
		if _, err := trial.sessions[1].destinationCoreSensorFeedback(stagedRequest); err != nil {
			t.Fatal(err)
		}
		trial.activity.mu.Lock()
		stagedErr := trial.activity.input(trial.ctx, trial.sessions[1], stagedRequest)
		trial.activity.mu.Unlock()
		pending, _ := trial.activity.game.Snapshot().State["sekrionRecovery"].(map[string]any)
		if stagedErr == nil || pending["generation"] != float64(*before.Generation) {
			t.Fatal("unpublished staged getter consumed qualified recovery intent", stagedErr, pending)
		}
		trial.connections[1].fail.Store(false)
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		after := core.MissionAuthority[key].(ActorSensorState)
		if *after.Generation != *before.Generation+1 {
			t.Fatal("frozen successful retry did not renew exactly once", before, after)
		}
		command := game.Command{ID: "obsolete-recovery", Type: "encounter.activate", Objective: "nexus_recover_sekrion"}
		if err := trial.activity.policy.Adapter.Project(trial.ctx, trial.activity, command, trial.activity.game.Snapshot().State); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
			t.Fatal("obsolete recovery renewed a later lifetime")
		}
		// This admitted getter reaches a newly published actor while its support
		// output fails. The committed input must acknowledge recovery despite the
		// later unrelated drain error; otherwise the next real loss cannot rearm.
		trial.connections[1].fail.Store(true)
		trial.serial++
		raw := aKellRisingActorSense(t, key, *after.Generation, trial.serial+5000, 5, false)
		writeMSBUintBits(raw, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
		request := NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, raw, 0)
		if _, err := trial.sessions[1].destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		trial.activity.mu.Lock()
		err := trial.activity.input(trial.ctx, trial.sessions[1], request)
		trial.activity.mu.Unlock()
		if err == nil || trial.activity.game.Snapshot().State["sekrionRecovery"] != nil {
			t.Fatal("committed new-life getter did not acknowledge through unrelated failed output", err, trial.activity.game.Snapshot().State["sekrionRecovery"])
		}
		trial.connections[1].fail.Store(false)
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		trial.sense(t, item, *after.Generation, 0, true)
		if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "nexus-renewed-life-also-unavailable"); err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		if got := core.MissionAuthority[key].(ActorSensorState); *got.Generation != *after.Generation+1 {
			t.Fatal("second genuinely unavailable allocation could not renew", got)
		}
	})
}

func TestNexusRequiredActorRecoveryWaitsForActualC03Started(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		item := nexusActorRecoveryCase()
		trial := newThreeMissionActorRecoveryTrial(t, item, nexusActorRecoveryCutoff(t))
		trial.send(t, "strike.squad", map[string]any{"name": "guard_6", "generation": 4,
			"authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
		key := trial.actorKey(t, item, 2, item.actor)
		for occurrence := 0; occurrence < 2; occurrence++ {
			old := trial.sessions[1]
			before := old.selectedCore.MissionAuthority[key].(ActorSensorState)
			trial.sense(t, item, *before.Generation, 10, false)
			trial.sense(t, item, *before.Generation, 0, true)
			old.closed.Store(true)
			replacement, join := admitTriggerReporter(t, trial.main, fmt.Sprintf("%s/replacement-%d", t.Name(), occurrence), 19603+uint64(occurrence))
			defer replacement.selectedCore.Publication.stop()
			if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
				t.Fatal("actual C03 did not replace the earned primary")
			}
			trial.sessions[1] = replacement
			advance := func(request SelectedAccountRequest) {
				t.Helper()
				runTriggerAdmissionRequest(t, replacement, request)
				if err := replacement.flushSelectedAccountPublication(t.Context(), replacement.selectedCore); err != nil {
					t.Fatal(err)
				}
			}
			advance(NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
			goal := replacement.selectedCore.Load.Goal
			if goal.Index != nexusRuinsScene {
				t.Fatal("replacement lost earned arena", goal)
			}
			var current SchemaBitWriter
			current.WriteBit(true)
			writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: nexusRuinsScene, Index: nexusRuinsScene, Hash: EmptyDefinitionHash, Kind: 1}}})
			advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
			advance(startupLoadRequest(join, 3, goal))
			advance(startupLoadRequest(join, 0, goal))
			sequence := uint32(22000 + occurrence*100)
			advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 27, sequence, true, false))
			ready := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
			if *ready.Generation != *before.Generation {
				t.Fatal("Ready-only primary renewed the unavailable actor")
			}
			advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 27, sequence+1, true, true))
			after := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
			if *after.Generation != *before.Generation+1 {
				t.Fatalf("Started primary failed renewal: beforeG%d afterG%d published=%v started=%v publishing=%v load=%+v request=%+v pending=%d storyPending=%d", *before.Generation, *after.Generation, replacement.selectedCore.Published, replacement.selectedCore.Story.Started, replacement.selectedCore.MissionPublishing, replacement.selectedCore.Load, trial.activity.game.Snapshot().State["sekrionRecovery"], len(trial.activity.game.Snapshot().Pending), len(trial.activity.storyPending))
			}
		}
		current := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		trial.sense(t, item, *current.Generation, 10, false)
		trial.input(t, trial.terminal(t, item))
		trial.sense(t, item, *current.Generation, 0, true)
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("twice-replaced actor cannot earn native terminal completion")
		}
	})
}
