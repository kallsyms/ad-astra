package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The semantic route uses declared source-owned events, not historical195
// packets or video-clock registration. All output passes through the registered
// mission projector and successful selected writer.
type buriedCityAVTrial struct {
	t      *testing.T
	trial  *retailPresentationTrial
	serial int
}

func newBuriedCityAVTrial(t *testing.T) *buriedCityAVTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "buried-city", Selection: marsBuriedCityActivity,
		Scenes: map[int]int32{1: 144, 2: 48}, OwnerCharacterKey: 0x200000000ef35ec8})
	result := &buriedCityAVTrial{t: t, trial: trial}
	result.send("activity.ready", nil)
	result.admit()
	result.send("strike.scene.ready", map[string]any{"id": "barrens"})
	return result
}
func (a *buriedCityAVTrial) admit() {
	a.t.Helper()
	s := a.trial.sessions[1]
	clock := s.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(a.t, s)
	s.restorationWire().restoreSensorClock(clock)
}
func (a *buriedCityAVTrial) send(kind string, values map[string]any) {
	a.t.Helper()
	a.serial++
	time.Sleep(time.Millisecond * 200)
	data := map[string]any{}
	for k, v := range values {
		data[k] = v
	}
	activity := a.trial.activity
	state := activity.game.Snapshot().State
	for k, f := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, ok := data[k]; !ok {
			data[k] = state[f]
		}
	}
	if _, ok := data["sequence"]; !ok {
		data["sequence"] = a.serial
	}
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if err := activity.game.Dispatch(a.trial.ctx, game.Event{ID: fmt.Sprintf("buried-av/%d", a.serial), Type: kind, Data: data}); err != nil {
		a.t.Fatal(err)
	}
	state = activity.game.Snapshot().State
	if err := activity.game.Drain(a.trial.ctx, func(command game.Command) error {
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil
		}
		return activity.policy.Adapter.Project(a.trial.ctx, activity, command, state)
	}); err != nil {
		a.t.Fatal("registered projector", err)
	}
}
func (a *buriedCityAVTrial) scene(name string, index int32) {
	a.t.Helper()
	s := a.trial.sessions[1]
	s.mu.Lock()
	s.restorationWire().current = &bubbleReference{Index: index, Ordinal: index / 8, Kind: 1}
	s.selectedCore.PhaseScenes.observeCurrent(*s.restorationWire().current)
	_, err := s.selectedCore.buildDestinationSensorSnapshot(index, true, true)
	s.mu.Unlock()
	if err != nil {
		a.t.Fatal(err)
	}
	a.admit()
	a.send("strike.scene.ready", map[string]any{"id": name})
}
func (a *buriedCityAVTrial) sequence(index int, marker uint8, args []uint32) retailPresentationObservation {
	a.t.Helper()
	mark := a.trial.Mark()
	a.trial.Refresh(a.t, 1)
	a.admit()
	for _, row := range a.trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{buriedCityShared, 5, index}) && row.State.Marker == marker && slices.Equal(row.State.Arguments, args) {
			return row
		}
	}
	a.t.Fatalf("actual selected writer lacks F5:%d marker%d args%v", index, marker, args)
	return retailPresentationObservation{}
}
func (a *buriedCityAVTrial) population(registry uint32, name string, counts []int16) SquadSensorState {
	a.t.Helper()
	key, err := (storySensorCommand{Registry: registry, Name: name, Family: 1}).sensorKey("buried-city")
	if err != nil {
		a.t.Fatal(err)
	}
	mark := a.trial.PopulationMark()
	a.trial.Refresh(a.t, 1)
	a.admit()
	for _, row := range a.trial.PopulationObservations()[mark:] {
		if row.Key == key {
			actual := feedbackSquadCounts(a.t, row.Record)
			if !slices.Equal(actual, counts) {
				a.t.Fatal("actual written cohort demand", name, actual, counts)
			}
			return a.trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		}
	}
	a.t.Fatal("no successfully written population", name)
	return SquadSensorState{}
}
func (a *buriedCityAVTrial) clear(stage string) {
	a.t.Helper()
	for _, g := range buriedCityCohorts[stage].Groups {
		if len(g.Counts) > 0 && g.Counts[0] > 0 {
			a.send("strike.squad", map[string]any{"name": g.Name, "generation": 4, "authorityGeneration": 4, "quota": g.Counts, "consumedByTemplate": g.Counts})
		}
	}
}
func (a *buriedCityAVTrial) office() {
	a.scene("hollows", 48)
	a.send("strike.trigger", map[string]any{"name": "city"})
	a.send("strike.trigger", map[string]any{"name": "downtown-overlook"})
	a.send("strike.trigger", map[string]any{"name": "signal"})
	a.send("strike.interaction", map[string]any{"name": "feed"})
	a.scene("atrium", 0)
	a.send("strike.trigger", map[string]any{"name": "atrium-entry"})
}
func (a *buriedCityAVTrial) penthouse() {
	a.office()
	a.clear("office")
	a.send("strike.trigger", map[string]any{"name": "atrium-exit"})
	a.scene("penthouse", 136)
	a.send("strike.trigger", map[string]any{"name": "overwatch"})
}
func (a *buriedCityAVTrial) nativeTrigger(key StorySensorKey) {
	a.t.Helper()
	a.serial++
	s := a.trial.sessions[1]
	request := NewSelectedAccountRequest(s.serviceToken, SAIncident, triggerIncidentBody(a.t, s.selectedCore.Join.Identity.CharacterKey, key), 0)
	a.trial.activity.mu.Lock()
	defer a.trial.activity.mu.Unlock()
	if err := a.trial.activity.input(a.trial.ctx, s, request); err != nil {
		a.t.Fatal("actual primary F29 input", err)
	}
}
func (a *buriedCityAVTrial) killMajor() {
	a.send("strike.actor", map[string]any{"name": "major", "generation": 4, "authorityGeneration": 4, "bodyVitality": 15, "retired": false})
	live := a.serial
	a.send("strike.actor.killed", map[string]any{"name": "major", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true, "terminalSerial": 1000 + live, "currentLifetimeSequence": live})
	a.send("strike.actor", map[string]any{"name": "major", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": true})
}
func TestBuriedCityAVWholeRouteWrittenPresentationAndStagedPopulation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newBuriedCityAVTrial(t)
		a.sequence(0, 0, nil)
		a.sequence(3, 0, nil)
		a.office()
		for _, index := range []int{4, 5, 6, 7, 8} {
			a.sequence(index, 0, nil)
		}
		a.population(buriedCityAtrium, "sq_office_cabal_support1", []int16{2})
		a.clear("office")
		a.send("strike.trigger", map[string]any{"name": "atrium-exit"})
		a.sequence(10, 0, nil)
		a.sequence(11, 0, nil)
		a.scene("penthouse", 136)
		a.sequence(11, 255, nil)
		// A future-scene occurrence has not earned the ordinary entrance.
		a.send("strike.trigger", map[string]any{"name": "recon"})
		if a.trial.activity.game.Snapshot().State["reconReached"] == true {
			t.Fatal("unearned recon")
		}
		a.nativeTrigger(StorySensorKey{buriedCityMission, 29, 39})
		if a.trial.activity.game.Snapshot().State["penthouseReached"] != true {
			t.Fatal("actual native entry did not admit Overwatch")
		}
		a.population(buriedCityPenthouse, "sq_room1_support1", []int16{2})
		a.sequence(1, 0, []uint32{1})
		a.send("strike.trigger", map[string]any{"name": "recon"})
		a.sequence(1, 0, []uint32{2})
		a.clear("room-1")
		a.send("strike.trigger", map[string]any{"name": "room-2"})
		a.clear("room-2")
		a.send("strike.trigger", map[string]any{"name": "room-3"})
		prior := a.sequence(1, 0, []uint32{4})
		a.clear("wave-1")
		a.clear("wave-2")
		a.send("strike.trigger", map[string]any{"name": "major-entry"})
		after := a.sequence(1, 0, []uint32{8})
		assertRetailPresentationRetainedAge(t, prior, after)
		a.clear("wave-3")
		mark := a.trial.Mark()
		a.trial.Refresh(t, 1)
		a.admit()
		for _, row := range a.trial.Observations()[mark:] {
			if row.Key == (StorySensorKey{buriedCityShared, 5, 12}) && row.State.Marker != 255 {
				t.Fatal("supports alone earned machine speech")
			}
		}
		a.killMajor()
		a.sequence(12, 0, nil)
		a.sequence(1, 255, []uint32{8})
		a.send("strike.interaction", map[string]any{"name": "machine"})
		ending := a.sequence(15, 0, nil)
		a.send("strike.interaction", map[string]any{"name": "machine"})
		assertRetailPresentationRetainedAge(t, ending, a.sequence(15, 0, nil))
		a.send("mission.countdown.elapsed", nil)
		if a.trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("route did not reach postgame")
		}
	})
}
func TestBuriedCityAVObserverResumeKeepsPartialAllocationAndClear(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newBuriedCityAVTrial(t)
		a.office()
		prior := a.population(buriedCityAtrium, "sq_office_cabal_support2", []int16{2})
		a.send("strike.squad", map[string]any{"name": "sq_office_cabal_support1", "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}})
		a.send("strike.observation.restarted", nil)
		a.scene("atrium", 0)
		after := a.population(buriedCityAtrium, "sq_office_cabal_support2", []int16{2})
		if prior.Generation == nil || after.Generation == nil || *prior.Generation != *after.Generation || prior.SpawnSeed == nil || after.SpawnSeed == nil || *prior.SpawnSeed != *after.SpawnSeed {
			t.Fatal("observer restoration respawned survivors", prior, after)
		}
		a.population(buriedCityAtrium, "sq_office_cabal_support1", []int16{0})
		old := a.trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, a.trial.main, t.Name()+"/replacement", marsBuriedCityActivity, 1959)
		core := replacement.selectedCore
		defer core.Publication.stop()
		if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 0 {
			t.Fatal("not a supported replacement", core.ResumedScene)
		}
		body, err := core.buildDestinationSensorSnapshot(0, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		key, _ := (storySensorCommand{Registry: buriedCityAtrium, Family: 1, Name: "sq_office_cabal_support2"}).sensorKey("buried-city")
		if got := feedbackSquadCounts(t, records[key]); !slices.Equal(got, []int16{2}) {
			t.Fatal("replacement lost surviving demand", got)
		}
		state := core.MissionAuthority[key].(SquadSensorState)
		if state.Generation == nil || *state.Generation != *after.Generation {
			t.Fatal("replacement recreated retained allocation", state, after)
		}
	})
}
func TestBuriedCityAVPendingCancelAndCommittedRetryMusicLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newBuriedCityAVTrial(t)
		a.penthouse()
		a.send("strike.trigger", map[string]any{"name": "recon"})
		prior := a.sequence(1, 0, []uint32{2})
		a.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "solo": true})
		assertRetailPresentationRetainedAge(t, prior, a.sequence(1, 0, []uint32{2}))
		a.send("player.respawned", map[string]any{"checkpointCancelled": true})
		assertRetailPresentationRetainedAge(t, prior, a.sequence(1, 0, []uint32{2}))
		a.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "solo": true})
		mark := a.trial.Mark()
		epoch := a.trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		a.send("strike.checkpoint.retry", map[string]any{"scene": "penthouse", "epoch": epoch + 1})
		after := a.sequence(1, 0, []uint32{2})
		if after.State.StartTick <= prior.State.StartTick {
			t.Fatal("committed retry retained old playback age", prior, after)
		}
		stopped := false
		for _, row := range a.trial.Observations()[mark:] {
			if row.Refresh || row.Key != (StorySensorKey{buriedCityShared, 5, 1}) {
				continue
			}
			if row.State.Marker == 255 {
				stopped = true
			}
			if row.State.Marker == 0 && !stopped {
				t.Fatal("retry start preceded native release")
			}
		}
		if !stopped {
			t.Fatal("committed retry never released old owner")
		}
		a.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "checkpointTarget": map[string]any{"scene": "penthouse", "index": 136, "phase": "room-1", "epoch": -1}})
		assertRetailPresentationRetainedAge(t, after, a.sequence(1, 0, []uint32{2}))
		a.scene("atrium", 0)
		a.sequence(1, 255, []uint32{2})
		a.scene("penthouse", 136)
		a.sequence(1, 0, []uint32{2})
		a.sequence(0, 255, nil)
	})
}

