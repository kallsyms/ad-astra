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

// Source-owned semantic events drive the registered VM/projector/selected
// writer. This is not a retail199 input replay or video-clock registration.
type risingTideAVTrial struct {
	t      *testing.T
	trial  *retailPresentationTrial
	serial int
}

func newRisingTideAVTrial(t *testing.T) *risingTideAVTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "rising-tide", Selection: marsRisingTideActivity,
		Scenes: map[int]int32{1: 144, 2: 8}, OwnerCharacterKey: 0x200000000ef35ec8})
	a := &risingTideAVTrial{t: t, trial: trial}
	a.send("activity.ready", nil)
	a.admit()
	a.send("strike.scene.ready", map[string]any{"id": "barrens"})
	return a
}
func (a *risingTideAVTrial) admit() {
	a.t.Helper()
	s := a.trial.sessions[1]
	clock := s.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(a.t, s)
	s.restorationWire().restoreSensorClock(clock)
}
func (a *risingTideAVTrial) send(kind string, values map[string]any) {
	a.t.Helper()
	a.serial++
	time.Sleep(200 * time.Millisecond)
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
	if err := activity.game.Dispatch(a.trial.ctx, game.Event{ID: fmt.Sprintf("rising-av/%d", a.serial), Type: kind, Data: data}); err != nil {
		a.t.Fatal(err)
	}
	state = activity.game.Snapshot().State
	if err := activity.game.Drain(a.trial.ctx, func(c game.Command) error {
		if c.Type == "activity.complete" || c.Type == "activity.results" || c.Type == "activity.stats" {
			return nil
		}
		return activity.policy.Adapter.Project(a.trial.ctx, activity, c, state)
	}); err != nil {
		a.t.Fatal("registered projector", err)
	}
}
func (a *risingTideAVTrial) scene(name string, index int32) {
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
func (a *risingTideAVTrial) trigger(name string) {
	a.t.Helper()
	a.send("strike.trigger", map[string]any{"name": name})
}
func (a *risingTideAVTrial) nativeTrigger(key StorySensorKey) {
	a.t.Helper()
	s := a.trial.sessions[1]
	r := NewSelectedAccountRequest(s.serviceToken, SAIncident, triggerIncidentBody(a.t, s.selectedCore.Join.Identity.CharacterKey, key), 0)
	a.trial.activity.mu.Lock()
	defer a.trial.activity.mu.Unlock()
	if err := a.trial.activity.input(a.trial.ctx, s, r); err != nil {
		a.t.Fatal("actual primary input", err)
	}
}
func (a *risingTideAVTrial) sequence(index int, marker uint8, args []uint32) retailPresentationObservation {
	a.t.Helper()
	mark := a.trial.Mark()
	a.trial.Refresh(a.t, 1)
	a.admit()
	for _, r := range a.trial.Observations()[mark:] {
		if r.Key == (StorySensorKey{risingTideNarrative, 5, index}) && r.State.Marker == marker && slices.Equal(r.State.Arguments, args) {
			return r
		}
	}
	a.t.Fatalf("actual writer missing sequence%d marker%d args%v", index, marker, args)
	return retailPresentationObservation{}
}
func (a *risingTideAVTrial) population(registry uint32, name string, counts []int16) SquadSensorState {
	a.t.Helper()
	key, err := (storySensorCommand{Registry: registry, Name: name, Family: 1}).sensorKey("rising-tide")
	if err != nil {
		a.t.Fatal(err)
	}
	mark := a.trial.PopulationMark()
	a.trial.Refresh(a.t, 1)
	a.admit()
	for _, r := range a.trial.PopulationObservations()[mark:] {
		if r.Key == key {
			if got := feedbackSquadCounts(a.t, r.Record); !slices.Equal(got, counts) {
				a.t.Fatal("written cohort demand", name, got, counts)
			}
			return a.trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		}
	}
	a.t.Fatal("no actual population write", name)
	return SquadSensorState{}
}
func (a *risingTideAVTrial) clear(cohort string) {
	a.t.Helper()
	for _, g := range risingTideCohorts[cohort].Groups {
		a.send("strike.squad", map[string]any{"name": g.Name, "generation": 4, "authorityGeneration": 4, "quota": g.Counts, "consumedByTemplate": g.Counts})
	}
}
func (a *risingTideAVTrial) lobby() {
	a.scene("battleground", 8)
	a.trigger("battleground")
	a.clear("guards")
	a.send("strike.interaction", map[string]any{"name": "scan"})
	a.scene("lobby", 96)
	a.trigger("lobby")
	a.trigger("south")
}
func (a *risingTideAVTrial) north() {
	a.lobby()
	for _, id := range []string{"south-cloud", "south-mid", "south-back", "north-platform", "north-entered", "north-pit", "north-mid"} {
		a.trigger(id)
	}
	a.trigger("north")
}
func (a *risingTideAVTrial) killCyclops() {
	a.send("strike.actor", map[string]any{"name": "cyclops", "generation": 4, "authorityGeneration": 4, "bodyVitality": 14, "retired": false})
	live := a.serial
	a.send("strike.actor.killed", map[string]any{"name": "cyclops", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true, "terminalSerial": 1000 + live, "currentLifetimeSequence": live})
	a.send("strike.actor", map[string]any{"name": "cyclops", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": true})
}
func (a *risingTideAVTrial) subway() {
	a.north()
	a.clear("north")
	a.killCyclops()
	a.scene("subway", 176)
}
func (a *risingTideAVTrial) finalHall() {
	a.subway()
	for _, id := range []string{"platform", "subway", "tracks", "gate-two", "gate-resident", "gate-final"} {
		a.trigger(id)
	}
}
func TestRisingTideAVWholeRouteSourceStagingAndMusic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRisingTideAVTrial(t)
		a.sequence(0, 0, nil)
		a.sequence(3, 0, nil)
		a.lobby()
		a.sequence(6, 0, nil)
		a.sequence(8, 0, nil)
		a.population(risingTideLobby, "sq_s_cloud1_support1", []int16{0})
		a.nativeTrigger(StorySensorKey{risingTideLobby, 29, 32})
		a.population(risingTideLobby, "sq_s_cloud1_support1", []int16{2})
		a.population(risingTideLobby, "sq_s_back_support1", []int16{0})
		for _, id := range []string{"south-mid", "south-back", "north-platform", "north-entered", "north-pit", "north-mid"} {
			a.trigger(id)
		}
		a.population(risingTideLobby, "sq_n_plat_support1", []int16{2})
		if a.trial.activity.game.Snapshot().State["northReached"] == true {
			t.Fatal("native north groups waited for or manufactured later mission volume")
		}
		a.trigger("north")
		a.clear("north")
		a.killCyclops()
		a.scene("subway", 176)
		a.population(risingTideSubway, "sq_plat_wide_support1", []int16{0})
		a.nativeTrigger(StorySensorKey{risingTideSubway, 29, 45})
		a.population(risingTideSubway, "sq_plat_wide_support1", []int16{2})
		if a.trial.activity.game.Snapshot().State["subwayReached"] == true {
			t.Fatal("platform volume manufactured first-gate objective")
		}
		a.population(risingTideSubway, "sq_warpgate1_support1", []int16{0})
		a.trigger("subway")
		a.sequence(9, 0, nil)
		music := a.sequence(1, 0, []uint32{2})
		for _, id := range []string{"tracks", "gate-two", "gate-resident"} {
			a.trigger(id)
		}
		a.sequence(10, 0, nil)
		a.population(risingTideSubway, "sq_warpgate4_major_anchor1", []int16{1})
		a.population(risingTideSubway, "sq_warpgate1_support1", []int16{0})
		a.nativeTrigger(StorySensorKey{risingTideSubway, 29, 51})
		a.population(risingTideSubway, "sq_warpgate1_support1", []int16{2})
		assertRetailPresentationRetainedAge(t, music, a.sequence(1, 0, []uint32{4}))
		a.send("strike.actor.cohort.dead", map[string]any{"id": "transfer-gates", "trusted": true})
		a.sequence(11, 0, nil)
		a.sequence(12, 255, nil)
		a.clear("platform")
		a.clear("thin")
		a.clear("gate-support")
		a.sequence(12, 0, nil)
		a.sequence(1, 255, []uint32{4})
		a.send("strike.interaction", map[string]any{"name": "claim"})
		ending := a.sequence(13, 0, nil)
		a.send("strike.interaction", map[string]any{"name": "claim"})
		assertRetailPresentationRetainedAge(t, ending, a.sequence(13, 0, nil))
		a.send("mission.countdown.elapsed", nil)
		if a.trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("full route did not reach results")
		}
	})
}
func TestRisingTideAVSourceMonitorsAreExactInstalledBindings(t *testing.T) {
	var fixture struct {
		Monitors []struct {
			Key, Name   string
			Map         int32  `json:"map_bubble"`
			IdentityHex string `json:"identity_hex"`
			VolumeHex   string `json:"volume_reference_hex"`
		} `json:"monitors"`
	}
	data, err := os.ReadFile("testdata/rising-tide-av.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	scenes, err := risingTideSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, trigger := range risingTideAVTriggers {
		t.Run(trigger.ID, func(t *testing.T) {
			var found bool
			for _, source := range fixture.Monitors {
				if source.Name != trigger.Name {
					continue
				}
				found = true
				var registry uint32
				var family, index int
				if _, err := fmt.Sscanf(source.Key, "%x:%d:%d", &registry, &family, &index); err != nil {
					t.Fatal(err)
				}
				binding, ok := scenes[trigger.Map*8].bindings[StorySensorKey{registry, family, index}]
				if !ok || binding.ID != trigger.ID || source.Map != trigger.Map || len(source.IdentityHex) != 16 || len(source.VolumeHex) != 16 {
					t.Fatal("source monitor ownership mismatch", source, binding)
				}
			}
			if !found {
				t.Fatal("no independent installed monitor", trigger)
			}
		})
	}
}

