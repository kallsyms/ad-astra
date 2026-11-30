package bap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Generated native-schema inputs exercise the registered ordinary strike,
// collector, projector and successful selected writer. The separate Walker
// fixture retains unchanged native packets; these probes are not a retail run.
func shadowSecondInput(t *testing.T, trial *retailPresentationTrial, request SelectedAccountRequest) error {
	t.Helper()
	session := trial.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			return err
		}
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	return trial.activity.input(trial.ctx, session, request)
}

func shadowSecondPlayer(t *testing.T, trial *retailPresentationTrial) {
	t.Helper()
	session := trial.sessions[1]
	key := session.selectedCore.primaryPlayerSensorKey()
	request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, key,
		session.restorationWire().current.Index/8, session.selectedCore.Senses[key].Sequence+1, true, true)
	writeMSBUintBits(request.Body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
	if err := shadowSecondInput(t, trial, request); err != nil {
		t.Fatal("current-player ingress", err)
	}
}

func shadowSecondRequest(t *testing.T, trial *retailPresentationTrial, key StorySensorKey, fields bapwire.SchemaFields) SelectedAccountRequest {
	t.Helper()
	session := trial.sessions[1]
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(session.restorationWire().sensorEpoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[key.Variant]), Fields: fields}).WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(max(uint32(100), session.selectedCore.Senses[key].Sequence+1)), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
}

func shadowSecondActor(t *testing.T, trial *retailPresentationTrial, actor shadowFixedActor, body uint64, retired bool) {
	t.Helper()
	key := StorySensorKey{actor.Registry, 2, actor.ActorIndex}
	session := trial.sessions[1]
	state, ok := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(ActorSensorState)
	if !ok || state.Generation == nil || !state.Enabled {
		t.Fatal("required actor lacks published allocation", key, state)
	}
	fields := bapwire.SchemaFields{0: {Scalar: uint64(*state.Generation)}, 8: {Scalar: body}, 9: {Scalar: 15}, 10: {Scalar: 0}}
	if retired {
		fields[10] = bapwire.SchemaValue{Scalar: 1}
	}
	if err := shadowSecondInput(t, trial, shadowSecondRequest(t, trial, key, fields)); err != nil {
		t.Fatal("published actor feedback", err)
	}
}

func shadowSecondWalkerTrial(t *testing.T) *retailPresentationTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "shadow-thief", Selection: installedStrikeActivities[305].Selection, Scenes: map[int]int32{1: 56},
		OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffState: map[string]any{"scene": "warrens", "phase": "board", "sceneEpoch": 2,
			"boardingEarned": true, "eyeComplete": true},
		CutoffEvidence: []string{"Declared earned boarding and Eye cutoff; Walker allocation, proof, and recovery are not seeded"},
	})
	shadowSecondPlayer(t, trial)
	if trial.activity.game.Snapshot().State["phase"] != "walker" {
		t.Fatal("actual player ingress did not admit earned Walker", trial.activity.game.Snapshot().State)
	}
	return trial
}

func shadowSecondResume(t *testing.T, trial *retailPresentationTrial, id string) {
	t.Helper()
	trial.activity.mu.Lock()
	err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, id)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("actual observer resume", err)
	}
	shadowSecondPlayer(t, trial)
}

