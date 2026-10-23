package bap

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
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
// writer. This is not a retail213 input replay or video-clock registration.
type rulingHouseAVTrial struct {
	t      *testing.T
	trial  *retailPresentationTrial
	serial int
}

func newRulingHouseAVTrial(t *testing.T) *rulingHouseAVTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "ruling-house", Selection: rulingHouseSelection,
		Scenes: map[int]int32{1: 120}, OwnerCharacterKey: 0x200000000ef35ec8})
	trial.activity.startedAt = time.Now()
	// The AV trial begins after the ordinary resource handshake. Explicitly
	// declare that service preparation for real completion/Results projection;
	// this helper is not a captured213 C03/load replay.
	trial.main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, trial.main)
	prepareMissionResourcesForTest(t, trial.main, trial.sessions[1], "ruling-house")
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	a := &rulingHouseAVTrial{t: t, trial: trial}
	a.send("activity.ready", nil)
	a.admit()
	a.send("strike.scene.ready", map[string]any{"id": "grottos"})
	return a
}
func (a *rulingHouseAVTrial) admit() {
	a.t.Helper()
	s := a.trial.sessions[1]
	clock := s.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(a.t, s)
	s.restorationWire().restoreSensorClock(clock)
}
func (a *rulingHouseAVTrial) send(kind string, values map[string]any) {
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
	if err := activity.game.Dispatch(a.trial.ctx, game.Event{ID: fmt.Sprintf("ruling-av/%d", a.serial), Type: kind, Data: data}); err != nil {
		a.t.Fatal(err)
	}
	state = activity.game.Snapshot().State
	if err := activity.game.Drain(a.trial.ctx, func(c game.Command) error {
		if c.Type == "activity.complete" || c.Type == "activity.results" || c.Type == "activity.stats" {
			return nil
		}
		return activity.policy.Mission.Project(a.trial.ctx, activity, c, state)
	}); err != nil {
		a.t.Fatal("registered projector", err)
	}
}
func (a *rulingHouseAVTrial) scene(name string, index int32) {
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
func (a *rulingHouseAVTrial) nativeTrigger(key StorySensorKey) {
	a.t.Helper()
	s := a.trial.sessions[1]
	r := NewSelectedAccountRequest(s.serviceToken, SAIncident, triggerIncidentBody(a.t, s.selectedCore.Join.Identity.CharacterKey, key), 0)
	a.trial.activity.mu.Lock()
	defer a.trial.activity.mu.Unlock()
	if err := a.trial.activity.input(a.trial.ctx, s, r); err != nil {
		a.t.Fatal("actual primary input", err)
	}
}
func (a *rulingHouseAVTrial) sequence(index int, marker uint8, args []uint32) retailPresentationObservation {
	a.t.Helper()
	mark := a.trial.Mark()
	a.trial.Refresh(a.t, 1)
	a.admit()
	for _, r := range a.trial.Observations()[mark:] {
		if r.Key == (StorySensorKey{rulingHouseMission, 5, index}) && r.State.Marker == marker && slices.Equal(r.State.Arguments, args) {
			return r
		}
	}
	a.t.Fatalf("actual writer missing sequence%d marker%d args%v", index, marker, args)
	return retailPresentationObservation{}
}
func (a *rulingHouseAVTrial) population(registry uint32, name string, counts []int16) SquadSensorState {
	a.t.Helper()
	key, err := (storySensorCommand{Registry: registry, Name: name, Family: 1}).sensorKey("ruling-house")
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

func (a *rulingHouseAVTrial) nativeClear(key StorySensorKey) {
	a.t.Helper()
	s := a.trial.sessions[1]
	state := s.selectedCore.MissionAuthority[key].(SquadSensorState)
	if state.Generation == nil {
		a.t.Fatal("unallocated required cohort", key)
	}
	request := rulingHouseSquadInput(a.t, s, key, *state.Generation, s.selectedCore.Senses[key].Sequence+1, 1)
	if _, err := s.destinationCoreSensorFeedback(request); err != nil {
		a.t.Fatal(err)
	}
	a.trial.activity.mu.Lock()
	defer a.trial.activity.mu.Unlock()
	if err := a.trial.activity.input(a.trial.ctx, s, request); err != nil {
		a.t.Fatal("actual quota ingress", err)
	}
}

func (a *rulingHouseAVTrial) refinery() {
	a.t.Helper()
	a.nativeTrigger(StorySensorKey{rulingHouseMission, 29, 40})
	a.nativeClear(StorySensorKey{rulingHouseGrottos, 1, 9})
	a.scene("refinery", 152)
}

func (a *rulingHouseAVTrial) kings() {
	a.t.Helper()
	a.refinery()
	a.nativeTrigger(StorySensorKey{rulingHouseRefinery, 29, 18})
	a.nativeTrigger(StorySensorKey{rulingHouseRefinery, 29, 15})
	a.nativeClear(StorySensorKey{rulingHouseRefinery, 1, 8})
	a.scene("rocketyard", 160)
	a.scene("kings-watch", 32)
}

func TestRulingHouseAVWholeRouteNativeStagesQuotasAndSelectedWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRulingHouseAVTrial(t)
		a.sequence(6, 0, nil)
		a.sequence(0, 0, []uint32{3})
		a.population(rulingHouseGrottos, "sq_hive_road_mid01", []int16{0})
		a.population(rulingHouseGrottos, "sq_fallen_entrance01", []int16{0})
		a.nativeTrigger(StorySensorKey{rulingHouseGrottos, 29, 27})
		before := a.population(rulingHouseGrottos, "sq_hive_road_mid01", []int16{1})
		a.nativeTrigger(StorySensorKey{rulingHouseGrottos, 29, 28})
		a.population(rulingHouseGrottos, "sq_hive_entrance_front01", []int16{1})
		a.population(rulingHouseGrottos, "sq_hive_entrance_shrieker01", []int16{1})
		a.population(rulingHouseGrottos, "sq_fallen_entrance01", []int16{1})
		a.population(rulingHouseGrottos, "sq_fallen_entrance02", []int16{1, 1})
		a.population(rulingHouseGrottos, "sq_fallen_entrance03", []int16{1, 1})
		after := a.population(rulingHouseGrottos, "sq_hive_road_mid01", []int16{1})
		if before.Generation == nil || after.Generation == nil || *before.Generation != *after.Generation {
			t.Fatal("new stage recreated surviving earlier cohort")
		}
		a.refinery()
		a.population(rulingHouseRefinery, "sq_fallen_strike01", []int16{1})
		a.population(rulingHouseRefinery, "sq_fallen_strike02", []int16{1, 1})
		a.population(rulingHouseRefinery, "sq_hive_strike01", []int16{1})
		a.population(rulingHouseRefinery, "sq_hive_strike02", []int16{1, 1})
		a.sequence(8, 0, nil)
		a.sequence(9, 0, nil)
		a.sequence(0, 255, []uint32{3})
		a.sequence(1, 0, []uint32{3})
		a.nativeTrigger(StorySensorKey{rulingHouseRefinery, 29, 18})
		a.sequence(10, 0, nil)
		a.nativeTrigger(StorySensorKey{rulingHouseRefinery, 29, 15})
		a.sequence(11, 0, nil)
		a.nativeClear(StorySensorKey{rulingHouseRefinery, 1, 8})
		a.sequence(12, 0, nil)
		s := a.trial.sessions[1]
		revision, _ := rulingHouseMonitorRevision(a.trial.activity.game.Snapshot().State)
		r := dreadAVNativeMonitorRequest(t, s, rulingHouseExitMonitor, s.restorationWire().sensorEpoch,
			PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision})
		dreadAVInput(t, a.trial, r, true)
		a.sequence(13, 0, nil)
		a.scene("rocketyard", 160)
		a.sequence(14, 0, nil)
		a.scene("kings-watch", 32)
		a.sequence(16, 0, nil)
		a.sequence(2, 0, []uint32{1})
		a.population(rulingHouseCommand, "sq_fallen_lockerroom01", []int16{1, 1})
		a.population(rulingHouseCommand, "sq_fallen_lunchroom01", []int16{0})
		a.nativeTrigger(StorySensorKey{rulingHouseCommand, 29, 44})
		a.population(rulingHouseCommand, "sq_fallen_lunchroom01", []int16{1})
		a.nativeTrigger(StorySensorKey{rulingHouseCommand, 29, 45})
		a.population(rulingHouseCommand, "sq_fallen_lunchroom02", []int16{1, 1})
		a.nativeTrigger(StorySensorKey{rulingHouseCommand, 29, 46})
		a.population(rulingHouseCommand, "sq_fallen_2levels_lower01", []int16{1})
		a.population(rulingHouseCommand, "sq_fallen_2levels_upper03", []int16{0})
		a.nativeTrigger(StorySensorKey{rulingHouseCommand, 29, 47})
		a.population(rulingHouseCommand, "sq_fallen_2levels_upper03", []int16{1})
		a.population(rulingHouseCommand, "sq_fallen_servitor", []int16{0})
		a.nativeTrigger(StorySensorKey{rulingHouseCommand, 29, 49})
		a.population(rulingHouseCommand, "sq_fallen_servitor", []int16{1})
		a.population(rulingHouseCommand, "sq_boss_wolves", []int16{0})
		a.nativeTrigger(StorySensorKey{rulingHouseMission, 29, 47})
		a.sequence(2, 0, []uint32{4})
		for _, index := range []int{13, 15, 17} {
			a.nativeClear(StorySensorKey{rulingHouseCommand, 1, index})
		}
		a.sequence(2, 255, []uint32{4})
		a.sequence(17, 0, nil)
		activity := a.trial.activity
		activity.mu.Lock()
		err := activity.game.Dispatch(a.trial.ctx, game.Event{ID: "ruling-av/results", Type: "mission.countdown.elapsed"})
		if err == nil {
			err = activity.drain(a.trial.ctx)
		}
		activity.mu.Unlock()
		if err != nil {
			t.Fatal("serving Results projection", err)
		}
		if a.trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("full source-owned route did not reach script postgame")
		}
		life := a.trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{storyCommonRegistry, 16, 3}].(ActivityLifetimeState)
		if life.Phase != ActivityLifetimeResults {
			t.Fatal("serving path omitted Results lifetime", life)
		}
	})
}