func TestBuriedCityAVCommittedRetryRenewsUnsatisfiedCohortWithoutRevivingClear(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newBuriedCityAVTrial(t)
		a.office()
		prior := a.population(buriedCityAtrium, "sq_office_cabal_support2", []int16{2})
		a.send("strike.squad", map[string]any{"name": "sq_office_cabal_support1", "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}})
		a.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		epoch := a.trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		a.send("strike.checkpoint.retry", map[string]any{"scene": "atrium", "epoch": epoch + 1})
		after := a.population(buriedCityAtrium, "sq_office_cabal_support2", []int16{2})
		if prior.Generation == nil || after.Generation == nil || *after.Generation <= *prior.Generation {
			t.Fatal("committed retry kept old unsatisfied cohort", prior, after)
		}
		a.population(buriedCityAtrium, "sq_office_cabal_support1", []int16{0})
		// The retained clear is not a second prerequisite. Only current-live
		// unsatisfied members are needed to reach the existing stage boundary.
		for _, g := range buriedCityCohorts["office"].Groups {
			if g.Name != "sq_office_cabal_support1" {
				a.send("strike.squad", map[string]any{"name": g.Name, "generation": 8, "authorityGeneration": 8, "quota": g.Counts, "consumedByTemplate": g.Counts})
			}
		}
		if state := a.trial.activity.game.Snapshot().State; state["officeCleared"] != true || state["phase"] != "atrium" {
			t.Fatal("retry required an already retained clear", state)
		}
	})
}

