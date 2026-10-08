package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCrotasCapturedCohortDepletion(t *testing.T) {
	for _, trial := range []struct {
		name, path         string
		index, quota, wave int
	}{
		{"alerted Wizard", "wizard-sparse-population.json", 37, 1, 1},
		{"unalerted Wizard", "wizard-kill-without-state-transition.json", 44, 1, 1},
		{"Thrall without filtered count", "thrall-quota-without-filtered-count.json", 33, 3, 0},
	} {
		t.Run(trial.name, func(t *testing.T) {
			raw, err := os.ReadFile("../../../captures/rpcs3/analysis/20261007-crota-review/" + trial.path)
			if err != nil {
				t.Fatal(err)
			}
			var fixture struct {
				Frames []struct {
					ID      int    `json:"id"`
					Payload string `json:"payload_hex"`
				}
			}
			if err := json.Unmarshal(raw, &fixture); err != nil {
				t.Fatal(err)
			}
			indices := []int{37, 44}
			if trial.wave == 0 {
				indices = []int{31, 33, 35, 38, 40, 42}
			}
			groups := map[int]map[string]any{}
			for _, index := range indices {
				groups[index] = map[string]any{"defeated": true}
			}
			groups[trial.index] = map[string]any{"observation": map[string]any{}}
			groupJSON, err := json.Marshal(groups)
			if err != nil {
				t.Fatal(err)
			}
			definition := game.CrotasEndDefinition(false)
			definition.Source = fmt.Sprintf(`(function(ctx) { %s(ctx);
 ctx.on("fixture", function() {
  ctx.state.phase="bridge"; ctx.state.scene="bridge"; ctx.state.sceneEpoch=8;
  ctx.state.lensBridge={defenseWave:%d, defenseSquads:%s, plates:{}, revision:0};
 });
})`, definition.Source, trial.wave, groupJSON)
			g, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := g.Dispatch(t.Context(), game.Event{ID: "fixture", Type: "fixture"}); err != nil {
				t.Fatal(err)
			}
			demand := SquadSensorState{Generation: resourcePointer(uint32(1)), DesiredMemberCounts: resourcePointer([]int16{int16(trial.quota)})}
			matched := 0
			for i, frame := range fixture.Frames {
				if frame.ID != 8 {
					continue
				}
				raw, err := hex.DecodeString(frame.Payload)
				if err != nil {
					t.Fatal(err)
				}
				request, err := ParseSelectedAccountRequest(raw)
				if err != nil {
					t.Fatal(err)
				}
				if request.Kind != SAKind06 {
					continue
				}
				sense, err := DecodeStorySense(request.Body)
				if err != nil {
					t.Fatal(err)
				}
				for _, record := range sense.Records {
					if record.Sensor != (StorySensorKey{0x94b164df, 1, trial.index}) {
						continue
					}
					matched++
					data, ok := squadPopulationData(record, demand)
					if !ok {
						t.Fatal("captured population rejected")
					}
					data["epoch"], data["index"] = 8, trial.index
					if err := g.Dispatch(t.Context(), game.Event{ID: fmt.Sprint("capture/", i), Type: "raid.bridge.squad", Data: data}); err != nil {
						t.Fatal(err)
					}
					wave := g.Snapshot().State["lensBridge"].(map[string]any)["defenseWave"]
					if i < len(fixture.Frames)-1 && wave != float64(trial.wave) {
						t.Fatal("unexhausted cohort completed wave")
					}
				}
			}
			if matched < 3 || g.Snapshot().State["lensBridge"].(map[string]any)["defenseWave"] != float64(trial.wave+1) {
				t.Fatal("captured exhausted quota failed to advance the defense wave", g.Snapshot().State)
			}
		})
	}
}
