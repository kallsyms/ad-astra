package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestOfflineEncounterCapturedInteractionRequiresCandidateAuthority(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/encounter-workbench/gate-interaction.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		CharacterKeyHex string                `json:"character_key_hex"`
		Input           OfflineEncounterInput `json:"input"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.Input.SchemaHex)
	if err != nil {
		t.Fatal(err)
	}
	character, err := strconv.ParseUint(fixture.CharacterKeyHex, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	spec := gardensSpireSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	scene := scenes[72]
	key := StorySensorKey{gardensSpireMission, 4, 22}
	for _, trial := range []struct {
		name      string
		owner     uint64
		enabled   bool
		wantState string
	}{
		{"disabled gate", character, false, "candidate_controller_disabled"},
		{"unproven owner", 0, true, "ownership_unproven"},
		{"different owner", character + 1, true, "ownership_unproven"},
		{"earned gate", character, true, "admitted"},
	} {
		t.Run(trial.name, func(t *testing.T) {
			authority := map[StorySensorKey]missionSensorState{key: ObjectInitialState{Enabled: trial.enabled, Generation: 3}}
			event, diagnostic, err := offlineEncounterIncident(body, scene, authority, trial.owner)
			if err != nil || diagnostic["status"] != trial.wantState {
				t.Fatalf("status=%v error=%v", diagnostic, err)
			}
			if trial.wantState != "admitted" {
				if event != nil {
					t.Fatal("recorded action bypassed candidate admission")
				}
				return
			}
			if event == nil || event.Type != "strike.interaction" || event.Data["name"] != "gate" || diagnostic["target"] != "5b54c09c" {
				t.Fatalf("native action lost its binding: %v %v", event, diagnostic)
			}
			repeated, _, err := offlineEncounterIncident(body, scene, authority, trial.owner)
			if err != nil || repeated.ID != event.ID {
				t.Fatal("repeated producer serial acquired another event identity")
			}
		})
	}
}