func TestRisingTideAVObserverResumeKeepsPartialAllocationAndClear(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRisingTideAVTrial(t)
		a.north()
		prior := a.population(risingTideLobby, "sq_n_cloud1_support1", []int16{2})
		a.send("strike.squad", map[string]any{"name": "sq_n_plat_support1", "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}})
		a.send("strike.observation.restarted", nil)
		a.scene("lobby", 96)
		after := a.population(risingTideLobby, "sq_n_cloud1_support1", []int16{2})
		if prior.Generation == nil || after.Generation == nil || *prior.Generation != *after.Generation || prior.SpawnSeed == nil || after.SpawnSeed == nil || *prior.SpawnSeed != *after.SpawnSeed {
			t.Fatal("observer restoration respawned survivors", prior, after)
		}
		a.population(risingTideLobby, "sq_n_plat_support1", []int16{0})
		actorKey, err := (storySensorCommand{Registry: risingTideLobby, Name: "sq_n_pit_turret__cyclops", Family: 2}).sensorKey("rising-tide")
		if err != nil {
			t.Fatal(err)
		}
		priorActor := a.trial.sessions[1].selectedCore.MissionAuthority[actorKey].(ActorSensorState)
		old := a.trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, a.trial.main, t.Name()+"/replacement", marsRisingTideActivity, 1999)
		core := replacement.selectedCore
		defer core.Publication.stop()
		if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 96 {
			t.Fatal("not a supported replacement", core.ResumedScene)
		}
		body, err := core.buildDestinationSensorSnapshot(96, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		key, _ := (storySensorCommand{Registry: risingTideLobby, Family: 1, Name: "sq_n_cloud1_support1"}).sensorKey("rising-tide")
		if got := feedbackSquadCounts(t, records[key]); !slices.Equal(got, []int16{2}) {
			t.Fatal("replacement lost surviving demand", got)
		}
		actor, err := readDevilsLairActorAuthority(records[actorKey])
		if err != nil || actor.Field0 == nil || priorActor.Generation == nil || *actor.Field0 != *priorActor.Generation || !darkWithinAVActorEnabled(t, records[actorKey]) {
			t.Fatal("replacement reset or disabled surviving Cyclops", actor, priorActor, err)
		}
		state := core.MissionAuthority[key].(SquadSensorState)
		if state.Generation == nil || *state.Generation != *after.Generation {
			t.Fatal("replacement recreated retained allocation", state, after)
		}
	})
}
func TestRisingTideAVPendingCancelAndCommittedRetryMusicLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRisingTideAVTrial(t)
		a.finalHall()
		prior := a.sequence(1, 0, []uint32{4})
		a.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "solo": true})
		assertRetailPresentationRetainedAge(t, prior, a.sequence(1, 0, []uint32{4}))
		a.send("player.respawned", map[string]any{"checkpointCancelled": true})
		assertRetailPresentationRetainedAge(t, prior, a.sequence(1, 0, []uint32{4}))
		a.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "solo": true})
		mark := a.trial.Mark()
		epoch := a.trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		a.send("strike.checkpoint.retry", map[string]any{"scene": "subway", "epoch": epoch + 1})
		after := a.sequence(1, 0, []uint32{4})
		if after.State.StartTick <= prior.State.StartTick {
			t.Fatal("committed retry retained old playback age", prior, after)
		}
		stopped := false
		for _, row := range a.trial.Observations()[mark:] {
			if row.Refresh || row.Key != (StorySensorKey{risingTideNarrative, 5, 1}) {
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
		a.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "checkpointTarget": map[string]any{"scene": "subway", "index": 176, "phase": "subway", "epoch": -1}})
		assertRetailPresentationRetainedAge(t, after, a.sequence(1, 0, []uint32{4}))
		a.scene("lobby", 96)
		a.sequence(1, 255, []uint32{4})
		a.scene("subway", 176)
		a.sequence(1, 0, []uint32{4})
		a.sequence(0, 255, nil)
	})
}

