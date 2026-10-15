package game_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestFallenSaberRetainsNativeOccupancyUntilGhostAcknowledgement(t *testing.T) {
	var fixture struct {
		Events []struct {
			Type string         `json:"type"`
			Data map[string]any `json:"data"`
		} `json:"events"`
	}
	raw, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261009-saber-ghost-filter-build/pre-ack-occupancy-order.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Events) != 3 {
		t.Fatal("native initial object, occupancy and deployment reports missing")
	}
	runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warsat"})
	for index, event := range fixture.Events {
		// Keep the captured facts/times/order, with the new trial's scope.
		delete(event.Data, "epoch")
		delete(event.Data, "observationEpoch")
		send(event.Type, event.Data)
		if index < 2 {
			state := runtime.Snapshot().State
			if state["phase"] != "warsat_await_ghost" || state["downloadMilliseconds"] != float64(0) || state["warsatOccupied"] != false {
				t.Fatal("occupancy bypassed the native deployment acknowledgement", state)
			}
		}
	}
	ackTime := fixture.Events[2].Data["atUnixMilli"].(float64)
	state := runtime.Snapshot().State
	if state["phase"] != "warsat" || state["warsatOccupied"] != true || state["downloadMilliseconds"] != float64(0) || state["downloadDeadline"] != ackTime+1000 {
		t.Fatal("same-epoch occupancy did not start at the actual ACK", state)
	}
	// Native need not report the unchanged ring again. Its first timer interval
	// must count only time after deployment, despite the long pre-ACK wait.
	send("strike.download.elapsed", map[string]any{"deadline": ackTime + 1000, "atUnixMilli": ackTime + 1000})
	if got := runtime.Snapshot().State["downloadMilliseconds"]; got != float64(1000) {
		t.Fatal("download counted pre-ACK time or required a second ring report", got)
	}
}

func TestFallenSaberPendingOccupancyKeepsLatestSampleAndLifetime(t *testing.T) {
	for _, trial := range []struct {
		name  string
		reset string
	}{
		{name: "latest zero wins"},
		{name: "observation restart", reset: "strike.observation.restarted"},
		{name: "owned death", reset: "combat.report"},
		{name: "checkpoint retry", reset: "strike.checkpoint.retry"},
	} {
		t.Run(trial.name, func(t *testing.T) {
			runtime, send := authoredMissionTrial(t, game.FallenSaberDefinition())
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": "warsat"})
			send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1000})
			if trial.reset == "" {
				send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 2, "count": 0, "atUnixMilli": 1100})
				// An older positive retransmission cannot undo the latest exit.
				send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": 1, "count": 1, "atUnixMilli": 1200})
			} else {
				data := map[string]any{}
				if trial.reset == "combat.report" {
					data = map[string]any{"kind": "death", "solo": true}
				} else if trial.reset == "strike.checkpoint.retry" {
					data = map[string]any{"scene": "warsat", "epoch": 2}
				}
				send(trial.reset, data)
				if trial.reset == "combat.report" {
					send("player.respawned", map[string]any{"scene": "warsat", "epoch": 1})
				}
			}
			state := runtime.Snapshot().State
			send("strike.object", map[string]any{"name": "warsat_ghost", "sequence": 1,
				"generation": 2, "authorityGeneration": 2,
				"authorityInteractionRevision": state["warsatRevision"], "authorityInteractionActive": false,
				"interactionRevision": state["warsatRevision"], "interactionActive": true, "atUnixMilli": 2000})
			state = runtime.Snapshot().State
			if state["phase"] != "warsat" || state["warsatOccupied"] == true || state["downloadDeadline"] != nil || state["downloadMilliseconds"] != float64(0) {
				t.Fatal("superseded occupancy leaked through deployment", state)
			}
			sequence := 1
			if trial.reset == "" {
				sequence = 3
			}
			send("strike.monitor", map[string]any{"name": "warsat_ring", "sequence": sequence, "count": 1, "atUnixMilli": 3000})
			if got := runtime.Snapshot().State["downloadDeadline"]; got != float64(4000) {
				t.Fatal("fresh occupancy could not resume after its lifetime reset", got)
			}
		})
	}
}
