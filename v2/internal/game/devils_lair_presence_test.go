package game_test

import "testing"

func TestDevilsLairRefineryFStateThreePresence(t *testing.T) {
	h := newStrike(t, nil)
	h.startRefinery()
	a, b := strikeStages[0][0], strikeStages[0][1]
	report := func(name string, sequence, state int) {
		h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": name, "sequence": sequence, "state": state})
	}
	// Exact changed-state sequence from live F; no raw4 exists for fallen01a.
	report(a, 1, 1)
	report(b, 1, 1)
	report(b, 45, 3)
	report(a, 47, 3)
	report(b, 64, 4)
	report(b, 118, 2)
	h.stage("1a")
	report(a, 155, 2)
	h.stage("1b")
	report(a, 155, 2)
	if countStrike(h.i, "encounter.activate", "devils_lair_refinery_1b") != 1 {
		t.Fatal("subwave activation duplicated")
	}
}

func TestDevilsLairRefineryThreeRetainsScopeAndInterruptionGuards(t *testing.T) {
	for _, mode := range []string{"before-stage", "wrong-epoch", "wrong-scene", "stale", "during-death"} {
		t.Run(mode, func(t *testing.T) {
			h := newStrike(t, nil)
			h.send("activity.ready", nil)
			h.arrival("refinery", 1)
			a, b := strikeStages[0][0], strikeStages[0][1]
			event := map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": 10, "state": 3}
			if mode == "before-stage" {
				h.send("strike.squad.state", event)
			}
			h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 1})
			switch mode {
			case "wrong-epoch":
				event["epoch"] = 2
			case "wrong-scene":
				event["scene"] = "blast"
			case "stale":
				h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": 11, "state": 1})
			case "during-death":
				h.send("combat.report", map[string]any{"kind": "death"})
			}
			if mode != "before-stage" {
				h.send("strike.squad.state", event)
			}
			if mode == "during-death" {
				h.send("player.respawned", map[string]any{"scene": "refinery", "epoch": 1})
			}
			h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": 12, "state": 2})
			h.clear(b)
			h.stage("1a")
			h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": 13, "state": 3})
			h.stage("1a")
			h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": a, "sequence": 14, "state": 2})
			h.stage("1b")
		})
	}
}

func TestDevilsLairStateThreeDoesNotCompleteWalker(t *testing.T) {
	h := newStrike(t, nil)
	h.startRefinery()
	h.refinery()
	h.arrival("blast", 2)
	h.state("sq_tank", 3)
	h.state("sq_tank", 2)
	h.phase("walker")
	h.clear("sq_tank")
	h.phase("reach_lair")
}