func TestRisingTideAVCommittedRetryRenewsUnsatisfiedCohortWithoutRevivingClear(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRisingTideAVTrial(t)
		a.north()
		prior := a.population(risingTideLobby, "sq_n_cloud1_support1", []int16{2})
		a.send("strike.squad", map[string]any{"name": "sq_n_plat_support1", "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}})
		a.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		epoch := a.trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		a.send("strike.checkpoint.retry", map[string]any{"scene": "lobby", "epoch": epoch + 1})
		after := a.population(risingTideLobby, "sq_n_cloud1_support1", []int16{2})
		if prior.Generation == nil || after.Generation == nil || *after.Generation <= *prior.Generation {
			t.Fatal("committed retry kept old unsatisfied cohort", prior, after)
		}
		a.population(risingTideLobby, "sq_n_plat_support1", []int16{0})
		// The retained clear is not a second prerequisite. Only current-live
		// unsatisfied members are needed to reach the existing stage boundary.
		for _, g := range risingTideCohorts["north"].Groups {
			if g.Name != "sq_n_plat_support1" {
				a.send("strike.squad", map[string]any{"name": g.Name, "generation": 8, "authorityGeneration": 8, "quota": g.Counts, "consumedByTemplate": g.Counts})
			}
		}
		if state := a.trial.activity.game.Snapshot().State; state["northCleared"] != true || state["phase"] != "north" {
			t.Fatal("retry required an already retained clear", state)
		}
	})
}