func TestRulingHouseAVOptionalCrossfireClearPersistsWithoutEarningServitor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRulingHouseAVTrial(t)
		a.nativeTrigger(StorySensorKey{rulingHouseGrottos, 29, 28})
		before := a.population(rulingHouseGrottos, "sq_fallen_entrance02", []int16{1, 1})
		a.nativeClear(StorySensorKey{rulingHouseGrottos, 1, 6})
		a.population(rulingHouseGrottos, "sq_fallen_entrance01", []int16{0})
		state := a.trial.activity.game.Snapshot().State
		if state["grottosReached"] == true || state["servitorACleared"] == true {
			t.Fatal("optional entrance quota borrowed a mandatory clear")
		}
		a.send("strike.observation.restarted", nil)
		a.scene("grottos", 120)
		a.population(rulingHouseGrottos, "sq_fallen_entrance01", []int16{0})
		after := a.population(rulingHouseGrottos, "sq_fallen_entrance02", []int16{1, 1})
		if before.Generation == nil || after.Generation == nil || *before.Generation != *after.Generation {
			t.Fatal("optional survivor was replaced during observation restart")
		}
	})
}

func TestRulingHouseAVRefineryOptionalEntrySurvivorAndEarnedClearRetention(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRulingHouseAVTrial(t)
		a.scene("refinery", 152)
		for _, name := range []string{"sq_fallen_strike01", "sq_hive_strike01"} {
			// Future scene admission alone cannot earn the entry policy.
			key, _ := (storySensorCommand{Registry: rulingHouseRefinery, Name: name, Family: 1}).sensorKey("ruling-house")
			if state, present := a.trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState); present && state.DesiredMemberCounts != nil {
				for _, count := range *state.DesiredMemberCounts {
					if count > 0 {
						t.Fatal("unearned Refinery admission populated crossfire")
					}
				}
			}
		}
		a.scene("grottos", 120)
		a.refinery()
		before := a.population(rulingHouseRefinery, "sq_hive_strike02", []int16{1, 1})
		a.nativeClear(StorySensorKey{rulingHouseRefinery, 1, 2})
		a.population(rulingHouseRefinery, "sq_fallen_strike01", []int16{0})
		if a.trial.activity.game.Snapshot().State["servitorBCleared"] == true {
			t.Fatal("optional entry cohort cleared Servitor")
		}
		a.send("strike.squad", map[string]any{"name": "sq_hive_strike01", "generation": 3, "authorityGeneration": 3,
			"quota": []int{1}, "consumedByTemplate": []int{1}, "observationEpoch": -1})
		a.population(rulingHouseRefinery, "sq_hive_strike01", []int16{1})
		a.send("strike.observation.restarted", nil)
		a.scene("refinery", 152)
		a.population(rulingHouseRefinery, "sq_fallen_strike01", []int16{0})
		after := a.population(rulingHouseRefinery, "sq_hive_strike02", []int16{1, 1})
		if before.Generation == nil || after.Generation == nil || *before.Generation != *after.Generation {
			t.Fatal("entry survivor lost its allocation")
		}
	})
}

