package bap

import (
	"testing"
)

func shrineOryxAVGhost(t *testing.T, owners ...uint64) *shrineOryxAVTrial {
	t.Helper()
	trial := newShrineOryxAVTrial(t, owners...)
	trial.start(t)
	trial.enter(t, "gatehouse", 96)
	trial.destroy(t, "frigoris")
	trial.enter(t, "shrine", 72)
	trial.send(t, "strike.trigger", map[string]any{"name": "shrine-approach"})
	trial.clear(t, "sq_chamber_trooper_a", []int{1, 1, 1})
	trial.clear(t, "sq_chamber_trooper_b", []int{1, 1, 1})
	if trial.activity.game.Snapshot().State["phase"] != "weaken-shrine" {
		t.Fatal("fixture did not earn Ghost prompt")
	}
	return trial
}
