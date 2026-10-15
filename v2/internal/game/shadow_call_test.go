package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestShadowCallChestThreeDeathsAndQuotaMustBeatOriginalDeadline(t *testing.T) {
	for _, late := range []bool{false, true} {
		t.Run(fmt.Sprint(late), func(t *testing.T) {
			run, send := authoredMissionTrial(t, game.ShadowCallDefinition())
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": "spire", "atUnixMilli": 1000})
			deadline := run.Snapshot().State["deadline"]
			if deadline != float64(241000) {
				t.Fatal("wrong race duration", deadline)
			}
			send("strike.quest.kill", map[string]any{"name": "wizards", "serial": "early", "atUnixMilli": 2000})
			send("strike.collectible", map[string]any{"name": "chest", "atUnixMilli": 3000})
			if run.Snapshot().State["completed"] == true || run.Snapshot().State["wizardKills"] != float64(0) {
				t.Fatal("chest or early kill completed encounter")
			}
			// Failed placements also consume quota; they cannot substitute for kills.
			send("strike.squad", map[string]any{"name": "wizards", "sequence": 1, "generation": 1, "authorityGeneration": 1,
				"quota": []int{3}, "consumedByTemplate": []int{3}, "atUnixMilli": 4000})
			for _, command := range run.Snapshot().Pending {
				if command.Objective == "strike.retire-cleared" {
					t.Fatal("quota retired combat authority before the three death reports")
				}
			}
			for i := 0; i < 2; i++ {
				send("strike.quest.kill", map[string]any{"name": "wizards", "serial": fmt.Sprint(i), "authorityGeneration": 1, "atUnixMilli": 5000})
			}
			send("strike.quest.kill", map[string]any{"name": "wizards", "serial": "1", "authorityGeneration": 1, "atUnixMilli": 6000})
			if run.Snapshot().State["completed"] == true {
				t.Fatal("duplicate kill completed three-Wizard encounter")
			}
			at := 240999
			if late {
				at = 241000
			}
			send("strike.quest.kill", map[string]any{"name": "wizards", "serial": "2", "authorityGeneration": 1, "atUnixMilli": at})
			if run.Snapshot().State["completed"] == late {
				t.Fatal("deadline boundary accepted wrong outcome", run.Snapshot().State)
			}
			if late && run.Snapshot().State["checkpointRequired"] != true {
				t.Fatal("timeout left player in unwinnable race")
			}
		})
	}
}

func TestShadowCallReconnectCannotRenewDeadlineOrCarryKillsIntoNewPopulation(t *testing.T) {
	run, send := authoredMissionTrial(t, game.ShadowCallDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "spire", "atUnixMilli": 1000})
	send("strike.collectible", map[string]any{"name": "chest", "atUnixMilli": 2000})
	send("strike.quest.kill", map[string]any{"name": "wizards", "serial": "one", "authorityGeneration": 1, "atUnixMilli": 3000})
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "spire", "atUnixMilli": 100000})
	state := run.Snapshot().State
	if state["deadline"] != float64(241000) || state["phase"] != "wizards" || state["wizardKills"] != float64(0) {
		t.Fatal("reconnect changed earned chest, time or population", state)
	}
	send("strike.shadow.elapsed", map[string]any{"deadline": float64(241000), "atUnixMilli": 241000})
	send("player.respawned", nil)
	if run.Snapshot().State["phase"] != "failed" {
		t.Fatal("respawn bypassed timeout")
	}
	state = run.Snapshot().State
	send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	send("strike.shadow.start", map[string]any{"atUnixMilli": 250000})
	send("strike.shadow.elapsed", map[string]any{"deadline": float64(241000), "atUnixMilli": 251000})
	if run.Snapshot().State["phase"] != "ascent" || run.Snapshot().State["deadline"] != float64(490000) {
		t.Fatal("fresh race failed to restart or old timer invalidated retry", run.Snapshot().State)
	}
}

func TestShadowCallOrdinaryRespawnReplacesFinalPopulationWithinOriginalDeadline(t *testing.T) {
	run, send := authoredMissionTrial(t, game.ShadowCallDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "spire", "atUnixMilli": 1000})
	send("strike.collectible", map[string]any{"name": "chest", "atUnixMilli": 2000})
	send("strike.quest.kill", map[string]any{"name": "wizards", "serial": "one", "authorityGeneration": 1, "atUnixMilli": 3000})
	send("strike.squad", map[string]any{"name": "wizards", "sequence": 1, "generation": 1, "authorityGeneration": 1,
		"quota": []int{3}, "consumedByTemplate": []int{3}, "atUnixMilli": 4000})
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("player.respawned", nil)
	state := run.Snapshot().State
	squads := state["squads"].(map[string]any)
	if state["phase"] != "wizards" || state["deadline"] != float64(241000) || state["wizardKills"] != float64(0) || squads["wizards"] != nil {
		t.Fatal("respawn retained consumed quota or renewed the race", state)
	}
	// Serial identity is scoped to the replacement allocation. Old deaths and
	// a consumed old quota cannot substitute for this generation's three kills.
	for _, serial := range []string{"one", "two", "three"} {
		send("strike.quest.kill", map[string]any{"name": "wizards", "serial": serial, "authorityGeneration": 2, "atUnixMilli": 5000})
	}
	if run.Snapshot().State["completed"] == true {
		t.Fatal("replacement kills used the old exhausted quota")
	}
	send("strike.squad", map[string]any{"name": "wizards", "sequence": 1, "generation": 2, "authorityGeneration": 2,
		"quota": []int{3}, "consumedByTemplate": []int{3}, "atUnixMilli": 6000})
	if run.Snapshot().State["completed"] != true {
		t.Fatal("three replacement deaths and their own quota did not finish")
	}
}
