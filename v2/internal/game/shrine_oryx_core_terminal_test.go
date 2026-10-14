package game_test

import "testing"

func TestShrineOryxCoreTerminalRequiresCurrentDeathAndNewerRemoval(t *testing.T) {
	for _, scenario := range []string{"qualified pair", "removal alone", "terminal alone", "expired", "wrong join", "wrong generation", "old observation", "old sequence", "Resume", "premature death"} {
		t.Run(scenario, func(t *testing.T) {
			run, send := shrineOryxReachBoss(t)
			send("strike.object", map[string]any{"name": "core", "generation": 1,
				"authorityGeneration": 1, "sequence": 1, "hasLiveEntity": true})
			terminal := map[string]any{"serial": "38a57de9", "qualified": true, "generation": 1,
				"resourceJoin": "0000000000000001", "atUnixMilli": 1000, "expiresAtUnixMilli": 6000}
			if scenario == "premature death" {
				send("shrine-oryx.core-terminal", terminal)
			}
			worldsGraveDestroy(send, "sardok", false)
			if scenario != "removal alone" && scenario != "premature death" {
				send("shrine-oryx.core-terminal", terminal)
			}
			if run.Snapshot().State["completed"] == true {
				t.Fatal("bare terminal completed without newer core removal")
			}
			if scenario == "Resume" {
				send("strike.observation.restarted", nil)
				send("strike.scene.ready", map[string]any{"id": "shrine"})
			}
			observation := map[string]any{"name": "core", "generation": 1, "sequence": 2,
				"removed": true, "resourceJoin": "0000000000000001", "atUnixMilli": 1001}
			switch scenario {
			case "expired":
				observation["atUnixMilli"] = 6001
			case "wrong join":
				observation["resourceJoin"] = "0000000000000002"
			case "wrong generation":
				observation["generation"] = 2
			case "old observation":
				observation["observationEpoch"] = -1
			case "old sequence":
				observation["sequence"] = 1
			}
			if scenario != "terminal alone" {
				send("strike.object", map[string]any{"name": "core", "generation": 1,
					"authorityGeneration": 1, "sequence": 2, "hasLiveEntity": false, "boundDead": true})
				send("shrine-oryx.core-observation", observation)
			}
			want := scenario == "qualified pair"
			if (run.Snapshot().State["completed"] == true) != want {
				t.Fatal("wrong current core terminal result", run.Snapshot().State)
			}
			completions := 0
			for _, command := range run.Snapshot().Pending {
				if command.Type == "activity.complete" {
					completions++
				}
				if command.Type == "strike.quest.credit" {
					t.Fatal("unbound Shrine quest credit emitted")
				}
			}
			if want && completions != 1 || !want && completions != 0 {
				t.Fatal("completion outbox does not match qualified terminal", completions)
			}
			if want {
				send("shrine-oryx.core-observation", observation)
				send("mission.countdown.elapsed", nil)
				send("mission.countdown.elapsed", nil)
				results := 0
				for _, command := range run.Snapshot().Pending {
					if command.Type == "activity.results" {
						results++
					}
				}
				if results != 1 || run.Snapshot().State["phase"] != "postgame" {
					t.Fatal("results did not remain once-only")
				}
			}
		})
	}
}
