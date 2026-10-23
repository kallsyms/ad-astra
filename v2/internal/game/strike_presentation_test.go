package game_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestOrdinaryStrikeArrivalWaitsForSceneAndPersistsOnce(t *testing.T) {
	for _, trial := range []struct {
		definition game.Definition
		scene      string
	}{
		{game.CerberusVaeIIIDefinition(), "mesa"}, {game.DustPalaceDefinition(), "route-6"},
		{game.EchoChamberDefinition(), "route-28"}, {game.FallenSaberDefinition(), "route-11"},
		{game.NexusDefinition(), "commons"}, {game.ShadowThiefDefinition(), "launch-tubes"},
		{game.ShieldBrothersDefinition(), "route-19"},
		{game.SunlessCellDefinition(), "route-19"}, {game.UndyingMindDefinition(), "lower"},
		{game.WillOfCrotaDefinition(), "route-11"}, {game.WintersRunDefinition(), "route-20"},
	} {
		t.Run(trial.definition.Activity, func(t *testing.T) {
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", trial.definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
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
				if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			count := func() int {
				count := 0
				for _, command := range runtime.Snapshot().Pending {
					if command.Type == "encounter.activate" && command.Objective == "presentation/arrival" {
						count++
					}
				}
				return count
			}
			send("activity.ready", nil)
			if count() != 0 {
				t.Fatal("arrival spoke before an admitted scene")
			}
			send("strike.scene.ready", map[string]any{"id": trial.scene})
			if count() != 1 {
				t.Fatal("admitted initial scene omitted arrival")
			}
			pending := runtime.Snapshot().Pending
			lastObjectives := []string{"presentation/arrival"}
			if trial.definition.Activity == "will-of-crota" {
				// Will refreshes retained music after its one-time arrival. Both
				// remain behind mandatory scene setup, with no extra effects.
				lastObjectives = append(lastObjectives, "music-state")
			}
			if len(pending) < len(lastObjectives) {
				t.Fatal("arrival tail is missing", pending)
			}
			assertStrikeCheckpointEffectsAppend(t, pending[:len(pending)-len(lastObjectives)], pending, lastObjectives...)
			if err := runtime.Drain(t.Context(), func(game.Command) error { return errors.New("transport unavailable") }); err == nil {
				t.Fatal("failed publication disappeared")
			}
			raw, err := json.Marshal(runtime.Snapshot())
			if err != nil {
				t.Fatal(err)
			}
			runtime, err = game.OpenDefinition(t.Context(), t.Name(), "guardian", trial.definition, &definitionStore{state: raw})
			if err != nil {
				t.Fatal(err)
			}
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": trial.scene})
			if count() != 1 {
				t.Fatal("duplicate readiness or reopen replayed arrival")
			}
		})
	}
}

func TestOrdinaryStrikeArrivalsDoNotLeakIntoTakenOrQuestPolicies(t *testing.T) {
	for _, definition := range []game.Definition{
		game.DustPalaceTakenDefinition(), game.CerberusVaeIIITakenDefinition(), game.UndyingMindTakenDefinition(true),
		game.WintersRunTakenDefinition(), game.FallenSaberSleeperQuestDefinition(),
		game.SunlessCellSwordQuestDefinition(), game.ShieldBrothersShotgunQuestDefinition(),
	} {
		t.Run(definition.Activity, func(t *testing.T) {
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "ready", Type: "activity.ready"}); err != nil {
				t.Fatal(err)
			}
			state := runtime.Snapshot().State
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "scene", Type: "strike.scene.ready", Data: map[string]any{
				"id": "route-19", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
			}}); err != nil {
				t.Fatal(err)
			}
			for _, command := range runtime.Snapshot().Pending {
				if command.Type == "encounter.activate" && command.Objective == "presentation/arrival" {
					t.Fatal("ordinary cue entered a separately scoped variant")
				}
			}
		})
	}
}

