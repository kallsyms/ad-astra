package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestUndyingMindMusicRefreshSurvivesVMReopen(t *testing.T) {
	store := &definitionStore{}
	definition := game.UndyingMindDefinition()
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, store)
	if err != nil {
		t.Fatal(err)
	}
	h := &undyingTrial{t: t, runtime: runtime}
	h.send("activity.created", nil)
	h.send("activity.ready", nil)
	h.send("strike.scene.ready", map[string]any{"id": "lower"})
	for _, groups := range [][]string{
		{"sq_harpy_right", "sq_harpy_left", "sq_sniper_right", "sq_sniper_left"},
		{"wave_1_back._squad[0]", "wave_1_front._squad[0]", "wave_1_front_1._squad[0]"},
		{"wave_2_front._squad[0]", "wave_2_top._squad[0]", "wave_2_top_1._squad[0]", "wave_2_harpy1._squad[0]", "wave_2_harpy2._squad[0]"},
		{"wave_3_back._squad[0]", "wave_boss._squad[0]", "wave_3_harpy1._squad[0]", "wave_3_harpy2._squad[0]"},
	} {
		h.clear(groups...)
	}
	h.send("strike.scene.ready", map[string]any{"id": "upper"})
	before := h.runtime.Snapshot()
	h.runtime, err = game.OpenDefinition(t.Context(), before.ID, before.Owner, definition, store)
	if err != nil {
		t.Fatal(err)
	}
	h.send("strike.observation.restarted", nil)
	after := h.runtime.Snapshot()
	if after.State["scene"] != "upper" || after.State["phase"] != "upper-residents" || after.State["lowerCleared"] != true {
		t.Fatal("VM reopen lost the earned ascent music prerequisites", after.State)
	}
	refresh := 0
	for _, command := range after.Pending[len(before.Pending):] {
		if command.Type == "encounter.activate" && command.Objective == "music-state" {
			refresh++
		}
	}
	if refresh != 1 {
		t.Fatal("reopened VM did not request one ordinary music-state refresh", refresh)
	}
}