func TestShadowSecondPassUnavailableWalkerRecoveryActualIngressWriter(t *testing.T) {
	for _, retired := range []bool{false, true} {
		t.Run(fmt.Sprintf("retired=%v", retired), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := shadowSecondWalkerTrial(t)
				actor := shadowFixedActors[2]
				key := StorySensorKey{actor.Registry, 2, actor.ActorIndex}
				parent := StorySensorKey{actor.Registry, 1, actor.SquadIndex}
				core := trial.sessions[1].selectedCore
				before := core.MissionAuthority[key].(ActorSensorState)
				parentBefore := core.MissionAuthority[parent]
				supportKey := StorySensorKey{shadowKetch, 1, 108}
				supportBefore := core.MissionAuthority[supportKey]
				musicBefore := core.MissionAuthority[shadowMusicKey]
				shadowSecondActor(t, trial, actor, 13, false)
				if retired {
					shadowSecondActor(t, trial, actor, 0, true)
				}
				state := trial.activity.game.Snapshot().State
				if state["walkerComplete"] == true || state["phase"] != "walker" {
					t.Fatal("unpaired retirement earned Walker", state)
				}
				mark := trial.PopulationMark()
				shadowSecondResume(t, trial, "first")
				after := core.MissionAuthority[key].(ActorSensorState)
				if !after.Enabled || retired && *after.Generation <= *before.Generation ||
					!retired && *after.Generation != *before.Generation {
					t.Fatal("observer retained an unavailable required life or recreated a survivor", before, after, trial.activity.game.Snapshot().State)
				}
				if !reflect.DeepEqual(parentBefore, core.MissionAuthority[parent]) ||
					!reflect.DeepEqual(supportBefore, core.MissionAuthority[supportKey]) ||
					!reflect.DeepEqual(musicBefore, core.MissionAuthority[shadowMusicKey]) {
					t.Fatal("unique recovery changed parent, support or retained score")
				}
				shadowSecondResume(t, trial, "second-without-actor-feedback")
				if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
					t.Fatal("repeated reset renewed an actor without a fresh retired proof")
				}
				trial.Refresh(t, 1)
				found := false
				for _, row := range trial.PopulationObservations()[mark:] {
					if row.Key != key {
						continue
					}
					wire, err := readDevilsLairActorAuthority(row.Record)
					if err != nil || wire.Field0 == nil || *wire.Field0 != *after.Generation {
						t.Fatal("successful writer lost recovered actor generation", wire, err)
					}
					found = true
				}
				if !found {
					t.Fatal("no selected writer observation of required life")
				}
				blob, err := json.Marshal(map[string]any{"before": before, "after": after, "state": trial.activity.game.Snapshot().State,
					"population_observations": trial.PopulationObservations(), "presentation_observations": trial.Observations()})
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("SHADOW_SECOND_RECOVERY %s", blob)
			})
		})
	}
}

func TestShadowSecondPassUnpairedNativeWalkerRetirementRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := shadowSecondWalkerTrial(t)
		fixture := loadShadowWalkerTerminalFixture(t)
		// All original getters, deliberately withholding only the independent
		// destruction report. Retirement is unavailable proof, never a kill.
		for index := range fixture.Frames {
			if index == 8 {
				continue
			}
			request := shadowWalkerFixtureRequest(t, fixture, index)
			request.ServiceToken = trial.sessions[1].serviceToken
			if err := shadowSecondInput(t, trial, request); err != nil {
				t.Fatal("original Walker getter ingress", index, err)
			}
		}
		state := trial.activity.game.Snapshot().State
		actor, ok := state["actors"].(map[string]any)["walker"].(map[string]any)
		if !ok || actor["retired"] != true || actor["bodyVitality"] != float64(0) ||
			actor["generation"] != actor["authorityGeneration"] || state["walkerComplete"] == true {
			t.Fatal("independent packets did not establish unavailable current Walker", state)
		}
		key := StorySensorKey{shadowKetch, 2, 98}
		before := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		shadowSecondResume(t, trial, "native-unpaired-retirement")
		after := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
		if !after.Enabled || *after.Generation <= *before.Generation || trial.activity.game.Snapshot().State["walkerComplete"] == true {
			t.Fatal("original unavailable life was neither refightable nor safely unearned", before, after)
		}
		shadowSecondActor(t, trial, shadowFixedActors[2], 13, false)
		terminal := shadowWalkerFixtureRequest(t, fixture, 8)
		terminal.ServiceToken = trial.sessions[1].serviceToken
		if err := shadowSecondInput(t, trial, terminal); err != nil {
			t.Fatal("independent terminal after a new current-life witness", err)
		}
		shadowSecondActor(t, trial, shadowFixedActors[2], 0, true)
		if state := trial.activity.game.Snapshot().State; state["walkerComplete"] != true || state["phase"] != "chase" || state["completed"] == true {
			t.Fatal("recovered life cannot earn its independent terminal", state)
		}
	})
}

