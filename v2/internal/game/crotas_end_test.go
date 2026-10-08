package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasEntranceStartsOnceAcrossReadinessAndReopen(t *testing.T) {
	for _, earlyPlate := range []bool{false, true} {
		t.Run(fmt.Sprintf("plate_before_ready=%v", earlyPlate), func(t *testing.T) {
			ctx := t.Context()
			store := &definitionStore{}
			open := func() *game.Instance {
				t.Helper()
				g, err := game.OpenDefinition(ctx, "raid", "owner", game.CrotasEndDefinition(false), store)
				if err != nil {
					t.Fatal(err)
				}
				return g
			}
			g := open()
			send := func(id, kind string) {
				t.Helper()
				if err := g.Dispatch(ctx, game.Event{ID: id, Type: kind}); err != nil {
					t.Fatal(err)
				}
			}
			send("created", "activity.created")
			if earlyPlate {
				send("plate", "raid.entrance.activated")
				if len(g.Snapshot().Pending) != 0 {
					t.Fatal("bridge published before startup readiness")
				}
			}
			send("ready", "activity.ready")
			send("plate", "raid.entrance.activated")
			g = open()
			send("another-entry", "raid.entrance.activated")
			send("another-ready", "activity.ready")
			commands := g.Snapshot().Pending
			if len(commands) != 2 || commands[0].Type != "objective.activate" || commands[1].Type != "encounter.activate" {
				t.Fatalf("expected one objective and one bridge sequence, got %+v", commands)
			}
			if g.Snapshot().State["phase"] != "hellmouth-descent" {
				t.Fatal("stepping on the plate completed the descent")
			}
		})
	}
}

func TestCrotasDescentRequiresActivationAndDoesNotRepeat(t *testing.T) {
	ctx := t.Context()
	g, err := game.OpenDefinition(ctx, "raid", "owner", game.CrotasEndDefinition(false), nil)
	if err != nil {
		t.Fatal(err)
	}
	send := func(id, kind string) {
		t.Helper()
		if err := g.Dispatch(ctx, game.Event{ID: id, Type: kind}); err != nil {
			t.Fatal(err)
		}
	}
	send("created", "activity.created")
	send("ready", "activity.ready")
	send("early-descent", "raid.entrance.descended")
	if g.Snapshot().State["phase"] != "hellmouth-descent" {
		t.Fatal("unactivated entrance advanced the raid")
	}
	send("plate", "raid.entrance.activated")
	send("descent", "raid.entrance.descended")
	send("another-descent", "raid.entrance.descended")
	snapshot := g.Snapshot()
	if snapshot.State["phase"] != "abyss" {
		t.Fatal("entering the pit did not activate the Abyss")
	}
	if len(snapshot.Pending) != 4 || snapshot.Pending[2].Type != "objective.complete" || snapshot.Pending[3].Objective != "abyss" {
		t.Fatalf("unexpected descent commands: %+v", snapshot.Pending)
	}
}

