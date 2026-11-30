package bap

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSunlessQuestWardensUseDistinctAuthoredControllersAndCombatants(t *testing.T) {
	t.Parallel()
	scenes, err := sunlessCellVariantSpec(true).resolve()
	if err != nil {
		t.Fatal(err)
	}
	crypts := scenes[24]
	for index, expected := range []struct {
		sensorIndex int
		combatant   uint32
	}{{47, 0x8f65f880}, {48, 0x10a02858}, {49, 0x66425c1f}} {
		name := fmt.Sprintf("sq_blademaster%d", index)
		binding, ok := crypts.bindings[StorySensorKey{sunlessCrypts, 1, expected.sensorIndex}]
		if !ok || binding.ID != name || binding.QuestCombatantHash != expected.combatant {
			t.Fatalf("Warden%d has wrong authored binding: %+v", index, binding)
		}
		for _, retire := range []bool{false, true} {
			effect := fmt.Sprintf("warden_%d", index)
			if retire {
				effect = fmt.Sprintf("warden_retire_%d", index)
			}
			commands, found, err := sunlessCellWardenPopulation(effect)
			if err != nil || !found {
				t.Fatalf("%s: found%v err%v", effect, found, err)
			}
			foundSquad := false
			for _, command := range commands {
				if _, err := command.sensorKey("sunless-cell"); err != nil {
					t.Fatal(err)
				}
				if command.Family != 1 || command.Name != name {
					continue
				}
				squad, ok := command.State.(SquadSensorState)
				if !ok || squad.DesiredMemberCounts == nil || len(*squad.DesiredMemberCounts) != 1 {
					t.Fatalf("%s missing one-member native quota", effect)
				}
				want := int16(1)
				if retire {
					want = 0
				}
				if (*squad.DesiredMemberCounts)[0] != want || squad.Unknown68 == nil || *squad.Unknown68 != 4 || squad.ObjectiveAttachment == nil || *squad.ObjectiveAttachment != 2 {
					t.Fatalf("%s has wrong native selector/attachment/count: %+v", effect, squad)
				}
				foundSquad = true
			}
			if !foundSquad {
				t.Fatalf("%s omitted authored Warden", effect)
			}
		}
	}
	ordinary, err := sunlessCellSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, binding := range ordinary[24].bindings {
		if binding.QuestCombatantHash != 0 {
			t.Fatal("ordinary activity acquired a sword Warden kill binding")
		}
	}
	if _, err := shieldBrothersVariantSpec(true).resolve(); err != nil {
		t.Fatal(err)
	}
}

func TestSunlessSwordCompletionPreservesOnlyPendingEligibleNativeQuota(t *testing.T) {
	t.Parallel()
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.SunlessCellSwordQuestDefinition(), nil)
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
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		data["sequence"] = serial
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	clear := func(names ...string) {
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "founts"})
	clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
	send("strike.scene.ready", map[string]any{"id": "asylum"})
	for _, name := range []string{"rune_left", "rune_right"} {
		send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	}
	clear("sq_terrace_left", "sq_terrace_right", "sq_suppress_left", "sq_suppress_right", "sq_stormers_weak", "sq_stormers_strong", "sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
	send("strike.scene.ready", map[string]any{"id": "crypts"})
	send("strike.trigger", map[string]any{"name": "descended"})
	send("strike.actor", map[string]any{"name": "darkblade", "generation": 4, "authorityGeneration": 4, "bodyVitality": 7, "retired": false})

	core := &selectedAccountCore{Catalog: "sunless-cell"}
	project := func(commands []storySensorCommand) {
		t.Helper()
		for _, command := range commands {
			if command.Family != 1 {
				continue
			}
			key, err := command.sensorKey(core.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, effect := range []string{"wardens_reset", "warden_0", "warden_1"} {
		commands, _, err := sunlessCellWardenPopulation(effect)
		if err != nil {
			t.Fatal(err)
		}
		project(commands)
	}
	scenes, err := sunlessCellVariantSpec(true).resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding, generation, found := authoredStrikeQuestCombatant(scenes[24], core.MissionAuthority, nil, 0x8f65f880)
	if !found || binding.ID != "sq_blademaster0" || binding.RequireDeathWitness {
		t.Fatal("terminal Warden incident lost unique current squad admission")
	}
	send("strike.quest.kill", map[string]any{"name": binding.ID, "authorityGeneration": generation, "atUnixMilli": 100000})
	send("strike.quest.kill", map[string]any{"name": "darkblade", "authorityGeneration": 4, "atUnixMilli": 101000, "requiresDeathWitness": true})
	send("strike.actor.killed", map[string]any{"name": "darkblade", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
	send("strike.actor", map[string]any{"name": "darkblade", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": false})
	if runtime.Snapshot().State["completed"] != true {
		t.Fatal("ordinary completion waited for Warden quota")
	}
	commands, err := sunlessCellSwordQuestEffects(game.Command{Type: "encounter.activate", Objective: "finished"}, runtime.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	project(commands)
	warden := core.MissionAuthority[binding.key].(SquadSensorState)
	if *warden.Generation != generation || (*warden.DesiredMemberCounts)[0] != 1 {
		t.Fatal("completion retired or restarted the already-killed eligible Warden before its native witness")
	}
	other := core.MissionAuthority[StorySensorKey{sunlessCrypts, 1, 48}].(SquadSensorState)
	if (*other.DesiredMemberCounts)[0] != 0 {
		t.Fatal("completion retained an unrelated live Warden")
	}
	record := StorySenseRecord{Sensor: binding.key, Sequence: uint32(serial + 1), NativeFields: map[int]uint64{0: uint64(generation)},
		SchemaFields: map[int]SenseSchemaField{10: {Children: map[int]SenseSchemaField{
			0: {Value: 1}, 1: {Children: map[int]SenseSchemaField{0: {Value: 0x80000001}}},
		}}}}
	kind, data, accepted := authoredStrikeSenseData(record, warden)
	if !accepted || kind != "squad" {
		t.Fatal("finished projection rejected the real pending native quota")
	}
	data["name"] = binding.ID
	send("strike."+kind, data)
	credits := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "strike.quest.credit" && command.Objective == "sunless.arc" {
			credits++
		}
	}
	if credits != 1 {
		t.Fatalf("native late quota credited%d times, want1", credits)
	}
	commands, _, err = sunlessCellWardenPopulation("warden_retire_0")
	if err != nil {
		t.Fatal(err)
	}
	project(commands)
	if _, accepted := squadPopulationData(record, core.MissionAuthority[binding.key].(SquadSensorState)); accepted {
		t.Fatal("retired eligible quota remained available for late admissions")
	}
}
