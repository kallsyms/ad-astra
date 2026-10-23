package game

import (
	"fmt"
	"testing"
)

type prometheanCodeTrial struct {
	t       *testing.T
	runtime *Instance
	serial  int
}

func newPrometheanCodeTrial(t *testing.T) *prometheanCodeTrial {
	t.Helper()
	runtime, err := OpenDefinition(t.Context(), t.Name(), "guardian", PrometheanCodeDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &prometheanCodeTrial{t: t, runtime: runtime}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "route-11"})
	return trial
}

func (trial *prometheanCodeTrial) send(kind string, extra map[string]any) {
	trial.t.Helper()
	trial.serial++
	state := trial.runtime.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range extra {
		data[key] = value
	}
	if err := trial.runtime.Dispatch(trial.t.Context(), Event{ID: fmt.Sprint(trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *prometheanCodeTrial) phase(want string) {
	trial.t.Helper()
	if got := trial.runtime.Snapshot().State["phase"]; got != want {
		trial.t.Fatalf("phase=%v, want %s", got, want)
	}
}

func (trial *prometheanCodeTrial) quota(name string, counts []int, extra map[string]any) {
	trial.t.Helper()
	data := map[string]any{"name": name, "quota": counts, "consumedByTemplate": counts, "authorityGeneration": 3, "generation": 3}
	for key, value := range extra {
		data[key] = value
	}
	trial.send("strike.squad", data)
}

func (trial *prometheanCodeTrial) scan(name string, extra map[string]any) {
	trial.t.Helper()
	revision := trial.runtime.Snapshot().State["scanRevision"]
	data := map[string]any{"name": name, "authorityRevision": revision, "restartRevision": revision, "scanning": false, "normalizedProgress": 1}
	for key, value := range extra {
		data[key] = value
	}
	trial.send("strike.ghost-link", data)
}

func (trial *prometheanCodeTrial) enterMine() {
	trial.t.Helper()
	trial.send("strike.scene.ready", map[string]any{"id": "bunker"})
	trial.phase("bunker")
	trial.quota("centurion_squad", []int{1}, nil)
	trial.quota("psion_squad", []int{1, 1, 1}, nil)
	trial.phase("enter-mine")
	trial.send("strike.scene.ready", map[string]any{"id": "mine"})
	trial.phase("entry")
}

func (trial *prometheanCodeTrial) clearEntryAndHall() {
	trial.t.Helper()
	for _, name := range []string{"entry_upper_sniper_squad", "entry_lower_sniper_squad", "entry_lower_squad01", "entry_lower_squad02", "entry_anchor_adds_squad", "entry_anchor_squad", "entry_front_anchor_squad"} {
		trial.quota(name, []int{1}, nil)
	}
	trial.phase("hall")
	trial.quota("hall_thrall_squad", []int{1}, nil)
	trial.quota("hall_sniper_squad", []int{1}, nil)
	trial.phase("depths")
}

func (trial *prometheanCodeTrial) clearDepths() {
	trial.t.Helper()
	for _, name := range []string{"depths_sniper_mid_squad", "depths_sniper_rear_squad", "depths_anchor_btm_squad", "depths_top_squad", "depths_top_right_squad", "depths_top_left_squad"} {
		trial.quota(name, []int{1}, nil)
	}
	trial.quota("depths_btm_squad", []int{1, 1, 1}, nil)
	trial.phase("codes")
}

func TestPrometheanCodeRequiresFiniteClearsAndFinalScanWithoutOptionalMonitor(t *testing.T) {
	trial := newPrometheanCodeTrial(t)
	trial.enterMine()
	trial.clearEntryAndHall()
	trial.scan("codes", nil)
	trial.phase("depths")
	trial.clearDepths()
	trial.scan("codes", nil)
	trial.phase("mission_complete")
	if state := trial.runtime.Snapshot().State; state["codesScanned"] != true || state["monitorScanned"] == true {
		t.Fatal("final codes acquired a synthetic optional-scan prerequisite", state)
	}
	trial.scan("codes", nil)
	trial.send("mission.countdown.elapsed", nil)
	trial.send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range trial.runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 || counts["activity.results"] != 1 || counts["activity.xp"] != 0 {
		t.Fatal("completion duplicated or inferred rewards", counts)
	}
}

func TestPrometheanCodeAVMusicRetryCancellationAndHistoricalEnding(t *testing.T) {
	trial := newPrometheanCodeTrial(t)
	trial.enterMine()
	trial.clearEntryAndHall()
	trial.clearDepths()
	if trial.runtime.Snapshot().State["musicMask"] != float64(256) {
		t.Fatal("current depths clear lost finite ending")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
	if trial.runtime.Snapshot().State["musicMask"] != float64(256) {
		t.Fatal("cancelled retry stopped current ending")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	epoch := trial.runtime.Snapshot().State["sceneEpoch"].(float64)
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	if trial.runtime.Snapshot().State["musicMask"] != float64(0) {
		t.Fatal("committed codes retry replayed finite ending")
	}
}

func TestPrometheanCodeAVArrivalOwnershipAndDeparture(t *testing.T) {
	trial := newPrometheanCodeTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "route-18"})
	if trial.runtime.Snapshot().State["musicMask"] != float64(6) {
		t.Fatal("fresh approach omitted native predicates")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "route-17"})
	trial.send("strike.scene.ready", map[string]any{"id": "route-0"})
	if trial.runtime.Snapshot().State["musicMask"] != float64(0) {
		t.Fatal("qualified departure did not release music")
	}
	before := len(trial.runtime.Snapshot().Pending)
	trial.send("strike.scene.ready", map[string]any{"id": "route-17"})
	if trial.runtime.Snapshot().State["musicMask"] != float64(8) {
		t.Fatal("qualified combat return remained stopped")
	}
	for _, command := range trial.runtime.Snapshot().Pending[before:] {
		if command.Objective == "presentation/vault-arrival" {
			t.Fatal("return replayed finite arrival")
		}
	}
}

func TestPrometheanCodeOptionalMonitorNeverCreditsCodesOrFutureEncounters(t *testing.T) {
	trial := newPrometheanCodeTrial(t)
	trial.enterMine()
	trial.scan("monitor", nil)
	trial.phase("entry")
	state := trial.runtime.Snapshot().State
	if state["monitorScanned"] != true || state["codesScanned"] == true || state["entryCleared"] == true || state["completed"] == true {
		t.Fatal("optional scan bypassed independent encounters", state)
	}
}

func TestPrometheanCodeWrongSceneGenerationAndMemberCategoryCannotClear(t *testing.T) {
	for _, test := range []struct {
		name  string
		extra map[string]any
	}{
		{"old generation", map[string]any{"generation": 2}},
		{"foreign scene", map[string]any{"scene": "mine"}},
		{"old observation", map[string]any{"observationEpoch": -1}},
		{"missing member", map[string]any{"consumedByTemplate": []int{1, 1}}},
		{"incomplete member", map[string]any{"consumedByTemplate": []int{1, 0, 1}}},
		{"future group", map[string]any{"name": "depths_btm_squad"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newPrometheanCodeTrial(t)
			trial.send("strike.scene.ready", map[string]any{"id": "bunker"})
			trial.quota("centurion_squad", []int{1}, nil)
			trial.quota("psion_squad", []int{1, 1, 1}, test.extra)
			trial.phase("bunker")
		})
	}
}

func TestPrometheanCodeFinalScanRejectsOldScopeRevisionAndPartialProgress(t *testing.T) {
	for _, test := range []struct {
		name  string
		extra map[string]any
	}{
		{"old revision", map[string]any{"authorityRevision": 0, "restartRevision": 0}},
		{"unacknowledged", map[string]any{"restartRevision": 0}},
		{"old scene", map[string]any{"scene": "bunker"}},
		{"old observation", map[string]any{"observationEpoch": -1}},
		{"zero sequence", map[string]any{"sequence": 0}},
		{"partial", map[string]any{"normalizedProgress": 0.9}},
		{"negative", map[string]any{"normalizedProgress": -1}},
		{"other scan", map[string]any{"name": "monitor"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := newPrometheanCodeTrial(t)
			trial.enterMine()
			trial.clearEntryAndHall()
			trial.clearDepths()
			trial.scan("codes", test.extra)
			trial.phase("codes")
		})
	}
}

func TestPrometheanCodeReadmissionRetainsEarnedClearAndRefreshesScanRevision(t *testing.T) {
	trial := newPrometheanCodeTrial(t)
	trial.enterMine()
	trial.quota("entry_upper_sniper_squad", []int{1}, nil)
	old := trial.runtime.Snapshot().State["scanRevision"]
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "mine"})
	trial.phase("entry")
	state := trial.runtime.Snapshot().State
	cleared := state["cleared"].(map[string]any)
	if cleared["entry:entry_upper_sniper_squad"] != true || state["scanRevision"] == old || state["entryCleared"] == true {
		t.Fatal("readmission lost earned quota or reused old interaction", state)
	}
	trial.scan("monitor", map[string]any{"authorityRevision": old, "restartRevision": old})
	if trial.runtime.Snapshot().State["monitorScanned"] == true {
		t.Fatal("old interaction challenge acquired eligibility after readmission")
	}
}