func TestCrotasAbyssReplenishmentRequiresQuotaExhaustion(t *testing.T) {
	ctx := t.Context()
	store := &definitionStore{}
	open := func() *game.Instance {
		t.Helper()
		g, err := game.OpenDefinition(ctx, "raid", "owner", game.CrotasEndDefinition(false), store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := g.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	waves := func() int {
		count := 0
		for _, command := range g.Snapshot().Pending {
			if command.Type == "encounter.activate" && command.Objective != "hellmouth-bridge" {
				count++
			}
		}
		return count
	}
	send("created", "activity.created", nil)
	send("early-abyss", "raid.abyss.entered", nil)
	if waves() != 0 {
		t.Fatal("Abyss spawned before descent")
	}
	send("ready", "activity.ready", nil)
	send("plate", "raid.entrance.activated", nil)
	send("descent", "raid.entrance.descended", nil)
	send("entered", "raid.abyss.entered", nil)
	send("entered-again", "raid.abyss.entered", nil)
	if waves() != 4 {
		t.Fatal("entering the Abyss did not start exactly four roaming groups")
	}
	report := func(id string, sequence, consumed int, count any) {
		data := map[string]any{"group": 0, "sequence": sequence, "authorityGeneration": 1, "generation": 1,
			"quota": []int{1}, "consumedByTemplate": []int{consumed}}
		if count != nil {
			data["referenceMatchedMemberCount"] = count
		}
		send(id, "raid.abyss.squad", data)
	}
	report("initial-empty", 1, 0, 0)
	report("sparse-active", 2, 0, nil)
	report("sparse-empty", 3, 0, nil)
	if waves() != 4 {
		t.Fatal("empty or sparse reports replenished unconsumed quota")
	}
	report("populated", 4, 0, 6)
	g = open()
	report("stale-clear", 3, 1, 0)
	report("unconsumed", 5, 0, nil)
	if waves() != 4 {
		t.Fatal("stale or unconsumed quota replenished the group")
	}
	report("depleted", 6, 1, 0)
	report("repeat-empty", 7, 1, 0)
	if waves() != 5 {
		t.Fatal("confirmed depletion must replenish exactly once across reopening")
	}
	if g.Snapshot().State["phase"] != "abyss" {
		t.Fatal("roaming kills must not complete the Abyss")
	}
}

func TestCrotasAbyssRoutingDoesNotRegressAcrossReopen(t *testing.T) {
	ctx := t.Context()
	store := &definitionStore{}
	open := func() *game.Instance {
		t.Helper()
		g, err := game.OpenDefinition(ctx, "raid", "owner", game.CrotasEndDefinition(false), store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := g.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("created", "activity.created", nil)
	send("early", "raid.abyss.region", map[string]any{"region": "upper"})
	for _, kind := range []string{"activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
		send(kind, kind, nil)
	}
	send("middle", "raid.abyss.region", map[string]any{"region": "middle"})
	g = open()
	send("upper", "raid.abyss.region", map[string]any{"region": "upper"})
	send("trailing-player", "raid.abyss.region", map[string]any{"region": "middle"})
	send("duplicate", "raid.abyss.region", map[string]any{"region": "upper"})
	send("invalid", "raid.abyss.region", map[string]any{"region": "finale"})
	var routes []string
	knightWaves := 0
	for _, command := range g.Snapshot().Pending {
		if command.Objective == "abyss-maze-knights" {
			knightWaves++
		}
		if command.Objective == "abyss-grid-middle" || command.Objective == "abyss-grid-upper" {
			routes = append(routes, command.Objective)
		}
	}
	if len(routes) != 2 || routes[0] != "abyss-grid-middle" || routes[1] != "abyss-grid-upper" || g.Snapshot().State["abyssRegion"] != "upper" {
		t.Fatalf("routing regressed or repeated: routes=%v state=%+v", routes, g.Snapshot().State)
	}
	if knightWaves != 1 {
		t.Fatalf("maze Knights must start once across regions, reopen and trailing contacts; got %d", knightWaves)
	}
}

func TestCrotasAbyssDefenseSurvivesReopenAndRequiresFinishedCrossing(t *testing.T) {
	ctx := t.Context()
	store := &definitionStore{}
	open := func() *game.Instance {
		t.Helper()
		g, err := game.OpenDefinition(ctx, "raid", "owner", game.CrotasEndDefinition(false), store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := g.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
		send(kind, kind, nil)
	}
	const start = int64(1700000000000)
	send("bridge-before-crossing", "raid.bridge.plate", map[string]any{"epoch": g.Snapshot().State["sceneEpoch"], "side": "near", "occupied": true, "sequence": 1, "atUnixMilli": start})
	send("unstarted-exit", "raid.abyss.exited", nil)
	send("invalid-time", "raid.abyss.plate", map[string]any{"atUnixMilli": -1})
	send("plate", "raid.abyss.plate", map[string]any{"atUnixMilli": start})
	send("defense-populated", "raid.abyss.defense-squad", map[string]any{"group": "thrall", "sequence": 1, "authorityGeneration": 1, "generation": 1,
		"quota": []int{1}, "consumedByTemplate": []int{0}, "referenceMatchedMemberCount": 6})
	g = open()
	send("defense-cleared", "raid.abyss.defense-squad", map[string]any{"group": "thrall", "sequence": 2, "authorityGeneration": 1, "generation": 1,
		"quota": []int{1}, "consumedByTemplate": []int{1}, "referenceMatchedMemberCount": 0})
	send("defense-still-empty", "raid.abyss.defense-squad", map[string]any{"group": "thrall", "sequence": 3, "authorityGeneration": 1, "generation": 1,
		"quota": []int{1}, "consumedByTemplate": []int{1}, "referenceMatchedMemberCount": 0})
	send("plate-again", "raid.abyss.plate", map[string]any{"atUnixMilli": start + 5000})
	send("early-exit", "raid.abyss.exited", nil)
	send("early-timer", "raid.abyss.elapsed", map[string]any{"epoch": 2, "stage": 0, "atUnixMilli": start + 19999})
	if g.Snapshot().State["phase"] != "abyss" {
		t.Fatal("crossing before construction finished advanced the raid")
	}
	finale := g.Snapshot().State["abyssFinale"].(map[string]any)
	if finale["stage"] != float64(0) || finale["deadline"] != float64(start+20000) {
		t.Fatalf("early timer or repeated plate changed the original deadline: %+v", finale)
	}
	// The plate need not remain occupied. No further player input is required
	// for bridge construction, including when callbacks arrive late.
	for stage := 0; stage < 6; stage++ {
		send(fmt.Sprintf("elapsed-%d", stage), "raid.abyss.elapsed", map[string]any{
			"epoch": 2, "stage": stage, "atUnixMilli": start + 130000,
		})
	}
	send("stale-timer", "raid.abyss.elapsed", map[string]any{"epoch": 2, "stage": 0, "atUnixMilli": start + 130000})
	send("bridge-still-moving", "raid.abyss.elapsed", map[string]any{"epoch": 2, "stage": 6, "atUnixMilli": start + 132999})
	send("moving-exit", "raid.abyss.exited", nil)
	if g.Snapshot().State["phase"] != "abyss" {
		t.Fatal("last bridge segment's travel interval was skipped")
	}
	g = open()
	send("bridge-ready", "raid.abyss.elapsed", map[string]any{"epoch": 2, "stage": 6, "atUnixMilli": start + 133000})
	send("finished-population", "raid.abyss.defense-squad", map[string]any{"group": "thrall", "sequence": 4, "authorityGeneration": 1, "generation": 1,
		"quota": []int{1}, "consumedByTemplate": []int{0}, "referenceMatchedMemberCount": 6})
	send("finished-clear", "raid.abyss.defense-squad", map[string]any{"group": "thrall", "sequence": 5, "authorityGeneration": 1, "generation": 1,
		"quota": []int{1}, "consumedByTemplate": []int{1}, "referenceMatchedMemberCount": 0})
	if g.Snapshot().State["phase"] != "abyss" {
		t.Fatal("building the bridge completed the encounter without crossing")
	}
	send("crossed", "raid.abyss.exited", nil)
	send("crossed-again", "raid.abyss.exited", nil)
	send("late-timer", "raid.abyss.elapsed", map[string]any{"epoch": 2, "stage": 6, "atUnixMilli": start + 150000})
	if g.Snapshot().State["phase"] != "bridge" {
		t.Fatal("crossing the completed bridge did not select the Dark Lens phase")
	}
	g = open()
	if state := g.Snapshot().State; state["scene"] != "bridge" || state["sceneEpoch"] != float64(3) {
		t.Fatalf("completed crossing retained the Abyss attempt after reopening: %+v", state)
	}
	if g.Snapshot().State["bridgeStarted"] == true {
		t.Fatal("the next encounter started before its plate was occupied")
	}
	send("bridge-plate", "raid.bridge.plate", map[string]any{"epoch": g.Snapshot().State["sceneEpoch"], "side": "near", "occupied": true, "sequence": 1, "atUnixMilli": start + 160000})
	g = open()
	send("bridge-plate-again", "raid.bridge.plate", map[string]any{"epoch": g.Snapshot().State["sceneEpoch"], "side": "near", "occupied": true, "sequence": 2, "atUnixMilli": start + 160000})
	counts := map[string]int{}
	for _, command := range g.Snapshot().Pending {
		counts[command.Type+"/"+command.Objective]++
	}
	for _, command := range []string{"abyss-defense", "abyss-ogres", "abyss-path-clear",
		"abyss-bridge-segment-0", "abyss-bridge-segment-1", "abyss-bridge-segment-2", "abyss-bridge-segment-3",
		"abyss-bridge-segment-4", "abyss-bridge-segment-5", "abyss-bridge-segment-6"} {
		if counts["encounter.activate/"+command] != 1 {
			t.Fatalf("%s was skipped or repeated: %+v", command, counts)
		}
	}
	if counts["objective.complete/abyss"] != 1 || counts["objective.activate/bridge"] != 1 || counts["encounter.activate/bridge-travel"] != 1 {
		t.Fatalf("crossing repeated phase completion: %+v", counts)
	}
	if counts["encounter.activate/abyss-defense-thrall"] != 1 {
		t.Fatalf("defense replenishment repeated without population or after completion: %+v", counts)
	}
	if counts["encounter.activate/bridge-opening"] != 1 {
		t.Fatalf("bridge population restarted after reopening or repeated plate contact: %+v", counts)
	}
}

func TestCrotasSoloRetryResetsEncounterAndPreservesStatistics(t *testing.T) {
	ctx := t.Context()
	store := &definitionStore{}
	open := func() *game.Instance {
		t.Helper()
		g, err := game.OpenDefinition(ctx, "raid-retry", "owner", game.CrotasEndDefinition(false), store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := g.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
		send(kind, kind, nil)
	}
	send("kill", "combat.report", map[string]any{"kind": "kill", "precision": true})
	send("kill", "combat.report", map[string]any{"kind": "kill", "precision": true})
	send("party-death", "combat.report", map[string]any{"kind": "death", "solo": false})
	if g.Snapshot().State["interrupted"] != false {
		t.Fatal("one party death interrupted the raid")
	}
	send("upper", "raid.abyss.region", map[string]any{"region": "upper"})
	send("plate", "raid.abyss.plate", map[string]any{"atUnixMilli": 100000})
	send("death", "combat.report", map[string]any{"kind": "death", "solo": true})
	send("interrupted-timer", "raid.abyss.elapsed", map[string]any{"epoch": 2, "stage": 0, "atUnixMilli": 120000})
	if g.Snapshot().State["abyssFinale"].(map[string]any)["stage"] != float64(0) {
		t.Fatal("defense advanced while dead")
	}
	g = open()
	for _, data := range []map[string]any{{"scene": "abyss", "epoch": 2}, {"scene": "bridge", "epoch": 3}} {
		send(fmt.Sprint(data), "raid.checkpoint.retry", data)
		if g.Snapshot().State["interrupted"] != true {
			t.Fatal("invalid retry resumed encounter")
		}
	}
	send("retry", "raid.checkpoint.retry", map[string]any{"scene": "abyss", "epoch": 3})
	send("retry", "raid.checkpoint.retry", map[string]any{"scene": "abyss", "epoch": 3})
	state := g.Snapshot().State
	if state["sceneEpoch"] != float64(3) || state["interrupted"] != false || state["abyssRegion"] != "lower" || state["abyssFinale"].(map[string]any)["stage"] != float64(-1) {
		t.Fatalf("retry did not reset encounter: %+v", state)
	}
	stats := state["stats"].(map[string]any)
	if stats["kills"] != float64(1) || stats["precision"] != float64(1) || stats["deaths"] != float64(2) {
		t.Fatalf("statistics lost or duplicated: %+v", stats)
	}
	send("new-plate", "raid.abyss.plate", map[string]any{"atUnixMilli": 200000})
	send("old-timer", "raid.abyss.elapsed", map[string]any{"epoch": 2, "stage": 0, "atUnixMilli": 220000})
	if g.Snapshot().State["abyssFinale"].(map[string]any)["stage"] != float64(0) {
		t.Fatal("old attempt advanced new defense")
	}
	send("new-timer", "raid.abyss.elapsed", map[string]any{"epoch": 3, "stage": 0, "atUnixMilli": 220000})
	if g.Snapshot().State["abyssFinale"].(map[string]any)["stage"] != float64(1) {
		t.Fatal("new defense did not advance")
	}
}
