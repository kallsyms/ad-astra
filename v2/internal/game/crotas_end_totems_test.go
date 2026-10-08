package game_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasTotemSuppressionExpiryAndRetry(t *testing.T) {
	store := &definitionStore{}
	open := func() *game.Instance {
		t.Helper()
		g, err := game.OpenDefinition(t.Context(), "totems", "owner", game.CrotasEndDefinition(false), store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	const start int64 = 1700000200000
	advanceCrotasTestToBridge(t, g, start)
	next := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		next++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(next), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	bridge := func() map[string]any { return g.Snapshot().State["lensBridge"].(map[string]any) }
	plate := func(sequence int, occupied bool, elapsed int64) {
		send("raid.bridge.plate", map[string]any{"epoch": g.Snapshot().State["sceneEpoch"], "side": "near", "sequence": sequence, "occupied": occupied, "atUnixMilli": start + elapsed})
	}
	totem := func(index, epoch, sequence int, occupied bool, elapsed int64) {
		send("raid.bridge.totem", map[string]any{"index": index, "epoch": epoch, "sequence": sequence, "occupied": occupied, "atUnixMilli": start + elapsed})
	}
	elapsed := func(at int64) {
		send("raid.bridge.elapsed", map[string]any{"epoch": g.Snapshot().State["sceneEpoch"], "revision": bridge()["revision"], "atUnixMilli": start + at})
	}
	wipes := func() []string {
		var names []string
		for _, cmd := range g.Snapshot().Pending {
			if strings.HasPrefix(cmd.Objective, "bridge-totem-wipe-") {
				names = append(names, cmd.Objective)
			}
		}
		return names
	}
	plate(1, true, 0)
	plate(2, false, 9000)
	elapsed(11000)
	if len(wipes()) != 0 {
		t.Fatal("leaving the center plate did not cancel charge")
	}
	for index := range 2 {
		totem(index, 3, 1, true, 12000)
	}
	plate(3, true, 12000)
	elapsed(42000)
	if len(wipes()) != 0 || bridge()["segments"] != float64(7) {
		t.Fatal("occupied near totems did not protect construction or idle far totems charged")
	}
	totem(0, 3, 2, false, 43000)
	g = open()
	totem(0, 2, 3, true, 44000)  // Wrong attempt must not suppress a live charge.
	totem(0, 3, 1, true, 45000)  // Old occupancy must not suppress it either.
	totem(0, 3, 3, false, 46000) // Repeated absence must not extend the deadline.
	elapsed(52999)
	if len(wipes()) != 0 {
		t.Fatal("totem fired before its full charge interval")
	}
	elapsed(53000)
	elapsed(60000)
	plate(4, false, 60001)
	if got := wipes(); len(got) != 1 || got[0] != "bridge-totem-wipe-0" || bridge()["deadline"] != nil {
		t.Fatalf("unopposed totem did not fire exactly once after reopen: %v", got)
	}
	if g.Snapshot().State["interrupted"] == true {
		t.Fatal("policy fabricated a death instead of waiting for native damage")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("player.respawned", map[string]any{"scene": "bridge", "epoch": 3})
	if g.Snapshot().State["interrupted"] != true || g.Snapshot().State["checkpointRequired"] != true {
		t.Fatal("individual resurrection cancelled a terminal encounter reset")
	}
	send("raid.checkpoint.retry", map[string]any{"scene": "bridge", "epoch": 4})
	if g.Snapshot().State["checkpointRequired"] != false {
		t.Fatal("fresh checkpoint admission retained the terminal wipe")
	}
	send("raid.bridge.plate", map[string]any{
		"epoch": 3, "side": "near", "sequence": 20, "occupied": true, "atUnixMilli": start + 69999,
	})
	if g.Snapshot().State["bridgeStarted"] == true || bridge()["deadline"] != nil {
		t.Fatal("previous attempt's plate contact restarted the reset bridge")
	}
	plate(1, true, 70000)
	elapsed(80000)
	if len(wipes()) != 2 {
		t.Fatal("checkpoint retained the previous attempt's totem suppression or wipe latch")
	}
}

func TestCrotasFarTotemsRemainActiveAfterNearPlateRelease(t *testing.T) {
	g, err := game.OpenDefinition(t.Context(), "far-totems", "owner", game.CrotasEndDefinition(false), &definitionStore{})
	if err != nil {
		t.Fatal(err)
	}
	const start int64 = 1700000200000
	advanceCrotasTestToBridge(t, g, start)
	next := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		next++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(next), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	for _, index := range []int{0, 1, 3} {
		send("raid.bridge.totem", map[string]any{"epoch": 3, "index": index, "sequence": 1, "occupied": true, "atUnixMilli": start})
	}
	send("raid.bridge.plate", map[string]any{"epoch": g.Snapshot().State["sceneEpoch"], "side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start})
	send("raid.bridge.plate", map[string]any{"epoch": g.Snapshot().State["sceneEpoch"], "side": "far", "sequence": 1, "occupied": true, "atUnixMilli": start + 100})
	send("raid.bridge.plate", map[string]any{"epoch": g.Snapshot().State["sceneEpoch"], "side": "near", "sequence": 2, "occupied": false, "atUnixMilli": start + 200})
	bridge := g.Snapshot().State["lensBridge"].(map[string]any)
	// The timer arrives very late. It must neither miss the far-side wipe
	// nor build segments for time after that wipe became due.
	send("raid.bridge.elapsed", map[string]any{"epoch": 3, "revision": bridge["revision"], "atUnixMilli": start + 40000})
	var wipes []string
	for _, cmd := range g.Snapshot().Pending {
		if strings.HasPrefix(cmd.Objective, "bridge-totem-wipe-") {
			wipes = append(wipes, cmd.Objective)
		}
	}
	bridge = g.Snapshot().State["lensBridge"].(map[string]any)
	if len(wipes) != 1 || wipes[0] != "bridge-totem-wipe-2" || bridge["segments"] != float64(2) {
		t.Fatalf("wrong side or delayed-deadline behavior: wipes=%v bridge=%v", wipes, bridge)
	}
}
