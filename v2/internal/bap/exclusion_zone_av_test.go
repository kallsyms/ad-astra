package bap

import (
	"compress/gzip"

	"encoding/json"
	"fmt"
	"os"

	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This immutable export retains original connection20 bytes, not a candidate's
// predictions. Frame/timestamp is retail capture time; synthetic driver time is
// separately owned by retailPresentationTrial and never used as a timing oracle.
func exclusionZoneAVSource(t *testing.T) retailPresentationSegment {
	t.Helper()
	f, err := os.Open("testdata/exclusion-zone-av-original.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var source struct{ Segments []retailPresentationSegment }
	if err = json.NewDecoder(z).Decode(&source); err != nil || len(source.Segments) != 1 {
		t.Fatal("original full connection", err)
	}
	return source.Segments[0]
}

type exclusionZoneAVTrial struct {
	t      *testing.T
	trial  *retailPresentationTrial
	serial int
	source retailPresentationSegment
}

func newExclusionZoneAVTrial(t *testing.T) *exclusionZoneAVTrial {
	return newExclusionZoneAVTrialAt(t, 0)
}
func newExclusionZoneAVTrialAt(t *testing.T, nativeEpoch byte) *exclusionZoneAVTrial {
	t.Helper()
	source := exclusionZoneAVSource(t)
	options := retailPresentationOptions{Kind: "exclusion-zone", Selection: marsExclusionZoneActivity,
		Scenes: map[int]int32{1: 144, 2: 208}, OwnerCharacterKey: 0x200000000ef35ec8, OriginUS: source.OriginalInputs[0].TimestampUS}
	if nativeEpoch != 0 {
		options.SensorEpochs = map[int]byte{1: nativeEpoch}
		options.CutoffEvidence = []string{"original connection20 post-retry C06 epoch1 beginning38647; prior vent/control explicit"}
	}
	trial := newRetailPresentationTrial(t, options)

	for _, session := range trial.sessions {
		session.lifetime = trial.ctx
	}
	result := &exclusionZoneAVTrial{t: t, trial: trial, source: source}
	result.send("activity.ready", nil)
	result.send("strike.scene.ready", map[string]any{"id": "bunker"})
	clock := trial.sessions[1].restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(t, trial.sessions[1])
	trial.sessions[1].restorationWire().restoreSensorClock(clock)
	return result
}
func (a *exclusionZoneAVTrial) send(kind string, values map[string]any) {
	a.t.Helper()
	a.serial++
	data := map[string]any{}
	for k, v := range values {
		data[k] = v
	}
	state := a.trial.activity.game.Snapshot().State
	for k, f := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, ok := data[k]; !ok {
			data[k] = state[f]
		}
	}
	if _, ok := data["sequence"]; !ok {
		data["sequence"] = a.serial
	}
	activity := a.trial.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if err := activity.game.Dispatch(a.trial.ctx, game.Event{ID: fmt.Sprintf("exclusion-av/%d", a.serial), Type: kind, Data: data}); err != nil {
		a.t.Fatal(err)
	}
	snapshot := activity.game.Snapshot().State
	if err := activity.game.Drain(a.trial.ctx, func(command game.Command) error {
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil
		}
		return activity.policy.Adapter.Project(a.trial.ctx, activity, command, snapshot)
	}); err != nil {
		a.t.Fatal("registered Exclusion projector", err)
	}
}

// Adapter replay deliberately omits random quest/loot accounting. Those
// independent serving paths are not an oracle for the captured spawn policy.
func (a *exclusionZoneAVTrial) adapterInput(input retailPresentationInput) {
	a.t.Helper()
	a.trial.AdvanceTo(a.t, input.TimestampUS)
	session, request := a.trial.request(a.t, 1, input)
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			a.t.Fatal(err)
		}
	}
	activity := a.trial.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if err := activity.policy.Adapter.Input(a.trial.ctx, activity, session, request); err != nil {
		a.t.Fatal("registered adapter", input.ID, err)
	}
}
func (a *exclusionZoneAVTrial) inputFrames(first, last int) {
	a.t.Helper()
	for _, input := range a.source.OriginalInputs {
		if input.FrameOrder >= first && input.FrameOrder <= last && (input.Kind == SAKind06 || input.Kind == SAIncident) {
			a.trial.Input(a.t, 1, input)
		}
	}
}
func (a *exclusionZoneAVTrial) pilot(name string) ActorSensorState {
	a.t.Helper()
	transport, _ := exclusionZoneTransportFor(name)
	key := StorySensorKey{transport.Registry, 2, transport.PilotIndex}
	state, ok := a.trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
	if !ok {
		a.t.Fatal("missing pilot authority", name)
	}
	return state
}
func (a *exclusionZoneAVTrial) toControl() {
	a.send("strike.interaction", map[string]any{"name": "vent"})
	a.send("strike.interaction", map[string]any{"name": "control"})
}
