package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasBridgePlateHandoffRetractionAndReopen(t *testing.T) {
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
	const start = int64(1700000200000)
	advanceCrotasTestToBridge(t, g, start)
	plate := func(side string, sequence int, occupied bool, elapsed int64) {
		t.Helper()
		send(fmt.Sprintf("%s/%d/%d", side, sequence, elapsed), "raid.bridge.plate", map[string]any{
			"epoch": g.Snapshot().State["sceneEpoch"], "side": side, "sequence": sequence, "occupied": occupied, "atUnixMilli": start + elapsed,
		})
	}
	bridge := func() map[string]any { return g.Snapshot().State["lensBridge"].(map[string]any) }
	for index := range 4 {
		send(fmt.Sprintf("totem/%d", index), "raid.bridge.totem", map[string]any{
			"index": index, "sequence": 1, "occupied": true, "epoch": 3, "atUnixMilli": start,
		})
	}
	plate("near", 1, true, 0)
	plate("far", 1, true, 5000)
	plate("near", 2, false, 6000)
	if bridge()["direction"] != float64(1) {
		t.Fatal("leaving the near plate retracted a bridge held from the far side")
	}
	plate("far", 2, false, 8000)
	g = open()
	plate("near", 1, true, 8100)
	if bridge()["direction"] != float64(-1) {
		t.Fatal("stale occupancy reversed retraction after reopening")
	}
	plate("near", 3, true, 8500)
	if bridge()["progressMillis"] != float64(7500) || bridge()["segments"] != float64(1) {
		t.Fatalf("partial work was reset or retraction lost: %+v", bridge())
	}
	revision := bridge()["revision"]
	send("wrong-attempt", "raid.bridge.elapsed", map[string]any{"epoch": 2, "revision": revision, "atUnixMilli": start + 40000})
	send("old-timer", "raid.bridge.elapsed", map[string]any{"epoch": 3, "revision": 1, "atUnixMilli": start + 40000})
	if bridge()["progressMillis"] != float64(7500) {
		t.Fatal("stale timer advanced construction")
	}
	g = open()
	send("delayed-timer", "raid.bridge.elapsed", map[string]any{"epoch": 3, "revision": revision, "atUnixMilli": start + 40000})
	if bridge()["segments"] != float64(7) || bridge()["deadline"] != nil || g.Snapshot().State["phase"] != "bridge" {
		t.Fatalf("construction failed or completed the encounter without combat: %+v", g.Snapshot().State)
	}
	counts := map[string]int{}
	for _, command := range g.Snapshot().Pending {
		counts[command.Objective]++
	}
	if counts["bridge-opening"] != 1 || counts["bridge-raise-1"] != 2 || counts["bridge-lower-1"] != 1 {
		t.Fatalf("opening repeated or reversible segment commands were lost: %+v", counts)
	}
	squad := func(name, id string, epoch, sequence, consumed, count int) {
		t.Helper()
		data := map[string]any{"epoch": epoch, "sequence": sequence, "authorityGeneration": 1, "generation": 1,
			"quota": []int{1}, "consumedByTemplate": []int{consumed}}
		if count >= 0 {
			data["referenceMatchedMemberCount"] = count
		}
		send(id, "raid.bridge."+name, data)
	}
	gatekeepers := func() int {
		count := 0
		for _, command := range g.Snapshot().Pending {
			if command.Type == "encounter.activate" && command.Objective == "bridge-gatekeeper" {
				count++
			}
		}
		return count
	}
	squad("swordbearer", "initially-empty", 3, 1, 0, 0)
	squad("swordbearer", "swordbearer-present", 3, 2, 0, 1)
	squad("swordbearer", "unconsumed", 3, 3, 0, 0)
	squad("swordbearer", "foreign-attempt", 2, 4, 1, 0)
	if gatekeepers() != 0 {
		t.Fatal("unconsumed quota or a stale attempt spawned a Gatekeeper")
	}
	g = open()
	squad("swordbearer", "swordbearer-killed", 3, 4, 1, 0)
	g = open()
	squad("swordbearer", "duplicate-clear", 3, 5, 1, 0)
	if gatekeepers() != 1 {
		t.Fatal("a witnessed Swordbearer defeat did not produce exactly one Gatekeeper across reopen")
	}
	clearedGatekeepers := func() int {
		count := 0
		for _, command := range g.Snapshot().Pending {
			if command.Objective == "bridge-gatekeeper-cleared" {
				count++
			}
		}
		return count
	}
	squad("gatekeeper", "gatekeeper-initial-empty", 3, 1, 0, 0)
	squad("gatekeeper", "gatekeeper-present", 3, 2, 0, 1)
	squad("gatekeeper", "gatekeeper-unconsumed", 3, 3, 0, 0)
	squad("gatekeeper", "gatekeeper-stale", 2, 4, 1, 0)
	if clearedGatekeepers() != 0 {
		t.Fatal("unconsumed quota or a foreign attempt retired a Gatekeeper")
	}
	g = open()
	squad("gatekeeper", "gatekeeper-last-member-dead", 3, 4, 0, 0)
	squad("gatekeeper", "gatekeeper-terminal", 3, 5, 1, -1)
	g = open()
	squad("gatekeeper", "gatekeeper-duplicate", 3, 6, 1, 0)
	if clearedGatekeepers() != 1 || g.Snapshot().State["phase"] != "bridge" {
		t.Fatal("Gatekeeper defeat must retire its spawn demand once without completing the raid")
	}
	send("party-death", "combat.report", map[string]any{"kind": "death", "solo": false})
	if g.Snapshot().State["interrupted"] == true {
		t.Fatal("one party member's death interrupted the bridge")
	}
	send("solo-death", "combat.report", map[string]any{"kind": "death", "solo": true})
	plate("near", 4, false, 41000)
	send("wrong-retry", "raid.checkpoint.retry", map[string]any{"scene": "abyss", "epoch": 4})
	if g.Snapshot().State["interrupted"] != true || bridge()["segments"] != float64(7) {
		t.Fatal("dead-player occupancy or a foreign retry changed the interrupted bridge")
	}
	g = open()
	send("retry", "raid.checkpoint.retry", map[string]any{"scene": "bridge", "epoch": 4})
	if g.Snapshot().State["sceneEpoch"] != float64(4) || g.Snapshot().State["bridgeStarted"] == true ||
		bridge()["segments"] != float64(0) || bridge()["deadline"] != nil {
		t.Fatalf("bridge retry retained construction or an expired deadline: %+v", g.Snapshot().State)
	}
	travel := 0
	for _, command := range g.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "bridge-travel" {
			travel++
		}
	}
	if travel != 1 {
		t.Fatal("checkpoint retry requested another arrival load")
	}
	plate("near", 1, true, 42000)
	if g.Snapshot().State["bridgeStarted"] != true {
		t.Fatal("fresh-attempt monitor sequence could not restart the encounter")
	}
	squad("swordbearer", "retry-empty", 4, 1, 0, 0)
	if gatekeepers() != 1 {
		t.Fatal("fresh retry inherited exhausted Swordbearer quota")
	}
	// Consumption may arrive after an independently sparse reference count.
	squad("swordbearer", "retry-swordbearer", 4, 2, 0, 1)
	squad("swordbearer", "retry-zero", 4, 3, 0, 0)
	squad("swordbearer", "retry-kill", 4, 4, 1, -1)
	if gatekeepers() != 2 {
		t.Fatal("a fresh Swordbearer defeat could not restart the Gatekeeper step after wipe")
	}
}