func TestRulingHouseAVLocalStageRequiresCurrentSelectionAndPublishedTrigger(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRulingHouseAVTrial(t)
		a.kings()
		core := a.trial.sessions[1].selectedCore
		core.Selection.ActivityHash++
		a.nativeTrigger(StorySensorKey{rulingHouseCommand, 29, 44})
		if rulingHouseStageEarned(a.trial.activity.game.Snapshot().State, "lunchroom") {
			t.Fatal("foreign selection staged room")
		}
		core.Selection = rulingHouseSelection
		a.send("strike.trigger", map[string]any{"name": "lunchroom", "observationEpoch": -1})
		a.population(rulingHouseCommand, "sq_fallen_lunchroom01", []int16{0})
		a.nativeTrigger(StorySensorKey{rulingHouseCommand, 29, 44})
		before := a.population(rulingHouseCommand, "sq_fallen_lunchroom01", []int16{1})
		a.nativeTrigger(StorySensorKey{rulingHouseCommand, 29, 44})
		after := a.population(rulingHouseCommand, "sq_fallen_lunchroom01", []int16{1})
		if before.Generation == nil || after.Generation == nil || *before.Generation != *after.Generation {
			t.Fatal("duplicate stage created a new allocation")
		}
	})
}

func TestRulingHouseAVExitMonitorRequiresFreshPublishedEcho(t *testing.T) {
	for _, mode := range []string{"positive", "before-clear", "wrong-revision", "stale-epoch", "foreign-selection", "newest-negative"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := newRulingHouseAVTrial(t)
				a.refinery()
				if mode != "before-clear" {
					a.nativeClear(StorySensorKey{rulingHouseRefinery, 1, 8})
				}
				s := a.trial.sessions[1]
				revision, _ := rulingHouseMonitorRevision(a.trial.activity.game.Snapshot().State)
				if mode == "wrong-revision" {
					revision++
				}
				epoch := s.restorationWire().sensorEpoch
				if mode == "stale-epoch" {
					epoch++
				}
				if mode == "foreign-selection" {
					s.selectedCore.Selection.ActivityHash++
				}
				values := []PlayerMonitorSense{{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision}}
				if mode == "newest-negative" {
					values = append(values, PlayerMonitorSense{AllMatched: true, Unknown08: revision})
				}
				r := dreadAVNativeMonitorRequest(t, s, rulingHouseExitMonitor, epoch, values...)
				if _, err := s.destinationCoreSensorFeedback(r); err != nil {
					t.Fatal(err)
				}
				activity := a.trial.activity
				activity.mu.Lock()
				err := activity.input(a.trial.ctx, s, r)
				activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				_, issued := activity.game.Snapshot().State["presentationCues"].(map[string]any)["presentation/refinery_exit_dialog"]
				if issued != (mode == "positive") {
					t.Fatal("exit producer accepted invalid context", mode, issued)
				}
				if issued {
					prior := a.sequence(13, 0, nil)
					dreadAVInput(t, a.trial, r, false)
					assertRetailPresentationRetainedAge(t, prior, a.sequence(13, 0, nil))
				}
			})
		})
	}
}

