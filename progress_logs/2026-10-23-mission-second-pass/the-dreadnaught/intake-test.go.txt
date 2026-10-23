package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
)

// The earned route and classified checkpoint proposal are declared contract
// scaffolding. The held F2 delta, duplicate admission and later generation come
// through native-schema ingress and the successful selected writer.
func TestDreadnaughtSecondPassHeldGoliathRetirement(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		for _, retired := range []bool{false, true} {
			t.Run(fmt.Sprintf("cancel=%t/retired=%t", cancel, retired), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial := newRequiredUniqueActorTrial(t, "the-dreadnaught")
					before := trial.actor()
					trial.sense(t, *before.Generation, 8, false)
					activity := trial.serving.activity
					primary := trial.serving.sessions[1]
					parent := primary.selectedCore.MissionAuthority[trial.parent]
					musicKey := StorySensorKey{theDreadnaughtDialogue, 11, 30}
					music := primary.selectedCore.MissionAuthority[musicKey]
					state := activity.game.Snapshot().State
					observation := state["observationEpoch"]
					coreDeaths, coreScans := state["coreDead"], state["coreScanned"]
					priorActor := state["actors"].(map[string]any)["goliath"]
					trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true,
						"checkpointTarget": map[string]any{"scene": "hull", "phase": "tank", "index": 8, "epoch": state["sceneEpoch"]}})
					if activity.game.Snapshot().State["interrupted"] != true {
						t.Fatal("classified checkpoint proposal did not hold active gameplay")
					}
					body, retirement := uint64(9), uint64(0)
					if retired {
						body, retirement = 0, 1
					}
					trial.serial++
					data := aKellRisingActorSense(t, trial.key, *before.Generation, trial.serial+20000, body, retired)
					writeMSBUintBits(data, 0, 10, uint64(primary.restorationWire().sensorEpoch)<<1)
					request := NewSelectedAccountRequest(primary.serviceToken, SAKind06, data, 0)
					trial.input(t, request)
					committed := primary.selectedCore.Senses[trial.key]
					if committed.NativeFields[8] != body || committed.NativeFields[10] != retirement {
						t.Fatal("held native F2 delta did not commit", committed)
					}
					held := activity.game.Snapshot().State
					if !reflect.DeepEqual(priorActor, held["actors"].(map[string]any)["goliath"]) || held["tankDead"] == true ||
						!reflect.DeepEqual(before, trial.actor()) {
						t.Fatal("held availability progressed active gameplay or replaced allocation")
					}
					if cancel {
						trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
						if activity.game.Snapshot().State["observationEpoch"] != observation || !reflect.DeepEqual(before, trial.actor()) {
							t.Fatal("cancellation discarded observation scope or renewed the actor")
						}
					}
					trial.input(t, request) // An old duplicate cannot replace a lost delta.
					trial.reset(t)
					after := trial.actor()
					want := *before.Generation
					if retired {
						want++
					}
					if after.Generation == nil {
						t.Fatal("restored Goliath allocation lacks a generation")
					}
					if *after.Generation != want {
						t.Errorf("held Goliath availability lost at observer reset: before=%d after=%d want=%d", *before.Generation, *after.Generation, want)
					}
					if !reflect.DeepEqual(parent, primary.selectedCore.MissionAuthority[trial.parent]) ||
						!reflect.DeepEqual(music, primary.selectedCore.MissionAuthority[musicKey]) || activity.game.Snapshot().State["tankDead"] == true {
						t.Fatal("target-only availability recovery changed parent/music or fabricated Goliath death")
					}
					afterState := activity.game.Snapshot().State
					if !reflect.DeepEqual(coreDeaths, afterState["coreDead"]) || !reflect.DeepEqual(coreScans, afterState["coreScanned"]) || afterState["beaconPlaced"] != true {
						t.Fatal("Goliath availability recovery changed three earned cores or beacon")
					}
					trial.assertWriter(t, *after.Generation)
					trial.reset(t)
					if !reflect.DeepEqual(after, trial.actor()) {
						t.Fatal("a second observer reset replayed the same unavailable-life proof")
					}
					receipt, err := json.Marshal(map[string]any{"cancel": cancel, "retired": retired,
						"input_body_hex": hex.EncodeToString(data), "committed_core_record": committed,
						"held_state": held, "before": before, "after": after,
						"writer": trial.serving.PopulationObservations(), "music_writer": trial.serving.MusicObservations()})
					if err != nil {
						t.Fatal(err)
					}
					t.Logf("D1_DREAD_SECOND_PASS_JSON=%s", receipt)
				})
			})
		}
	}
}

func TestDreadnaughtSecondPassNewGoliathLifeHeldBeforeActiveGetter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newRequiredUniqueActorTrial(t, "the-dreadnaught")
		primary := trial.serving.sessions[1]
		activity := trial.serving.activity
		parent := primary.selectedCore.MissionAuthority[trial.parent]
		musicKey := StorySensorKey{theDreadnaughtDialogue, 11, 30}
		initial := trial.actor()
		trial.sense(t, *initial.Generation, 8, false)
		music := primary.selectedCore.MissionAuthority[musicKey]
		state := activity.game.Snapshot().State
		coreDeaths, coreScans := state["coreDead"], state["coreScanned"]
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "hull", "phase": "tank", "index": 8, "epoch": state["sceneEpoch"]}})
		trial.sense(t, *initial.Generation, 0, true)
		trial.reset(t)
		second := trial.actor()
		if second.Generation == nil || *second.Generation != *initial.Generation+1 {
			t.Fatal("first held life was not recovered", initial, second)
		}
		// No G2 active getter precedes this accepted legacy interruption. The
		// first G2 retirement arrives while normal actor bookkeeping is held.
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		if activity.game.Snapshot().State["interrupted"] != true {
			t.Fatal("legacy interruption was not accepted")
		}
		trial.sense(t, *second.Generation, 0, true)
		held := activity.game.Snapshot().State
		trial.send(t, "player.respawned", nil)
		third := trial.actor()
		if third.Generation == nil || *third.Generation != *second.Generation+1 {
			t.Fatal("old issued request suppressed the independently published newer unavailable life", second, third)
		}
		if !reflect.DeepEqual(parent, primary.selectedCore.MissionAuthority[trial.parent]) ||
			!reflect.DeepEqual(music, primary.selectedCore.MissionAuthority[musicKey]) || activity.game.Snapshot().State["tankDead"] == true {
			t.Fatal("new-life recovery changed parent/music or fabricated Goliath death")
		}
		afterState := activity.game.Snapshot().State
		if !reflect.DeepEqual(coreDeaths, afterState["coreDead"]) || !reflect.DeepEqual(coreScans, afterState["coreScanned"]) || afterState["beaconPlaced"] != true {
			t.Fatal("new-life recovery changed three earned cores or beacon")
		}
		trial.assertWriter(t, *third.Generation)
		trial.reset(t)
		if !reflect.DeepEqual(third, trial.actor()) {
			t.Fatal("proof-cleared observer restoration repeated the new-life recovery")
		}
		receipt, err := json.Marshal(map[string]any{"initial": initial, "second": second, "third": third,
			"new_life_held_state": held, "writer": trial.serving.PopulationObservations(), "music_writer": trial.serving.MusicObservations()})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_DREAD_SECOND_NEW_LIFE_JSON=%s", receipt)
	})
}