func shadowSecondTrigger(t *testing.T, trial *retailPresentationTrial, serial uint32) error {
	t.Helper()
	session := trial.sessions[1]
	body := triggerIncidentBody(t, session.selectedCore.Join.Identity.CharacterKey, StorySensorKey{shadowMission, 29, 53})
	body = authoredTriggerNewSerial(t, body, serial)
	return shadowSecondInput(t, trial, NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0))
}

func TestShadowSecondPassWalkerObjectiveRequiresOwnedDoorway(t *testing.T) {
	for _, admission := range []string{"owned", "unpublished", "unstarted", "foreign selection"} {
		t.Run(admission, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := shadowSecondWalkerTrial(t)
				core := trial.sessions[1].selectedCore
				lifetimeKey := core.lifetimeSensorKey()
				if lifetime := core.MissionAuthority[lifetimeKey].(ActivityLifetimeState); lifetime.PhaseIndex != 3 {
					t.Fatal("Eye clear announced Destroy Walker before the source doorway", lifetime)
				}
				actorKey := StorySensorKey{shadowKetch, 2, 98}
				actor := core.MissionAuthority[actorKey].(ActorSensorState)
				if !actor.Enabled || actor.Generation == nil {
					t.Fatal("objective correction changed existing Walker allocation")
				}
				before := map[StorySensorKey]missionSensorState{}
				for key, state := range core.MissionAuthority {
					if key.Variant == 1 || key.Variant == 2 || key.Variant == 4 || key.Variant == 24 {
						before[key] = state
					}
				}
				switch admission {
				case "unpublished":
					core.Published = false
				case "unstarted":
					core.Story.Started = false
				case "foreign selection":
					core.Selection.ActivityHash ^= 1
				}
				if err := shadowSecondTrigger(t, trial, 7001); err != nil {
					t.Fatal(err)
				}
				want := int32(3)
				if admission == "owned" {
					want = 4
				}
				if lifetime := core.MissionAuthority[lifetimeKey].(ActivityLifetimeState); lifetime.PhaseIndex != want {
					t.Fatal("doorway input has wrong admission or objective phase", admission, lifetime, want)
				}
				for key, state := range before {
					if !reflect.DeepEqual(state, core.MissionAuthority[key]) {
						t.Fatal("objective phase changed allocation, physical gates or continuity", key)
					}
				}
				if admission == "owned" {
					mark := trial.Mark()
					if err := shadowSecondTrigger(t, trial, 7001); err != nil {
						t.Fatal(err)
					}
					shadowSecondResume(t, trial, "entered-room")
					trial.AssertNone(t, mark, shadowMusicKey)
					if core.MissionAuthority[lifetimeKey].(ActivityLifetimeState).PhaseIndex != 4 {
						t.Fatal("observer erased earned room announcement")
					}
				}
			})
		})
	}
}

func TestShadowSecondPassDoorwayDuringUnrelatedPendingOutput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := shadowSecondWalkerTrial(t)
		activity, core := trial.activity, trial.sessions[1].selectedCore
		commands := []storySensorCommand{primarySequenceCommand(shadowMission, "mns02_100_110", 0)}
		trial.connections[1].fail.Store(true)
		if err := activity.projectStoryCommands(trial.ctx, "shadow-unrelated-pending", commands); err == nil {
			t.Fatal("negative control did not fail a real selected write")
		}
		err := shadowSecondTrigger(t, trial, 7002)
		if err == nil || activity.game.Snapshot().State["walkerRoomAnnounced"] != true {
			t.Fatal("unrelated pending output discarded a legitimate committed doorway", err, activity.game.Snapshot().State)
		}
		trial.connections[1].fail.Store(false)
		if err := activity.projectStoryCommands(trial.ctx, "shadow-unrelated-pending", commands); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(trial.ctx); err != nil {
			t.Fatal("earned objective outbox retry", err)
		}
		if core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).PhaseIndex != 4 {
			t.Fatal("successful selected writer omitted earned Walker objective")
		}
	})
}

