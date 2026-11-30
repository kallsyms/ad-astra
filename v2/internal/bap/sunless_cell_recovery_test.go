package bap

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func sunlessRecoveryCase() threeMissionRecoveryCase {
	return threeMissionRecoveryCase{
		kind: "sunless-cell", scene: "crypts", id: "darkblade", selection: installedStrikeActivities[288].Selection,
		current: 24, publicCurrent: 152, registry: sunlessCrypts, actor: "sq_boss__boss", parent: "sq_boss",
		member: 0x5cfe4c22, combatant: sunlessBossCombatant,
	}
}

func TestSunlessCellRecoveryFrozenWriterRejectsStagedAndObsoleteLife(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := sunlessRecoveryTrial(t)
		item := sunlessRecoveryCase()
		sunlessRecoveryOriginalGetters(t, trial, true)
		session := trial.sessions[1]
		core := session.selectedCore
		key := StorySensorKey{sunlessCrypts, 2, 7}
		before := core.MissionAuthority[key].(ActorSensorState)
		if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "sunless-frozen-recovery"); err != nil {
			t.Fatal(err)
		}
		trial.connections[1].fail.Store(true)
		for range 2 {
			err := trial.activity.drain(trial.ctx)
			if !errors.Is(err, io.ErrClosedPipe) ||
				!reflect.DeepEqual(before, trial.activity.publishedStrikeCaptureAuthority(session, core, key)) ||
				len(trial.activity.game.Snapshot().Pending) == 0 {
				t.Fatal("failed whole write advanced authority or consumed recovery", err)
			}
		}
		input := func(generation uint32, body uint64) error {
			t.Helper()
			trial.serial++
			raw := aKellRisingActorSense(t, key, generation, trial.serial+5000, body, false)
			writeMSBUintBits(raw, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
			request := NewSelectedAccountRequest(session.serviceToken, SAKind06, raw, 0)
			if _, err := session.destinationCoreSensorFeedback(request); err != nil {
				t.Fatal(err)
			}
			trial.activity.mu.Lock()
			defer trial.activity.mu.Unlock()
			return trial.activity.input(trial.ctx, session, request)
		}
		if err := input(*before.Generation+1, 10); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("staged getter did not retain frozen failed output", err)
		}
		pending, _ := trial.activity.game.Snapshot().State["darkbladeRecovery"].(map[string]any)
		if pending["generation"] != float64(*before.Generation) {
			t.Fatal("unpublished staged life acknowledged recovery", pending)
		}
		trial.connections[1].fail.Store(false)
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		after := core.MissionAuthority[key].(ActorSensorState)
		if *after.Generation != *before.Generation+1 {
			t.Fatal("successful frozen retry renewed more than once", before, after)
		}
		if err := trial.activity.policy.Adapter.Project(trial.ctx, trial.activity,
			game.Command{ID: "sunless-obsolete", Type: "encounter.activate", Objective: "recover_darkblade"},
			trial.activity.game.Snapshot().State); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
			t.Fatal("obsolete intent renewed a newer published generation")
		}
		// A stale old-life getter cannot acknowledge the newly allocated life.
		if err := input(*before.Generation, 10); err != nil {
			t.Fatal(err)
		}
		if trial.activity.game.Snapshot().State["darkbladeRecovery"] == nil {
			t.Fatal("old lifetime consumed current recovery")
		}
		trial.sense(t, item, *after.Generation, 10, false)
		if trial.activity.game.Snapshot().State["darkbladeRecovery"] != nil {
			t.Fatal("fresh successfully published life did not acknowledge recovery")
		}
	})
}

