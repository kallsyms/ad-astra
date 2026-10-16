package game

import "testing"

func lastRitesRecoveryCount(runtime *Instance) int {
	count := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "strike.carry.recover" {
			count++
		}
	}
	return count
}

func TestLastRitesDestroyedHuskRequestsOneRecovery(t *testing.T) {
	trial := newLastRitesTrial(t)
	trial.enterLens()
	trial.pickup(map[string]any{"sequence": 40})
	trial.phase("deposit")
	trial.send("strike.object", map[string]any{"name": "husk", "generation": 2, "authorityGeneration": 2,
		"sequence": 41, "hasLiveEntity": false, "boundDead": true})
	batch := map[string]any{"resourceJoin": "0000000000000001", "boundDeaths": []map[string]any{{
		"name": "husk", "authorityGeneration": 2, "sequence": 41}}}
	trial.send("strike.carry.batch-complete", batch)
	trial.send("strike.carry.batch-complete", batch)
	if got := lastRitesRecoveryCount(trial.runtime); got != 1 {
		t.Fatalf("destroyed required husk produced %d recovery requests, want 1", got)
	}
}
