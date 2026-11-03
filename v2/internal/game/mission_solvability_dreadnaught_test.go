package game

import "testing"

func TestTheDreadnaughtLostCoreWitnessRequestsReplacementWithoutCredit(t *testing.T) {
	for _, interruption := range []string{"reconnect", "personal respawn"} {
		t.Run(interruption, func(t *testing.T) {
			trial := newDreadnaughtTrial(t)
			trial.send("strike.scene.ready", map[string]any{"id": "cores"})
			trial.object("breech", true, false, 3)
			trial.scan("breech", nil)
			trial.object("breech", false, true, 3)
			trial.scan("wall", nil)
			trial.object("wall", false, true, 3)
			if len(trial.runtime.Snapshot().State["coreRecoveryRequests"].(map[string]any)) != 0 {
				t.Fatal("never-live core requested replacement")
			}
			trial.object("wall", true, false, 3)
			if interruption == "reconnect" {
				trial.send("strike.observation.restarted", nil)
				trial.send("strike.scene.ready", map[string]any{"id": "cores"})
			} else {
				trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": false})
				trial.send("player.respawned", nil)
				trial.object("wall", false, true, 3)
				state := trial.runtime.Snapshot().State
				if state["coreDead"].(map[string]any)["wall"] != true ||
					len(state["coreRecoveryRequests"].(map[string]any)) != 0 {
					t.Fatal("ordinary unrestricted respawn lost its current live witness", state)
				}
				return
			}
			before := len(trial.runtime.Snapshot().Pending)
			for _, fields := range []map[string]any{
				{"epoch": 999}, {"observationEpoch": 999}, {"scene": "hull"},
			} {
				fields["name"], fields["generation"], fields["authorityGeneration"] = "wall", 3, 3
				fields["hasLiveEntity"], fields["boundDead"] = false, true
				trial.send("strike.object", fields)
			}
			trial.object("wall", false, false, 3)
			trial.object("wall", false, true, 2)
			if len(trial.runtime.Snapshot().Pending) != before {
				t.Fatal("foreign, unbound or other-life input requested replacement")
			}
			trial.object("wall", false, true, 3)
			state := trial.runtime.Snapshot().State
			if state["coreDead"].(map[string]any)["wall"] == true ||
				state["coreDead"].(map[string]any)["breech"] != true ||
				state["coreScanned"].(map[string]any)["wall"] != true ||
				len(trial.runtime.Snapshot().Pending) != before+1 {
				t.Fatal("lost witness credited death, lost earned state or omitted recovery", state)
			}
			trial.object("wall", false, true, 3)
			if len(trial.runtime.Snapshot().Pending) != before+1 {
				t.Fatal("repeated getter duplicated the recovery request")
			}
			// The BAP regression separately proves generation4 is actually
			// published. A replacement getter alone still cannot earn death.
			trial.object("wall", false, true, 4)
			if trial.runtime.Snapshot().State["coreDead"].(map[string]any)["wall"] == true {
				t.Fatal("replacement terminal bypassed fresh live evidence")
			}
			trial.object("wall", true, false, 4)
			trial.object("wall", false, true, 4)
			state = trial.runtime.Snapshot().State
			if state["coreDead"].(map[string]any)["wall"] != true ||
				state["coreRecoveryRequests"].(map[string]any)["wall"] != nil ||
				state["coreRecoveryLives"].(map[string]any)["wall"] != nil {
				t.Fatal("fresh replacement did not retire recovery on earned death", state)
			}
		})
	}
}
