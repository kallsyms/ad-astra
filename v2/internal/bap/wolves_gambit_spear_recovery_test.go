package bap

import (
	"reflect"
	"testing"
	"testing/synctest"
)

func TestWolvesGambitSpearReceiverConsumesRetirementOnce(t *testing.T) {
	t.Parallel()
	for _, repeatedBeforeAdmission := range []bool{false, true} {
		t.Run(map[bool]string{false: "ordinary", true: "repeated-before-admission"}[repeatedBeforeAdmission], func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newWolvesAVTrial(t)
				trial.finale()
				trial.actor("captain-spear", 14, false)
				trial.actor("captain-spear", 0, true)
				core := trial.serving.sessions[1].selectedCore
				key := StorySensorKey{wolvesVault, 2, 15}
				before := core.MissionAuthority[key].(ActorSensorState)
				trial.send("strike.observation.restarted", nil)
				if repeatedBeforeAdmission {
					trial.send("strike.observation.restarted", nil)
				}
				trial.scene("vault", 128)
				renewed := core.MissionAuthority[key].(ActorSensorState)
				if !renewed.Enabled || *renewed.Generation <= *before.Generation {
					t.Fatal("current retired, unearned Spear did not receive a recoverable life", before, renewed)
				}
				if trial.serving.activity.game.Snapshot().State["spearRecoveryPending"] != nil {
					t.Fatal("recovery intent was not consumed into its durable command")
				}

				// No getter for the renewed life has arrived. The retained retired
				// boolean belongs to the observation that was invalidated above.
				trial.send("strike.observation.restarted", nil)
				trial.scene("vault", 128)
				again := core.MissionAuthority[key].(ActorSensorState)
				if !reflect.DeepEqual(renewed, again) {
					t.Fatal("stale retired boolean refought an already renewed Spear without a current getter", renewed, again)
				}
				trial.spear()
			})
		})
	}
}

func TestWolvesGambitSpearReceiverQualifiesProofLossBoundary(t *testing.T) {
	t.Parallel()
	for _, boundary := range []string{"legacy-respawn", "departure-return", "cancelled-proposal"} {
		for _, retired := range []bool{false, true} {
			t.Run(boundary+"/"+map[bool]string{false: "live", true: "retired"}[retired], func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial := newWolvesAVTrial(t)
					trial.finale()
					trial.actor("captain-spear", 14, false)
					if retired {
						trial.actor("captain-spear", 0, true)
					}
					core := trial.serving.sessions[1].selectedCore
					key := StorySensorKey{wolvesVault, 2, 15}
					before := core.MissionAuthority[key].(ActorSensorState)
					switch boundary {
					case "departure-return":
						trial.scene("route-1", 8)
						trial.scene("vault", 128)
					case "legacy-respawn":
						trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
						trial.send("player.respawned", nil)
					case "cancelled-proposal":
						trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
						trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
					}
					after := core.MissionAuthority[key].(ActorSensorState)
					refight := retired && boundary != "cancelled-proposal"
					if !after.Enabled || refight && *after.Generation <= *before.Generation || !refight && !reflect.DeepEqual(before, after) {
						t.Fatal("proof-loss boundary reset a live/cancelled life or retained an unavailable retired life", before, after)
					}
					state := trial.serving.activity.game.Snapshot().State
					if state["spearCleared"] == true || state["spearRecoveryPending"] != nil {
						t.Fatal("recovery invented completion or retained an already scheduled intent", state)
					}
					if refight || !retired {
						trial.spear()
					}
				})
			})
		}
	}
}

func TestWolvesGambitSpearReceiverCommittedRetryUsesColdAuthority(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := newWolvesAVTrial(t)
		trial.finale()
		trial.actor("captain-spear", 14, false)
		trial.actor("captain-spear", 0, true)
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		session := trial.serving.sessions[1]
		core := session.selectedCore
		key := StorySensorKey{wolvesVault, 2, 15}
		policy := wolvesGambitDefinition()
		// The production checkpoint unload clears attempt-local authority
		// before the registered retry. Do not simulate retry against the old
		// retained actor and then infer a missing allocation from that fixture.
		session.mu.Lock()
		err := policy.Checkpoints.Reset(core, "vault")
		session.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		cold := core.MissionAuthority[key].(ActorSensorState)
		if cold.Generation == nil || *cold.Generation == 0 || cold.Enabled {
			t.Fatal("actual checkpoint Reset did not construct a disabled cold Spear", cold)
		}
		body, err := core.buildDestinationSensorSnapshot(128, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil || readMSBUintBits(records[key].Data, 0, 1) != 1 {
			t.Fatal("cold Spear constructor omitted its native reset boundary", err)
		}
		if err := session.sendSelectedAccountResponsesAndWait(trial.serving.ctx,
			[]SelectedAccountResponse{NewSelectedAccountResponse(session.serviceToken, SASensorAuthUpdate, body)}); err != nil {
			t.Fatal("actual cold constructor writer", err)
		}
		mark := len(trial.commands)
		state := trial.serving.activity.game.Snapshot().State
		trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		for _, command := range trial.commands[mark:] {
			if command.Type == "encounter.activate" && command.Objective == "spear-restore" {
				t.Fatal("committed cold retry redundantly scheduled old-life Spear recovery")
			}
		}
		after := core.MissionAuthority[key].(ActorSensorState)
		if !after.Enabled || after.Generation == nil || *after.Generation != *cold.Generation {
			t.Fatal("registered retry did not enable the checkpoint's new cold Spear", cold, after)
		}
		trial.scene("vault", 128)
		trial.player()
		trial.spear()
	})
}