func TestRulingHouseAVExitMonitorUsesWholeWriteDuringUnrelatedPendingOutput(t *testing.T) {
	for _, unrelated := range []bool{false, true} {
		t.Run(fmt.Sprint(unrelated), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := newRulingHouseAVTrial(t)
				a.refinery()
				a.nativeClear(StorySensorKey{rulingHouseRefinery, 1, 8})
				if !unrelated {
					a.send("strike.observation.restarted", nil)
				}
				activity, s := a.trial.activity, a.trial.sessions[1]
				a.trial.connections[1].fail.Store(true)
				activity.mu.Lock()
				var err error
				if unrelated {
					err = activity.projectStoryCommands(a.trial.ctx, "ruling-unrelated", []storySensorCommand{primarySequenceCommand(rulingHouseMission, "refinery_mid_dialog", 0)})
				} else {
					state := activity.game.Snapshot().State
					err = activity.game.Dispatch(a.trial.ctx, game.Event{ID: "ruling-rearm", Type: "strike.scene.ready", Data: map[string]any{
						"id": "refinery", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}})
					if err == nil {
						// Fail the monitor's own prepared write, rather than an
						// earlier population/objective command in the game queue.
						err = activity.projectStoryCommands(a.trial.ctx, "ruling-unwritten-monitor", rulingHouseMonitorCommands(activity.game.Snapshot().State))
					}
				}
				activity.mu.Unlock()
				if err == nil {
					t.Fatal("whole-write failure not exercised")
				}
				revision, _ := rulingHouseMonitorRevision(activity.game.Snapshot().State)
				prepared := s.selectedCore.MissionAuthority[rulingHouseExitMonitor].(PlayerMonitorState)
				if prepared.Unknown08 != revision {
					t.Fatal("negative did not actually prepare the tested monitor challenge", prepared, revision)
				}
				r := dreadAVNativeMonitorRequest(t, s, rulingHouseExitMonitor, s.restorationWire().sensorEpoch,
					PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision})
				if _, err := s.destinationCoreSensorFeedback(r); err != nil {
					t.Fatal(err)
				}
				activity.mu.Lock()
				_ = activity.input(a.trial.ctx, s, r)
				activity.mu.Unlock()
				_, issued := activity.game.Snapshot().State["presentationCues"].(map[string]any)["presentation/refinery_exit_dialog"]
				if issued != unrelated {
					t.Fatal("prepared demand counted as written or unrelated output fenced input", unrelated, issued)
				}
				a.trial.connections[1].fail.Store(false)
				if err := s.flushSelectedAccountPublication(a.trial.ctx, s.selectedCore); err != nil {
					t.Fatal(err)
				}
				activity.mu.Lock()
				if unrelated {
					err = activity.projectStoryCommands(a.trial.ctx, "ruling-unrelated", nil)
				} else {
					err = activity.projectStoryCommands(a.trial.ctx, "ruling-unwritten-monitor", nil)
				}
				if err == nil {
					err = activity.drain(a.trial.ctx)
				}
				activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				if !unrelated {
					a.admit()
					fresh := dreadAVNativeMonitorRequest(t, s, rulingHouseExitMonitor, s.restorationWire().sensorEpoch,
						PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision})
					dreadAVInput(t, a.trial, fresh, true)
				}
				a.sequence(13, 0, nil)
			})
		})
	}
}

