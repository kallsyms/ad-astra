package bap

import (
	"encoding/hex"
	"reflect"
	"testing"
)

// Read only the independently known 80802a1b reset/authority/phase prefix.
// Both retained published authority and a successfully written selected refresh
// must agree; an uncommitted prepared objective is insufficient.
func darkBeyondSecondPassObjective(t *testing.T, trial *darkBeyondAVTrial, active int) {
	t.Helper()
	session := trial.sessions[1]
	rows, err := session.destinationCoreSensorSnapshot(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := session.writeMessages(selectedAccountResponseBatch(rows)); err != nil {
		t.Fatal(err)
	}
	found := make(map[int]bool)
	actual := make(map[int]int8)
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key.Key != darkBeyondMission || record.Key.Variant != 32 || record.Key.Index != 29 && record.Key.Index != 32 {
				continue
			}
			published, ok := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, record.Key).(PlayerObjectiveState)
			if !ok {
				t.Fatal("objective lacks committed publication", record.Key)
			}
			r := newBubbleReader(record.Data)
			r.bit()
			hasAuthority := r.bit()
			hasPhase := r.bit()
			if !hasAuthority || !hasPhase || int8(r.u(3))-1 != published.Phase || r.err != nil {
				t.Fatal("successful selected writer lost objective phase", active, record.Key)
			}
			found[record.Key.Index] = true
			actual[record.Key.Index] = published.Phase
			t.Logf("D1_DARK_BEYOND_OBJECTIVE index=%d phase=%d bits=%d record_hex=%s", record.Key.Index, published.Phase, record.Bits, hex.EncodeToString(record.Data))
		}
	}
	if len(found) != 2 {
		t.Fatal("selected writer omitted one installed objective", found)
	}
	for index, phase := range actual {
		want := int8(0)
		if index == active {
			want = 3
		}
		if phase != want {
			t.Fatal("published HUD differs from recorded travel/Wizard boundary", active, actual)
		}
	}
}

func darkBeyondSecondPassCourt(t *testing.T) *darkBeyondAVTrial {
	t.Helper()
	trial := darkBeyondAVTemple(t)
	trial.send(t, "strike.interaction", map[string]any{"name": "dead-guardian"})
	trial.guardianMovie(t)
	owner := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
	// A real owned foyer report cannot pre-earn the later travel objective.
	darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondMission, 29, 49}, 901, owner)
	for _, name := range []string{"gate-knight", "gate-acolyte-a", "gate-acolyte-b", "gate-acolyte-c", "gate-thrall-a", "gate-thrall-b", "gate-thrall-c"} {
		trial.destroy(t, name)
	}
	return trial
}

func TestDarkBeyondSecondPassFindGhostBeforeOwnedWizardApproach(t *testing.T) {
	trial := darkBeyondSecondPassCourt(t)
	darkBeyondSecondPassObjective(t, trial, 29)
	actor := trial.actor(t, "vurok")
	if !actor.Enabled || actor.Generation == nil || *actor.Generation <= 0 {
		t.Fatal("travel HUD delayed the existing Wizard allocation", actor)
	}
	trial.publication(t, 24)
	cohort := trial.publishedCohorts["sq_court_low_b"]
	owner := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
	trial.send(t, "strike.trigger", map[string]any{"name": "wizard-near", "scene": "accelerator"})
	darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondMission, 29, 49}, 902, owner+1)
	// The farther Ghost-room volume is not the Wizard foyer source.
	darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondMission, 29, 48}, 903, owner)
	darkBeyondSecondPassObjective(t, trial, 29)
	darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondMission, 29, 49}, 904, owner)
	darkBeyondSecondPassObjective(t, trial, 32)
	darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondMission, 29, 49}, 904, owner)
	darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondMission, 29, 49}, 905, owner)
	darkBeyondSecondPassObjective(t, trial, 32)
	trial.publication(t, 24)
	if !reflect.DeepEqual(actor, trial.actor(t, "vurok")) || trial.publishedCohorts["sq_court_low_b"] != cohort || trial.activity.game.Snapshot().State["phase"] != "temple-court" {
		t.Fatal("HUD approach replaced population or changed encounter phase")
	}
}

func TestDarkBeyondSecondPassTravelObjectiveRestoreLegacyAndRetry(t *testing.T) {
	trial := darkBeyondSecondPassCourt(t)
	darkBeyondAVResume(t, trial, "temple", 24)
	darkBeyondSecondPassObjective(t, trial, 29)
	owner := trial.sessions[1].selectedCore.Join.Identity.CharacterKey
	darkBeyondAVTrigger(t, trial, 1, StorySensorKey{darkBeyondMission, 29, 49}, 911, owner)
	darkBeyondAVResume(t, trial, "temple", 24)
	darkBeyondSecondPassObjective(t, trial, 32)
	// An old retained Court checkpoint can already lie beyond the corrected
	// fresh-entry boundary. Missing state preserves its previous Wizard HUD.
	darkBeyondAVRewriteSnapshot(t, trial, func(state map[string]any) { delete(state, "wizardApproached") })
	darkBeyondAVResume(t, trial, "temple", 24)
	darkBeyondSecondPassObjective(t, trial, 32)
	trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	state := trial.activity.game.Snapshot().State
	trial.send(t, "strike.checkpoint.retry", map[string]any{"scene": "temple", "epoch": state["sceneEpoch"].(float64) + 1})
	state = trial.activity.game.Snapshot().State
	if state["phase"] != "temple-hive" || state["wizardApproached"] != false {
		t.Fatal("committed retry inherited the prior Wizard approach", state)
	}
}
