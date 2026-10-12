package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type undyingTrial struct {
	t       *testing.T
	runtime *game.Instance
	serial  int
}

func newUndyingTrial(t *testing.T, taken, quest bool) *undyingTrial {
	t.Helper()
	definition := game.UndyingMindDefinition()
	if taken {
		definition = game.UndyingMindTakenDefinition(quest)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := &undyingTrial{t: t, runtime: runtime}
	h.send("activity.created", nil)
	h.send("activity.ready", nil)
	return h
}

func (h *undyingTrial) send(kind string, data map[string]any) {
	h.t.Helper()
	if data == nil {
		data = map[string]any{}
	}
	state := h.runtime.Snapshot().State
	for _, key := range []string{"scene", "epoch", "observationEpoch"} {
		if _, exists := data[key]; exists {
			continue
		}
		stateKey := key
		if key == "epoch" {
			stateKey = "sceneEpoch"
		}
		data[key] = state[stateKey]
	}
	h.serial++
	if err := h.runtime.Dispatch(h.t.Context(), game.Event{ID: fmt.Sprint(h.serial), Type: kind, Data: data}); err != nil {
		h.t.Fatal(err)
	}
}

func (h *undyingTrial) phase(want string) {
	h.t.Helper()
	if got := h.runtime.Snapshot().State["phase"]; got != want {
		h.t.Fatalf("phase=%v, want %s", got, want)
	}
}

func (h *undyingTrial) clear(names ...string) {
	h.t.Helper()
	for _, name := range names {
		h.send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 2,
			"authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func (h *undyingTrial) kill(name string) {
	h.t.Helper()
	h.send("strike.actor.killed", map[string]any{"name": name, "killed": true,
		"authorityGeneration": 2, "requiresDeathWitness": true})
	h.send("strike.actor", map[string]any{"name": name, "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "bodyVitality": 0, "retired": false})
}

func TestUndyingMindOriginalStagesReentryAndExactBossDeath(t *testing.T) {
	h := newUndyingTrial(t, false, false)
	h.send("strike.scene.ready", map[string]any{"id": "lower"})
	h.clear("sq_harpy_right")
	h.send("strike.scene.ready", map[string]any{"id": "route-12"})
	h.send("strike.scene.ready", map[string]any{"id": "lower"})
	h.clear("sq_harpy_left", "sq_sniper_right", "sq_sniper_left")
	h.phase("lower-wave-1")
	h.clear("wave_3_back._squad[0]") // Future clears cannot be banked.
	h.clear("wave_1_back._squad[0]", "wave_1_front._squad[0]", "wave_1_front_1._squad[0]")
	h.phase("lower-wave-2")
	h.clear("wave_2_front._squad[0]", "wave_2_top._squad[0]", "wave_2_top_1._squad[0]", "wave_2_harpy1._squad[0]", "wave_2_harpy2._squad[0]")
	h.phase("lower-wave-3")
	h.clear("wave_3_back._squad[0]", "wave_boss._squad[0]", "wave_3_harpy1._squad[0]", "wave_3_harpy2._squad[0]")
	h.phase("travel")
	h.send("strike.scene.ready", map[string]any{"id": "upper"})
	h.clear("sq_bottom", "sq_bottom_1", "sq_stair_a", "sq_stair_b", "sq_stair_c", "sq_stair_d", "sq_stair_upper")
	h.phase("cyclops")
	h.kill("cyclops")
	h.phase("travel")
	h.send("strike.scene.ready", map[string]any{"id": "boss-room"})
	h.send("strike.trigger", map[string]any{"name": "boss-start"})
	h.phase("boss-entry")
	h.clear("sq_entry_probe", "sq_entry_anchor", "sq_entry_upper")
	h.phase("boss")
	h.send("strike.actor", map[string]any{"name": "undying-mind", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "bodyVitality": 0, "retired": false})
	h.phase("boss") // A zero getter alone cannot declare a kill.
	h.send("strike.actor.killed", map[string]any{"name": "undying-mind", "killed": true,
		"authorityGeneration": 2, "requiresDeathWitness": true})
	h.phase("mission_complete")
	h.send("mission.countdown.elapsed", nil)
	h.send("mission.countdown.elapsed", nil)
	h.phase("postgame")
	counts := map[string]int{}
	for _, command := range h.runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("completion/results were not exactly once", counts)
	}
}

func TestUndyingMindTakenBlightsAndHungerPangs(t *testing.T) {
	h := newUndyingTrial(t, true, true)
	h.send("strike.scene.ready", map[string]any{"id": "lower"})
	h.clear("sq_initial_vex_left_1", "sq_initial_vex_left_2", "sq_initial_vex_right_1", "sq_initial_vex_right_2", "sq_initial_vex_sniper",
		"sq_initial_taken_base", "sq_initial_taken_center", "sq_initial_taken_left", "sq_initial_taken_right")
	h.phase("lower-polyps")
	h.send("strike.object", map[string]any{"name": "lower-polyp-a", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "hasLiveEntity": false, "boundDead": false})
	h.phase("lower-polyps") // Unloading a blight is not destroying it.
	for _, name := range []string{"lower-polyp-a", "lower-polyp-b1", "lower-polyp-b2", "lower-polyp-b3"} {
		h.send("strike.object", map[string]any{"name": name, "sequence": 2,
			"generation": 2, "authorityGeneration": 2, "boundDead": true})
	}
	h.phase("lower-taken-boss")
	h.clear("sq_taken_blight_boss_1", "sq_taken_blight_boss_2")
	h.send("strike.scene.ready", map[string]any{"id": "upper"})
	h.clear("sq_initial_taken_1", "sq_initial_taken_2", "sq_initial_vex_1", "sq_initial_vex_2")
	h.phase("upper-polyps")
	for _, name := range []string{"upper-polyp-1", "upper-polyp-2"} {
		h.send("strike.object", map[string]any{"name": name, "sequence": 1,
			"generation": 2, "authorityGeneration": 2, "boundDead": true})
	}
	h.phase("upper-necro")
	h.kill("necromancer")
	h.phase("cyclops")
	h.kill("cyclops")
	h.send("strike.scene.ready", map[string]any{"id": "boss-room"})
	h.clear("sq_hypo_vex_intro", "sq_hypo_vex_gate")
	h.send("strike.trigger", map[string]any{"name": "boss-start"})
	h.phase("boss")
	h.kill("undying-mind")
	h.phase("boss") // A one-shot cannot bypass the quest's named knight.
	h.send("strike.scene.ready", map[string]any{"id": "route-10"})
	h.send("strike.scene.ready", map[string]any{"id": "boss-room"})
	h.send("strike.observation.restarted", nil)
	h.clear("sq_named_knight")
	h.phase("boss") // Quota alone cannot credit or clear the quest's knight.
	h.send("strike.quest.kill", map[string]any{"name": "sq_named_knight", "authorityGeneration": 2,
		"combatantHash": uint32(0x915f60d2), "requiresDeathWitness": false})
	h.phase("mission_complete") // Earned boss death survives re-entry/rebinding.
}

func TestUndyingMindCheckpointRejectsOldAttempt(t *testing.T) {
	h := newUndyingTrial(t, false, false)
	h.send("strike.scene.ready", map[string]any{"id": "lower"})
	h.clear("sq_harpy_right")
	oldEpoch := h.runtime.Snapshot().State["sceneEpoch"].(float64)
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	h.send("strike.checkpoint.retry", map[string]any{"epoch": oldEpoch + 1})
	h.send("strike.squad", map[string]any{"name": "sq_harpy_right", "epoch": oldEpoch,
		"sequence": 1, "generation": 2, "authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	h.clear("sq_harpy_left", "sq_sniper_right", "sq_sniper_left")
	h.phase("lower-initial")
	h.clear("sq_harpy_right")
	h.phase("lower-wave-1")
}
