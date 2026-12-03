package game_test

import (
	"fmt"
	"maps"
	"testing"
)

func TestROIRaidAksisPreviousContainmentChargeCannotCreditNewRound(t *testing.T) {
	h := openROIRaid(t, "guard")
	// Three ordinary Servitors can leave one unused charge after the first
	// two-target round. Keeping that actual object is not a new-round producer.
	old := h.cannonCharge("old-unused", "1")
	h.send("containment.targets", map[string]any{"round": 0, "nodes": []int{0, 1}})
	for node := range 2 {
		charge := h.cannonCharge(fmt.Sprintf("first/%d", node), "2")
		charge["round"], charge["node"], charge["nativeImpact"] = 0, node, true
		h.send("containment.node", charge)
	}
	if h.mechanic("containment")["round"] != float64(1) {
		t.Fatal("first containment round did not complete")
	}
	h.send("containment.targets", map[string]any{"round": 1, "nodes": []int{0, 1, 2}})
	old["round"], old["node"], old["nativeImpact"] = 1, 0, true
	h.send("containment.node", old)
	if len(h.mechanic("containment")["nodes"].(map[string]any)) != 0 {
		t.Fatal("an old-round held charge was relabeled as a current charge")
	}
	if h.playerState("1")["held"] != "charge/old-unused" {
		t.Fatal("rejecting stale credit fabricated a native drop")
	}
	late := maps.Clone(old)
	late["pickup"] = "another-old-source-charge"
	late["player"], late["playerLife"] = "3", 1
	h.send("pickup.created", late)
	h.send("pickup.taken", late)
	if h.playerState("3")["held"] != nil {
		t.Fatal("a previous-round Servitor terminal created another current charge")
	}
}

func TestROIRaidAksisThirdRoundRefillRequiresDistinctConsumedTargets(t *testing.T) {
	h := openROIRaid(t, "guard")
	clearAksisContainment(h)
	h.drain()
	if h.commandCount("encounter.activate", "aksis-containment-refill-3") != 1 ||
		h.commandCount("encounter.activate", "aksis-containment-refill-1") != 1 {
		t.Fatal("third round did not request exactly its3/1 replacement Servitor batches")
	}
}

func clearAksisContainment(h *roiRaidHarness) {
	h.t.Helper()
	for round, count := range []int{2, 3, 7} {
		nodes := make([]int, count)
		for index := range nodes {
			nodes[index] = index
		}
		h.send("containment.targets", map[string]any{"round": round, "nodes": nodes})
		for node := range count {
			charge := h.cannonCharge(fmt.Sprintf("round/%d/node/%d", round, node), "1")
			charge["round"], charge["node"], charge["nativeImpact"] = round, node, true
			h.send("containment.node", charge)
			// Reordered/duplicate native delivery cannot schedule another
			// batch, even after the original pickup has been consumed.
			h.send("containment.node", charge)
		}
	}
	if h.mechanic("containment")["stage"] != "cleared" || h.phase() != "guard" {
		h.t.Fatal("source containment fixture must await its separate chest shot")
	}
}

func TestROIRaidAksisChestShotMustMatchTheExactStoredNativeWitness(t *testing.T) {
	for _, trial := range []struct {
		name   string
		mutate func(map[string]any)
		allow  bool
	}{
		{"qualified", func(map[string]any) {}, true},
		{"changed-time", func(v map[string]any) { v["atUnixMilli"] = int64(2000000) }, false},
		{"changed-epoch", func(v map[string]any) { v["epoch"] = 2 }, false},
		{"changed-join", func(v map[string]any) { v["join"] = "0000000000000002" }, false},
		{"changed-generation", func(v map[string]any) { v["generation"] = 8 }, false},
		{"missing-native-bound-death", func(v map[string]any) { delete(v, "nativeBoundDeath") }, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			h := openROIRaid(t, "guard")
			clearAksisContainment(h)
			data := map[string]any{"source": "c51f1499:4:1", "generation": 7, "sequence": 20,
				"admission": "0000000000000000000000000000000000000000000000000000000000000001",
				"join":      "0000000000000001", "hasLiveEntity": true, "boundEntityPresent": true}
			h.send("containment.object.observed", data)
			data["hasLiveEntity"], data["sequence"], data["atUnixMilli"] = false, 21, h.at+1
			h.send("containment.object.observed", data)
			data["nativeBoundDeath"] = true
			trial.mutate(data)
			h.send("containment.boss-shot", data)
			if advanced := h.phase() == "guard-boss"; advanced != trial.allow {
				t.Fatal("chest transition accepted a different witness", advanced, trial.allow)
			}
		})
	}
}
