package bap

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The hold/cancellation are explicit decoder-boundary premises. All F2 reports
// below use generated native-schema records, the real committed collector,
// registered script/projector and successfully written primary authority.
func shadowPassiveHold(t *testing.T, trial *retailPresentationTrial) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	shadowMusicSend(t, trial, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": state["scene"], "phase": state["phase"],
			"index": trial.sessions[1].restorationWire().current.Index, "epoch": state["sceneEpoch"]}})
	if trial.activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("fixture did not establish a qualified pending checkpoint")
	}
}

func shadowPassiveResume(t *testing.T, trial *retailPresentationTrial, cancel bool, id string) {
	t.Helper()
	if cancel {
		shadowMusicSend(t, trial, "player.respawned", map[string]any{"checkpointCancelled": true})
	}
	shadowSecondResume(t, trial, id)
	if trial.activity.game.Snapshot().State["interrupted"] == true {
		t.Fatal("ordinary Resume did not retire the cancellable hold")
	}
}

func shadowPassivePublished(t *testing.T, trial *retailPresentationTrial, actor shadowFixedActor) ActorSensorState {
	t.Helper()
	primary := trial.sessions[1]
	key := StorySensorKey{actor.Registry, 2, actor.ActorIndex}
	state, ok := trial.activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, key).(ActorSensorState)
	if !ok || !state.Enabled || state.Generation == nil {
		t.Fatal("required actor has no successful published lifetime", key, state)
	}
	return state
}

func TestShadowPassiveRecoveryFirstHeldGetterAndNewPublishedLife(t *testing.T) {
	t.Parallel()
	for _, actor := range shadowFixedActors {
		for _, cancel := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/explicit_cancel=%v", actor.ID, cancel), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial := shadowSecondRequiredActorTrial(t, actor)
					before := shadowPassivePublished(t, trial, actor)
					if trial.activity.game.Snapshot().State["actors"].(map[string]any)[actor.ID] != nil {
						t.Fatal("first-getter premise unexpectedly contains active required-actor bookkeeping")
					}
					for life := 0; life < 2; life++ {
						old := shadowPassivePublished(t, trial, actor)
						shadowPassiveHold(t, trial)
						held := trial.activity.game.Snapshot().State
						mark := trial.PopulationMark()
						// This is the first getter for G1, then the first getter for
						// successfully published G2. Both arrive under a hold.
						shadowSecondActor(t, trial, actor, 0, true)
						state := trial.activity.game.Snapshot().State
						proofs, _ := state["actorAvailability"].(map[string]any)
						proof, _ := proofs[actor.ID].(map[string]any)
						if proof["generation"] != float64(*old.Generation) || proof["bodyVitality"] != float64(0) || proof["retired"] != true {
							t.Fatal("held native getter lost exact published passive proof", actor.ID, old, proof)
						}
						if state["actors"].(map[string]any)[actor.ID] != nil || state["phase"] != held["phase"] ||
							state["completed"] == true || !reflect.DeepEqual(state["stats"], held["stats"]) ||
							trial.PopulationMark() != mark {
							t.Fatal("passive held input changed active gameplay or output", held, state)
						}
						if life == 1 {
							pending, _ := state["actorRecoveryPending"].(map[string]any)
							if pending["generation"] != float64(*before.Generation) || pending["issued"] != true {
								t.Fatal("held G2 getter unexpectedly acknowledged or replaced G1 intent", pending)
							}
						}
						shadowPassiveResume(t, trial, cancel, fmt.Sprintf("passive-first-getter/%s/%v/%d", actor.ID, cancel, life))
						renewed := shadowPassivePublished(t, trial, actor)
						if *renewed.Generation != *old.Generation+1 || trial.activity.game.Snapshot().State["completed"] == true {
							t.Fatal("first held getter was stranded or manufactured completion", actor.ID, old, renewed)
						}
						shadowSecondResume(t, trial, fmt.Sprintf("passive-repeat/%s/%v/%d", actor.ID, cancel, life))
						if got := shadowPassivePublished(t, trial, actor); *got.Generation != *renewed.Generation {
							t.Fatal("repeat observer renewed the same unavailable life again", renewed, got)
						}
						t.Logf("SHADOW_PASSIVE actor=%s explicit_cancel=%v life=%d generation=%d->%d proof=%v", actor.ID, cancel, life, *old.Generation, *renewed.Generation, proof)
					}
				})
			})
		}
	}
}

