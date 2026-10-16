package game_test

import "testing"

func TestLostToLightDestroyedActiveRelicRequestsOneRecovery(t *testing.T) {
	run, send := lostLightEarnCrystal(t)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	send("strike.trigger", map[string]any{"name": "door-1"})
	relic := func(sequence int, live, dead bool) map[string]any {
		return map[string]any{"name": "husk-1-0", "generation": 2, "authorityGeneration": 2,
			"sequence": sequence, "hasLiveEntity": live, "boundDead": dead}
	}
	send("strike.object", relic(1, true, false))
	send("strike.object", relic(2, false, true))
	batch := map[string]any{"resourceJoin": "0000000000000001", "boundDeaths": []map[string]any{{
		"name": "husk-1-0", "authorityGeneration": 2, "sequence": 2}}}
	send("strike.carry.batch-complete", batch)
	send("strike.carry.batch-complete", batch)
	if got := saberRecoveryCount(run); got != 1 {
		t.Fatalf("destroyed active relic produced %d recovery requests, want 1", got)
	}
}