func TestShadowSecondPassRecoveryWaitsAndRetriesDelivery(t *testing.T) {
	for _, failure := range []string{"temporarily unready", "unknown Current", "whole write"} {
		t.Run(failure, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := shadowSecondWalkerTrial(t)
				activity, core := trial.activity, trial.sessions[1].selectedCore
				actor := shadowFixedActors[2]
				key := StorySensorKey{shadowKetch, 2, 98}
				shadowSecondActor(t, trial, actor, 13, false)
				shadowSecondActor(t, trial, actor, 0, true)
				before := core.MissionAuthority[key].(ActorSensorState)
				project := activity.policy.Adapter.Project
				injected := false
				activity.policy.Adapter.Project = func(ctx context.Context, a *activityInstance, command game.Command, state map[string]any) error {
					if command.Objective == "recover/walker" && !injected {
						injected = true
						if failure == "temporarily unready" {
							core.Story.Started = false
						} else if failure == "unknown Current" {
							trial.sessions[1].restorationWire().current = &bubbleReference{Index: -1, Ordinal: -1}
						} else {
							trial.connections[1].fail.Store(true)
						}
					}
					return project(ctx, a, command, state)
				}
				activity.mu.Lock()
				err := activity.policy.Adapter.Resume(trial.ctx, activity, failure)
				activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				session := trial.sessions[1]
				playerKey := core.primaryPlayerSensorKey()
				request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, playerKey,
					7, core.Senses[playerKey].Sequence+1, true, true)
				writeMSBUintBits(request.Body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
				err = shadowSecondInput(t, trial, request)
				if err == nil || !injected || failure != "whole write" && !errors.Is(err, errStoryStreamPending) {
					t.Fatal("valid recovery was consumed before readiness/delivery", err, injected)
				}
				published := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
				if *published.Generation != *before.Generation || len(activity.game.Snapshot().Pending) == 0 {
					t.Fatal("failed delivery gained publication or lost durable request", published)
				}
				if failure == "whole write" {
					frozenCommands := activity.game.Snapshot().Pending
					staged := core.MissionAuthority[key].(ActorSensorState)
					fields := bapwire.SchemaFields{0: {Scalar: uint64(*staged.Generation)}, 8: {Scalar: 0}, 9: {Scalar: 15}, 10: {Scalar: 1}}
					if err := shadowSecondInput(t, trial, shadowSecondRequest(t, trial, key, fields)); err == nil {
						t.Fatal("staged-feedback control unexpectedly delivered the held recovery")
					}
					activity.mu.Lock()
					err := activity.policy.Adapter.Resume(trial.ctx, activity, "staged-retirement")
					activity.mu.Unlock()
					if err != nil {
						t.Fatal(err)
					}
					request := activity.game.Snapshot().State["actorRecoveryPending"].(map[string]any)
					if request["generation"] != float64(*before.Generation) || request["issued"] != true {
						t.Fatal("unwritten staged F2 retirement rearmed current-life recovery", request)
					}
					activity.mu.Lock()
					err = activity.policy.Adapter.Resume(trial.ctx, activity, "repeat-before-successful-write")
					activity.mu.Unlock()
					if err != nil || !reflect.DeepEqual(frozenCommands, activity.game.Snapshot().Pending) {
						t.Fatal("repeated reset created a second command beyond frozen retry", err, activity.game.Snapshot().Pending)
					}
				}
				core.Story.Started = true
				trial.sessions[1].restorationWire().current = &bubbleReference{Index: 56, Ordinal: 56, Kind: 1}
				trial.connections[1].fail.Store(false)
				if err := activity.drain(trial.ctx); err != nil {
					t.Fatal("owned recovery retry", err)
				}
				after := core.MissionAuthority[key].(ActorSensorState)
				if *after.Generation != *before.Generation+1 || activity.game.Snapshot().State["walkerComplete"] == true {
					t.Fatal("delivery did not renew exactly one unearned life", before, after)
				}
				shadowSecondResume(t, trial, "after-failed-delivery")
				if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
					t.Fatal("repeated observer renewed the delivered recovery again")
				}
			})
		})
	}
}

