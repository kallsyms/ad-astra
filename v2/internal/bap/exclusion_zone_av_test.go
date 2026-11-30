package bap

import (
	"compress/gzip"

	"encoding/json"
	"fmt"
	"os"

	"slices"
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
func (a *exclusionZoneAVTrial) scene(name string, index int32) {
	a.t.Helper()
	s := a.trial.sessions[1]
	s.mu.Lock()
	s.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	s.selectedCore.PhaseScenes.observeCurrent(*s.restorationWire().current)
	_, err := s.selectedCore.buildDestinationSensorSnapshot(index, true, true)
	s.mu.Unlock()
	if err != nil {
		a.t.Fatal(err)
	}
	clock := s.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(a.t, s)
	s.restorationWire().restoreSensorClock(clock)
	a.send("strike.scene.ready", map[string]any{"id": name})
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
func (a *exclusionZoneAVTrial) sequence(index int, marker uint8, args []uint32) retailPresentationObservation {
	a.t.Helper()
	mark := a.trial.Mark()
	a.trial.Refresh(a.t, 1)
	for _, row := range a.trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{exclusionZoneNarrative, 5, index}) && row.State.Marker == marker && slices.Equal(row.State.Arguments, args) {
			return row
		}
	}
	a.t.Fatalf("forced selected write lacks narrative F5:%d marker%d args%v", index, marker, args)
	return retailPresentationObservation{}
}
func (a *exclusionZoneAVTrial) population(registry uint32, name string, expected []int16) SquadSensorState {
	a.t.Helper()
	core := a.trial.sessions[1].selectedCore
	key, err := (storySensorCommand{Registry: registry, Name: name, Family: 1}).sensorKey("exclusion-zone")
	if err != nil {
		a.t.Fatal(err)
	}
	index := int32(144)
	if registry == exclusionZoneCheckpoint {
		index = 24
	}
	body, err := core.buildDestinationSensorSnapshot(index, true, true)
	if err != nil {
		a.t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		a.t.Fatal(err)
	}
	record := records[key]
	reader := newBubbleReader(record.Data)
	reader.bit()
	present := reader.bit()
	if !present && !slices.ContainsFunc(expected, func(v int16) bool { return v != 0 }) {
		if state, owned := core.MissionAuthority[key].(SquadSensorState); owned && state.DesiredMemberCounts != nil && slices.ContainsFunc(*state.DesiredMemberCounts, func(v int16) bool { return v > 0 }) {
			a.t.Fatal("unissued cohort retained positive demand", name)
		}
		return SquadSensorState{}
	}
	actual := feedbackSquadCounts(a.t, record)
	if !slices.Equal(actual, expected) {
		a.t.Fatal("actual serialized demand differs from original", name, actual, expected)
	}
	return core.MissionAuthority[key].(SquadSensorState)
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

func exclusionZoneAVQuotas(t *testing.T) map[string][]int {
	t.Helper()
	f, err := os.Open("testdata/exclusion-zone-av-population.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var rows []struct {
		Name  string
		State struct{ Counts []int }
	}
	if err = json.NewDecoder(z).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	out := map[string][]int{}
	for _, row := range rows {
		if slices.ContainsFunc(row.State.Counts, func(n int) bool { return n > 0 }) {
			if _, seen := out[row.Name]; !seen {
				out[row.Name] = row.State.Counts
			}
		}
	}
	return out
}
func (a *exclusionZoneAVTrial) ship(name string) {
	a.t.Helper()
	path := 1
	if name == "boss" {
		path = 3
	}
	generation := *a.pilot(name).Generation
	for _, ack := range []int{0, 1, 2, 3, 4} {
		a.send("exclusion.transport", map[string]any{"name": name, "path": path, "passengers": ack, "generation": generation, "authorityGeneration": generation})
	}
}
func (a *exclusionZoneAVTrial) clear(names ...string) {
	a.t.Helper()
	quotas := exclusionZoneAVQuotas(a.t)
	for _, name := range names {
		quota := quotas[name]
		if quota == nil {
			a.t.Fatal("missing independently captured demand", name)
		}
		registry := exclusionZoneBunker
		if a.trial.activity.game.Snapshot().State["scene"] == "checkpoint" {
			registry = exclusionZoneCheckpoint
		}
		counts := make([]int16, len(quota))
		for i, n := range quota {
			counts[i] = int16(n)
		}
		state := a.population(registry, name, counts)
		a.send("strike.squad", map[string]any{"name": name, "generation": *state.Generation, "authorityGeneration": *state.Generation, "quota": quota, "consumedByTemplate": quota})
	}
}

func (a *exclusionZoneAVTrial) kill(name string) {
	a.t.Helper()
	key := StorySensorKey{exclusionZoneCheckpoint, 2, 15}
	if name != "bracus" {
		scene, err := destinationPackageScene("exclusion-zone", 24)
		if err != nil {
			a.t.Fatal(err)
		}
		suffix := name[len("road-legionary-"):]
		definition, err := scene.sensorNamed("20e6676d", "sq_road_front_legionary__legionary_"+suffix, 2)
		if err != nil {
			a.t.Fatal(err)
		}
		key.Index = definition.Index
	}
	generation := *a.trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState).Generation
	a.send("strike.actor", map[string]any{"name": name, "generation": generation, "authorityGeneration": generation, "bodyVitality": 14, "retired": false})
	a.send("strike.actor.killed", map[string]any{"name": name, "killed": true, "authorityGeneration": generation, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	a.send("strike.actor", map[string]any{"name": name, "generation": generation, "authorityGeneration": generation, "bodyVitality": 0, "retired": true})
}