func TestOrdinaryStrikeLegacyEarnedSnapshotDoesNotInventArrival(t *testing.T) {
	raw, err := os.ReadFile("testdata/summoning-pits-earned-arena-20261009.json")
	if err != nil {
		t.Fatal(err)
	}
	var saved game.Snapshot
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if _, exists := saved.State["presentationArrivalPending"]; exists {
		t.Fatal("independent legacy snapshot unexpectedly contains the new landing flag")
	}
	definition := game.SummoningPitsDefinition()
	definition.ActivityHash = saved.ActivityHash
	probe, err := game.OpenDefinition(t.Context(), "presentation-capability-migration", saved.Owner, definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Explicitly migrate only the capability hash, as the independent earned
	// fixture's existing regression does. Its progress and counters remain intact.
	saved.DefinitionHash = probe.Snapshot().DefinitionHash
	raw, err = json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), saved.ID, saved.Owner, definition, &definitionStore{state: raw})
	if err != nil {
		t.Fatal(err)
	}
	for index, kind := range []string{"activity.ready", "strike.observation.restarted", "strike.scene.ready"} {
		state := runtime.Snapshot().State
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("legacy/%d", index), Type: kind, Data: map[string]any{
			"id": "gatehouse", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "presentation/") {
			t.Fatal("an earned legacy continuation invented historical narration", command.Objective)
		}
	}
	state := runtime.Snapshot().State
	if state["gateComplete"] != true || state["stats"].(map[string]any)["kills"] != float64(17) {
		t.Fatal("presentation migration changed independent earned progress", state)
	}
}

func TestOrdinaryStrikeEarnedRestorationDoesNotReplayHistoricalAnnouncements(t *testing.T) {
	type sendEvent func(string, map[string]any)
	clear := func(send sendEvent, names ...string) {
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
				"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	for _, trial := range []struct {
		definition                   game.Definition
		scene, outside, cue, restore string
		prepare                      func(sendEvent)
	}{
		{game.NexusDefinition(), "engineering", "dig_site", "upper-open", "nexus_engineering_clear", func(send sendEvent) {
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": "engineering"})
			clear(send, "servitor_1", "servitor_2", "servitor_3")
		}},
		{game.WintersRunDefinition(), "dock", "ash_coves", "open", "dock_open", func(send sendEvent) {
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": "dock"})
			clear(send, "dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_vex01", "dock:sq_vex02")
			send("strike.interaction", map[string]any{"name": "ghost_terminal"})
			clear(send, "dock:sq_wave01_minotaur", "dock:sq_wave01_goblins01", "dock:sq_wave01_goblins02")
			clear(send, "dock:sq_wave02_goblins01", "dock:sq_wave02_goblins02", "dock:sq_wave02_hobgoblins", "dock:sq_wave02_snipers")
			clear(send, "dock:sq_wave03_hydra", "dock:sq_wave03_harpies01", "dock:sq_wave03_harpies02")
		}},
		{game.ShieldBrothersDefinition(), "hold", "deck", "tank-clear", "hold_open", func(send sendEvent) {
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": "hold"})
			send("strike.actor.killed", map[string]any{"name": "tank", "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
			send("strike.actor", map[string]any{"name": "tank", "sequence": 1, "authorityGeneration": 7, "generation": 7, "bodyVitality": 0, "retired": false})
		}},
	} {
		t.Run(trial.definition.Activity, func(t *testing.T) {
			runtime, send := authoredMissionTrial(t, trial.definition)
			trial.prepare(send)
			positive := false
			for _, command := range runtime.Snapshot().Pending {
				positive = positive || command.Type == "encounter.activate" && command.Objective == "presentation/"+trial.cue
			}
			if !positive {
				t.Fatal("current-life earned transition omitted its announcement")
			}
			saved := runtime.Snapshot()
			// Model the pre-presentation snapshot shape after genuinely earning
			// the gate through the serving script, leaving all progression intact.
			for key := range saved.State {
				if strings.HasPrefix(key, "presentation") {
					delete(saved.State, key)
				}
			}
			saved.Pending = nil
			raw, err := json.Marshal(saved)
			if err != nil {
				t.Fatal(err)
			}
			runtime, err = game.OpenDefinition(t.Context(), saved.ID, saved.Owner, trial.definition, &definitionStore{state: raw})
			if err != nil {
				t.Fatal(err)
			}
			for index, scene := range []string{trial.outside, trial.scene} {
				state := runtime.Snapshot().State
				if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("legacy-return/%d", index), Type: "strike.scene.ready", Data: map[string]any{
					"id": scene, "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
				}}); err != nil {
					t.Fatal(err)
				}
			}
			restored := false
			for _, command := range runtime.Snapshot().Pending {
				if command.Type != "encounter.activate" {
					continue
				}
				if strings.HasPrefix(command.Objective, "presentation/") {
					t.Fatal("earned restoration replayed historical speech", command.Objective)
				}
				restored = restored || command.Objective == trial.restore
			}
			if !restored {
				t.Fatal("negative speech control suppressed the real earned door restoration")
			}
		})
	}
}