func TestRulingHouseAVSourceControllerBytes(t *testing.T) {
	f, err := os.Open("testdata/ruling-house-av.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	type sourceMonitor struct {
		Key, Name, Config string
		SHA               string `json:"config_sha256"`
		Hex               string `json:"config_hex"`
		Identity          string `json:"identity_hex"`
		Source            string `json:"source_reference_hex"`
		IdentityOffset    int    `json:"identity_offset"`
		SourceOffset      int    `json:"source_reference_offset"`
	}
	var fixture struct {
		Monitors    []sourceMonitor
		PrivateExit sourceMonitor `json:"private_exit_monitor"`
	}
	if err := json.NewDecoder(r).Decode(&fixture); err != nil {
		t.Fatal(err)
	}
	exit := fixture.PrivateExit
	blob, err := hex.DecodeString(exit.Hex)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != exit.SHA ||
		hex.EncodeToString(blob[exit.IdentityOffset:exit.IdentityOffset+8]) != "0f0a7e941c000030" ||
		hex.EncodeToString(blob[exit.SourceOffset:exit.SourceOffset+8]) != "0f0a7e943a000035" {
		t.Fatal("source F28 identity/volume differs", exit, err)
	}
	key, err := (storySensorCommand{Registry: rulingHouseMission, Name: exit.Name, Family: 28}).sensorKey("ruling-house")
	if err != nil || key != rulingHouseExitMonitor {
		t.Fatal("served exit monitor differs from source config", key, err)
	}
	for _, trigger := range rulingHouseAVTriggers {
		found := false
		for _, row := range fixture.Monitors {
			if row.Name != trigger.Name {
				continue
			}
			blob, err := hex.DecodeString(row.Hex)
			if err != nil || fmt.Sprintf("%x", sha256.Sum256(blob)) != row.SHA || row.IdentityOffset+8 > len(blob) || row.SourceOffset+8 > len(blob) ||
				hex.EncodeToString(blob[row.IdentityOffset:row.IdentityOffset+8]) != row.Identity || hex.EncodeToString(blob[row.SourceOffset:row.SourceOffset+8]) != row.Source {
				t.Fatal("independently verified source bytes differ", row.Name)
			}
			key, err := (storySensorCommand{Registry: trigger.Registry, Name: trigger.Name, Family: 29}).sensorKey("ruling-house")
			if err != nil || row.Key != fmt.Sprintf("%08x:29:%d", key.Key, key.Index) {
				t.Fatal("installed controller differs from independent F29 identity", row, key, err)
			}
			found = true
		}
		if !found {
			t.Fatal("missing independent source controller", trigger.Name)
		}
	}
}

