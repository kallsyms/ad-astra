package bap

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
)

// The checkpoint proposal is the existing classified modern event contract.
// Actor observations use independently captured native schemas through the
// selected core and registered adapter; no mission state is edited by this test.
func TestDustPalacePendingCheckpointThenNativeFlayerRetirement(t *testing.T) {
	t.Parallel()
	for _, retired := range []bool{false, true} {
		t.Run(fmt.Sprintf("retired-%t", retired), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := dustSecondFlayerTrial(t)
				dustSecondActor(t, trial, 0, 13, false)
				dustSecondTerminal(t, trial, 0)
				dustSecondActor(t, trial, 0, 0, true)
				dustSecondActor(t, trial, 1, 13, false)
				dustSecondActor(t, trial, 2, 13, false)
				activity, session := trial.activity, trial.sessions[1]
				core := session.selectedCore
				key := StorySensorKey{dustPalaceCortex, 2, 25}
				parentKey := StorySensorKey{dustPalaceCortex, 1, 24}
				voidKey := StorySensorKey{dustPalaceCortex, 2, 27}
				musicKey := StorySensorKey{dustPalaceMusicRegistry, 5, 1}
				before := core.MissionAuthority[key].(ActorSensorState)
				parent, living, music := core.MissionAuthority[parentKey], core.MissionAuthority[voidKey], core.MissionAuthority[musicKey]
				state := activity.game.Snapshot().State
				observation := state["observationEpoch"]
				actors := state["actors"].(map[string]any)
				priorActor := actors["solar-flayer"].(map[string]any)
				priorSequence := priorActor["sequence"]
				trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true,
					"checkpointTarget": map[string]any{"scene": "cortex", "phase": "flayers", "index": 40, "epoch": state["sceneEpoch"]}})
				if activity.game.Snapshot().State["interrupted"] != true {
					t.Fatal("classified pending checkpoint did not interrupt")
				}
				body := uint64(9) // Lingering damage leaves the living twin available.
				if retired {
					body = 0
				}
				request := dustSecondActorRequest(t, trial, 1, body, retired)
				decoded, err := DecodeStorySense(request.Body)
				if err != nil || len(decoded.Records) != 1 {
					t.Fatal("native F2 stimulus", err, decoded)
				}
				sequence := decoded.Records[0].Sequence
				dustSecondInput(t, trial, request)
				committed := core.Senses[key]
				if committed.Sequence != sequence || committed.LoadEpoch != session.restorationWire().sensorEpoch {
					t.Fatal("selected core did not accept current published-generation F2", committed)
				}
				published := activity.publishedStrikeCaptureAuthority(session, core, key).(ActorSensorState)
				if *published.Generation != *before.Generation {
					t.Fatal("interrupted getter changed published allocation")
				}
				interruptedState := activity.game.Snapshot().State
				interruptedActor := interruptedState["actors"].(map[string]any)["solar-flayer"].(map[string]any)
				t.Logf("DUST_PENDING_ORDER_CORE retired=%t generation=%d core_sequence=%d old_js_sequence=%v interrupted_js_actor=%v", retired, *before.Generation, sequence, priorSequence, interruptedActor)
				trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
				state = activity.game.Snapshot().State
				if state["interrupted"] == true || state["observationEpoch"] != observation {
					t.Fatal("modern cancellation did not retain observation")
				}
				// Duplicate raw delivery cannot substitute for a fresh accepted
				// native getter. Test whether the latest core state is replayed.
				dustSecondInput(t, trial, request)
				if err := activity.policy.Adapter.Resume(trial.ctx, activity, "pending-order-first-resume"); err != nil {
					t.Fatal(err)
				}
				trial.scene(t, 40, "cortex")
				after := core.MissionAuthority[key].(ActorSensorState)
				if retired && *after.Generation != *before.Generation+1 {
					t.Errorf("unavailable required Flayer not recovered after pending checkpoint cancellation and Resume: before=%d after=%d", *before.Generation, *after.Generation)
				}
				if !retired && *after.Generation != *before.Generation {
					t.Fatal("living twin was renewed")
				}
				if !reflect.DeepEqual(parent, core.MissionAuthority[parentKey]) || !reflect.DeepEqual(living, core.MissionAuthority[voidKey]) || !reflect.DeepEqual(music, core.MissionAuthority[musicKey]) {
					t.Fatal("pending order altered parent, living peer or music age")
				}
				firstState := activity.game.Snapshot().State
				// This is a generated later getter, not a claim that native retail
				// necessarily retransmits a retired actor after the lost delta.
				dustSecondActor(t, trial, 1, body, retired)
				afterFresh := core.MissionAuthority[key].(ActorSensorState)
				if err := activity.policy.Adapter.Resume(trial.ctx, activity, "pending-order-after-fresh-getter"); err != nil {
					t.Fatal(err)
				}
				trial.scene(t, 40, "cortex")
				afterFreshResume := core.MissionAuthority[key].(ActorSensorState)
				deaths := activity.game.Snapshot().State["deadFlayers"].(map[string]any)
				if deaths["arc-flayer"] != true || deaths["solar-flayer"] == true || deaths["void-flayer"] == true {
					t.Fatal("recovery awarded a death or lost an earned peer", deaths)
				}
				report, err := json.Marshal(map[string]any{"retired": retired, "published_before": before,
					"accepted_interrupted_core": committed, "interrupted_state": interruptedState,
					"first_resume_generation": *after.Generation, "first_resume_state": firstState,
					"fresh_getter_generation": *afterFresh.Generation, "fresh_getter_then_resume_generation": *afterFreshResume.Generation,
					"populations": trial.PopulationObservations(), "presentation": trial.Observations()})
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("DUST_PENDING_ORDER_WRITER %s", report)
			})
		})
	}
}

func TestDustPalacePendingCheckpointNativeRetirementResumeBeforeCancel(t *testing.T) {
	t.Parallel()
	for _, retired := range []bool{false, true} {
		t.Run(fmt.Sprintf("retired-%t", retired), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := dustSecondFlayerTrial(t)
				dustSecondActor(t, trial, 1, 13, false)
				key := StorySensorKey{dustPalaceCortex, 2, 25}
				core := trial.sessions[1].selectedCore
				before := core.MissionAuthority[key].(ActorSensorState)
				passiveAvailabilityHold(t, trial)
				body := uint64(9)
				if retired {
					body = 0
				}
				dustSecondActor(t, trial, 1, body, retired)
				if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "resume-before-explicit-cancel"); err != nil {
					t.Fatal(err)
				}
				trial.scene(t, 40, "cortex")
				after := core.MissionAuthority[key].(ActorSensorState)
				want := *before.Generation
				if retired {
					want++
				}
				if *after.Generation != want || trial.activity.game.Snapshot().State["interrupted"] == true {
					t.Fatal("direct observer resume lost held availability before saving intent", retired, before, after, trial.activity.game.Snapshot().State)
				}
			})
		})
	}
}
