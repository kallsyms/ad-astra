package bap

import (
	"encoding/hex"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
)

func sunlessHeldOriginalGetter(t *testing.T, trial *threeMissionActorRecoveryTrial, index int) {
	t.Helper()
	frame := loadDarkbladeTerminalFixture(t).Frames[index]
	if frame.RequestKind != SAKind06 {
		t.Fatal("held fixture index is not an original getter", index)
	}
	body, err := hex.DecodeString(frame.RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, frame.RequestKind, body, 0))
}

func sunlessHeldProposal(t *testing.T, trial *threeMissionActorRecoveryTrial) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": "crypts", "phase": state["phase"], "index": 24, "epoch": state["sceneEpoch"]}})
	if trial.activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("fixture did not establish the classified checkpoint hold")
	}
}

func sunlessHeldResume(t *testing.T, trial *threeMissionActorRecoveryTrial, id string) {
	t.Helper()
	if err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, id); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.drain(trial.ctx); err != nil {
		t.Fatal(err)
	}
}

// Original C06s are unchanged; only the independent C12 is withheld. A held
// getter must stay passive until cancellation/observation recovery selects it.
func TestSunlessCellHeldNativeRetirementCancellationAndDirectResume(t *testing.T) {
	t.Parallel()
	for _, boundary := range []string{"direct-resume", "cancel-resume", "legacy-respawn"} {
		for _, retired := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/retired=%t", boundary, retired), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial := sunlessRecoveryTrial(t)
					for index := 0; index < 4; index++ {
						sunlessHeldOriginalGetter(t, trial, index)
					}
					key := StorySensorKey{sunlessCrypts, 2, 7}
					core := trial.sessions[1].selectedCore
					before := core.MissionAuthority[key].(ActorSensorState)
					music := core.MissionAuthority[sunlessMusicKey]
					parent := core.MissionAuthority[StorySensorKey{sunlessCrypts, 1, 6}]
					if boundary == "legacy-respawn" {
						trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
					} else {
						sunlessHeldProposal(t, trial)
					}
					held := trial.activity.game.Snapshot().State
					sunlessHeldOriginalGetter(t, trial, 4)
					if retired {
						sunlessHeldOriginalGetter(t, trial, 6)
					}
					afterGetter := trial.activity.game.Snapshot()
					if !reflect.DeepEqual(held["actors"], afterGetter.State["actors"]) ||
						held["phase"] != afterGetter.State["phase"] || held["bossAdds"] != afterGetter.State["bossAdds"] ||
						held["enraged"] != afterGetter.State["enraged"] ||
						!reflect.DeepEqual(held["stats"], afterGetter.State["stats"]) || len(afterGetter.Pending) != 0 {
						t.Fatal("held native feedback progressed active gameplay", held, afterGetter)
					}
					if boundary == "cancel-resume" {
						trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
					} else if boundary == "legacy-respawn" {
						trial.send(t, "player.respawned", nil)
					}
					sunlessHeldResume(t, trial, "held-native-resume")
					after := core.MissionAuthority[key].(ActorSensorState)
					want := *before.Generation
					if retired {
						want++
					}
					if !after.Enabled || *after.Generation != want || trial.activity.game.Snapshot().State["completed"] == true {
						t.Fatal("held unavailable life stranded or living twin renewed", before, after, trial.activity.game.Snapshot().State)
					}
					if !reflect.DeepEqual(music, core.MissionAuthority[sunlessMusicKey]) ||
						!reflect.DeepEqual(parent, core.MissionAuthority[StorySensorKey{sunlessCrypts, 1, 6}]) {
						t.Fatal("held-life recovery changed retained score or parent")
					}
					sunlessHeldResume(t, trial, "held-repeat-without-new-proof")
					if !reflect.DeepEqual(after, core.MissionAuthority[key]) {
						t.Fatal("repeated observation reset renewed an unacknowledged life")
					}
					trial.Refresh(t, 1)
					found := false
					for _, observation := range trial.PopulationObservations() {
						if observation.Key == key {
							wire, err := readDevilsLairActorAuthority(observation.Record)
							found = found || err == nil && wire.Field0 != nil && *wire.Field0 == want
						}
					}
					if !found {
						t.Fatal("successful selected writer omitted the selected life", want)
					}
				})
			})
		}
	}
}

func TestSunlessCellHeldNewPublishedLifeSupersedesOldIssuedRequest(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		trial := sunlessRecoveryTrial(t)
		sunlessRecoveryOriginalGetters(t, trial, true)
		sunlessHeldResume(t, trial, "first-unavailable-life")
		key := StorySensorKey{sunlessCrypts, 2, 7}
		core := trial.sessions[1].selectedCore
		second := core.MissionAuthority[key].(ActorSensorState)
		if *second.Generation != 2 {
			t.Fatal("first proof did not publish G2", second)
		}
		// No ordinary G2 getter acknowledges G1's issued request first. The
		// next held report independently describes successfully published G2.
		sunlessHeldProposal(t, trial)
		trial.sense(t, sunlessRecoveryCase(), *second.Generation, 0, true)
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		sunlessHeldResume(t, trial, "second-unavailable-life")
		third := core.MissionAuthority[key].(ActorSensorState)
		if *third.Generation != 3 {
			t.Fatal("old issued request suppressed a newer published unavailable life", second, third, trial.activity.game.Snapshot().State)
		}
		trial.sense(t, sunlessRecoveryCase(), *third.Generation, 10, false)
		if trial.activity.game.Snapshot().State["darkbladeRecovery"] != nil {
			t.Fatal("fresh new-life getter did not acknowledge current durable intent")
		}
	})
}