func TestRulingHouseAVPendingCancelCommittedRetryAndClearRetention(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRulingHouseAVTrial(t)
		a.kings()
		a.nativeTrigger(StorySensorKey{rulingHouseMission, 29, 47})
		a.nativeClear(StorySensorKey{rulingHouseCommand, 1, 13})
		prior := a.sequence(2, 0, []uint32{4})
		cohort := a.population(rulingHouseCommand, "sq_boss_wolves", []int16{1})
		a.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		assertRetailPresentationRetainedAge(t, prior, a.sequence(2, 0, []uint32{4}))
		a.send("player.respawned", map[string]any{"checkpointCancelled": true})
		assertRetailPresentationRetainedAge(t, prior, a.sequence(2, 0, []uint32{4}))
		a.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		mark := a.trial.Mark()
		epoch := a.trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		a.send("strike.checkpoint.retry", map[string]any{"scene": "kings-watch", "epoch": epoch + 1})
		after := a.sequence(2, 0, []uint32{4})
		if after.State.StartTick <= prior.State.StartTick {
			t.Fatal("committed retry retained old music activation")
		}
		stopped := false
		for _, row := range a.trial.Observations()[mark:] {
			if row.Refresh || row.Key != (StorySensorKey{rulingHouseMission, 5, 2}) {
				continue
			}
			if row.State.Marker == 255 {
				stopped = true
			}
			if row.State.Marker == 0 && !stopped {
				t.Fatal("retry started before native release")
			}
		}
		if !stopped {
			t.Fatal("retry omitted native release")
		}
		resumed := a.population(rulingHouseCommand, "sq_boss_wolves", []int16{1})
		if cohort.Generation == nil || resumed.Generation == nil || *resumed.Generation <= *cohort.Generation {
			t.Fatal("retry did not renew unsatisfied captain")
		}
		a.population(rulingHouseCommand, "sq_boss_devils", []int16{0})
		a.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "kings-watch", "index": 32, "phase": "barons", "epoch": -1}})
		assertRetailPresentationRetainedAge(t, after, a.sequence(2, 0, []uint32{4}))
	})
}

func TestRulingHouseAVObserverReopenAndReplacementRetainSurvivors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newRulingHouseAVTrial(t)
		a.kings()
		a.nativeTrigger(StorySensorKey{rulingHouseCommand, 29, 44})
		before := a.population(rulingHouseCommand, "sq_fallen_lunchroom01", []int16{1})
		music := a.sequence(2, 0, []uint32{1})
		snapshot := a.trial.activity.game.Snapshot()
		definition := game.RulingHouseDefinition()
		definition.ActivityHash = rulingHouseSelection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, a.trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		a.trial.activity.game = reopened
		a.send("strike.observation.restarted", nil)
		a.scene("kings-watch", 32)
		after := a.population(rulingHouseCommand, "sq_fallen_lunchroom01", []int16{1})
		if before.Generation == nil || after.Generation == nil || *before.Generation != *after.Generation {
			t.Fatal("observer recreated survivor")
		}
		assertRetailPresentationRetainedAge(t, music, a.sequence(2, 0, []uint32{1}))
		old := a.trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, a.trial.main, t.Name()+"/replacement", rulingHouseSelection, 2139)
		core := replacement.selectedCore
		defer core.Publication.stop()
		if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 32 {
			t.Fatal("not a supported fresh recipient", core.ResumedScene)
		}
		body, err := core.buildDestinationSensorSnapshot(32, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		key := StorySensorKey{rulingHouseCommand, 1, 3}
		got := core.MissionAuthority[key].(SquadSensorState)
		if !slices.Equal(feedbackSquadCounts(t, records[key]), []int16{1}) || got.Generation == nil || *got.Generation != *before.Generation {
			t.Fatal("replacement reset survivor", got)
		}
	})
}