func TestBuriedCityAVNativeEntranceRejectsForeignSelectionAndDuplicateAllocation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newBuriedCityAVTrial(t)
		a.office()
		a.clear("office")
		a.send("strike.trigger", map[string]any{"name": "atrium-exit"})
		a.scene("penthouse", 136)
		core := a.trial.sessions[1].selectedCore
		core.Selection.ActivityHash = 0x53ad8487
		a.nativeTrigger(StorySensorKey{buriedCityMission, 29, 39})
		if a.trial.activity.game.Snapshot().State["penthouseReached"] == true {
			t.Fatal("foreign heroic selection earned ordinary entrance")
		}
		core.Selection = marsBuriedCityActivity
		a.nativeTrigger(StorySensorKey{buriedCityMission, 29, 39})
		if a.trial.activity.game.Snapshot().State["penthouseReached"] != true {
			t.Fatal("restored ordinary owner did not admit actual entrance")
		}
		prior := a.population(buriedCityPenthouse, "sq_room1_support1", []int16{2})
		a.nativeTrigger(StorySensorKey{buriedCityMission, 29, 39})
		after := a.population(buriedCityPenthouse, "sq_room1_support1", []int16{2})
		if prior.Generation == nil || after.Generation == nil || *prior.Generation != *after.Generation {
			t.Fatal("duplicate native entrance respawned occupants", prior, after)
		}
	})
}

