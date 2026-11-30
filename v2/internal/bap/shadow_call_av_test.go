package bap

import (
	"fmt"

	"reflect"
	"testing"

	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var shadowAVMusic = StorySensorKey{shadowCallMission, 11, 0}
var shadowAVFloor = StorySensorKey{shadowCallSpire, 29, 25}
var shadowAVWizards = StorySensorKey{shadowCallSpire, 1, 15}

type shadowAVTrial struct {
	t        *testing.T
	serving  *retailPresentationTrial
	serial   int
	commands []game.Command
}

func newShadowAVTrial(t *testing.T) *shadowAVTrial {
	t.Helper()
	serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "shadow-call", Selection: shadowCallSelection, Scenes: map[int]int32{1: 8}, OwnerCharacterKey: 0x2000000011f35ec8})
	trial := &shadowAVTrial{t: t, serving: serving}
	if serving.activity.selection != shadowCallSelection || serving.activity.game.Snapshot().ActivityHash != shadowCallSelection.ActivityHash {
		t.Fatal("registered selection/runtime hash mismatch")
	}
	trial.send("activity.ready", nil)
	trial.scene("spire", 8)
	return trial
}

func (trial *shadowAVTrial) drain() {
	trial.t.Helper()
	a := trial.serving.activity
	state := a.game.Snapshot().State
	if err := a.game.Drain(trial.serving.ctx, func(command game.Command) error {
		trial.commands = append(trial.commands, command)
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil
		}
		return a.policy.Adapter.Project(trial.serving.ctx, a, command, state)
	}); err != nil {
		trial.t.Fatal("registered Shadow projection", err)
	}
}
func (trial *shadowAVTrial) send(kind string, fields map[string]any) {
	trial.t.Helper()
	trial.serial++
	state := trial.serving.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "atUnixMilli": time.Now().UnixMilli()}
	for key, value := range fields {
		data[key] = value
	}
	if err := trial.serving.activity.game.Dispatch(trial.serving.ctx, game.Event{ID: fmt.Sprintf("shadow-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	trial.drain()
}
func (trial *shadowAVTrial) scene(id string, index int32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	session.selectedCore.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		trial.t.Fatal(err)
	}
	clock := session.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(trial.t, session)
	session.restorationWire().restoreSensorClock(clock)
	trial.send("strike.scene.ready", map[string]any{"id": id})
}
func (trial *shadowAVTrial) music(mask uint32) retailPresentationMusicObservation {
	trial.t.Helper()
	mark := len(trial.serving.MusicObservations())
	trial.serving.Refresh(trial.t, 1)
	for _, row := range trial.serving.MusicObservations()[mark:] {
		if row.Key == shadowAVMusic && reflect.DeepEqual(row.State.Arguments, []uint32{mask}) {
			return row
		}
	}
	trial.t.Fatal("selected writer omitted complete Shadow F11 vector", mask, trial.serving.activity.game.Snapshot().State)
	return retailPresentationMusicObservation{}
}
func (trial *shadowAVTrial) input(request SelectedAccountRequest) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			trial.t.Fatal(err)
		}
	}
	a := trial.serving.activity
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.input(trial.serving.ctx, session, request); err != nil {
		trial.t.Fatal("actual registered input", err)
	}

	a.cancelMissionDeadline()
}
func (trial *shadowAVTrial) floor(serial uint32) {
	trial.t.Helper()
	trial.input(gateLordOptionalTriggerRequest(trial.t, trial.serving.sessions[1], shadowAVFloor, serial))
}
func (trial *shadowAVTrial) chest() {
	trial.t.Helper()
	trial.send("strike.collectible", map[string]any{"name": "chest"})
}
func (trial *shadowAVTrial) generation() uint32 {
	trial.t.Helper()
	authority, ok := trial.serving.sessions[1].selectedCore.MissionAuthority[shadowAVWizards].(SquadSensorState)
	if !ok || authority.Generation == nil || authority.DesiredMemberCounts == nil || !reflect.DeepEqual(*authority.DesiredMemberCounts, []int16{3}) {
		trial.t.Fatal("driver lacks published three-Wizard allocation", authority)
	}
	return *authority.Generation
}