func sunlessRecoveryTrial(t *testing.T) *threeMissionActorRecoveryTrial {
	t.Helper()
	earned := newEarnedCheckpointTrial(t, sunlessCellDefinition(), sunlessCellSpec())
	sunlessAudioEnterCrypts(earned)
	trial := newThreeMissionActorRecoveryTrial(t, sunlessRecoveryCase(), earned.runtime.Snapshot().State)
	trial.send(t, "strike.trigger", map[string]any{"name": "descended"})
	actor := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], trial.sessions[1].selectedCore,
		StorySensorKey{sunlessCrypts, 2, 7}).(ActorSensorState)
	if !actor.Enabled || actor.Generation == nil || *actor.Generation != 1 {
		t.Fatal("earned fresh allocation differs from the captured native generation1", actor)
	}
	return trial
}

func TestSunlessCellRecoveryWaitsForActualTwiceC03StartedAndEarnsRewards(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := sunlessRecoveryTrial(t)
		item := sunlessRecoveryCase()
		key := StorySensorKey{sunlessCrypts, 2, 7}
		sunlessRecoveryOriginalGetters(t, trial, true)
		for occurrence := 0; occurrence < 2; occurrence++ {
			old := trial.sessions[1]
			before := old.selectedCore.MissionAuthority[key].(ActorSensorState)
			if occurrence > 0 {
				// Only the first life replays unchanged original packets. This
				// later life uses declared schema-valid current-generation input.
				trial.sense(t, item, *before.Generation, 10, false)
				trial.sense(t, item, *before.Generation, 0, true)
			}
			old.closed.Store(true)
			replacement, join := admitTriggerReporter(t, trial.main, fmt.Sprintf("%s/replacement-%d", t.Name(), occurrence), 24603+uint64(occurrence))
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
			if goal.Index != 24 {
				t.Fatal("replacement lost earned Hanging Crypts", goal)
			}
			var current SchemaBitWriter
			current.WriteBit(true)
			writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 24, Index: 24, Hash: EmptyDefinitionHash, Kind: 1}}})
			advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
			advance(startupLoadRequest(join, 3, goal))
			advance(startupLoadRequest(join, 0, goal))
			sequence := uint32(25000 + occurrence*100)
			advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 3, sequence, true, false))
			ready := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
			if *ready.Generation != *before.Generation {
				t.Fatal("Ready-only primary renewed the unavailable life")
			}
			advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 3, sequence+1, true, true))
			after := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
			if *after.Generation != *before.Generation+1 || trial.activity.game.Snapshot().State["completed"] == true {
				t.Fatal("Started primary failed one exact unearned renewal", before, after, trial.activity.game.Snapshot().State)
			}
		}
		current := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		trial.sense(t, item, *current.Generation, 10, false)
		if trial.activity.game.Snapshot().State["darkbladeRecovery"] != nil {
			t.Fatal("newly published admitted getter did not acknowledge the durable request")
		}
		frame := loadDarkbladeTerminalFixture(t).Frames[5]
		body, err := hex.DecodeString(frame.RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		terminal := NewSelectedAccountRequest(trial.sessions[1].serviceToken, frame.RequestKind, body, 0)
		trial.input(t, terminal)
		trial.sense(t, item, *current.Generation, 0, true)
		state := trial.activity.game.Snapshot().State
		if state["completed"] != true || state["phase"] != "mission_complete" {
			t.Fatal("recovered life did not earn completion from the unchanged original terminal", state)
		}
		_, character, err := trial.main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		receipt, found, err := trial.main.server.Store.ActivityAwardReceipt(t.Context(), trial.activity.id, "mission-complete", character.ID)
		if err != nil || !found || len(receipt.Items) != 2 || !trial.activity.resultsScheduled {
			t.Fatal("recovered native terminal did not earn ordinary rewards and Results", receipt, found, err)
		}
		trial.input(t, terminal)
		trial.sense(t, item, *current.Generation, 0, true)
		if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "sunless-completed-resume"); err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		latest, found, err := trial.main.server.Store.ActivityAwardReceipt(t.Context(), trial.activity.id, "mission-complete", character.ID)
		if err != nil || !found || !reflect.DeepEqual(receipt, latest) ||
			*trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState).Generation != *current.Generation {
			t.Fatal("duplicate terminal or completed Resume renewed the actor or award", latest, err)
		}
	})
}

