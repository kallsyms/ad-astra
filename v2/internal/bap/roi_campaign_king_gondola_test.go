package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIKingStationGateUsesInstalledApproachAndSeparatePower(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-king-gondola-approach-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Trigger struct {
			Registry string   `json:"registry"`
			Name     string   `json:"name"`
			Family   int      `json:"family"`
			Index    int      `json:"index"`
			Volumes  []string `json:"volumes"`
		} `json:"approach_trigger"`
		Power struct {
			Name   string `json:"name"`
			Family int    `json:"family"`
			Index  int    `json:"index"`
		} `json:"power_interaction"`
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if source.Trigger.Registry != "898e3eb8" || source.Trigger.Family != 29 || source.Trigger.Index != 92 ||
		len(source.Trigger.Volumes) != 1 || source.Trigger.Volumes[0] != "898e3eb8:58:228" ||
		source.Power.Family != 63 || source.Power.Index != 8 {
		t.Fatal("independent native station contract changed", source)
	}
	chapter := roiKingChapter()
	resolved, err := chapter.spec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	approach, power := StorySensorKey{roiKingMission, source.Trigger.Family, source.Trigger.Index}, StorySensorKey{roiKingMission, source.Power.Family, source.Power.Index}
	if binding := resolved[8].bindings[approach]; binding.ID != "gondola-approach" || binding.Name != source.Trigger.Name {
		t.Fatal("approach did not resolve to the installed trigger", binding)
	}
	if binding := resolved[8].bindings[power]; binding.ID != "gondola-power" || binding.Name != source.Power.Name {
		t.Fatal("power did not retain its separate installed interaction", binding)
	}
	// These deliberately complete all former quota conditions. Exhausting the
	// nearby groups must neither substitute for approach nor complete the scan.
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", chapter.gameDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "slice-8", "epoch": 0, "observationEpoch": 0})
	current := runtime.Snapshot().State
	if current["scene"] != "slice-8" {
		t.Fatal("quota fixture did not enter the current scene", current)
	}
	for _, witness := range chapter.Stages[0].Witnesses {
		if witness.Type != "squad" {
			continue
		}
		send("strike.squad", map[string]any{"name": witness.ID, "scene": "slice-8", "epoch": current["sceneEpoch"], "observationEpoch": current["observationEpoch"],
			"generation": 1, "authorityGeneration": 1, "sequence": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	if state := runtime.Snapshot().State; state["phase"] != "capture-observatory" || len(state["stageProofs"].(map[string]any)) != 0 {
		t.Fatal("optional combat replaced station approach", state)
	}
}

func TestROIKingNativeOwnedApproachEnablesOnlyPowerInteraction(t *testing.T) {
	chapter := roiKingChapter()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: chapter.Kind, Selection: chapter.Selection, Scenes: map[int]int32{1: 8}, MainWriter: true,
		OwnerCharacterKey: 0x2000000011f35ec8,
	})
	activity, primary := trial.activity, trial.sessions[1]
	activity.startedAt = trial.origin
	defer activity.cancelMissionDeadline()
	input := func(request SelectedAccountRequest) {
		t.Helper()
		if err := primary.handleSelectedAccount(t.Context(), Plaintext{Payload: request.Marshal()}); err != nil {
			t.Fatal(err)
		}
		if err := primary.flushSelectedAccountPublication(t.Context(), primary.selectedCore); err != nil {
			t.Fatal(err)
		}
	}
	core := primary.selectedCore
	approach, power := StorySensorKey{roiKingMission, 29, 92}, StorySensorKey{roiKingMission, 63, 8}
	request := func(owner uint64, key StorySensorKey) SelectedAccountRequest {
		t.Helper()
		body, err := toOrbisIncident.translate(triggerIncidentBody(t, owner, key))
		if err != nil {
			t.Fatal(err)
		}
		return NewSelectedAccountRequest(primary.serviceToken, SAIncident, body, 0)
	}
	input(roiCampaignNativePlayerFeedback(t, primary, 1, 1, true))
	if state := activity.game.Snapshot().State; state["phase"] != "capture-observatory" || state["scene"] != "slice-8" {
		t.Fatal("native player did not admit the ordinary opening stage", state)
	}
	if trigger, ok := core.MissionAuthority[approach].(TriggerInitialState); !ok || !trigger.Enabled {
		t.Fatal("current approach was not published", core.MissionAuthority[approach])
	}
	if scanner, ok := core.MissionAuthority[power].(GhostLinkState); !ok || scanner.Enabled {
		t.Fatal("power interaction enabled before approach", core.MissionAuthority[power])
	}
	input(request(core.Join.Identity.CharacterKey+1, approach))
	input(request(core.Join.Identity.CharacterKey, StorySensorKey{roiKingMission, 29, 93}))
	if activity.game.Snapshot().State["phase"] != "capture-observatory" {
		t.Fatal("unowned or unrelated native trigger advanced approach")
	}
	before := map[StorySensorKey]uint32{}
	for key, state := range core.MissionAuthority {
		if squad, ok := state.(SquadSensorState); ok && key.Key == roiKingMission && squad.Generation != nil && *squad.Generation > 0 {
			before[key] = *squad.Generation
		}
	}
	if len(before) != 6 {
		t.Fatal("station approach lost its six nearby combat populations", before)
	}
	earned := request(core.Join.Identity.CharacterKey, approach)
	input(earned)
	if state := activity.game.Snapshot().State; state["phase"] != "restart-gondola" || state["completed"] == true ||
		state["earnedStages"].(map[string]any)["capture-observatory"] != true || len(state["stageProofs"].(map[string]any)) != 0 {
		t.Fatal("native approach did not stop at the separate power interaction", state)
	}
	if trigger := core.MissionAuthority[approach].(TriggerInitialState); trigger.Enabled {
		t.Fatal("earned approach trigger remained enabled")
	}
	if scanner, ok := core.MissionAuthority[power].(GhostLinkState); !ok || !scanner.Enabled {
		t.Fatal("earned approach omitted power interaction authority", core.MissionAuthority[power])
	}
	for key, generation := range before {
		if squad, ok := core.MissionAuthority[key].(SquadSensorState); !ok || squad.Generation == nil || *squad.Generation != generation {
			t.Fatal("approach restarted a nearby combat generation", key)
		}
	}
	input(earned)
	if activity.game.Snapshot().State["phase"] != "restart-gondola" || activity.game.Snapshot().State["completed"] == true || trial.main.resourceActivity.Activity.Activated {
		t.Fatal("duplicate approach earned scan or activity completion")
	}
}
