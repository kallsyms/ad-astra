package game

import (
	"fmt"
	"testing"
)

func TestAuthoredStrikeDefinitionsRegisterDestructionOnce(t *testing.T) {
	definitions := []Definition{
		WillOfCrotaDefinition(), WintersRunDefinition(), WintersRunTakenDefinition(),
		UndyingMindDefinition(), UndyingMindTakenDefinition(false), UndyingMindTakenDefinition(true),
		SunlessCellDefinition(), SunlessCellSwordQuestDefinition(), ShieldBrothersDefinition(),
		ShieldBrothersShotgunQuestDefinition(), EchoChamberDefinition(), FallenSaberDefinition(),
		FallenSaberSleeperQuestDefinition(), BlightedChaliceDefinition(), ShadowThiefDefinition(),
		CerberusVaeIIIDefinition(), CerberusVaeIIITakenDefinition(), DustPalaceDefinition(),
		DustPalaceTakenDefinition(), NexusDefinition(), SummoningPitsDefinition(),
	}
	for index, definition := range definitions {
		t.Run(fmt.Sprintf("%s/%d", definition.Activity, index), func(t *testing.T) {
			runtime, err := OpenDefinition(t.Context(), t.Name(), "guardian", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(runtime.handlers["strike.actor.destroyed"]); got != 1 {
				t.Fatalf("destruction subscriptions=%d, want1", got)
			}
			if err := runtime.Dispatch(t.Context(), Event{ID: "created", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			if err := runtime.Reload(t.Context(), definition.Source); err != nil {
				t.Fatal(err)
			}
			if got := len(runtime.handlers["strike.actor.destroyed"]); got != 1 {
				t.Fatalf("reload retained %d destruction subscriptions", got)
			}
		})
	}
}

type destructionConsumerTrial struct {
	runtime *Instance
	t       *testing.T
	serial  int
}

func (trial *destructionConsumerTrial) send(kind string, fields map[string]any) {
	trial.t.Helper()
	trial.serial++
	data := map[string]any{}
	state := trial.runtime.Snapshot().State
	data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
	for key, value := range fields {
		data[key] = value
	}
	if err := trial.runtime.Dispatch(trial.t.Context(), Event{ID: fmt.Sprint(trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *destructionConsumerTrial) clear(name string) {
	trial.send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
		"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
}

func (trial *destructionConsumerTrial) actor(name string, sequence, generation, vitality int, retired bool) {
	trial.send("strike.actor", map[string]any{"name": name, "sequence": sequence, "generation": generation,
		"authorityGeneration": generation, "bodyVitality": vitality, "retired": retired})
}

func TestAuthoredStrikeVehicleConsumersRequireFreshLaterRetirement(t *testing.T) {
	missions := []struct {
		name, actor, phase, next, earned string
		definition                       Definition
		prepare                          func(*destructionConsumerTrial)
	}{
		{"shield", "tank", "tank", "travel", "tankComplete", ShieldBrothersDefinition(), func(trial *destructionConsumerTrial) {
			trial.send("strike.scene.ready", map[string]any{"id": "hold"})
		}},
		{"shadow", "walker", "walker", "chase", "walkerComplete", ShadowThiefDefinition(), func(trial *destructionConsumerTrial) {
			trial.send("strike.scene.ready", map[string]any{"id": "warrens"})
			for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right"} {
				trial.clear(name)
			}
			trial.actor("warrens-taniks", 1, 7, 14, false)
			trial.actor("warrens-taniks", 2, 7, 6, false)
			trial.send("strike.scene.ready", map[string]any{"id": "ketch"})
			trial.actor("eye-taniks", 1, 7, 14, false)
			trial.actor("eye-taniks", 2, 7, 5, false)
			for _, name := range []string{"sq_eye_capt_bouncer", "sq_eye_shock_vandals", "sq_eye_dagger_dregs"} {
				trial.clear(name)
			}
		}},
		{"cerberus", "goliath", "goliath", "travel", "goliathDead", CerberusVaeIIIDefinition(), func(trial *destructionConsumerTrial) {
			trial.send("strike.scene.ready", map[string]any{"id": "mesa"})
			trial.send("strike.interaction", map[string]any{"name": "garage"})
			trial.send("strike.scene.ready", map[string]any{"id": "trenchworks"})
			trial.clear("guard-1")
			for _, name := range []string{"guard-2", "guard-3"} {
				trial.send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 7,
					"killed": true, "requiresDeathWitness": true})
				trial.actor(name, 1, 7, 0, false)
			}
		}},
	}
	for _, mission := range missions {
		for _, scenario := range []string{"valid", "unqualified", "no prior bound witness", "missing native generation",
			"retired before report", "wrong generation", "wrong scene", "wrong epoch", "wrong observation epoch",
			"restart before report", "restart after report", "generation replaced after report", "interrupted after report"} {
			t.Run(mission.name+"/"+scenario, func(t *testing.T) {
				runtime, err := OpenDefinition(t.Context(), t.Name(), "guardian", mission.definition, nil)
				if err != nil {
					t.Fatal(err)
				}
				trial := &destructionConsumerTrial{runtime: runtime, t: t}
				trial.send("activity.created", nil)
				trial.send("activity.ready", nil)
				mission.prepare(trial)
				if got := runtime.Snapshot().State["phase"]; got != mission.phase {
					t.Fatalf("setup phase=%v, want%s", got, mission.phase)
				}
				vitality := 8
				if scenario == "no prior bound witness" {
					vitality = 15
				}
				if scenario == "missing native generation" {
					trial.send("strike.actor", map[string]any{"name": mission.actor, "sequence": 1,
						"authorityGeneration": 7, "bodyVitality": vitality, "retired": false})
				} else {
					trial.actor(mission.actor, 1, 7, vitality, false)
				}
				if scenario == "retired before report" {
					trial.actor(mission.actor, 2, 7, 0, true)
				} else if scenario != "no prior bound witness" && scenario != "missing native generation" {
					trial.actor(mission.actor, 2, 7, 0, false)
				}
				if scenario == "restart before report" {
					trial.send("strike.observation.restarted", nil)
				}
				report := map[string]any{"name": mission.actor, "authorityGeneration": 7, "destroyed": true}
				switch scenario {
				case "unqualified":
					report["destroyed"] = false
				case "wrong generation":
					report["authorityGeneration"] = 6
				case "wrong scene":
					report["scene"] = "departed"
				case "wrong epoch":
					report["epoch"] = 0
				case "wrong observation epoch":
					report["observationEpoch"] = 1
				}
				trial.send("strike.actor.destroyed", report)
				trial.send("strike.actor.destroyed", report)
				if got := runtime.Snapshot().State["phase"]; got != mission.phase {
					t.Fatalf("report or duplicate advanced phase to%v before a later getter", got)
				}
				trial.actor(mission.actor, 2, 7, 0, true)
				if got := runtime.Snapshot().State["phase"]; got != mission.phase {
					t.Fatalf("duplicate sequence advanced phase to%v", got)
				}
				generation := 7
				switch scenario {
				case "restart after report":
					trial.send("strike.observation.restarted", nil)
				case "generation replaced after report":
					generation = 8
				case "interrupted after report":
					trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
				}
				trial.actor(mission.actor, 3, generation, 0, true)
				state := runtime.Snapshot().State
				want := mission.phase
				if scenario == "valid" {
					want = mission.next
					if state[mission.earned] != true {
						t.Fatal("later retirement lost earned vehicle destruction", state)
					}
				}
				if state["phase"] != want || state["completed"] == true {
					t.Fatalf("phase=%v completed=%v, want%s without strike completion", state["phase"], state["completed"], want)
				}
				stats := state["stats"].(map[string]any)
				if stats["kills"] != float64(0) || stats["primary"] != float64(0) {
					t.Fatal("nonplayer destruction acquired player kill statistics", stats)
				}
				for _, command := range runtime.Snapshot().Pending {
					if command.Type == "activity.complete" || command.Type == "strike.quest.credit" {
						t.Fatal("vehicle progression granted strike or quest credit", command)
					}
				}
			})
		}
	}
}
