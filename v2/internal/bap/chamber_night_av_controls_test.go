package bap

import (
	"testing"
)

func chamberNightAVTemple(t *testing.T, owners ...uint64) *chamberNightAVTrial {
	t.Helper()
	trial := newChamberNightAVTrial(t, owners...)
	trial.start(t)
	trial.enter(t, "hellmouth", 16)
	for _, name := range []string{"crack-a", "crack-b"} {
		trial.send(t, "strike.interaction", map[string]any{"name": name})
	}
	trial.enter(t, "temple", 24)
	return trial
}

func chamberNightAVGrave(t *testing.T, owners ...uint64) *chamberNightAVTrial {
	t.Helper()
	trial := chamberNightAVTemple(t, owners...)
	trial.send(t, "strike.trigger", map[string]any{"name": "gate-approach"})
	trial.gateMovie(t)
	trial.enter(t, "grave", 88)
	return trial
}
