package game_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type wintersAudioHarness struct {
	t       *testing.T
	runtime *game.Instance
	store   *definitionStore
	serial  int
}

func newWintersAudioHarness(t *testing.T) *wintersAudioHarness {
	t.Helper()
	h := &wintersAudioHarness{t: t, store: &definitionStore{}}
	h.reopen()
	h.send("activity.ready", nil)
	return h
}

func (h *wintersAudioHarness) reopen() {
	h.t.Helper()
	var err error
	h.runtime, err = game.OpenDefinition(h.t.Context(), h.t.Name(), "guardian", game.WintersRunDefinition(), h.store)
	if err != nil {
		h.t.Fatal(err)
	}
}

func (h *wintersAudioHarness) send(kind string, data map[string]any) {
	h.t.Helper()
	h.serial++
	if data == nil {
		data = map[string]any{}
	}
	state := h.runtime.Snapshot().State
	for key, stateKey := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, supplied := data[key]; !supplied {
			data[key] = state[stateKey]
		}
	}
	if err := h.runtime.Dispatch(h.t.Context(), game.Event{ID: fmt.Sprint(h.serial), Type: kind, Data: data}); err != nil {
		h.t.Fatal(err)
	}
}

func (h *wintersAudioHarness) scene(name string) {
	h.send("strike.scene.ready", map[string]any{"id": name})
}

func (h *wintersAudioHarness) clear(name string) {
	h.send("strike.squad", map[string]any{"name": name, "sequence": h.serial + 1,
		"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
}

func (h *wintersAudioHarness) cueCount(name string) int {
	h.t.Helper()
	count := 0
	for _, command := range h.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "presentation/"+name {
			count++
		}
	}
	return count
}

func (h *wintersAudioHarness) clearDock() {
	for _, name := range []string{"sq_fallen01", "sq_fallen02", "sq_vex01", "sq_vex02"} {
		h.clear("dock:" + name)
	}
}

func (h *wintersAudioHarness) finishDefense() {
	for _, names := range [][]string{
		{"sq_wave01_minotaur", "sq_wave01_goblins01", "sq_wave01_goblins02"},
		{"sq_wave02_goblins01", "sq_wave02_goblins02", "sq_wave02_hobgoblins", "sq_wave02_snipers"},
		{"sq_wave03_hydra", "sq_wave03_harpies01", "sq_wave03_harpies02"},
	} {
		for _, name := range names {
			h.clear("dock:" + name)
		}
	}
}

func TestWintersRunAudioRequiresEarnedBoundariesAndDoesNotReplay(t *testing.T) {
	h := newWintersAudioHarness(t)
	h.scene("ash_coves")
	h.scene("arena")
	h.send("strike.trigger", map[string]any{"name": "summon"})
	if h.cueCount("comms") != 0 || h.cueCount("summon") != 0 {
		t.Fatal("unearned travel or trigger narrated a future stage")
	}
	h.scene("dock")
	h.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	if h.cueCount("breach") != 0 || h.cueCount("locked") != 0 {
		t.Fatal("terminal bypassed initial dock clear")
	}
	h.clearDock()
	if h.cueCount("breach") != 1 || h.runtime.Snapshot().State["phase"] != "terminal" {
		t.Fatal("earned dock clear omitted the breach line or terminal gate")
	}
	h.clearDock()
	h.send("strike.interaction", map[string]any{"name": "ghost_terminal", "epoch": -1})
	if h.cueCount("breach") != 1 || h.cueCount("locked") != 0 {
		t.Fatal("duplicate clear or stale interaction changed narration")
	}
	h.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	h.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	h.finishDefense()
	if h.cueCount("comms") != 0 || h.cueCount("open") != 1 {
		t.Fatal("defense terminal stacked travel narration with the open-door line")
	}
	h.reopen()
	h.send("strike.observation.restarted", nil)
	h.scene("ash_coves")
	h.scene("dock")
	h.scene("ash_coves")
	if h.cueCount("comms") != 1 || h.cueCount("breach") != 1 {
		t.Fatal("durable earned travel lost or repeated narration")
	}
	h.scene("arena")
	h.send("strike.trigger", map[string]any{"name": "summon", "epoch": -1})
	for _, name := range []string{"sq_vex", "sq_vex_snipers", "sq_fallen_init", "sq_ledge01", "sq_ledge02", "sq_ledge03", "sq_lower01"} {
		h.clear("arena:" + name)
	}
	if h.cueCount("summon") != 0 || h.runtime.Snapshot().State["phase"] != "summon" {
		t.Fatal("cohort clear substituted for owned summon occupancy")
	}
	h.send("strike.trigger", map[string]any{"name": "another-trigger"})
	h.send("strike.trigger", map[string]any{"name": "summon"})
	h.send("strike.trigger", map[string]any{"name": "summon"})
	if h.cueCount("summon") != 1 || h.runtime.Snapshot().State["phase"] != "aksor" {
		t.Fatal("earned summon warning absent, duplicated or changed boss admission")
	}
	h.reopen()
	h.send("strike.observation.restarted", nil)
	h.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
	state := h.runtime.Snapshot().State
	h.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	for _, name := range []string{"sq_vex", "sq_vex_snipers", "sq_fallen_init", "sq_ledge01", "sq_ledge02", "sq_ledge03", "sq_lower01"} {
		h.clear("arena:" + name)
	}
	h.send("strike.trigger", map[string]any{"name": "summon"})
	if h.cueCount("summon") != 1 || h.cueCount("cell") != 1 || h.runtime.Snapshot().State["phase"] != "aksor" {
		t.Fatal("checkpoint reconstruction repeated narrative or lost boss gate")
	}
}

func TestWintersRunAudioEarlyOccupancyWaitsForBothArenaCohorts(t *testing.T) {
	h := newWintersAudioHarness(t)
	h.scene("dock")
	h.clearDock()
	h.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	h.finishDefense()
	h.scene("arena")
	h.scene("ash_coves")
	if h.cueCount("comms") != 0 {
		t.Fatal("late backtracking invented the skipped earlier tunnel announcement")
	}
	h.scene("arena")
	h.send("strike.trigger", map[string]any{"name": "summon"})
	for _, name := range []string{"sq_vex", "sq_vex_snipers", "sq_fallen_init", "sq_ledge01", "sq_ledge02", "sq_ledge03"} {
		h.clear("arena:" + name)
	}
	if h.cueCount("summon") != 0 {
		t.Fatal("early occupancy bypassed the final required cohort")
	}
	h.clear("arena:sq_lower01")
	if h.cueCount("summon") != 1 || h.runtime.Snapshot().State["phase"] != "aksor" {
		t.Fatal("earned remembered occupancy failed to release Aksor exactly once")
	}
}

func TestWintersRunAudioLegacyTravelDoesNotInventCommsHistory(t *testing.T) {
	h := newWintersAudioHarness(t)
	h.scene("dock")
	h.clearDock()
	h.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	h.finishDefense()
	saved := h.runtime.Snapshot()
	delete(saved.State, "presentationCommsPending")
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	h.store.state = data
	h.reopen()
	h.scene("ash_coves")
	if h.cueCount("comms") != 0 || h.runtime.Snapshot().State["dockComplete"] != true {
		t.Fatal("old earned snapshot gained historical narration or lost door progress")
	}
}