func TestShadowPassiveRecoveryHeldLivingGetterRetainsGeneration(t *testing.T) {
	t.Parallel()
	for _, cancel := range []bool{false, true} {
		t.Run(fmt.Sprintf("explicit_cancel=%v", cancel), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := shadowSecondWalkerTrial(t)
				actor := shadowFixedActors[2]
				before := shadowPassivePublished(t, trial, actor)
				shadowPassiveHold(t, trial)
				shadowSecondActor(t, trial, actor, 13, false)
				shadowPassiveResume(t, trial, cancel, fmt.Sprintf("passive-living/%v", cancel))
				if got := shadowPassivePublished(t, trial, actor); *got.Generation != *before.Generation ||
					trial.activity.game.Snapshot().State["actorRecoveryPending"] != nil {
					t.Fatal("held living getter manufactured recovery", before, got)
				}
			})
		})
	}
}

func TestShadowPassiveRecoveryStopsNewLegacyRetirementReceipts(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := shadowSecondWalkerTrial(t)
		actor := shadowFixedActors[2]
		shadowSecondActor(t, trial, actor, 13, false)
		shadowSecondActor(t, trial, actor, 0, true)
		state := trial.activity.game.Snapshot().State
		active := state["actors"].(map[string]any)[actor.ID].(map[string]any)
		if active["recoveryRetiredGeneration"] != nil || active["recoveryRetiredSequence"] != nil {
			t.Fatal("new local retirement producer bypasses passive published-life fence", active)
		}
		shadowSecondResume(t, trial, "passive-outside-hold")
		if got := shadowPassivePublished(t, trial, actor); *got.Generation != 2 {
			t.Fatal("ordinary unavailable recovery was lost while disabling old producer", got)
		}
	})
}

func TestShadowPassiveRecoveryRetainsSavedQualifiedJournalFallback(t *testing.T) {
	t.Parallel()
	for _, newerLiving := range []bool{false, true} {
		t.Run(fmt.Sprintf("newer_held_living=%v", newerLiving), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := shadowSecondWalkerTrial(t)
				actor := shadowFixedActors[2]
				before := shadowPassivePublished(t, trial, actor)
				shadowSecondActor(t, trial, actor, 13, false)
				shadowSecondActor(t, trial, actor, 0, true)
				active := trial.activity.game.Snapshot().State["actors"].(map[string]any)[actor.ID].(map[string]any)
				// Explicit retained-journal premise: replay the independently
				// qualified event emitted by the previously accepted adapter,
				// then reopen the actual durable VM without the new passive map.
				shadowMusicSend(t, trial, "strike.actor.recovery.retirement-qualified", map[string]any{
					"name": actor.ID, "generation": active["generation"], "sequence": active["sequence"]})
				saved := trial.activity.game.Snapshot()
				prior := saved.Revision
				delete(saved.State, "actorAvailability")
				saved.Revision++
				body, err := json.Marshal(saved)
				if err != nil {
					t.Fatal(err)
				}
				if err := trial.main.server.Store.CommitGameState(t.Context(), saved.ID, prior, body,
					[]byte(`{"type":"test.retained-pre-passive-shadow-journal"}`)); err != nil {
					t.Fatal(err)
				}
				definition := game.ShadowThiefDefinition()
				definition.ActivityHash = saved.ActivityHash
				trial.activity.game, err = game.OpenDefinition(t.Context(), saved.ID, saved.Owner, definition, trial.main.server.Store)
				if err != nil {
					t.Fatal(err)
				}
				if newerLiving {
					shadowPassiveHold(t, trial)
					shadowSecondActor(t, trial, actor, 13, false)
				}
				shadowSecondResume(t, trial, fmt.Sprintf("retained-journal/%v", newerLiving))
				want := *before.Generation + 1
				if newerLiving {
					want = *before.Generation
				}
				if got := shadowPassivePublished(t, trial, actor); *got.Generation != want ||
					trial.activity.game.Snapshot().State["walkerComplete"] == true {
					t.Fatal("saved receipt fallback or newer passive living precedence changed", before, got, newerLiving)
				}
			})
		})
	}
}