func TestShadowSecondPassLegacyWalkerAndDoorwayRestoration(t *testing.T) {
	for _, history := range []string{"before doorway", "after doorway", "legacy"} {
		t.Run(history, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := shadowSecondWalkerTrial(t)
				if history == "after doorway" {
					if err := shadowSecondTrigger(t, trial, 7100); err != nil {
						t.Fatal(err)
					}
				}
				if history == "legacy" {
					snapshot := trial.activity.game.Snapshot()
					prior := snapshot.Revision
					delete(snapshot.State, "walkerRoomAnnounced")
					snapshot.Revision++
					body, err := json.Marshal(snapshot)
					if err != nil {
						t.Fatal(err)
					}
					if err := trial.main.server.Store.CommitGameState(t.Context(), snapshot.ID, prior, body, []byte(`{"type":"test.legacy-walker-shape"}`)); err != nil {
						t.Fatal(err)
					}
					definition := game.ShadowThiefDefinition()
					definition.ActivityHash = snapshot.ActivityHash
					trial.activity.game, err = game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.main.server.Store)
					if err != nil {
						t.Fatal(err)
					}
				}
				shadowMusicEnter(t, trial, "warrens", 64)
				shadowMusicEnter(t, trial, "ketch", 56)
				core := trial.sessions[1].selectedCore
				want := int32(4)
				if history == "before doorway" {
					want = 3
				}
				if got := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).PhaseIndex; got != want {
					t.Fatal("reentry changed earned or unknown doorway history", history, got, want)
				}
				shadowMusicSend(t, trial, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
				shadowMusicSend(t, trial, "player.respawned", map[string]any{"checkpointCancelled": true})
				if got := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).PhaseIndex; got != want {
					t.Fatal("cancelled checkpoint changed room history", history, got)
				}
				shadowMusicSend(t, trial, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
				epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
				shadowMusicSend(t, trial, "strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
				if got := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).PhaseIndex; got != want {
					t.Fatal("committed checkpoint requires a historically earned doorway again", history, got, want)
				}
			})
		})
	}
}

func TestShadowSecondPassNarrationTriggerDuringUnrelatedPendingOutput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "shadow-thief",
			Selection: installedStrikeActivities[305].Selection, Scenes: map[int]int32{1: 24},
			CutoffState:    map[string]any{"scene": "launch-tubes", "phase": "approach", "sceneEpoch": 1},
			CutoffEvidence: []string{"Admitted approach cutoff; lift-field cue has not been earned"}})
		shadowSecondPlayer(t, trial)
		activity, session := trial.activity, trial.sessions[1]
		commands := []storySensorCommand{primarySequenceCommand(shadowMission, "music_intro", 0)}
		trial.connections[1].fail.Store(true)
		if err := activity.projectStoryCommands(trial.ctx, "shadow-unrelated-intro", commands); err == nil {
			t.Fatal("negative control did not fail selected writer")
		}
		body := triggerIncidentBody(t, session.selectedCore.Join.Identity.CharacterKey, StorySensorKey{shadowLaunch, 29, 26})
		body = authoredTriggerNewSerial(t, body, 7200)
		err := shadowSecondInput(t, trial, NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0))
		cues := activity.game.Snapshot().State["presentationCues"].(map[string]any)
		if err == nil || cues["presentation/lift-field"] == nil {
			t.Fatal("pending unrelated intro discarded the independently owned narrative entry", err, cues)
		}
		trial.connections[1].fail.Store(false)
		if err := activity.projectStoryCommands(trial.ctx, "shadow-unrelated-intro", commands); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		key := StorySensorKey{shadowMission, 5, 7}
		if session.selectedCore.MissionAuthority[key].(SequenceSensorState).Marker != 0 {
			t.Fatal("durably earned narrative entry did not reach selected writer")
		}
	})
}