func TestRisingTideAVNativeEntranceRejectsForeignSelectionAndDuplicateAllocation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRisingTideAVTrial(t)
		a.subway()
		core := a.trial.sessions[1].selectedCore
		core.Selection.ActivityHash = 0x53ad8482
		a.nativeTrigger(StorySensorKey{risingTideSubway, 29, 45})
		if risingTideStageEarned(a.trial.activity.game.Snapshot().State, "platform") {
			t.Fatal("foreign selection earned platform")
		}
		core.Selection = marsRisingTideActivity
		a.nativeTrigger(StorySensorKey{risingTideSubway, 29, 45})
		before := a.population(risingTideSubway, "sq_plat_wide_support1", []int16{2})
		a.nativeTrigger(StorySensorKey{risingTideSubway, 29, 45})
		after := a.population(risingTideSubway, "sq_plat_wide_support1", []int16{2})
		if before.Generation == nil || after.Generation == nil || *before.Generation != *after.Generation {
			t.Fatal("duplicate entry respawned platform")
		}
	})
}

func TestRisingTideAVNativeStageNeedsWholeWriteAndAllowsUnrelatedPendingOutput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRisingTideAVTrial(t)
		a.scene("battleground", 8)
		a.trigger("battleground")
		a.clear("guards")
		a.send("strike.interaction", map[string]any{"name": "scan"})
		a.scene("lobby", 96)
		a.trigger("lobby")
		activity := a.trial.activity
		s := a.trial.sessions[1]
		key := StorySensorKey{risingTideLobby, 29, 35}
		input := func() error {
			request := NewSelectedAccountRequest(s.serviceToken, SAIncident, triggerIncidentBody(t, s.selectedCore.Join.Identity.CharacterKey, key), 0)
			activity.mu.Lock()
			defer activity.mu.Unlock()
			return activity.input(a.trial.ctx, s, request)
		}
		if err := input(); err != nil {
			t.Fatal(err)
		}
		if risingTideStageEarned(activity.game.Snapshot().State, "north-platform") {
			t.Fatal("unearned south armed northern room")
		}
		state := activity.game.Snapshot().State
		activity.mu.Lock()
		err := activity.game.Dispatch(a.trial.ctx, game.Event{ID: "failed-south-write", Type: "strike.trigger", Data: map[string]any{"name": "south", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}})
		a.trial.connections[1].fail.Store(true)
		if err == nil {
			err = activity.drain(a.trial.ctx)
		}
		activity.mu.Unlock()
		if err == nil {
			t.Fatal("whole write failure was not exercised")
		}
		if next, ok := s.selectedCore.MissionAuthority[key].(TriggerInitialState); !ok || !next.Enabled {
			t.Fatal("negative never prepared controller", next)
		}
		a.admit()
		if err := input(); err != nil && !s.selectedCore.MissionPublishing {
			t.Fatal(err)
		}
		if risingTideStageEarned(activity.game.Snapshot().State, "north-platform") {
			t.Fatal("prepared but unwritten native stage advanced")
		}
		a.trial.connections[1].fail.Store(false)
		activity.mu.Lock()
		err = activity.drain(a.trial.ctx)
		activity.mu.Unlock()
		if err != nil {
			t.Fatal("retry whole publication", err)
		}
		a.admit()
		// An unrelated failed VO write must not discard a fresh, already
		// published source-volume occurrence. Its event is durably earned even
		// if the subsequent ordinary drain still reports that output failure.
		state = activity.game.Snapshot().State
		activity.mu.Lock()
		err = activity.game.Dispatch(a.trial.ctx, game.Event{ID: "unrelated-voice-write", Type: "strike.trigger", Data: map[string]any{"name": "lobby", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}})
		a.trial.connections[1].fail.Store(true)
		// This supported command leaves the controller's earlier receipt intact.
		if err == nil {
			err = activity.policy.Adapter.Project(a.trial.ctx, activity, game.Command{Type: "encounter.activate", Objective: "presentation/seq_d_lobby_to_subway_s01"}, state)
		}
		activity.mu.Unlock()
		if err == nil {
			t.Fatal("unrelated failure did not leave pending output")
		}
		a.admit()
		_ = input()
		if !risingTideStageEarned(activity.game.Snapshot().State, "north-platform") {
			t.Fatal("unrelated pending output lost fresh published input")
		}
		a.trial.connections[1].fail.Store(false)
		if err := s.flushSelectedAccountPublication(a.trial.ctx, s.selectedCore); err != nil {
			t.Fatal("flush independent pending output", err)
		}
		activity.mu.Lock()
		err = activity.drain(a.trial.ctx)
		activity.mu.Unlock()
		if err != nil {
			t.Fatal("flush retained event", err)
		}
	})
}

