package bap

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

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
	// Production sessions have a live request lifetime. Enable the common
	// actual-S05 write receipts (the base presentation helper suppresses idle
	// timers by leaving this field nil in its synthetic recipient fixture).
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

func TestExclusionZoneAVOriginalPilotInputsStagePassengerOwnership(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newExclusionZoneAVTrial(t)
		a.toControl()
		// These actual original C06s include the native generation seed and route
		// progress. No event is synthesized from an expected output timestamp.
		a.inputFrames(38399, 38418)
		for _, name := range []string{"sq_base_legionary_a", "sq_base_legionary_b", "sq_base_legionary_c"} {
			s := a.population(exclusionZoneBunker, name, []int16{1})
			if s.Generation == nil || *s.Generation != 0 || s.Unknown75 != 3 {
				t.Fatal("passenger became ordinary ground allocation", name, s)
			}
		}
		a.population(exclusionZoneBunker, "sq_base_phalanx", []int16{0})
		a.inputFrames(38426, 38426)
		a.population(exclusionZoneBunker, "sq_base_phalanx", []int16{2})
		a.population(exclusionZoneBunker, "sq_backup_legionary_a", []int16{0})
		a.inputFrames(38445, 38445)
		a.population(exclusionZoneBunker, "sq_backup_legionary_a", []int16{3})
		p := a.pilot("base")
		if p.Passengers == nil || p.Passengers.Generation != 3 {
			t.Fatal("native passenger cohort revision", p)
		}
		before := p
		a.trial.Refresh(t, 1)
		a.send("strike.observation.restarted", nil)
		a.scene("bunker", 144)
		if !reflect.DeepEqual(before, a.pilot("base")) {
			t.Fatal("observer refresh replayed pilot commands/passengers")
		}
	})
}

func TestExclusionZoneAVOriginalPlayingAndLateStartupClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := exclusionZoneAVSource(t)
		var intro, landing retailPresentationAnchor
		for _, anchor := range source.Anchors {
			if anchor.FrameOrder == 38194 && anchor.Resource.Registry == "11b7a83e" && anchor.Resource.Index == 0 {
				intro = anchor
			}
			if anchor.FrameOrder == 38208 && anchor.Resource.Registry == "11b7a83e" && anchor.Resource.Index == 5 {
				landing = anchor
			}
		}
		if intro.ID == "" || landing.ID == "" || landing.Authority.StartTick-intro.Authority.StartTick != 25 {
			t.Fatal("original startup publication interval missing")
		}
		trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "exclusion-zone", Selection: marsExclusionZoneActivity, Scenes: map[int]int32{1: 144}, Startup: true})
		// Original connection20 retains Ready/Started from the cinematic's
		// same-map player. Here explicit playable getter contracts exercise the
		// actual readiness path; the separate original S05 interval is oracle.
		// The omitted movie/Current/load handshake is tested separately by
		// TestExclusionZoneStartsThroughActualMovieCurrentReadyAndStarted.
		trial.sessions[1].selectedCore.Startup.Complete = true
		player := trial.sessions[1].selectedCore.primaryPlayerSensorKey()
		input := func(sequence uint32, started bool) {
			request := startupPlayerSensorRequest(t, SelectedAccountRequest{}, player, 18, sequence, true, started)
			raw := append([]byte{0, 0, 0, 0}, request.Body...)
			trial.Input(t, 1, retailPresentationInput{ID: fmt.Sprintf("declared-playable/%d", sequence), Kind: SAKind06, InnerHex: hex.EncodeToString(raw), InnerSHA256: fmt.Sprintf("%x", sha256.Sum256(raw))})
		}
		mark := trial.Mark()
		input(1, false)
		keys := []StorySensorKey{{exclusionZoneNarrative, 5, 0}, {exclusionZoneNarrative, 5, 1}, {exclusionZoneNarrative, 5, 5}, {exclusionZoneNarrative, 5, 7}}
		trial.AssertNone(t, mark, keys...)
		input(2, true)
		deadline := startupPresentationDeadline(t, trial)
		var first retailPresentationObservation
		for _, row := range trial.Observations()[mark:] {
			if row.Key == keys[0] && row.State.Marker == 0 {
				first = row
			}
		}
		if first.State.Marker != 0 || first.Header == 0 {
			t.Fatal("actual Playing did not coarm the intro")
		}
		lateMark := trial.Mark()
		time.Sleep(time.Until(deadline) - time.Nanosecond)
		trial.AssertNone(t, lateMark, keys[2])
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		trial.Assert(t, lateMark, []StorySensorKey{keys[2]}, landing)
		for _, row := range trial.Observations()[lateMark:] {
			if row.Key == keys[2] && row.State.StartTick-first.State.StartTick != 25 {
				t.Fatal("startup clock changed original interval", row, first)
			}
		}
		repeat := trial.Mark()
		input(3, true)
		trial.Refresh(t, 1)
		for _, row := range trial.Observations()[repeat:] {
			if !row.Refresh && slices.Contains(keys, row.Key) && row.State.Marker == 0 {
				t.Fatal("duplicate Started replayed finite startup", row)
			}
		}
	})
}