func shadowSecondClear(t *testing.T, trial *retailPresentationTrial, name string) {
	t.Helper()
	registry := shadowKetch
	if trial.sessions[1].restorationWire().current.Index == 64 {
		registry = shadowWarrens
	}
	key, err := (storySensorCommand{Registry: registry, Name: name, Family: 1}).sensorKey("shadow-thief")
	if err != nil {
		t.Fatal(err)
	}
	session := trial.sessions[1]
	demand := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(SquadSensorState)
	for _, consumed := range []bool{false, true} {
		entries := map[int]bapwire.SchemaFields{}
		for index, count := range *demand.DesiredMemberCounts {
			if !consumed {
				count = 0
			}
			entries[index] = bapwire.SchemaFields{0: {Scalar: uint64(uint32(int32(count)) ^ 0x80000000)}}
		}
		fields := bapwire.SchemaFields{0: {Scalar: uint64(*demand.Generation)},
			10: {Fields: bapwire.SchemaFields{0: {Scalar: uint64(len(entries))},
				1: {Array: &bapwire.SchemaArray{Count: len(entries), Entries: entries}}}}}
		if err := shadowSecondInput(t, trial, shadowSecondRequest(t, trial, key, fields)); err != nil {
			t.Fatal("published Eye cohort feedback", name, err)
		}
	}
}

func TestShadowSecondPassEarnedEyeDoesNotBankEarlyDoorway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "shadow-thief",
			Selection: installedStrikeActivities[305].Selection, Scenes: map[int]int32{1: 56},
			CutoffState:    map[string]any{"scene": "warrens", "phase": "board", "sceneEpoch": 2, "boardingEarned": true},
			CutoffEvidence: []string{"Earned boarding cutoff; Eye actor, three cohorts and doorway are earned through registered ingress"}})
		shadowSecondPlayer(t, trial)
		core := trial.sessions[1].selectedCore
		if err := shadowSecondTrigger(t, trial, 7300); err != nil {
			t.Fatal(err)
		}
		if core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).PhaseIndex != 2 {
			t.Fatal("pre-Eye doorway changed the objective")
		}
		shadowSecondActor(t, trial, shadowFixedActors[1], 14, false)
		shadowSecondActor(t, trial, shadowFixedActors[1], 6, false)
		for _, name := range []string{"sq_eye_capt_bouncer", "sq_eye_shock_vandals", "sq_eye_dagger_dregs"} {
			shadowSecondClear(t, trial, name)
		}
		state := trial.activity.game.Snapshot().State
		if state["eyeComplete"] != true || state["phase"] != "walker" || state["walkerRoomAnnounced"] != false ||
			core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).PhaseIndex != 3 {
			t.Fatal("Eye skipped pretank or banked an earlier doorway", state)
		}
		if err := shadowSecondTrigger(t, trial, 7300); err != nil {
			t.Fatal(err)
		}
		if core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).PhaseIndex != 3 {
			t.Fatal("old producer serial gained eligibility after Eye")
		}
		if err := shadowSecondTrigger(t, trial, 7301); err != nil {
			t.Fatal(err)
		}
		if core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).PhaseIndex != 4 {
			t.Fatal("fresh owned post-Eye doorway did not announce Walker")
		}
		blob, err := json.Marshal(map[string]any{"state": trial.activity.game.Snapshot().State,
			"population_observations": trial.PopulationObservations(), "presentation_observations": trial.Observations()})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("SHADOW_SECOND_STAGE %s", blob)
	})
}