func TestRisingTideAVNearConfluxUsesOwnedPublishedNativeMonitor(t *testing.T) {
	for _, invalid := range []string{"none", "empty-all", "old-challenge", "old-load", "foreign-owner", "foreign-selection", "unadmitted-player", "not-received", "final-empty"} {
		t.Run(invalid, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := newRisingTideAVTrial(t)
				a.scene("battleground", 8)
				activity, s := a.trial.activity, a.trial.sessions[2]
				revision, ok := risingTideMonitorRevision(activity.game.Snapshot().State)
				if !ok {
					t.Fatal("monitor not armed on admitted scene")
				}
				mark := a.trial.Mark()
				sense := PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision}
				epoch := s.restorationWire().sensorEpoch
				switch invalid {
				case "empty-all":
					sense.AnyMatched = false
					sense.MatchedCount = 0
				case "old-challenge":
					sense.Unknown08 = revision - 1
				case "old-load":
					epoch++
				case "foreign-owner":
					s.selectedCore.PublicWorld.mu.Lock()
					delete(s.selectedCore.PublicWorld.Owners, 8)
					s.selectedCore.PublicWorld.mu.Unlock()
				case "foreign-selection":
					a.trial.sessions[1].selectedCore.Selection.ActivityHash--
				case "unadmitted-player":
					a.trial.sessions[1].selectedCore.Senses = map[StorySensorKey]StorySenseRecord{}
				}
				observations := []PlayerMonitorSense{sense}
				if invalid == "final-empty" {
					observations = append(observations, PlayerMonitorSense{AllMatched: true, Unknown08: revision})
				}
				request := dreadAVNativeMonitorRequest(t, s, risingTideNearConfluxMonitor, epoch, observations...)
				if invalid != "not-received" {
					if _, err := s.destinationCoreSensorFeedback(request); err != nil && invalid != "foreign-owner" {
						t.Fatal(err)
					}
				}
				activity.mu.Lock()
				err := activity.input(a.trial.ctx, s, request)
				activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				got := activity.game.Snapshot().State["bgTravelPresented"] == true
				if got != (invalid == "none") {
					t.Fatal("native monitor admission", invalid, got)
				}
				if invalid == "none" {
					voice := a.sequence(5, 0, nil)
					activity.mu.Lock()
					err = activity.input(a.trial.ctx, s, request)
					activity.mu.Unlock()
					if err != nil {
						t.Fatal(err)
					}
					assertRetailPresentationRetainedAge(t, voice, a.sequence(5, 0, nil))
				} else {
					for _, r := range a.trial.Observations()[mark:] {
						if r.Key == (StorySensorKey{risingTideNarrative, 5, 5}) && r.State.Marker == 0 {
							t.Fatal("invalid input emitted finite voice", invalid)
						}
					}
				}
			})
		})
	}
}