// Independent source exports pin identities even for the explicitly unimplemented
// ending predecessors. This check supplies no playback/timing success credit.
func TestBuriedCityAVSourceQualifiedNarrativeBindings(t *testing.T) {
	raw, err := os.ReadFile("testdata/buried-city-av.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Controllers []struct {
			Index            int
			Name             string
			SequenceResource string `json:"sequence_resource"`
		}
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Controllers) != 18 {
		t.Fatal("incomplete source narrative inventory", len(source.Controllers))
	}
	scene, err := destinationPackageScene("buried-city", 136)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range source.Controllers {
		definition, err := scene.sensorNamed("c588d132", row.Name, 5)
		if err != nil || definition.Index != row.Index || row.SequenceResource == "" || row.SequenceResource == "ffffffff" {
			t.Fatal("source-qualified controller differs from installed schema", row, definition, err)
		}
	}
}

func TestBuriedCityAVEarnedMusicSurvivesObserverReopenAndReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newBuriedCityAVTrial(t)
		a.penthouse()
		a.send("strike.trigger", map[string]any{"name": "recon"})
		prior := a.sequence(1, 0, []uint32{2})
		snapshot := a.trial.activity.game.Snapshot()
		definition := game.BuriedCityDefinition()
		definition.ActivityHash = marsBuriedCityActivity.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, a.trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		a.trial.activity.game = reopened
		a.send("strike.observation.restarted", nil)
		a.scene("penthouse", 136)
		assertRetailPresentationRetainedAge(t, prior, a.sequence(1, 0, []uint32{2}))
		old := a.trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, a.trial.main, t.Name()+"/replacement", marsBuriedCityActivity, 1961)
		core := replacement.selectedCore
		defer core.Publication.stop()
		if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 136 {
			t.Fatal("not a new resumed recipient", core.ResumedScene)
		}
		body, err := core.buildDestinationSensorSnapshot(136, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		state, err := decodeRetailPresentationSequence(records[StorySensorKey{buriedCityShared, 5, 1}])
		if err != nil || state.Marker != 0 || !slices.Equal(state.Arguments, []uint32{2}) {
			t.Fatal("replacement lost earned music", state, err)
		}
		intro, err := decodeRetailPresentationSequence(records[StorySensorKey{buriedCityShared, 5, 0}])
		if err != nil || intro.Marker != 255 {
			t.Fatal("replacement recreated finite arrival", intro, err)
		}
	})
}

