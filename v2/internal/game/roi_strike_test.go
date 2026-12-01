package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWretchedEyeRequiresDeliveredNodesScanAndKovikLife(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.WretchedEyeDefinition())
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase=%v, want %s", got, want)
		}
	}
	node := func(letter string, sequence int, generation int, live, dead bool) {
		t.Helper()
		send("strike.object", map[string]any{"name": "node-" + letter, "sequence": sequence,
			"generation": generation, "authorityGeneration": generation, "hasLiveEntity": live, "boundDead": dead})
	}
	clear := func(name string) {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	actor := func(name string, sequence, body int) {
		send("strike.actor", map[string]any{"name": name, "sequence": sequence, "generation": 7,
			"authorityGeneration": 7, "bodyVitality": body, "retired": false})
	}
	kill := func(name string) {
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7,
			"killed": true, "requiresDeathWitness": true})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "silos"})
	phase("approach")
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	phase("bunker-nodes")
	node("a", 1, 7, false, true)
	if runtime.Snapshot().State["nodes"].(map[string]any)["a"] == true {
		t.Fatal("unallocated first zero destroyed a node")
	}
	node("a", 2, 7, true, false)
	node("a", 3, 8, false, true)
	if runtime.Snapshot().State["nodes"].(map[string]any)["a"] == true {
		t.Fatal("another life completed an allocated node")
	}
	node("a", 4, 7, false, true)
	phase("bunker-nodes")
	for _, name := range []string{"sq_oath_outside", "sq_oath_outside_2", "sq_oath_outside_b_3"} {
		clear(name)
	}
	for _, letter := range []string{"b", "c"} {
		node(letter, 1, 7, true, false)
		node(letter, 2, 7, false, true)
	}
	phase("midboss")
	actor("midboss", 1, 15)
	actor("midboss", 2, 0)
	phase("midboss")
	kill("midboss")
	phase("travel-silos")
	send("strike.scene.ready", map[string]any{"id": "silos"})
	phase("silo-nodes")
	for _, letter := range []string{"d", "e", "f"} {
		node(letter, 1, 7, true, false)
		node(letter, 2, 7, false, true)
	}
	phase("boss-room")
	send("strike.monitor", map[string]any{"name": "boss-room", "sequence": 1, "count": 1})
	phase("boss-room")
	for _, name := range []string{"sq_oath_room5", "sq_oath_room5_1", "sq_oath_room5_2"} {
		clear(name)
	}
	phase("scan")
	send("strike.object", map[string]any{"name": "ogre-scan", "sequence": 1, "generation": 7,
		"authorityGeneration": 7, "authorityInteractionRevision": 2, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
	phase("scan")
	send("strike.object", map[string]any{"name": "ogre-scan", "sequence": 2, "generation": 7,
		"authorityGeneration": 7, "authorityInteractionRevision": 2, "authorityInteractionActive": false,
		"interactionRevision": 2, "interactionActive": true})
	phase("kovik")
	actor("ogre", 1, 0)
	kill("ogre")
	phase("kovik")
	actor("kovik", 1, 12)
	actor("kovik", 2, 3)
	actor("kovik", 3, 14)
	actor("kovik", 4, 0)
	phase("kovik")
	kill("kovik")
	phase("mission_complete")
	kill("kovik")
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	phase("postgame")
	counts := map[string]int{}
	for _, command := range runtime.Snapshot().Pending {
		counts[command.Type+"/"+command.Objective]++
	}
	for _, name := range []string{"activity.complete/wretched-eye", "activity.results/wretched-eye",
		"encounter.activate/boss-wave-1", "encounter.activate/boss-wave-2", "encounter.activate/boss-wave-3", "encounter.activate/ogre-enrage"} {
		if counts[name] != 1 {
			t.Fatalf("%s emitted %d times", name, counts[name])
		}
	}
}

func TestWretchedEyeRetryPreservesNodesAndRejectsOldObservation(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.WretchedEyeDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	for sequence, live := range []bool{true, false} {
		send("strike.object", map[string]any{"name": "node-a", "sequence": sequence + 1,
			"generation": 7, "authorityGeneration": 7, "hasLiveEntity": live, "boundDead": !live})
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	oldEpoch := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch + 1})
	state := runtime.Snapshot().State
	if state["interrupted"] == true || state["nodes"].(map[string]any)["a"] != true {
		t.Fatal("retry lost an earned node", state)
	}
	send("strike.object", map[string]any{"name": "node-b", "sequence": 3, "generation": 7,
		"authorityGeneration": 7, "hasLiveEntity": false, "boundDead": true, "epoch": oldEpoch})
	if runtime.Snapshot().State["nodes"].(map[string]any)["b"] == true {
		t.Fatal("old observation advanced the restored encounter")
	}
}