func TestRisingTideAVNearConfluxRearmsForObserverWithoutAcceptingOldChallenge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRisingTideAVTrial(t)
		a.scene("battleground", 8)
		before, _ := risingTideMonitorRevision(a.trial.activity.game.Snapshot().State)
		a.send("strike.observation.restarted", nil)
		a.send("strike.scene.ready", map[string]any{"id": "battleground"})
		after, _ := risingTideMonitorRevision(a.trial.activity.game.Snapshot().State)
		if after <= before {
			t.Fatal("observer reused earlier challenge")
		}
		s := a.trial.sessions[2]
		for _, revision := range []int32{before, after} {
			r := dreadAVNativeMonitorRequest(t, s, risingTideNearConfluxMonitor, s.restorationWire().sensorEpoch, PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision})
			if _, err := s.destinationCoreSensorFeedback(r); err != nil {
				t.Fatal(err)
			}
			a.trial.activity.mu.Lock()
			err := a.trial.activity.input(a.trial.ctx, s, r)
			a.trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			if got := a.trial.activity.game.Snapshot().State["bgTravelPresented"] == true; got != (revision == after) {
				t.Fatal("occurrence challenge admission", revision, got)
			}
		}
		a.sequence(5, 0, nil)
	})
}

func TestRisingTideAVNearConfluxRequiresWrittenChallengeAndAllowsUnrelatedPendingVoice(t *testing.T) {
	for _, unrelated := range []bool{false, true} {
		t.Run(fmt.Sprint(unrelated), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := newRisingTideAVTrial(t)
				a.scene("battleground", 8)
				activity, s := a.trial.activity, a.trial.sessions[2]
				if !unrelated {
					a.send("strike.observation.restarted", nil)
				}
				activity.mu.Lock()
				a.trial.connections[2].fail.Store(true)
				var err error
				if unrelated {
					// Freeze a different controller on the world stream. The monitor's
					// earlier whole-write receipt remains current.
					err = activity.projectStoryCommands(a.trial.ctx, "rising-monitor-unrelated", []storySensorCommand{{Role: 2, Registry: risingTideBattleground, Family: 4, Name: "o_vex_block_network_a", State: ObjectInitialState{Enabled: true}}})
				} else {
					state := activity.game.Snapshot().State
					err = activity.game.Dispatch(a.trial.ctx, game.Event{ID: "rising-monitor-rearm", Type: "strike.scene.ready", Data: map[string]any{"id": "battleground", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}})
					if err == nil {
						err = activity.drain(a.trial.ctx)
					}
				}
				activity.mu.Unlock()
				if err == nil {
					t.Fatal("failed partial publication not exercised")
				}
				revision, _ := risingTideMonitorRevision(activity.game.Snapshot().State)
				r := dreadAVNativeMonitorRequest(t, s, risingTideNearConfluxMonitor, s.restorationWire().sensorEpoch, PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision})
				if _, err := s.destinationCoreSensorFeedback(r); err != nil {
					t.Fatal(err)
				}
				activity.mu.Lock()
				_ = activity.input(a.trial.ctx, s, r)
				activity.mu.Unlock()
				if got := activity.game.Snapshot().State["bgTravelPresented"] == true; got != unrelated {
					t.Fatal("publication admission", unrelated, got)
				}
				a.trial.connections[2].fail.Store(false)
				if err := s.flushSelectedAccountPublication(a.trial.ctx, s.selectedCore); err != nil {
					t.Fatal(err)
				}
				activity.mu.Lock()
				err = nil
				if unrelated {
					err = activity.projectStoryCommands(a.trial.ctx, "rising-monitor-unrelated", nil)
				}
				if err == nil {
					err = activity.drain(a.trial.ctx)
				}
				activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				if unrelated {
					a.sequence(5, 0, nil)
				}
			})
		})
	}
}