func TestPrometheanCodeFutureMineAndVaultCannotAdvanceBunker(t *testing.T) {
	trial := newPrometheanCodeTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "mine"})
	trial.quota("entry_anchor_squad", []int{1}, nil)
	trial.scan("codes", map[string]any{"authorityRevision": 1, "restartRevision": 1})
	trial.send("strike.scene.ready", map[string]any{"id": "route-17"})
	trial.phase("approach")
	if state := trial.runtime.Snapshot().State; state["bunkerCleared"] == true || state["completed"] == true {
		t.Fatal("unused or premature scene manufactured credit", state)
	}
}

func TestPrometheanCodeFinalScanRetryRetainsClearsAndRefreshesChallenge(t *testing.T) {
	for _, solo := range []bool{false, true} {
		t.Run(fmt.Sprintf("solo=%v", solo), func(t *testing.T) {
			trial := newPrometheanCodeTrial(t)
			trial.enterMine()
			trial.clearEntryAndHall()
			trial.clearDepths()
			before := trial.runtime.Snapshot().State
			oldEpoch, oldRevision := before["sceneEpoch"].(float64), before["scanRevision"].(float64)
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "teamWipe": false, "checkpointWipe": false})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("ordinary solo death interrupted codes despite checkpointWipe=false")
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("new recovery phase changed an undefined-field historical death")
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": solo, "teamWipe": !solo, "checkpointWipe": true})
			if trial.runtime.Snapshot().State["interrupted"] != true {
				t.Fatal("codes checkpoint had no matching interruption producer")
			}
			trial.send("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch + 1})
			state := trial.runtime.Snapshot().State
			for _, flag := range []string{"bunkerCleared", "entryCleared", "hallCleared", "depthsCleared"} {
				if state[flag] != true {
					t.Fatal("retry replenished an earned encounter", flag)
				}
			}
			if state["interrupted"] != false || state["codesScanned"] != false || state["scanRevision"] != oldRevision+1 {
				t.Fatal("codes retry reused a stale scanner or invented completion", state)
			}
			trial.scan("codes", map[string]any{"authorityRevision": oldRevision, "restartRevision": oldRevision})
			trial.phase("codes")
			trial.scan("codes", nil)
			trial.phase("mission_complete")
		})
	}
}
