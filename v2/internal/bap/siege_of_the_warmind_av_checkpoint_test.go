package bap

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The plans declare the existing unload/scene-load handshake cutoff. Delivery,
// failed whole-write retry, Reset, fresh player qualification and final retry
// are production code. This is not a hardware206 checkpoint replay.
func siegeAVCommittedCheckpoint(t *testing.T, trial *retailPresentationTrial, cleared StorySensorKey) {
	t.Helper()
	activity, session := trial.activity, trial.sessions[1]
	state := activity.game.Snapshot().State
	definition, err := checkpointDefinitionFor(siegeOfTheWarmindDefinition(), "vault", state["phase"].(string))
	if err != nil {
		t.Fatal(err)
	}
	oldEpoch := session.restorationWire().sensorEpoch
	checkpoint := &activity.checkpoint
	checkpoint.definition = definition
	checkpoint.state = &sceneCheckpoint{scene: "vault", sceneEpoch: uint64(state["sceneEpoch"].(float64)), epoch: oldEpoch + 1, oldEpoch: oldEpoch,
		current: worldReference{bubbleReference: bubbleReference{Index: 136, Ordinal: 136, Kind: 1}}, step: 3}
	checkpoint.generate = func(name string, _ byte) ([]byte, error) {
		return siegeOfTheWarmindDefinition().Checkpoints.Generate(name)
	}
	body, err := checkpoint.ownedGenerator("vault", oldEpoch+1)
	if err != nil {
		t.Fatal(err)
	}
	next := *checkpoint.state
	next.step = 4
	plan := checkpointPlan{Next: next, Actions: []checkpointAction{{Kind: "scene", Scene: body, SensorEpoch: oldEpoch + 1}}}
	live, err := checkpoint.live(activity, session)
	if err != nil {
		t.Fatal(err)
	}
	ready := true
	if err := plan.membership(live, nil, 2, 3, true, &ready); err != nil {
		t.Fatal(err)
	}
	before := session.selectedCore.MissionAuthority[cleared]
	mark := trial.PopulationMark()
	trial.connections[1].fail.Store(true)
	activity.mu.Lock()
	err = checkpoint.deliver(trial.ctx, activity, session, plan)
	activity.mu.Unlock()
	if err == nil || checkpoint.pending == nil || checkpoint.pending.wireDone || !reflect.DeepEqual(before, session.selectedCore.MissionAuthority[cleared]) || trial.PopulationMark() != mark {
		t.Fatal("unwritten checkpoint scene cleared population", err)
	}
	trial.connections[1].fail.Store(false)
	activity.mu.Lock()
	err = checkpoint.flush(trial.ctx, activity, session)
	activity.mu.Unlock()
	if err != nil {
		t.Fatal("actual scene retry/Reset", err)
	}
	if checkpoint.pending != nil || checkpoint.state.step != 4 || session.selectedCore.Senses[cleared].Sequence != 0 {
		t.Fatal("successful scene did not retire old sensed allocation", checkpoint.state)
	}
	switch cold := session.selectedCore.MissionAuthority[cleared].(type) {
	case nil:
		// The generic constructor can carry a reset-only annotation rather
		// than typed authority. Absence is a cold allocation, never the old
		// quota or actor generation; ResumeAllocation must create it below.
	case SquadSensorState:
		if cold.Generation != nil && *cold.Generation != 0 || cold.DesiredMemberCounts != nil && slices.ContainsFunc(*cold.DesiredMemberCounts, func(n int16) bool { return n > 0 }) {
			t.Fatal("reset retained exhausted squad", cold)
		}
	case ActorSensorState:
		if cold.Enabled || cold.Generation != nil && *cold.Generation != 0 || cold.Commands != nil {
			t.Fatal("reset retained retired actor lifetime", cold)
		}
	default:
		t.Fatal("reset retained an unexpected authority type", cold)
	}
	// The declared new-load probe uses the existing independent native F12
	// schema helper with this recipient's actual player key and loaded map.
	// No readiness helper resets its publication clock or retained authority.
	playerKey := session.selectedCore.primaryPlayerSensorKey()
	request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, playerKey, 17, 100, true, true)
	writeMSBUintBits(request.Body, 0, 10, uint64(oldEpoch+1)<<1)
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
	var refresh [8]byte
	binary.BigEndian.PutUint32(refresh[4:], uint32(17)^0x80000000)
	checkpoint.player.observeEpoch(playerKey, SAActivityClientRequestRefresh, refresh[:], &checkpoint.state.epoch)
	checkpoint.player.observeEpoch(playerKey, SAKind06, request.Body, &checkpoint.state.epoch)
	if !checkpoint.playerReady() {
		t.Fatal("fresh native-schema player admission did not qualify retry")
	}
	next = *checkpoint.state
	next.step = 5
	event := game.Event{ID: fmt.Sprintf("siege-actual-checkpoint/%d", next.epoch), Type: definition.RetryType,
		Data: map[string]any{"scene": "vault", "epoch": state["sceneEpoch"].(float64) + 1}}
	activity.mu.Lock()
	resumePlan := checkpointPlan{Next: next}
	live, err = checkpoint.live(activity, session)
	if err == nil {
		err = resumePlan.membership(live, nil, 3, 0, false, nil)
	}
	if err == nil {
		resumePlan.Actions = append(resumePlan.Actions, checkpointAction{Kind: "retry", Retry: &event, SensorEpoch: next.epoch})
		err = checkpoint.deliver(trial.ctx, activity, session, resumePlan)
	}
	activity.mu.Unlock()
	if err != nil {
		t.Fatal("actual checkpoint retry/script/projector", err)
	}
	if activity.game.Snapshot().State["interrupted"] != false || session.restorationWire().sensorEpoch != oldEpoch+1 {
		t.Fatal("retry did not enter new owned epoch")
	}
}