func TestRisingTideAVNearConfluxMatchesIndependentInstalledSource(t *testing.T) {
	data, err := os.ReadFile("testdata/rising-tide-av.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Public struct {
			Monitors []struct {
				Key, Name   string
				IdentityHex string `json:"identity_hex"`
				VolumeHex   string `json:"volume_reference_hex"`
				VolumeKey   string `json:"volume_key"`
			} `json:"monitors"`
		} `json:"public_monitor_evidence"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range fixture.Public.Monitors {
		if row.Key != "61f2c2cd:28:67" {
			continue
		}
		found = true
		if row.IdentityHex != "61f2c2cd1c000043" || row.VolumeHex != "61f2c2cd3a000067" || row.VolumeKey != "61f2c2cd:58:103" {
			t.Fatal("installed monitor identity/reference changed", row)
		}
		commands := risingTideMonitorCommands(map[string]any{"scene": "battleground", "bgMonitorRevision": float64(3), "bgTravelPresented": false})
		if len(commands) != 1 || commands[0].Role != 2 || commands[0].Name != row.Name {
			t.Fatal("command borrows a different source monitor", commands)
		}
		key, err := commands[0].sensorKey("mars_world")
		if err != nil || key != risingTideNearConfluxMonitor {
			t.Fatal("public catalogue identity", key, err)
		}
	}
	if !found {
		t.Fatal("source fixture lost positive near monitor")
	}
}

func TestRisingTideAVFixedActorSurvivesObserverAndRetryCreatesNewLifetime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRisingTideAVTrial(t)
		a.north()
		key, err := (storySensorCommand{Registry: risingTideLobby, Family: 2, Name: "sq_n_pit_turret__cyclops"}).sensorKey("rising-tide")
		if err != nil {
			t.Fatal(err)
		}
		written := func() uint32 {
			mark := a.trial.PopulationMark()
			a.trial.Refresh(t, 1)
			a.admit()
			for _, row := range a.trial.PopulationObservations()[mark:] {
				if row.Key == key {
					if !darkWithinAVActorEnabled(t, row.Record) {
						t.Fatal("source-earned Cyclops wasn't actually enabled")
					}
					state, err := readDevilsLairActorAuthority(row.Record)
					if err != nil || state.Field0 == nil {
						t.Fatal("actual F2 generation", err)
					}
					return *state.Field0
				}
			}
			t.Fatal("missing actual Cyclops write")
			return 0
		}
		before := written()
		a.send("strike.observation.restarted", nil)
		a.scene("lobby", 96)
		if after := written(); after != before {
			t.Fatal("observer reset live Cyclops", before, after)
		}
		a.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		epoch := a.trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		a.send("strike.checkpoint.retry", map[string]any{"scene": "lobby", "epoch": epoch + 1})
		if after := written(); after <= before {
			t.Fatal("committed retry retained prior Cyclops life", before, after)
		}
	})
}
