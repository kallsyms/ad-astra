package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestShadowWalkerSupportUsesInstalledOrdinarySource(t *testing.T) {
	var source struct {
		Scenario string `json:"scenario"`
		Squad    struct {
			Key            string `json:"key"`
			Variant, Index int
			Name           string `json:"name"`
		} `json:"squad"`
		Candidates publicSquadDefinition `json:"candidates"`
		Objective  struct {
			Index int
			AI    struct {
				Policies []struct {
					Row, Selector int32
					NameHash      string `json:"name_hash"`
				} `json:"policies"`
			} `json:"ai"`
		} `json:"objective"`
	}
	data, err := os.ReadFile("testdata/shadow_thief_walker_support_source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if source.Scenario != "80d4c0bc" || source.Squad.Key != "9f24395b" || source.Squad.Variant != 1 || len(source.Objective.AI.Policies) != 1 {
		t.Fatal("independent source fixture lost its normal strike scope")
	}
	policy := source.Objective.AI.Policies[0]
	if policy.NameHash != fmt.Sprintf("%08x", authoredNameHash("front_right_captain")) {
		t.Fatal("AI policy is not the Captain's named route")
	}
	aliases := 0
	for node, installed := range installedStrikeActivities {
		if installed.Scenario != 0x80d4c0bc {
			continue
		}
		definition, registered := activityDefinitions[installed.Selection]
		if !registered || definition.Catalog != "shadow-thief" {
			t.Fatal("installed alias is not registered", node)
		}
		aliases++
		scene, err := destinationPackageScene(definition.Catalog, 56)
		if err != nil {
			t.Fatal(err)
		}
		layout, err := destinationAdmissionLayout(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: definition.Catalog, Selection: installedStrikeActivities[node].Selection,
			Role: SelectedAccountPrimaryStream, Definition: definition.Global, Admission: &layout}
		if err := definition.Mission.InitializeScene(core, scene); err != nil {
			t.Fatal("cold Ketch mission initialization", err)
		}
		if _, err := core.buildDestinationSensorSnapshot(56, true, true); err != nil {
			t.Fatal("cold Ketch admission", err)
		}
		key := StorySensorKey{shadowKetch, source.Squad.Variant, source.Squad.Index}
		initial, exists := core.MissionAuthority[key].(SquadSensorState)
		if exists && initial.DesiredMemberCounts != nil && slices.ContainsFunc(*initial.DesiredMemberCounts, func(n int16) bool { return n > 0 }) {
			t.Fatal("Captain activated before the Eye prerequisites", node, initial)
		}
		commands, err := shadowThiefEffects(game.Command{Type: "encounter.activate", Objective: "walker"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, command := range commands {
			if command.Name != source.Squad.Name {
				continue
			}
			found = true
			actualKey, err := command.sensorKey(definition.Catalog)
			state := command.State.(SquadSensorState)
			if err != nil || actualKey != key || !command.Restart ||
				state.AIObjective == nil || *state.AIObjective != (SensorReference{shadowKetch, 3, int16(source.Objective.Index)}) ||
				state.Unknown68 == nil || *state.Unknown68 != policy.Selector ||
				state.ObjectiveAttachment == nil || *state.ObjectiveAttachment != policy.Row ||
				state.MemberSelection == nil || state.MemberSelection.CandidateSet != 0 ||
				len(*state.DesiredMemberCounts) != len(source.Candidates.Members) ||
				!slices.Equal(*state.DesiredMemberCounts, []int16{1}) {
				t.Fatal("Walker support lost its authored identity/route or finite policy", node, command)
			}
			if _, err := state.record(false); err != nil {
				t.Fatal(err)
			}
		}
		if !found {
			t.Fatal("Walker omitted the source-qualified optional Captain", node)
		}
	}
	if aliases != 5 {
		t.Fatal("alias coverage incomplete", aliases)
	}
	resolved, err := shadowThiefSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding := resolved[56].bindings[StorySensorKey{shadowKetch, 1, source.Squad.Index}]
	if binding.ID != "optional:"+source.Squad.Name {
		t.Fatal("support became a required kill gate", binding)
	}
}

func TestShadowWalkerSupportClearRestoreAndTerminalCancellation(t *testing.T) {
	for _, effect := range []string{"eye", "chase", "final"} {
		commands, err := shadowThiefEffects(game.Command{Type: "encounter.activate", Objective: effect}, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Name == "sq_front_right_captain" {
				t.Fatal("support activated outside Walker", effect)
			}
		}
	}
	commands, err := shadowThiefEffects(game.Command{Type: "encounter.activate", Objective: "walker"},
		map[string]any{"walkerSupportCleared": true})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name == "sq_front_right_captain" && !slices.Equal(*command.State.(SquadSensorState).DesiredMemberCounts, []int16{0}) {
			t.Fatal("scene reentry resurrected an earned optional clear")
		}
	}
	for _, effect := range []string{"walker-cleared", "finished"} {
		commands, err := shadowThiefEffects(game.Command{Type: "encounter.activate", Objective: effect}, nil)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, command := range commands {
			if command.Name != "sq_front_right_captain" {
				continue
			}
			found = true
			if command.Restart || !slices.Equal(*command.State.(SquadSensorState).DesiredMemberCounts, []int16{0}) {
				t.Fatal("terminal cancellation replaced a surviving native lifetime", effect)
			}
		}
		if !found {
			t.Fatal("terminal left support demand active", effect)
		}
	}
}

func TestShadowWalkerOptionalClearSurvivesReentryButNotWipe(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.ShadowThiefDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	prepareShadowNativeWalkerEncounter(t, runtime)
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		state := runtime.Snapshot().State
		for key, value := range map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]} {
			if _, exists := data[key]; !exists {
				data[key] = value
			}
		}
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("support/%d", serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	clear := func(epoch any, generation, sequence int) {
		t.Helper()
		send("strike.squad", map[string]any{"name": "optional:sq_front_right_captain", "epoch": epoch,
			"sequence": sequence, "generation": generation, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	cleared := func() bool {
		return runtime.Snapshot().State["walkerSupportCleared"] == true
	}
	epoch := runtime.Snapshot().State["sceneEpoch"]
	clear(epoch, 6, 1)
	if cleared() {
		t.Fatal("old cohort banked an optional clear")
	}
	clear(epoch, 7, 2)
	if !cleared() || runtime.Snapshot().State["phase"] != "walker" {
		t.Fatal("optional clear changed the Walker gate")
	}
	before := len(runtime.Snapshot().Pending)
	clear(epoch, 7, 2)
	if len(runtime.Snapshot().Pending) != before {
		t.Fatal("duplicate optional clear emitted another retirement")
	}
	send("strike.observation.restarted", map[string]any{})
	if !cleared() {
		t.Fatal("observer replacement lost the durable optional clear")
	}
	send("strike.scene.ready", map[string]any{"id": "route-9"})
	send("strike.scene.ready", map[string]any{"id": "ketch"})
	if !cleared() || runtime.Snapshot().State["phase"] != "walker" {
		t.Fatal("ordinary reentry lost the earned optional clear")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("strike.checkpoint.retry", map[string]any{"epoch": runtime.Snapshot().State["sceneEpoch"].(float64) + 1})
	if cleared() || runtime.Snapshot().State["phase"] != "walker" {
		t.Fatal("wipe did not rearm the optional cohort")
	}
	clear(epoch, 7, 2)
	if cleared() {
		t.Fatal("pre-wipe clear reached the replacement encounter")
	}
}

func TestShadowWalkerSupportCannotBankBeforeEarnedWalkerPhase(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, shadowThiefDefinition(), shadowThiefSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "warrens"})
	trial.clear("optional:sq_front_right_captain")
	if trial.runtime.Snapshot().State["walkerSupportCleared"] == true {
		t.Fatal("foreign pre-Ketch observation banked a support clear")
	}
	trial.clear("sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right")
	for _, vitality := range []int{14, 10} {
		trial.send("strike.actor", map[string]any{"name": "warrens-taniks", "generation": 4,
			"authorityGeneration": 4, "bodyVitality": vitality, "retired": false})
	}
	trial.send("strike.scene.ready", map[string]any{"id": "ketch"})
	if trial.runtime.Snapshot().State["phase"] != "eye" {
		t.Fatal("test did not reach the unearned Walker boundary")
	}
	before := len(trial.runtime.Snapshot().Pending)
	// Even a fully qualified quota observation in the same Ketch scene cannot
	// bank a clear for the future Walker cohort before its encounter starts.
	trial.clear("optional:sq_front_right_captain")
	if trial.runtime.Snapshot().State["walkerSupportCleared"] == true || len(trial.runtime.Snapshot().Pending) != before {
		t.Fatal("same-scene future cohort suppressed the later Walker Captain")
	}
}
