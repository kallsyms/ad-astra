package game_test

import "testing"

func TestROIRaidObservedPersonalLifeDeathAndDepartureDoNotReleaseCarry(t *testing.T) {
	h := openROIRaid(t, "foundry")
	for _, id := range []string{"0", "1"} {
		h.send("player.observed", map[string]any{"player": id, "participant": "owner/" + id, "admission": "admission/" + id})
	}
	h.send("foundry.voltage", map[string]any{"player": "0", "playerLife": 2})
	h.send("foundry.voltage", map[string]any{"player": "1", "playerLife": 2})
	h.dispatch("combat.report", map[string]any{"kind": "death", "participant": "owner/0"})
	if h.playerState("0")["alive"] != false || h.playerState("0")["voltage"] != nil ||
		h.playerState("1")["alive"] != true || h.playerState("1")["voltage"] != float64(1) {
		t.Fatal("one player's death changed another admitted personal mechanic")
	}
	h.send("player.observed", map[string]any{"player": "0", "participant": "owner/0", "admission": "admission/0"})
	if h.playerState("0")["life"] != float64(3) {
		t.Fatal("fresh qualified observation reused dead personal life")
	}
	h.send("foundry.voltage", map[string]any{"player": "0", "playerLife": 2})
	if h.playerState("0")["voltage"] != nil {
		t.Fatal("old life action acquired voltage after resurrection")
	}
	h.send("player.departed", map[string]any{"player": "1", "participant": "owner/1", "admission": "old", "playerLife": 2})
	if h.playerState("1")["connected"] != true {
		t.Fatal("stale departure removed a replacement admission")
	}
	h.send("player.departed", map[string]any{"player": "1", "participant": "owner/1", "admission": "admission/1", "playerLife": 2})
	if h.playerState("1")["connected"] != false || h.playerState("1")["voltage"] != nil || h.snapshot().State["interrupted"] == true {
		t.Fatal("actual departure retained voltage or manufactured a party wipe")
	}
	h.send("player.observed", map[string]any{"player": "replacement", "participant": "new/owner", "admission": "new/admission"})
	if h.playerState("replacement")["connected"] != true {
		t.Fatal("historical departed participant consumed a current fireteam slot")
	}
	h.send("player.observed", map[string]any{"player": "1", "participant": "owner/1", "admission": "rejoining/admission"})
	if h.playerState("1")["connected"] != false {
		t.Fatal("rejoining a full fireteam exceeded six current participants")
	}
	// Real carry stays unavailable after its owner departs until the native
	// release is acknowledged; departure is never a synthetic world pickup.
	// A fresh fixture drives the charge gate through its actual trusted policy.
	carry := openROIRaid(t, "foundry")
	for _, id := range []string{"0", "1"} {
		carry.send("player.observed", map[string]any{"player": id, "participant": "owner/" + id, "admission": "admission/" + id})
	}
	for station := range 3 {
		for range 4 {
			for range 4 {
				carry.send("foundry.voltage", map[string]any{"player": "0", "playerLife": 2})
			}
			carry.send("foundry.deposit", map[string]any{"player": "0", "playerLife": 2, "station": station})
		}
	}
	item := carry.createTake("charge", "charge", "5", nil)
	carry.send("player.lost", map[string]any{"player": "5", "playerLife": 1, "disconnected": true})
	item["player"], item["playerLife"] = "1", 2
	carry.send("pickup.taken", item)
	if carry.playerState("1")["held"] != nil {
		t.Fatal("unacknowledged carry release became another player's pickup")
	}
}