func shadowSecondRequiredActorTrial(t *testing.T, actor shadowFixedActor) *retailPresentationTrial {
	t.Helper()
	if actor.ID == "warrens-taniks" || actor.ID == "eye-taniks" {
		index, scene, phase := int32(64), "launch-tubes", "approach"
		if actor.ID == "eye-taniks" {
			index, scene, phase = 56, "warrens", "board"
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "shadow-thief",
			Selection: installedStrikeActivities[305].Selection, Scenes: map[int]int32{1: index},
			CutoffState:    map[string]any{"scene": scene, "phase": phase, "sceneEpoch": 2, "boardingEarned": actor.ID == "eye-taniks"},
			CutoffEvidence: []string{"Declared prior route cutoff; current required actor is allocated by real scene/quota ingress"}})
		shadowSecondPlayer(t, trial)
		if actor.ID == "warrens-taniks" {
			for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right"} {
				shadowSecondClear(t, trial, name)
			}
		}
		return trial
	}
	trial := shadowSecondWalkerTrial(t)
	if actor.ID == "walker" {
		return trial
	}
	fixture := loadShadowWalkerTerminalFixture(t)
	for index := range fixture.Frames {
		request := shadowWalkerFixtureRequest(t, fixture, index)
		request.ServiceToken = trial.sessions[1].serviceToken
		if err := shadowSecondInput(t, trial, request); err != nil {
			t.Fatal("earned Walker native continuation", err)
		}
	}
	if actor.ID == "final-taniks" {
		shadowSecondActor(t, trial, shadowFixedActors[3], 14, false)
		shadowSecondActor(t, trial, shadowFixedActors[3], 6, false)
		session := trial.sessions[1]
		body := triggerIncidentBody(t, session.selectedCore.Join.Identity.CharacterKey, StorySensorKey{shadowKetch, 29, 187})
		body = authoredTriggerNewSerial(t, body, 7500)
		if err := shadowSecondInput(t, trial, NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0)); err != nil {
			t.Fatal("earned final-room ingress", err)
		}
	}
	return trial
}

func TestShadowSecondPassAllRequiredIncarnationsAndSecondUnavailableLife(t *testing.T) {
	for _, actor := range shadowFixedActors {
		t.Run(actor.ID, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := shadowSecondRequiredActorTrial(t, actor)
				core := trial.sessions[1].selectedCore
				key := StorySensorKey{actor.Registry, 2, actor.ActorIndex}
				initial := core.MissionAuthority[key].(ActorSensorState)
				before := trial.activity.game.Snapshot().State
				shadowSecondActor(t, trial, actor, 13, false)
				shadowSecondActor(t, trial, actor, 0, true)
				shadowSecondResume(t, trial, "required-actor-first")
				first := core.MissionAuthority[key].(ActorSensorState)
				if *first.Generation != *initial.Generation+1 {
					t.Fatal("required incarnation retained an unavailable life", actor.ID, initial, first)
				}
				shadowSecondActor(t, trial, actor, 13, false)
				if trial.activity.game.Snapshot().State["actorRecoveryPending"] != nil {
					t.Fatal("published new-life acknowledgement did not retire old request")
				}
				shadowSecondActor(t, trial, actor, 0, true)
				shadowSecondResume(t, trial, "required-actor-second")
				second := core.MissionAuthority[key].(ActorSensorState)
				after := trial.activity.game.Snapshot().State
				if *second.Generation != *first.Generation+1 || after["phase"] != before["phase"] ||
					after["completed"] == true || !reflect.DeepEqual(before["stats"], after["stats"]) {
					t.Fatal("second independently unavailable life was lost or recovery manufactured progress", before, after)
				}
			})
		})
	}
}