func TestSiegeAVCommittedCheckpointReconstructsPartialRequiredHall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := siegeAVTrial(t, 136, map[string]any{"bunkerOpened": true})
		first := siegeOfTheWarmindEncounters["hall"].Groups[0].Name
		siegeAVClear(t, trial, "hall", first)
		if trial.activity.game.Snapshot().State["phase"] != "hall" {
			t.Fatal("control consumed an entire required stage")
		}
		key := StorySensorKey{siegeWarmindHall, 1, 2}
		state := trial.activity.game.Snapshot().State
		siegeAVSend(t, trial, "combat.report", map[string]any{"kind": "death", "solo": true,
			"checkpointWipe": true, "checkpointTarget": map[string]any{
				"scene": "vault", "index": 136, "phase": state["phase"], "epoch": state["sceneEpoch"],
			}})
		if trial.activity.game.Snapshot().State["interrupted"] != true {
			t.Fatal("owned checkpoint interruption was not accepted")
		}
		siegeAVCommittedCheckpoint(t, trial, key)
		published := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], trial.sessions[1].selectedCore, key).(SquadSensorState)
		if published.Generation == nil || published.DesiredMemberCounts == nil || !slices.Equal(*published.DesiredMemberCounts, []int16{1}) {
			t.Fatal("committed retry retained an exhausted mandatory cohort", published)
		}
		for _, id := range []string{"hall", "control"} {
			siegeAVClearStage(t, trial, id)
		}
		if err := siegeAVTrigger(t, trial, 13, 24000); err != nil {
			t.Fatal(err)
		}
		siegeAVActor(t, trial, 17, 15, false)
		siegeAVActor(t, trial, 17, 10, false)
		for _, id := range []string{"intro", "wave-1", "wave-2", "wave-3"} {
			siegeAVClearStage(t, trial, id)
		}
		siegeAVActor(t, trial, 21, 15, false)
		siegeAVTerminal(t, trial)
		siegeAVActor(t, trial, 21, 0, true)
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("new owned checkpoint cohort could not complete through actual adapters")
		}
	})
}