func advanceCrotasTestToBridge(t *testing.T, g *game.Instance, start int64) {
	t.Helper()
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := g.Dispatch(t.Context(), game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{"activity.created", "activity.ready", "raid.entrance.activated", "raid.entrance.descended", "raid.abyss.entered"} {
		send(kind, kind, nil)
	}
	send("abyss-plate", "raid.abyss.plate", map[string]any{"atUnixMilli": start - 200000})
	for stage := range 7 {
		send(fmt.Sprintf("abyss-%d", stage), "raid.abyss.elapsed", map[string]any{
			"epoch": 2, "stage": stage, "atUnixMilli": start - 60000 + int64(stage)*3000,
		})
	}
	send("abyss-exit", "raid.abyss.exited", nil)
	if g.Snapshot().State["phase"] != "bridge" {
		t.Fatal("fixture did not finish the Abyss")
	}
}

// The original raid advances from a nonempty crossing to infantry, Wizards,
// and two Ogres. Sensor indices come from the independently extracted Lens
// catalog, not from reading the script's wave table.
func TestCrotasBridgeDefenseRequiresCrossingAndBothOgres(t *testing.T) {
	store := &definitionStore{}
	open := func() *game.Instance {
		g, err := game.OpenDefinition(t.Context(), "bridge-defense", "owner", game.CrotasEndDefinition(false), store)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g := open()
	const start int64 = 1700000200000
	advanceCrotasTestToBridge(t, g, start)
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprint("defense/", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start})
	send("raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 2, "occupied": false, "atUnixMilli": start + 1000})
	cross := func(sequence, count int, all bool) {
		send("raid.bridge.crossing", map[string]any{"epoch": 3, "sequence": sequence, "count": count, "all": all, "atUnixMilli": start + 2000})
	}
	bridge := func() map[string]any { return g.Snapshot().State["lensBridge"].(map[string]any) }
	cross(1, 0, true)
	cross(2, 1, false)
	if bridge()["defenseWave"] != nil {
		t.Fatal("empty selection or partial crossing started defense")
	}
	cross(3, 1, true)
	g = open()
	if bridge()["defenseWave"] != float64(0) {
		t.Fatal("nonempty complete crossing did not start defense")
	}
	kill := func(index, sequence, consumed, count int) {
		send("raid.bridge.squad", map[string]any{"epoch": 3, "index": index, "sequence": sequence, "authorityGeneration": 1, "generation": 1,
			"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": count})
	}
	kill(51, 1, 0, 1)
	kill(51, 2, 1, 0) // Not spawned yet; cannot bank an Ogre defeat.
	for _, index := range []int{31, 33, 35, 38, 40, 42, 37, 44} {
		kill(index, 1, 0, 0)
		kill(index, 2, 0, 1)
		kill(index, 3, 1, 0)
		g = open()
	}
	if bridge()["defenseWave"] != float64(2) {
		t.Fatal("cleared infantry and Wizards failed to expose Ogres")
	}
	kill(51, 3, 0, 1)
	kill(51, 4, 1, 0)
	g = open()
	kill(51, 5, 1, 0)
	kill(53, 1, 0, 0)
	if g.Snapshot().State["phase"] != "bridge" {
		t.Fatal("one Ogre, a duplicate, or empty startup completed bridge")
	}
	kill(53, 2, 0, 1)
	kill(53, 3, 1, 0)
	g = open()
	if g.Snapshot().State["phase"] != "hall" || bridge()["segments"] != float64(7) {
		t.Fatal("both witnessed Ogre deaths must restore the bridge and unlock the hallway")
	}
	// The optional chest timing cannot gate mandatory hallway completion.
	send("raid.hall.start", map[string]any{"epoch": 4, "atUnixMilli": start + 300000})
	send("raid.hall.chest", map[string]any{"epoch": 4, "atUnixMilli": start + 360001})
	hall := g.Snapshot().State["hall"].(map[string]any)
	if hall["chestSaved"] == true || hall["chestExpired"] != true {
		t.Fatal("late chest contact extended the access window")
	}
	shriek := func(side, sequence, consumed, count int) {
		send("raid.hall.shrieker", map[string]any{"epoch": 4, "side": side, "sequence": sequence,
			"authorityGeneration": 1, "generation": 1,
			"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": count, "atUnixMilli": start + 360002})
	}
	shriek(0, 1, 0, 1)
	shriek(0, 2, 1, 0)
	send("raid.hall.exit", map[string]any{"epoch": 4, "atUnixMilli": start + 360003})
	if g.Snapshot().State["phase"] != "hall" {
		t.Fatal("one Shrieker unlocked the hallway exit")
	}
	g = open()
	shriek(1, 1, 1, 0)
	shriek(1, 2, 0, 1)
	shriek(1, 3, 1, 0)
	send("raid.hall.exit", map[string]any{"epoch": 4, "atUnixMilli": start + 360004})
	if g.Snapshot().State["phase"] != "council" {
		t.Fatal("missing the chest stranded the raid after both Shriekers died")
	}
}

func TestCrotasExpiredSwordCannotPermanentlyStrandBridge(t *testing.T) {
	g, err := game.OpenDefinition(t.Context(), "swords", "owner", game.CrotasEndDefinition(false), nil)
	if err != nil {
		t.Fatal(err)
	}
	const start int64 = 1700000200000
	advanceCrotasTestToBridge(t, g, start)
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := g.Dispatch(t.Context(), game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("plate", "raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 1, "occupied": true, "atUnixMilli": start})
	send("release", "raid.bridge.plate", map[string]any{"epoch": 3, "side": "near", "sequence": 2, "occupied": false, "atUnixMilli": start + 1000})
	generation, observedGeneration := 1, 1
	bearer := func(sequence, consumed, count int) {
		send(fmt.Sprint("bearer/", sequence), "raid.bridge.swordbearer", map[string]any{"epoch": 3, "sequence": sequence, "authorityGeneration": generation, "generation": observedGeneration,
			"quota": []int{1}, "consumedByTemplate": []int{consumed}, "referenceMatchedMemberCount": count, "atUnixMilli": start + 2000})
	}
	bearer(1, 0, 1)
	bearer(2, 1, 0)
	b := g.Snapshot().State["lensBridge"].(map[string]any)
	send("replacement", "raid.bridge.elapsed", map[string]any{"epoch": 3, "revision": b["revision"], "atUnixMilli": start + 120000})
	generation = 2
	bearer(3, 1, 0)
	b = g.Snapshot().State["lensBridge"].(map[string]any)
	if b["swordbearerDefeated"] == true {
		t.Fatal("old empty feedback killed the replacement before it existed")
	}
	observedGeneration = 2
	bearer(4, 0, 1)
	bearer(5, 1, 0)
	b = g.Snapshot().State["lensBridge"].(map[string]any)
	groups := b["gatekeepers"].([]any)
	if b["swordCycles"] != float64(2) || groups[0].(map[string]any)["defeated"] == true || groups[1].(map[string]any)["spawned"] != true {
		t.Fatal("replacement sword must preserve the living Gatekeeper and introduce the next one")
	}
}