func TestShadowSecondPassRecoveryWaitsForActualTwiceC03Started(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := shadowSecondWalkerTrial(t)
		trial.activity.startedAt = time.Now()
		primary := trial.sessions[1]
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
		actor := shadowFixedActors[2]
		key := StorySensorKey{shadowKetch, 2, 98}
		for occurrence := 0; occurrence < 2; occurrence++ {
			old := trial.sessions[1]
			before := old.selectedCore.MissionAuthority[key].(ActorSensorState)
			shadowSecondActor(t, trial, actor, 13, false)
			shadowSecondActor(t, trial, actor, 0, true)
			old.closed.Store(true)
			replacement, join := admitTriggerReporter(t, trial.main, fmt.Sprintf("%s/replacement-%d", t.Name(), occurrence), 30603+uint64(occurrence))
			defer replacement.selectedCore.Publication.stop()
			if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
				t.Fatal("actual C03 did not replace earned Shadow primary")
			}
			trial.sessions[1] = replacement
			advance := func(request SelectedAccountRequest) {
				t.Helper()
				runTriggerAdmissionRequest(t, replacement, request)
				if err := replacement.flushSelectedAccountPublication(t.Context(), replacement.selectedCore); err != nil {
					t.Fatal(err)
				}
				t.Logf("SHADOW_C03 kind=%x current=%+v load=%+v request=%+v phase=%v pending=%v", request.Kind, replacement.restorationWire().current, replacement.selectedCore.Load, trial.activity.game.Snapshot().State["actorRecoveryPending"], trial.activity.game.Snapshot().State["phase"], trial.activity.game.Snapshot().Pending)
			}
			advance(NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
			goal := replacement.selectedCore.Load.Goal
			if goal.Index != 56 {
				t.Fatal("replacement lost earned Ketch", goal)
			}
			var unknown SchemaBitWriter
			unknown.WriteBit(true)
			writeWorldDelta(&unknown, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash, Kind: 1}}})
			advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, unknown.Bytes(), 0))
			var current SchemaBitWriter
			current.WriteBit(true)
			writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 56, Index: 56, Hash: EmptyDefinitionHash, Kind: 1}}})
			advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
			advance(startupLoadRequest(join, 3, goal))
			advance(startupLoadRequest(join, 0, goal))
			sequence := uint32(23000 + occurrence*100)
			advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 7, sequence, true, false))
			ready := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
			if *ready.Generation != *before.Generation {
				t.Fatal("Ready-only primary renewed required Shadow actor")
			}
			advance(startupPlayerSensorRequest(t, join, replacement.selectedCore.primaryPlayerSensorKey(), 7, sequence+1, true, true))
			after := replacement.selectedCore.MissionAuthority[key].(ActorSensorState)
			if *after.Generation != *before.Generation+1 {
				t.Fatalf("Started replacement did not renew one unavailable Walker: before=%v after=%v pending=%v state=%+v core=%+v", *before.Generation, *after.Generation, trial.activity.game.Snapshot().Pending, trial.activity.game.Snapshot().State, replacement.selectedCore.Story)
			}
		}
		shadowSecondActor(t, trial, actor, 13, false)
		terminal := shadowWalkerFixtureRequest(t, loadShadowWalkerTerminalFixture(t), 8)
		terminal.ServiceToken = trial.sessions[1].serviceToken
		if err := shadowSecondInput(t, trial, terminal); err != nil {
			t.Fatal(err)
		}
		shadowSecondActor(t, trial, actor, 0, true)
		if state := trial.activity.game.Snapshot().State; state["walkerComplete"] != true || state["phase"] != "chase" {
			t.Fatal("twice replaced Walker could not earn actual terminal", state)
		}
	})
}
