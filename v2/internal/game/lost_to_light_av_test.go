package game_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestLostToLightAVOptionalScanIsCurrentAndNeverAProgressionGate(t *testing.T) {
	run, send := lostLightEarnCrystal(t)
	send("strike.scene.ready", map[string]any{"id": "grave"})
	scan := func(changes map[string]any) {
		data := map[string]any{"name": "first-door-scan", "authorityRevision": 1, "restartRevision": 1, "scanning": false, "normalizedProgress": 1.05}
		for key, value := range changes {
			data[key] = value
		}
		send("strike.ghost-link", data)
	}
	scan(nil)
	if run.Snapshot().State["firstDoorScanned"] == true {
		t.Fatal("future scan was banked before door approach")
	}
	send("strike.trigger", map[string]any{"name": "door-1"})
	for _, change := range []map[string]any{{"authorityRevision": 2}, {"restartRevision": 2}, {"scanning": true}, {"normalizedProgress": 0.5}, {"epoch": -1}, {"observationEpoch": -1}} {
		scan(change)
		if run.Snapshot().State["firstDoorScanned"] == true {
			t.Fatal("unqualified optional scan earned speech", change)
		}
	}
	// Existing accepted six-deposit mechanics remain available without scanning.
	lostLightInteraction(send, "husk-1-0-deposit", 10, nil)
	if run.Snapshot().State["phase"] != "approach-2" || run.Snapshot().State["firstDoorScanned"] == true {
		t.Fatal("optional scan became a door requirement")
	}
}

func TestLostToLightAVInboundClearsDoNotBorrowOtherRegistryOrGateBaxx(t *testing.T) {
	run, send := authoredMissionTrial(t, game.LostToLightDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "circle"})
	send("strike.squad", map[string]any{"name": "inbound:f9ce1750:ambient_squads[0]", "generation": 1, "authorityGeneration": 1, "quota": []int{2}, "consumedByTemplate": []int{2}})
	send("strike.scene.ready", map[string]any{"id": "chamber"})
	if run.Snapshot().State["clearedOptional"].(map[string]any)["inbound:72133705:ambient_squads[0]"] == true {
		t.Fatal("Circle exhaustion retired a different Chamber source")
	}
	send("strike.trigger", map[string]any{"name": "boss-approach"})
	if run.Snapshot().State["phase"] != "weaken" {
		t.Fatal("new inbound population became a boss approach requirement")
	}
}

func TestLostToLightAVJournalRequiresFirstFreshAdmission(t *testing.T) {
	for _, test := range []struct {
		name   string
		first  string
		legacy bool
		want   bool
	}{
		{"fresh-circle", "circle", false, true},
		{"middle-entry-then-return", "grave", false, false},
		{"legacy-circle", "circle", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			run, send := authoredMissionTrial(t, game.LostToLightDefinition())
			if test.legacy {
				old := run.Snapshot()
				delete(old.State, "avArrivalPending")
				delete(old.State, "avIntroduced")
				var err error
				saved, marshalErr := json.Marshal(old)
				if marshalErr != nil {
					t.Fatal(marshalErr)
				}
				run, err = game.OpenDefinition(t.Context(), t.Name(), "guardian", game.LostToLightDefinition(), &definitionStore{state: saved})
				if err != nil {
					t.Fatal(err)
				}
				serial := 0
				send = func(kind string, values map[string]any) {
					serial++
					state := run.Snapshot().State
					data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": serial}
					for key, value := range values {
						data[key] = value
					}
					if err := run.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("%s/%d", kind, serial), Type: kind, Data: data}); err != nil {
						t.Fatal(err)
					}
				}
			}
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": test.first})
			if test.first != "circle" {
				send("strike.scene.ready", map[string]any{"id": "circle"})
			}
			cues := run.Snapshot().State["presentationCues"].(map[string]any)
			if (cues["presentation/journal-arrival"] != nil) != test.want {
				t.Fatal("historical/middle admission invented journal", run.Snapshot().State)
			}
			before := cues["presentation/journal-arrival"]
			send("strike.scene.ready", map[string]any{"id": "grave"})
			send("strike.scene.ready", map[string]any{"id": "circle"})
			after := run.Snapshot().State["presentationCues"].(map[string]any)["presentation/journal-arrival"]
			if !reflect.DeepEqual(before, after) {
				t.Fatal("return replayed finite arrival", before, after)
			}
		})
	}
}
