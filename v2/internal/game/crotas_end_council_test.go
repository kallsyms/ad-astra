package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func advanceCrotasTestToCouncil(t *testing.T, g *game.Instance, start int64) {
	t.Helper()
	advanceCrotasTestToBridge(t, g, start)
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("council-approach/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start})
	send("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 2, "occupied": false, "atUnixMilli": start + 1000})
	send("raid.bridge.crossing", map[string]any{"epoch": 3, "sequence": 1, "count": 1, "all": true, "atUnixMilli": start + 2000})
	for _, index := range []int{31, 33, 35, 38, 40, 42, 37, 44, 51, 53} {
		for sequence, consumed := range []int{0, 1} {
			send("raid.bridge.squad", map[string]any{"epoch": 3, "index": index,
				"sequence": sequence + 1, "authorityGeneration": 1, "generation": 1,
				"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": 1 - sequence})
		}
	}
	send("raid.hall.start", map[string]any{"epoch": 4, "atUnixMilli": start + 3000})
	for side := range 2 {
		for sequence, consumed := range []int{0, 1} {
			send("raid.hall.shrieker", map[string]any{"epoch": 4, "side": side,
				"sequence": sequence + 1, "authorityGeneration": 1, "generation": 1,
				"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": 1 - sequence, "atUnixMilli": start + 4000})
		}
	}
	send("raid.hall.exit", map[string]any{"epoch": 4, "atUnixMilli": start + 5000})
	if g.Snapshot().State["phase"] != "council" || g.Snapshot().State["council"] == nil {
		t.Fatal("accepted Hall exit did not prepare Council")
	}
	if err := g.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestCrotasCouncilSideGatesReconnectAndBoundedCleanup(t *testing.T) {
	store := &definitionStore{}
	open := func() *game.Instance {
		t.Helper()
		g, err := game.OpenDefinition(t.Context(), "council", "owner", game.CrotasEndDefinition(false), store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	const start int64 = 1700000200000
	advanceCrotasTestToCouncil(t, g, start)
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("council/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	report := func(kind string, side, sequence, consumed, count int) {
		t.Helper()
		send("raid.council."+kind, map[string]any{"epoch": 5, "side": side, "sequence": sequence,
			"authorityGeneration": 1, "generation": 1,
			"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": count, "atUnixMilli": start + 10000})
	}
	defeat := func(kind string, side int) {
		t.Helper()
		report(kind, side, 1, 0, 0) // Initial empty quota is not exhausted.
		report(kind, side, 2, 0, 1)
		report(kind, side, 3, 1, 0)
	}
	council := func() map[string]any { return g.Snapshot().State["council"].(map[string]any) }
	countCommand := func(name string) int {
		count := 0
		for _, command := range g.Snapshot().Pending {
			if command.Type == "encounter.activate" && command.Objective == name {
				count++
			}
		}
		return count
	}
	send("raid.council.start", map[string]any{"epoch": 5, "atUnixMilli": start + 6000})
	defeat("shrieker", 0)
	if council()["unlocked"] == true || countCommand("council-shrieker-cleared-0") != 0 {
		t.Fatal("a Shrieker report before its Wizard defeat earned the gate")
	}
	report("wizard", 0, 1, 0, 1)
	report("wizard", 0, 2, 0, 0)
	if countCommand("council-shrieker-0") != 0 {
		t.Fatal("a filtered zero with unconsumed Wizard quota exposed a Shrieker")
	}
	report("wizard", 0, 3, 1, 0)
	defeat("shrieker", 0)
	defeat("shrieker", 1)
	if council()["unlocked"] == true || countCommand("council-shrieker-0") != 1 || countCommand("council-shrieker-1") != 0 {
		t.Fatal("side gates were conflated")
	}
	report("wizard", 1, 20, 0, 1)
	report("boss", 0, 20, 0, 1)
	send("raid.observation.restarted", map[string]any{"atUnixMilli": start + 11000})
	g = open()
	for _, kind := range []string{"wizard", "boss"} {
		send("raid.council."+kind, map[string]any{"epoch": 5, "side": 1, "sequence": 1,
			"authorityGeneration": 1, "generation": 0, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	if countCommand("council-shrieker-1") != 0 || council()["boss"].(map[string]any)["defeated"] == true {
		t.Fatal("reconnect accepted exhausted quota from an old generation")
	}
	report("wizard", 1, 2, 0, 1)
	report("wizard", 1, 3, 1, 0)
	defeat("shrieker", 1)
	if council()["unlocked"] != true || countCommand("council-vulnerable") != 1 || countCommand("council-barriers-open") != 1 {
		t.Fatal("both independently earned gates did not expose the boss")
	}
	report("boss", 0, 2, 0, 1)
	report("boss", 0, 3, 1, 0)
	if council()["boss"].(map[string]any)["defeated"] == true {
		t.Fatal("routing squad exhaustion counted as the fixed boss kill")
	}
	send("raid.council.boss", map[string]any{"epoch": 4, "killed": true, "atUnixMilli": start + 10000})
	if council()["boss"].(map[string]any)["defeated"] == true {
		t.Fatal("a previous attempt boss kill advanced Council")
	}
	send("raid.council.boss", map[string]any{"epoch": 5, "killed": true, "atUnixMilli": start + 10000})
	send("raid.council.boss", map[string]any{"epoch": 5, "killed": true, "atUnixMilli": start + 11000})
	deadline := council()["deadline"]
	if deadline == nil || g.Snapshot().State["phase"] != "council" {
		t.Fatal("boss defeat did not enter cleanup")
	}
	send("raid.council.elapsed", map[string]any{"epoch": 5, "stage": "song", "deadline": start + 156000, "atUnixMilli": start + 156000})
	if countCommand("council-boss-retire") != 1 || countCommand("council-song-start") != 0 {
		t.Fatal("boss defeat did not cancel pending song activation")
	}
	g = open()
	send("raid.council.elapsed", map[string]any{"epoch": 4, "stage": "cleanup", "deadline": deadline, "atUnixMilli": start + 200000})
	send("raid.council.elapsed", map[string]any{"epoch": 5, "stage": "cleanup", "deadline": deadline, "atUnixMilli": start + 10001})
	if g.Snapshot().State["phase"] != "council" {
		t.Fatal("stale or early cleanup delivery advanced the encounter")
	}
	send("raid.council.elapsed", map[string]any{"epoch": 5, "stage": "cleanup", "deadline": deadline, "atUnixMilli": start + 200000})
	if g.Snapshot().State["phase"] != "finale" || countCommand("council-cleared") != 1 || council()["deadline"] != nil {
		t.Fatal("unreachable remaining guards stranded the proven boss defeat")
	}
}

func TestCrotasCouncilWipeRetriesBothSidesWithoutOldDefeats(t *testing.T) {
	g, err := game.OpenDefinition(t.Context(), "council-retry", "owner", game.CrotasEndDefinition(false), nil)
	if err != nil {
		t.Fatal(err)
	}
	const start int64 = 1700000200000
	advanceCrotasTestToCouncil(t, g, start)
	for _, event := range []game.Event{
		{ID: "start", Type: "raid.council.start", Data: map[string]any{"epoch": 5, "atUnixMilli": start + 6000}},
		{ID: "left-present", Type: "raid.council.wizard", Data: map[string]any{"epoch": 5, "side": 0, "sequence": 1, "authorityGeneration": 1, "generation": 1,
			"quota": []int{1}, "consumedByTemplate": []int{0}, "referenceMatchedMemberCount": 1}},
		{ID: "left-dead", Type: "raid.council.wizard", Data: map[string]any{"epoch": 5, "side": 0, "sequence": 2, "authorityGeneration": 1, "generation": 1,
			"quota": []int{1}, "consumedByTemplate": []int{1}, "referenceMatchedMemberCount": 0}},
		{ID: "death", Type: "combat.report", Data: map[string]any{"kind": "death", "solo": true}},
		{ID: "retry", Type: "raid.checkpoint.retry", Data: map[string]any{"scene": "council", "epoch": 6}},
		{ID: "old-start", Type: "raid.council.start", Data: map[string]any{"epoch": 5, "atUnixMilli": start + 7000}},
	} {
		if err := g.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	state := g.Snapshot().State
	council := state["council"].(map[string]any)
	if state["interrupted"] != false || state["sceneEpoch"] != float64(6) || council["started"] != false || council["unlocked"] != false {
		t.Fatal("Council retry did not produce a fresh encounter", state)
	}
	for _, wizard := range council["wizards"].([]any) {
		if wizard.(map[string]any)["defeated"] == true {
			t.Fatal("an old Wizard defeat survived the wipe")
		}
	}
}

func TestCrotasCouncilSongScheduleSurvivesReconnectAndRetry(t *testing.T) {
	for _, hard := range []bool{false, true} {
		t.Run(fmt.Sprintf("hard=%t", hard), func(t *testing.T) {
			store := &definitionStore{}
			open := func() *game.Instance {
				t.Helper()
				g, err := game.OpenDefinition(t.Context(), "council-song", "owner", game.CrotasEndDefinition(hard), store)
				if err != nil {
					t.Fatal(err)
				}
				return g
			}
			g := open()
			const start int64 = 1700000200000
			advanceCrotasTestToCouncil(t, g, start)
			serial := 0
			send := func(kind string, data map[string]any) {
				t.Helper()
				serial++
				if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("song/%d", serial), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			count := func(name string) int {
				n := 0
				for _, c := range g.Snapshot().Pending {
					if c.Type == "encounter.activate" && c.Objective == name {
						n++
					}
				}
				return n
			}
			started := start + 6000
			deadline := started + 150000
			if hard {
				deadline = started + 90000
			}
			send("raid.council.start", map[string]any{"epoch": 5, "atUnixMilli": started})
			g = open()
			send("raid.observation.restarted", map[string]any{"atUnixMilli": started + 1000})
			send("raid.council.start", map[string]any{"epoch": 5, "atUnixMilli": started + 2000})
			elapsed := func(epoch int, at int64) {
				send("raid.council.elapsed", map[string]any{"epoch": epoch, "stage": "song", "deadline": deadline, "atUnixMilli": at})
			}
			elapsed(5, deadline-1)
			elapsed(4, deadline)
			if count("council-song-start") != 0 {
				t.Fatal("early or previous-attempt callback started song")
			}
			elapsed(5, deadline)
			elapsed(5, deadline+1)
			if count("council-song-start") != 1 {
				t.Fatal("reconnect changed deadline or repeated callback restarted song")
			}
			g = open()
			send("raid.observation.restarted", map[string]any{"atUnixMilli": deadline + 1000})
			if count("council-song-start") != 2 {
				t.Fatal("replacement observer did not restore active song")
			}
			send("combat.report", map[string]any{"kind": "death", "solo": true})
			send("raid.checkpoint.retry", map[string]any{"scene": "council", "epoch": 6})
			elapsed(5, deadline+2000)
			if count("council-boss-retire") != 1 || count("council-song-start") != 2 {
				t.Fatal("retry did not cancel song or accepted previous attempt deadline")
			}
		})
	}
}