func sunlessRecoveryOriginalGetters(t *testing.T, trial *threeMissionActorRecoveryTrial, retired bool) {
	t.Helper()
	frames := loadDarkbladeTerminalFixture(t).Frames
	for index, frame := range frames {
		if frame.RequestKind != SAKind06 || !retired && index == len(frames)-1 {
			continue // Withhold only the independent C12 and, for the living twin, the final zero.
		}
		body, err := hex.DecodeString(frame.RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, frame.RequestKind, body, 0))
	}
	state := trial.activity.game.Snapshot().State
	actor, _ := state["actors"].(map[string]any)["darkblade"].(map[string]any)
	if actor["generation"] != float64(1) || actor["authorityGeneration"] != float64(1) ||
		actor["retired"] != retired || state["completed"] == true || state["phase"] != "darkblade" {
		t.Fatal("unchanged original getters did not establish the independent current lifetime", state)
	}
}

func TestSunlessCellRecoveryRequiresPublishedNativeRetirementProof(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := sunlessRecoveryTrial(t)
		key := StorySensorKey{sunlessCrypts, 2, 7}
		before := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		// A generic decoder-boundary getter has no independent committed-sense
		// qualification. It must not authorize the extra recovery operation.
		trial.send(t, "strike.actor", map[string]any{"name": "darkblade", "generation": 1,
			"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
		if trial.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("unpaired generic retirement granted a kill")
		}
		if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "sunless-unqualified-resume"); err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(before, trial.sessions[1].selectedCore.MissionAuthority[key]) ||
			trial.activity.game.Snapshot().State["darkbladeRecovery"] != nil {
			t.Fatal("generic retired flag authorized recovery without successful published proof")
		}
	})
}

func TestSunlessCellRecoveryOriginalDarkbladeGettersThroughResume(t *testing.T) {
	t.Parallel()
	for _, retired := range []bool{false, true} {
		t.Run(fmt.Sprintf("retired=%t", retired), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := sunlessRecoveryTrial(t)
				sunlessRecoveryOriginalGetters(t, trial, retired)
				key := StorySensorKey{sunlessCrypts, 2, 7}
				core := trial.sessions[1].selectedCore
				before := core.MissionAuthority[key].(ActorSensorState)
				parent := core.MissionAuthority[StorySensorKey{sunlessCrypts, 1, 6}]
				music := core.MissionAuthority[sunlessMusicKey]
				if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "sunless-native-unpaired-resume"); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				after := core.MissionAuthority[key].(ActorSensorState)
				if !after.Enabled || retired && *after.Generation != *before.Generation+1 ||
					!retired && *after.Generation != *before.Generation {
					t.Fatal("Resume retained unavailable required life or restarted the living twin", before, after)
				}
				if trial.activity.game.Snapshot().State["completed"] == true ||
					!reflect.DeepEqual(parent, core.MissionAuthority[StorySensorKey{sunlessCrypts, 1, 6}]) ||
					!reflect.DeepEqual(music, core.MissionAuthority[sunlessMusicKey]) {
					t.Fatal("recovery granted a kill or changed parent/score authority")
				}
				if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "sunless-repeat-without-fresh-getter"); err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.drain(trial.ctx); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
					t.Fatal("repeated Resume renewed an unacknowledged allocation")
				}
				trial.Refresh(t, 1)
				seen := false
				for _, observation := range trial.PopulationObservations() {
					if observation.Key != key {
						continue
					}
					wire, err := readDevilsLairActorAuthority(observation.Record)
					if err == nil && wire.Field0 != nil && *wire.Field0 == *after.Generation {
						seen = true
					}
				}
				if !seen {
					t.Fatal("successful selected writer omitted the required lifetime")
				}
			})
		})
	}
}
