package game_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestBlightedChaliceDirectorAudioRequiresEarnedProgressAndSurvivesReopen(t *testing.T) {
	for _, trial := range []struct {
		name, retained string
		director       bool
	}{
		{name: "other-alias", director: false},
		{name: "director", director: true},
		{name: "legacy-late-snapshot", director: true, retained: "legacy"},
		{name: "skipped-approach", director: true, retained: "skip"},
	} {
		t.Run(trial.name, func(t *testing.T) {
			definition := game.BlightedChaliceDefinition()
			if trial.director {
				definition = game.BlightedChaliceDirectorDefinition()
			}
			store := &definitionStore{}
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, store)
			if err != nil {
				t.Fatal(err)
			}
			serial := 0
			send := func(kind string, data map[string]any) {
				t.Helper()
				serial++
				if data == nil {
					data = map[string]any{}
				}
				state := runtime.Snapshot().State
				data["scene"], data["observationEpoch"] = state["scene"], state["observationEpoch"]
				if _, supplied := data["epoch"]; !supplied {
					data["epoch"] = state["sceneEpoch"]
				}
				if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			scene := func(id string) { send("strike.scene.ready", map[string]any{"id": id}) }
			count := func(cue string) int {
				n := 0
				for _, command := range runtime.Snapshot().Pending {
					if command.Type == "encounter.activate" && command.Objective == "presentation/"+cue {
						n++
					}
				}
				return n
			}
			reopen := func() {
				t.Helper()
				var err error
				runtime, err = game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, store)
				if err != nil {
					t.Fatal(err)
				}
			}
			clear := func(name string) {
				send("strike.squad", map[string]any{"name": name, "sequence": 1,
					"generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
			}
			send("activity.created", nil)
			send("activity.ready", nil)
			scene("wisdom")
			scene("shrine")
			if count("hunt") != 0 || count("blight-warning") != 0 {
				t.Fatal("future scenes emitted speech before the opening locks")
			}
			scene("pits")
			clear("opening-taken-left")
			clear("opening-taken-right")
			for wave := 1; wave <= 3; wave++ {
				clear(fmt.Sprintf("hive-thrall-%d", wave))
				clear(fmt.Sprintf("hive-floor-%d", wave))
				if wave > 1 {
					clear(fmt.Sprintf("hive-upper-%d", wave))
				}
				send("strike.object", map[string]any{"name": fmt.Sprintf("husk-lock-%d", wave),
					"sequence": 1, "generation": 7, "authorityGeneration": 7,
					"authorityInteractionRevision": 4, "authorityInteractionActive": false,
					"interactionRevision": 4, "interactionActive": true})
			}
			if trial.retained == "legacy" {
				// Model an older late-stage save without inventing whether its
				// historical approach or warning was ever heard.
				saved := runtime.Snapshot()
				delete(saved.State, "presentationHuntPending")
				delete(saved.State, "presentationBlightWarningPending")
				saved.State["scene"], saved.State["phase"] = "shrine", "malok"
				data, err := json.Marshal(saved)
				if err != nil {
					t.Fatal(err)
				}
				store.state = data
				reopen()
			} else if trial.retained == "skip" {
				// Passing the first shrine boundary retires an unplayed hunt
				// intent; returning through Wisdom is not a fresh approach.
				scene("shrine")
			}
			scene("wormway")
			if count("hunt") != 0 {
				t.Fatal("travel speech preceded the qualified wisdom scene")
			}
			scene("wisdom")
			send("strike.observation.restarted", nil)
			reopen()
			scene("wormway")
			scene("wisdom")
			wantHunt, wantWarning := 0, 0
			if trial.director && trial.retained != "legacy" {
				wantWarning = 1
				if trial.retained != "skip" {
					wantHunt = 1
				}
			}
			if count("hunt") != wantHunt {
				t.Fatal("travel cue repeated after reopen or escaped ordinary Director policy", count("hunt"))
			}
			scene("shrine")
			for index, report := range []map[string]any{
				{"hasLiveEntity": false},
				{"generation": 6, "hasLiveEntity": false, "boundDead": true},
				{"epoch": -1, "hasLiveEntity": false, "boundDead": true},
			} {
				data := map[string]any{"name": "entrance-blight", "sequence": index + 1,
					"generation": 7, "authorityGeneration": 7}
				for key, value := range report {
					data[key] = value
				}
				send("strike.object", data)
			}
			if count("blight-warning") != 0 || runtime.Snapshot().State["phase"] != "outer-blight" {
				t.Fatal("unqualified blight absence started the warning or opened the door")
			}
			send("strike.object", map[string]any{"name": "entrance-blight", "sequence": 4,
				"generation": 7, "authorityGeneration": 7, "hasLiveEntity": false, "boundDead": true})
			send("strike.observation.restarted", nil)
			reopen()
			scene("wisdom")
			scene("shrine")
			send("strike.object", map[string]any{"name": "entrance-blight", "sequence": 5,
				"generation": 8, "authorityGeneration": 8, "hasLiveEntity": false, "boundDead": true})
			if count("blight-warning") != wantWarning || count("hunt") != wantHunt {
				t.Fatal("narrative cue repeated on retained reentry or escaped Director policy")
			}
		})
	}
}