func TestExclusionZoneAVOriginalPostRetryConnectionReachesBothAssaultClears(t *testing.T) {
	for _, control := range []string{"original", "withheld_door", "withheld_passenger_ack", "duplicate"} {
		t.Run(control, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := newExclusionZoneAVTrialAt(t, 1)
				a.toControl()
				// A bounded replay begins at the independently observed fresh retry's
				// pilot seed. Its prior vent/control are explicit premises; no squad clear,
				// route acknowledgment, desired vector or expected cue is seeded.
				accepted := 0
				for _, input := range a.source.OriginalInputs {
					if input.FrameOrder < 38647 || input.FrameOrder > 40189 || (input.Kind != SAKind06 && input.Kind != SAIncident) {
						continue
					}
					if control == "withheld_door" && input.FrameOrder == 39219 {
						continue
					}
					if control == "withheld_passenger_ack" && input.FrameOrder == 38703 {
						continue
					}
					a.adapterInput(input)
					accepted++
					if control == "duplicate" {
						a.adapterInput(input)
					}
				}
				state := a.trial.activity.game.Snapshot().State
				t.Logf("EXCLUSION_ORIGINAL_REPLAY control=%s input_count=%d phase=%v wave=%v cleared=%v", control, accepted, state["phase"], state["assaultWave"], state["clearedGroups"])
				if control == "original" || control == "duplicate" {
					if state["assaultComplete"] != true || state["phase"] != "reach-checkpoint" {
						t.Fatal("original admitted generation0 quotas did not release route", state)
					}
					for _, index := range []int{14, 15, 16, 17} {
						a.sequence(index, 0, nil)
					}
					a.sequence(1, 255, []uint32{7}) // Fresh driver music differs from the original post-retry mask4; timing/mask residual is retained.
				} else if state["assaultComplete"] == true || state["assaultWave"] != float64(1) {
					t.Fatal("removed original prerequisite still completed assault", state)
				}
			})
		})
	}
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
func (a *exclusionZoneAVTrial) toCheckpoint() {
	a.toControl()
	a.ship("base")
	a.clear("sq_base_legionary_a", "sq_base_legionary_b", "sq_base_legionary_c", "sq_base_phalanx")
	a.send("strike.trigger", map[string]any{"name": "assault-door"})
	a.ship("sand")
	a.clear("sq_anchor_centurion", "sq_sand_legionary_a", "sq_sand_legionary_b", "sq_sand_legionary_c", "sq_backup_legionary_a", "sq_backup_legionary_b")
	a.send("strike.trigger", map[string]any{"name": "checkpoint-music"})
	a.scene("checkpoint", 24)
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

func TestExclusionZoneAVWholeRouteStagedRoadBossAndNativePresentation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newExclusionZoneAVTrial(t)
		a.toCheckpoint()
		a.sequence(2, 0, []uint32{1})
		a.population(exclusionZoneCheckpoint, "sq_road_front_phalanx", []int16{0, 0})
		a.send("strike.trigger", map[string]any{"name": "checkpoint-road"})
		for name, counts := range map[string][]int16{"sq_road_front_phalanx": {1, 1}, "sq_road_overlook_phalanx": {2}, "sq_road_overlook_legionary": {1, 1}, "sq_bunker_legionary_a": {2}, "sq_bunker_legionary_b": {2}} {
			a.population(exclusionZoneCheckpoint, name, counts)
		}
		for _, index := range []int{3, 4, 5} {
			actor := a.trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{exclusionZoneCheckpoint, 2, index}].(ActorSensorState)
			if !actor.Enabled || actor.Generation == nil || *actor.Generation != 1 || actor.Commands == nil || actor.Commands.Revision != 1 {
				t.Fatal("source fixed roadside actor was not enabled exactly once", index, actor)
			}
		}
		a.population(exclusionZoneCheckpoint, "sq_road_front_legionary", []int16{0, 0, 0})
		a.population(exclusionZoneCheckpoint, "sq_bunker_legionary_c", []int16{0})
		a.send("strike.trigger", map[string]any{"name": "checkpoint-enter"})
		a.sequence(2, 0, []uint32{3})
		a.sequence(18, 0, nil)
		a.send("strike.trigger", map[string]any{"name": "checkpoint-bunker"})
		a.population(exclusionZoneCheckpoint, "sq_bunker_legionary_c", []int16{2})
		a.population(exclusionZoneCheckpoint, "sq_bunker_legionary_d", []int16{2})
		a.kill("road-legionary-a")
		a.send("strike.observation.restarted", nil)
		a.scene("checkpoint", 24)
		road := a.trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{exclusionZoneCheckpoint, 2, 3}].(ActorSensorState)
		surviving := a.trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{exclusionZoneCheckpoint, 2, 4}].(ActorSensorState)
		if road.Enabled || *surviving.Generation != 1 || surviving.Commands.Revision != 1 {
			t.Fatal("observation restore replayed roadside actors/commands")
		}
		a.send("strike.interaction", map[string]any{"name": "console"})
		a.sequence(2, 0, []uint32{7})
		if actor := a.trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{exclusionZoneCheckpoint, 2, 15}].(ActorSensorState); actor.Enabled {
			t.Fatal("console bypassed the source boss transport")
		}
		a.ship("boss")
		for _, name := range []string{"sq_boss_phalanx_a", "sq_boss_phalanx_b", "sq_boss_phalanx_c"} {
			a.population(exclusionZoneCheckpoint, name, []int16{1})
		}
		for _, name := range []string{"sq_boss_psion_a", "sq_boss_psion_b", "sq_boss_psion_c"} {
			a.population(exclusionZoneCheckpoint, name, []int16{3})
		}
		a.population(exclusionZoneCheckpoint, "sq_boss_legionary_a", []int16{0})
		a.kill("bracus")
		a.population(exclusionZoneCheckpoint, "sq_boss_legionary_a", []int16{2})
		a.population(exclusionZoneCheckpoint, "sq_boss_legionary_b", []int16{2})
		if a.trial.activity.game.Snapshot().State["keyEarned"] == true {
			t.Fatal("boss alone replaced the private key producer")
		}
		a.send("strike.pickup", map[string]any{"name": "key", "trusted": true, "target": uint32(0x0cd4d5f7), "mapBubble": 3, "serial": 31})
		a.sequence(2, 255, []uint32{7})
		for _, i := range []int{20, 21, 22} {
			a.sequence(i, 0, nil)
		}
		a.scene("valley", 208)
		a.sequence(3, 0, []uint32{1})
		mark := a.trial.Mark()
		a.send("strike.interaction", map[string]any{"name": "monitor"})
		a.send("strike.interaction", map[string]any{"name": "monitor"})
		a.sequence(3, 255, []uint32{1})
		a.sequence(23, 0, nil)
		count := 0
		for _, row := range a.trial.Observations()[mark:] {
			if !row.Refresh && row.Key == (StorySensorKey{exclusionZoneNarrative, 5, 23}) && row.State.Marker == 0 {
				count++
			}
		}
		if count != 1 || a.trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("final scan replayed or did not complete", count)
		}
		a.send("mission.countdown.elapsed", nil)
		if a.trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("postgame contract lost")
		}
	})
}

