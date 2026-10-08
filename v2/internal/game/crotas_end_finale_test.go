package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func advanceCrotasTestToFinale(t *testing.T, g *game.Instance, start int64) {
	t.Helper()
	advanceCrotasTestToCouncil(t, g, start)
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("finale-approach/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("raid.council.start", map[string]any{"epoch": 5, "atUnixMilli": start + 6000})
	for _, kind := range []string{"wizard", "shrieker"} {
		sides := 2
		for side := 0; side < sides; side++ {
			for seq, consumed := range []int{0, 1} {
				send("raid.council."+kind, map[string]any{"epoch": 5, "side": side, "sequence": seq + 1, "authorityGeneration": 1, "generation": 1,
					"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": 1 - seq, "atUnixMilli": start + 7000})
			}
		}
	}
	send("raid.council.boss", map[string]any{"epoch": 5, "killed": true, "atUnixMilli": start + 7000})
	council := g.Snapshot().State["council"].(map[string]any)
	send("raid.council.elapsed", map[string]any{"epoch": 5, "deadline": council["deadline"], "stage": "cleanup", "atUnixMilli": start + 200000})
	if g.Snapshot().State["phase"] != "finale" || g.Snapshot().State["crota"] == nil {
		t.Fatal("Council completion did not prepare Finale")
	}
	if err := g.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestCrotasFinaleMovementOgresAndReconnect(t *testing.T) {
	store := &definitionStore{}
	open := func() *game.Instance {
		t.Helper()
		g, err := game.OpenDefinition(t.Context(), "finale", "owner", game.CrotasEndDefinition(false), store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	const start int64 = 1700000200000
	advanceCrotasTestToFinale(t, g, start)
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("finale/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	finale := func() map[string]any { return g.Snapshot().State["crota"].(map[string]any) }
	commands := func(name string) int {
		n := 0
		for _, c := range g.Snapshot().Pending {
			if c.Type == "encounter.activate" && c.Objective == name {
				n++
			}
		}
		return n
	}
	now := start + 201000
	gather := func(seq, count int, all bool) {
		send("raid.finale.gather", map[string]any{"epoch": 6, "sequence": seq, "count": count, "all": all, "atUnixMilli": now})
	}
	gather(1, 0, true)
	gather(2, 1, false)
	if commands("finale-spawn-9") != 0 {
		t.Fatal("empty or partial cohort summoned Crota")
	}
	gather(3, 1, true)
	gather(4, 1, true)
	if commands("finale-spawn-9") != 1 {
		t.Fatal("full cohort did not summon exactly once")
	}
	elapsed := func(at int64) {
		send("raid.finale.elapsed", map[string]any{"epoch": 6, "revision": finale()["revision"], "atUnixMilli": at})
	}
	elapsed(now + 7999)
	if finale()["stage"] != "summoning" {
		t.Fatal("early timer started combat")
	}
	now += 8000
	elapsed(now)
	if finale()["stage"] != "combat" || commands("finale-combat-normal") != 1 {
		t.Fatal("summon did not open normal combat")
	}
	// A filtered zero does not establish exhaustion; a replacement observer
	// must acknowledge the currently demanded generation.
	report := func(index, seq, consumed, count int) {
		send("raid.finale.squad", map[string]any{"epoch": 6, "index": index, "sequence": seq, "authorityGeneration": 1, "generation": 1,
			"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": count, "atUnixMilli": now})
	}
	report(9, 1, 0, 1)
	report(9, 2, 0, 0)
	send("raid.observation.restarted", map[string]any{"atUnixMilli": now})
	g = open()
	send("raid.finale.squad", map[string]any{"epoch": 6, "index": 9, "sequence": 1,
		"authorityGeneration": 1, "generation": 0, "quota": []int{1}, "consumedByTemplate": []int{1}, "atUnixMilli": now})
	if g.Snapshot().State["phase"] != "finale" {
		t.Fatal("unconsumed quota or stale generation was mistaken for boss completion")
	}
	// Center -> right -> center -> left. Retargets must never summon a new boss.
	for _, position := range []int{1, 0, 2} {
		now += 60000
		elapsed(now)
		if commands(fmt.Sprintf("finale-position-%d", position)) != 1 {
			t.Fatal("missing movement", position)
		}
	}
	if commands("finale-spawn-9") != 1 || commands("finale-spawn-27") != 1 || commands("finale-spawn-29") != 1 {
		t.Fatal("movement restarted boss or did not start paired Ogres")
	}
	defeat := func(index int) { report(index, 1, 0, 1); report(index, 2, 1, 0) }
	defeat(11)
	now += 60000
	elapsed(now)
	if commands("finale-spawn-11") != 1 {
		t.Fatal("Swordbearer replaced while Ogres remained")
	}
	defeat(27)
	if commands("finale-spawn-11") != 1 {
		t.Fatal("one Ogre defeat released Swordbearer")
	}
	defeat(29)
	if commands("finale-spawn-11") != 2 {
		t.Fatal("both Ogre defeats stranded next sword")
	}
	report(9, 2, 0, 1)
	report(9, 3, 1, 0)
	if g.Snapshot().State["phase"] != "finale" {
		t.Fatal("routing squad exhaustion completed fixed boss")
	}
	send("raid.finale.boss", map[string]any{"epoch": 6, "killed": true, "atUnixMilli": now})
	if g.Snapshot().State["phase"] != "mission_complete" || commands("finale-clear") != 1 {
		t.Fatal("terminal boss death did not complete raid")
	}
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	results := 0
	for _, c := range g.Snapshot().Pending {
		if c.Type == "activity.results" {
			results++
		}
	}
	if results != 1 || g.Snapshot().State["phase"] != "postgame" {
		t.Fatal("results handoff did not occur exactly once")
	}
}

func TestCrotasFinaleRetryDiscardsOldSummonDeadline(t *testing.T) {
	g, err := game.OpenDefinition(t.Context(), "finale-retry", "owner", game.CrotasEndDefinition(true), nil)
	if err != nil {
		t.Fatal(err)
	}
	const start int64 = 1700000200000
	advanceCrotasTestToFinale(t, g, start)
	for i, e := range []game.Event{
		{Type: "raid.finale.gather", Data: map[string]any{"epoch": 6, "sequence": 1, "count": 1, "all": true, "atUnixMilli": start + 201000}},
		{Type: "combat.report", Data: map[string]any{"kind": "death", "solo": true}},
		{Type: "raid.checkpoint.retry", Data: map[string]any{"scene": "finale", "epoch": 7}},
		{Type: "raid.finale.elapsed", Data: map[string]any{"epoch": 6, "revision": 1, "atUnixMilli": start + 300000}},
	} {
		e.ID = fmt.Sprint("retry/", i)
		if err := g.Dispatch(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	state := g.Snapshot().State
	finale := state["crota"].(map[string]any)
	if state["interrupted"] != false || state["sceneEpoch"] != float64(7) || finale["stage"] != "waiting" || finale["deadline"] != nil {
		t.Fatal("old summon escaped checkpoint retry", state)
	}
}
