package bap

import (
	"slices"
	"testing"
)

func TestROITombAxePickupUsesCurrentBoundEntityAndRecoversBeforePickup(t *testing.T) {
	chapter := roiTombChapter()
	pickup := slices.IndexFunc(chapter.Stages, func(stage roiCampaignStage) bool {
		return stage.ID == "take-iron-axe"
	})
	if pickup < 0 {
		t.Fatal("missing Iron Axe stage")
	}
	earned := make(map[string]any)
	for _, stage := range chapter.Stages[:pickup] {
		earned[stage.ID] = true
	}
	const character uint64 = 0x2000000011f35ec8
	const sensorEpoch = 7
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: chapter.Kind, Selection: chapter.Selection, Scenes: map[int]int32{1: 152},
		SensorEpochs: map[int]byte{1: sensorEpoch}, MainWriter: true, OwnerCharacterKey: character,
		CutoffState:    map[string]any{"stageIndex": float64(pickup), "phase": "take-iron-axe", "earnedStages": earned},
		CutoffEvidence: []string{"offline cutoff after the first native replicator scan boundary; axe pickup and combat are unearned"},
	})
	activity, primary := trial.activity, trial.sessions[1]
	activity.startedAt = trial.origin
	send := func(epoch byte, request SelectedAccountRequest) {
		t.Helper()
		writeMSBUintBits(request.Body, 0, 10, uint64(epoch)<<1)
		if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal("native Tomb input", err)
		}
	}
	roiCampaignPublishNativeWorld(t, trial)
	send(sensorEpoch, roiCampaignNativePlayerFeedback(t, primary, 19, 1, true))
	axeDemand := func() ObjectInitialState {
		t.Helper()
		primary.mu.Lock()
		defer primary.mu.Unlock()
		state, ok := primary.selectedCore.MissionAuthority[roiTombIronAxeKey].(ObjectInitialState)
		if !ok || !state.Enabled || state.Generation <= 0 || len(state.Arguments) != 1 ||
			!state.Arguments[0].ReportBoundEntity {
			t.Fatal("current Iron Axe did not publish its enabled bound-entity request", state)
		}
		return state
	}
	requireTakingAxe := func() {
		t.Helper()
		state := activity.game.Snapshot().State
		if state["phase"] != "take-iron-axe" || state["earnedStages"].(map[string]any)["take-iron-axe"] == true {
			t.Fatal("unqualified observation advanced the Iron Axe objective", state)
		}
	}
	object := func(epoch byte, generation int32, sequence uint32, living bool, parent *ObjectBoundEntitySenseState) {
		t.Helper()
		record := StorySenseRecord{Sensor: roiTombIronAxeKey, State: generation, Sequence: sequence, Enabled: living}
		if parent != nil {
			record.Values = []StoryValue{{Schema: 0x80800478, BoundEntity: parent}}
		}
		send(epoch, NewSelectedAccountRequest(primary.serviceToken, SAKind06, carryRecoverySenseBatch(record), 0))
	}

	original := axeDemand()
	attached := &ObjectBoundEntitySenseState{HasParent: true, ParentCharacterKey: character}
	unattached := &ObjectBoundEntitySenseState{}
	object(sensorEpoch-1, original.Generation, 900, true, attached)
	requireTakingAxe()
	object(sensorEpoch, original.Generation, 20, false, unattached)
	if cold := axeDemand(); cold.Generation != original.Generation {
		t.Fatal("cold dead observation restarted an unseen Iron Axe", cold)
	}
	object(sensorEpoch, original.Generation, 21, true, unattached)
	object(sensorEpoch, original.Generation, 21, true, attached)
	requireTakingAxe()
	object(sensorEpoch, original.Generation, 22, false, nil)
	if missing := axeDemand(); missing.Generation != original.Generation {
		t.Fatal("missing bound value restarted the Iron Axe", missing)
	}
	object(sensorEpoch, original.Generation, 23, false, unattached)
	replacement := axeDemand()
	if replacement.Generation != original.Generation+1 {
		t.Fatal("the observed bound-dead Iron Axe did not restart once before pickup", replacement)
	}
	requireTakingAxe()

	object(sensorEpoch, original.Generation, 901, true, attached)
	requireTakingAxe()
	object(sensorEpoch, replacement.Generation, 1, true,
		&ObjectBoundEntitySenseState{HasParent: true, ParentCharacterKey: character + 1})
	requireTakingAxe()
	object(sensorEpoch, replacement.Generation, 2, true, attached)
	state := activity.game.Snapshot().State
	if state["phase"] != "defeat-felwinter" || state["earnedStages"].(map[string]any)["take-iron-axe"] != true {
		t.Fatal("fresh owned attachment did not open the Felwinter fight", state)
	}
	if next := axeDemand(); next.Generation != replacement.Generation {
		t.Fatal("entering combat replaced the held Iron Axe", next)
	}
}
