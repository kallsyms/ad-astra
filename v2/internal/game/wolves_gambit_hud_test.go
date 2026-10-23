package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWolvesGambitHUDPublishesOnlyNewQualifiedOracleProgress(t *testing.T) {
	run, send := wolvesOracleTrial(t)
	drain := func() {
		t.Helper()
		if err := run.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	drain()
	wolvesObject(send, "oracle-do", 1, map[string]any{"boundDead": false, "hasLiveEntity": true})
	if len(run.Snapshot().Pending) != 0 {
		t.Fatal("ordinary live sample republished the heading")
	}
	wolvesObject(send, "oracle-do", 2, nil)
	state := run.Snapshot()
	if len(state.Pending) != 4 || state.Pending[0].Type != "encounter.activate" || state.Pending[0].Objective != "presentation/oracle_2_dialog" ||
		state.Pending[1].Type != "encounter.activate" || state.Pending[1].Objective != "oracle-advance" ||
		state.Pending[2].Type != "objective.activate" || state.Pending[2].Objective != "current" ||
		state.Pending[3].Type != "encounter.activate" || state.Pending[3].Objective != "current" ||
		state.State["oracleDead"].(map[string]any)["oracle-do"] != true {
		t.Fatal("first genuine terminal did not publish Oracle progress", state)
	}
	drain()
	wolvesObject(send, "oracle-do", 2, nil)
	wolvesObject(send, "oracle-do", 3, nil)
	wolvesObject(send, "oracle-ti", 1, map[string]any{"generation": 0})
	wolvesObject(send, "oracle-ti", 2, map[string]any{"observationEpoch": -1})
	if len(run.Snapshot().Pending) != 0 || len(run.Snapshot().State["oracleDead"].(map[string]any)) != 1 {
		t.Fatal("duplicate or stale terminal repeated the heading/count")
	}
	before := run.Snapshot().State
	deadline := before["oracleWindowDeadline"].(float64)
	send("strike.oracle.window.elapsed", map[string]any{"deadline": deadline,
		"revision": before["oracleWindowRevision"], "atUnixMilli": deadline})
	if state := run.Snapshot().State; state["phase"] != "oracle-approach" || len(state["oracleDead"].(map[string]any)) != 0 {
		t.Fatal("expired round retained earned presentation count", state)
	}
	drain()
	send("strike.trigger", map[string]any{"name": "oracle-arrival", "atUnixMilli": 2_000_000})
	drain()
	wolvesObject(send, "oracle-do", 1, map[string]any{"generation": 2, "authorityGeneration": 2, "atUnixMilli": 2_000_100})
	if state := run.Snapshot(); len(state.Pending) != 3 ||
		state.Pending[0].Type != "encounter.activate" || state.Pending[0].Objective != "oracle-advance" ||
		state.Pending[1].Type != "objective.activate" || state.Pending[1].Objective != "current" ||
		state.Pending[2].Type != "encounter.activate" || state.Pending[2].Objective != "current" ||
		len(state.State["oracleDead"].(map[string]any)) != 1 {
		t.Fatal("fresh round did not publish its own first current-generation terminal", state)
	}
}
