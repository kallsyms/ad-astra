package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"testing/synctest"
)

// These are unmodified native188 inputs from the assisted historical client
// run. The earned checkpoint and positive optional F1 demand are explicit
// offline premises; no retail server-output or audible parity follows.
func TestScourgeOfWinterSecondPassOriginalDraksisPairWithDemandedSupport(t *testing.T) {
	blob, err := os.ReadFile("testdata/scourge-of-winter-draksis-native.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Version int `json:"format_version"`
		Frames  []struct {
			Frame  int
			Kind   SelectedAccountKind
			Body   string `json:"inner_body_hex"`
			SHA256 string `json:"body_sha256"`
		}
	}
	if err := json.Unmarshal(blob, &fixture); err != nil || fixture.Version != 1 || len(fixture.Frames) != 4 {
		t.Fatal("missing original Draksis generation and terminal inputs", err)
	}
	for _, omission := range []string{"complete pair", "omit terminal", "omit retired getter", "omit generation seed"} {
		t.Run(omission, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				earned := scourgeAVEarnedKetch(t)
				cutoff := earned.runtime.Snapshot().State
				cutoff["scene"] = ""
				// The capture uses committed membership-load epoch zero. Declare
				// that premise through the existing harness before publication.
				trial := newScourgeAVTrial(t, cutoff, 88, 0)
				trial.send(t, "strike.scene.ready", map[string]any{"id": "ketch"})
				trial.clear(t, 2, "")
				trial.trigger(t, scourgeMission, 23)
				key := scourgeAVKey(t, scourgeKetch, 2, "sq_throne_captain__captain")
				actor := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
				if !actor.Enabled || actor.Generation == nil || *actor.Generation != 1 {
					t.Fatal("original capture generation lacks actual published authority", actor)
				}
				optional := []string{"sq_throne_front", "sq_throne_back", "sq_captain_dreg01", "sq_captain_shanks01"}
				for _, name := range optional {
					key := scourgeAVKey(t, scourgeKetch, 1, name)
					state := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
					if state.Generation == nil || state.DesiredMemberCounts == nil || len(*state.DesiredMemberCounts) != 1 || (*state.DesiredMemberCounts)[0] != 1 {
						t.Fatal("optional support was not actually demanded before original boss inputs", name, state)
					}
				}
				mark := trial.Mark()
				for index, frame := range fixture.Frames {
					if omission == "omit terminal" && frame.Kind == SAIncident ||
						omission == "omit retired getter" && index == 3 ||
						omission == "omit generation seed" && index == 0 {
						continue
					}
					body := retailPresentationBytes(t, frame.Body, frame.SHA256, fmt.Sprint(frame.Frame))
					trial.input(t, SelectedAccountRequest{ServiceToken: trial.sessions[1].serviceToken, Kind: frame.Kind, Body: body})
					if index < 3 && trial.activity.game.Snapshot().State["completed"] == true {
						t.Fatal("original terminal completed without its retired current-life getter")
					}
				}
				state := trial.activity.game.Snapshot().State
				if omission != "complete pair" {
					if state["completed"] == true || state["phase"] != "kill-draksis" {
						t.Fatal("incomplete original proof completed the mission", omission, state["phase"])
					}
					trial.AssertNone(t, mark, StorySensorKey{scourgeNarrative, 5, 16})
					return
				}
				if state["completed"] != true || state["phase"] != "mission_complete" {
					t.Fatal("original native Draksis pair did not complete with optional support", state["phase"], state["actors"])
				}
				trial.active(t, mark, 16)
				cleared := state["clearedGroups"].(map[string]any)
				for _, name := range optional {
					if cleared[name] == true {
						t.Fatal("boss completion fabricated an optional support death", name)
					}
				}
				data, err := json.Marshal(map[string]any{"sequences": trial.Observations(), "populations": trial.PopulationObservations()})
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("SCOURGE_SECOND_NATIVE_WRITER_JSON=%s", data)
			})
		})
	}
}