func TestExclusionZoneAVPendingCancellationAndCommittedRetryUseDifferentLifetimes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newExclusionZoneAVTrial(t)
		a.toControl()
		a.inputFrames(38399, 38462)
		a.clear("sq_base_legionary_a")
		before := a.sequence(1, 0, []uint32{7})
		pilot := a.pilot("base")
		state := a.trial.activity.game.Snapshot().State
		target := map[string]any{"scene": "bunker", "index": 144, "phase": "assault", "epoch": state["sceneEpoch"]}
		a.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": target})
		assertRetailPresentationRetainedAge(t, before, a.sequence(1, 0, []uint32{7}))
		if !reflect.DeepEqual(pilot, a.pilot("base")) {
			t.Fatal("pending proposal changed the live carrier")
		}
		a.send("player.respawned", map[string]any{"checkpointCancelled": true})
		assertRetailPresentationRetainedAge(t, before, a.sequence(1, 0, []uint32{7}))
		time.Sleep(time.Second)
		a.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": target})
		mark := a.trial.Mark()
		epoch := a.trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		a.send("strike.checkpoint.retry", map[string]any{"scene": "bunker", "epoch": epoch + 1})
		after := a.sequence(1, 0, []uint32{4})
		if after.State.StartTick <= before.State.StartTick {
			t.Fatal("committed retry retained the old music age")
		}
		stopped := false
		for _, row := range a.trial.Observations()[mark:] {
			if !row.Refresh && row.Key == (StorySensorKey{exclusionZoneNarrative, 5, 1}) {
				if row.State.Marker == 255 {
					stopped = true
				}
				if row.State.Marker == 0 && !stopped {
					t.Fatal("retry restarted before old music release")
				}
			}
		}
		current := a.trial.activity.game.Snapshot().State
		if len(current["clearedGroups"].(map[string]any)) != 0 || current["assaultWave"] != float64(1) || *a.pilot("base").Generation <= *pilot.Generation {
			t.Fatal("retry retained partial-attempt deaths/carrier lifetime", current)
		}
		core := a.trial.sessions[1].selectedCore
		for _, name := range []string{"sq_base_legionary_a", "sq_base_phalanx", "sq_backup_legionary_a"} {
			allocation := a.population(exclusionZoneBunker, name, []int16{0})
			if allocation.passengerAllocation != nil {
				t.Fatal("new fight inherited old earned attachment", name)
			}
		}
		// The old packet is authentic but belongs to the previous pilot lifetime.
		original := passengerACKInput(t, a, 38426)
		_, request := a.trial.request(t, 1, original)
		if _, err := a.trial.sessions[1].destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		if len(core.passengerSquadProofs) != 0 {
			t.Fatal("old pilot ACK armed restarted encounter")
		}
	})
}