// Uses the independently captured native2665 layout with encoded source195
// controller/owner. No historical195 packet or missing wire epoch is invented.
func TestBuriedCityAVOverlookNeedsPublishedPrimaryAndAdmittedWorld(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newBuriedCityAVTrial(t)
		a.scene("hollows", 48)
		activity := a.trial.activity
		primary := a.trial.sessions[1]
		world := a.trial.sessions[2]
		world.restorationWire().active = true
		world.restorationWire().purgeReceived = true
		key := StorySensorKey{buriedCityMission, 29, 33}
		request := NewSelectedAccountRequest(world.serviceToken, SAIncident, triggerIncidentBody(t, world.selectedCore.Join.Identity.CharacterKey, key), 0)
		input := func() error {
			activity.mu.Lock()
			defer activity.mu.Unlock()
			return activity.policy.Adapter.Input(a.trial.ctx, activity, world, request)
		}
		if err := input(); err != nil {
			t.Fatal(err)
		}
		if activity.game.Snapshot().State["downtownOverlookReached"] == true {
			t.Fatal("unearned city armed optional speech")
		}
		// City delivery is genuinely attempted and fails a whole selected
		// write. Planned Enabled authority is not publication evidence.
		state := activity.game.Snapshot().State
		activity.mu.Lock()
		err := activity.game.Dispatch(a.trial.ctx, game.Event{ID: "prepare-city-failure", Type: "strike.trigger", Data: map[string]any{"name": "city", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": 100}})
		a.trial.connections[1].fail.Store(true)
		if err == nil {
			err = activity.drain(a.trial.ctx)
		}
		activity.mu.Unlock()
		if err == nil {
			t.Fatal("failed publication control never failed")
		}
		if controller, ok := primary.selectedCore.MissionAuthority[key].(TriggerInitialState); !ok || !controller.Enabled {
			t.Fatal("control never prepared overlook authority", controller)
		}
		a.admit() // Keep the failed-write negative's player readiness valid.
		if err := input(); err != nil && !primary.selectedCore.MissionPublishing {
			t.Fatal("unexpected input failure", err)
		}
		if activity.game.Snapshot().State["downtownOverlookReached"] == true {
			t.Fatal("unwritten trigger earned speech")
		}
		a.trial.connections[1].fail.Store(false)
		activity.mu.Lock()
		err = activity.drain(a.trial.ctx)
		activity.mu.Unlock()
		if err != nil {
			t.Fatal("retry actual publication", err)
		}
		a.admit()
		if controller, ok := activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, key).(TriggerInitialState); !ok || !controller.Enabled {
			t.Fatal("positive lacks committed trigger", controller)
		}
		// Wrong native Current cannot borrow the primary's source callback.
		world.restorationWire().current = &bubbleReference{Index: 0, Ordinal: 0, Kind: 1}
		if err := input(); err != nil {
			t.Fatal(err)
		}
		if activity.game.Snapshot().State["downtownOverlookReached"] == true {
			t.Fatal("foreign scene earned overlook")
		}
		world.restorationWire().current = &bubbleReference{Index: 48, Ordinal: 6, Kind: 1}
		if err := input(); err != nil {
			t.Fatal("actual world report", err)
		}
		if activity.game.Snapshot().State["downtownOverlookReached"] != true {
			t.Fatal("admitted written source overlook did not produce speech")
		}
		prior := a.sequence(5, 0, nil)
		if err := input(); err != nil {
			t.Fatal(err)
		}
		assertRetailPresentationRetainedAge(t, prior, a.sequence(5, 0, nil))
		a.send("strike.observation.restarted", nil)
		a.scene("hollows", 48)
		if err := input(); err != nil {
			t.Fatal(err)
		}
		assertRetailPresentationRetainedAge(t, prior, a.sequence(5, 0, nil))
	})
}

func TestBuriedCityAVOverlookBindingUsesLiteralSourceController(t *testing.T) {
	source := buriedCityFixture(t)
	for offset, want := range map[int]uint32{376: buriedCityMission, 380: 0x1d000021, 448: buriedCityMission, 452: 0x3a000048} {
		if got := buriedCitySourceWord(t, source, "80d004da", offset); got != want {
			t.Fatal("independent overlook source reference", offset, got, want)
		}
	}
	scenes, err := buriedCitySpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding := scenes[48].bindings[StorySensorKey{buriedCityMission, 29, 33}]
	if binding.ID != "downtown-overlook" || binding.ReportRole != 2 || binding.sourceRole() != 1 {
		t.Fatal("overlook lost primary ownership/public reporter", binding)
	}
}
