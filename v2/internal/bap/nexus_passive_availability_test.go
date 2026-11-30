package bap

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
)

func nexusPassiveServing(t *testing.T) (*threeMissionActorRecoveryTrial, threeMissionRecoveryCase) {
	t.Helper()
	item := nexusActorRecoveryCase()
	trial := newThreeMissionActorRecoveryTrial(t, item, nexusActorRecoveryCutoff(t))
	trial.send(t, "strike.squad", map[string]any{"name": "guard_6", "generation": 4,
		"authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
	return trial, item
}

func nexusPassiveHold(t *testing.T, trial *threeMissionActorRecoveryTrial) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": "ruins", "phase": "boss", "index": nexusRuinsScene, "epoch": state["sceneEpoch"]}})
	if trial.activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("classified modern proposal did not hold active gameplay")
	}
}

func nexusPassiveResume(t *testing.T, trial *threeMissionActorRecoveryTrial, cancel bool, label string) {
	t.Helper()
	if cancel {
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
	}
	if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, label); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.drain(trial.ctx); err != nil {
		t.Fatal(err)
	}
}

func TestNexusPassiveAvailabilityPendingRetirementTwins(t *testing.T) {
	t.Parallel()
	for _, cancel := range []bool{false, true} {
		for _, retired := range []bool{false, true} {
			t.Run(fmt.Sprintf("cancel=%v/retired=%v", cancel, retired), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial, item := nexusPassiveServing(t)
					core := trial.sessions[1].selectedCore
					key := trial.actorKey(t, item, 2, item.actor)
					before := core.MissionAuthority[key].(ActorSensorState)
					trial.sense(t, item, *before.Generation, 10, false)
					nexusPassiveHold(t, trial)
					held := trial.activity.game.Snapshot().State
					parent := core.MissionAuthority[trial.actorKey(t, item, 1, item.parent)]
					support := core.MissionAuthority[trial.actorKey(t, item, 1, item.support)]
					body := uint64(10)
					if retired {
						body = 0
					}
					trial.sense(t, item, *before.Generation, body, retired)
					observed := trial.activity.game.Snapshot().State
					if !reflect.DeepEqual(held["actors"], observed["actors"]) || !reflect.DeepEqual(held["stats"], observed["stats"]) ||
						observed["phase"] != "boss" || observed["completed"] == true {
						t.Fatal("passive getter progressed held actor, statistics or phase", observed)
					}
					nexusPassiveResume(t, trial, cancel, "nexus-passive-first")
					after := core.MissionAuthority[key].(ActorSensorState)
					want := *before.Generation
					if retired {
						want++
					}
					if *after.Generation != want {
						t.Fatal("held native availability lost or living actor restarted", retired, cancel, *before.Generation, *after.Generation)
					}
					if !reflect.DeepEqual(parent, core.MissionAuthority[trial.actorKey(t, item, 1, item.parent)]) ||
						!reflect.DeepEqual(support, core.MissionAuthority[trial.actorKey(t, item, 1, item.support)]) {
						t.Fatal("passive recovery changed earned parent or surviving support")
					}
					nexusPassiveResume(t, trial, false, "nexus-passive-repeat")
					if got := core.MissionAuthority[key].(ActorSensorState); *got.Generation != want {
						t.Fatal("repeat reset renewed a life twice")
					}
					trial.Refresh(t, 1)
					output, err := json.Marshal(map[string]any{"cancel_before_resume": cancel, "retired": retired,
						"held": held, "after_getter": observed, "before_generation": *before.Generation, "after_generation": *after.Generation,
						"population_writer": trial.PopulationObservations(), "state": trial.activity.game.Snapshot().State})
					if err != nil {
						t.Fatal(err)
					}
					t.Logf("NEXUS_PASSIVE_WRITER %s", output)
				})
			})
		}
	}
}

func TestNexusPassiveAvailabilityFirstHeldGetterAndNewPublishedLife(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, item := nexusPassiveServing(t)
		core := trial.sessions[1].selectedCore
		key := trial.actorKey(t, item, 2, item.actor)
		before := core.MissionAuthority[key].(ActorSensorState)
		// No ordinary actor getter precedes the first held native retirement.
		nexusPassiveHold(t, trial)
		trial.sense(t, item, *before.Generation, 0, true)
		nexusPassiveResume(t, trial, true, "nexus-first-held-getter")
		renewed := core.MissionAuthority[key].(ActorSensorState)
		if *renewed.Generation != *before.Generation+1 {
			t.Fatal("first held getter could not recover published actor", before, renewed)
		}
		// The old request has not been acknowledged by an active G2 getter.
		// The first G2 retirement during another hold must supersede G1 intent.
		nexusPassiveHold(t, trial)
		trial.sense(t, item, *renewed.Generation, 0, true)
		pending, _ := trial.activity.game.Snapshot().State["sekrionRecovery"].(map[string]any)
		if pending["generation"] != float64(*before.Generation) || pending["issued"] != true {
			t.Fatal("fixture acknowledged G2 through held active bookkeeping", pending)
		}
		nexusPassiveResume(t, trial, false, "nexus-second-held-life")
		after := core.MissionAuthority[key].(ActorSensorState)
		if *after.Generation != *renewed.Generation+1 {
			t.Fatal("old issued request or stale active generation stranded G2", before, renewed, after)
		}
		nexusPassiveResume(t, trial, false, "nexus-second-held-life-repeat")
		if got := core.MissionAuthority[key].(ActorSensorState); *got.Generation != *after.Generation {
			t.Fatal("second life renewed twice without new proof")
		}
		trial.sense(t, item, *after.Generation, 10, false)
		trial.input(t, trial.terminal(t, item))
		trial.sense(t, item, *after.Generation, 0, true)
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("published renewed actor cannot earn actual terminal continuation")
		}
	})
}

func TestNexusPassiveAvailabilityStopsNewLegacyRetirementReceipts(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial, item := nexusPassiveServing(t)
		key := trial.actorKey(t, item, 2, item.actor)
		actor := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		trial.sense(t, item, *actor.Generation, 10, false)
		trial.sense(t, item, *actor.Generation, 0, true)
		if state := trial.activity.game.Snapshot().State; state["sekrionRetiredProof"] != nil {
			t.Fatal("new getter produced a legacy fallback receipt", state["sekrionRetiredProof"])
		}
	})
}
