package game_test

import (
	"maps"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type lastArrayPickupTrial struct {
	*missionHarness
}

func newLastArrayPickupTrial(t *testing.T) *lastArrayPickupTrial {
	t.Helper()
	h := openMission(t, game.LastArrayDefinition())
	h.dispatch("activity.created", nil)
	h.dispatch("activity.ready", nil)
	h.dispatch("strike.scene.ready", map[string]any{"id": "skywatch"})
	h.dispatch("strike.trigger", map[string]any{"name": "find_ghosts"})
	return &lastArrayPickupTrial{missionHarness: h}
}

func (trial *lastArrayPickupTrial) send(kind string, data map[string]any) {
	trial.t.Helper()
	trial.dispatch(kind, data)
}

func (trial *lastArrayPickupTrial) pickup(serial int, changes map[string]any) {
	trial.t.Helper()
	data := map[string]any{
		"name": "ghost_pickup", "trusted": true, "target": uint32(0xda728072),
		"serial": serial, "mapBubble": 0,
	}
	maps.Copy(data, changes)
	trial.dispatch("strike.pickup", data)
}

func TestLastArrayFullPlaythroughAndPickupGuards(t *testing.T) {
	t.Run("arrival-and-unqualified-inputs", func(t *testing.T) {
		h := openMission(t, game.LastArrayDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("strike.trigger", map[string]any{"name": "find_ghosts"})
		h.requirePhase("loading")
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "skywatch"})
		h.dispatch("strike.trigger", map[string]any{"name": "find_ghosts", "observationEpoch": -1})
		h.requirePhase("reach_ghosts")
		h.dispatch("strike.trigger", map[string]any{"name": "find_ghosts"})
		h.requirePhase("recover_ghosts")
		for i := range 3 {
			h.dispatch("combat.report", map[string]any{"kind": "kill", "serial": i + 1, "character": "guardian"})
			h.dispatch("strike.collectible", map[string]any{"name": "ghost", "count": i + 1})
		}
		h.dispatch("strike.scene.ready", map[string]any{"id": "array"})
		h.dispatch("strike.interaction", map[string]any{"name": "terminal"})
		h.requirePhase("recover_ghosts")
		if h.hasCommand("activity.complete", "") || h.hasCommand("encounter.activate", "wave_1") {
			t.Fatal("unqualified input released future commands")
		}
	})

	t.Run("pickup-negative-guards", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			changes map[string]any
		}{
			{"untrusted", map[string]any{"trusted": false}},
			{"foreign_name", map[string]any{"name": "core_pickup"}},
			{"wrong_target", map[string]any{"target": uint32(0x8c52c41d)}},
			{"wrong_map", map[string]any{"mapBubble": 9}},
			{"wrong_scene", map[string]any{"scene": "array"}},
			{"stale_epoch", map[string]any{"epoch": -1}},
			{"stale_obs", map[string]any{"observationEpoch": -1}},
			{"zero_serial", map[string]any{"serial": 0}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				trial := newLastArrayPickupTrial(t)
				trial.pickup(17, tc.changes)
				if trial.snapshot().State["recoveredGhosts"] != float64(0) || trial.phase() != "recover_ghosts" {
					t.Fatal("unqualified pickup advanced recovery")
				}
			})
		}
	})

	t.Run("pickups-station-three-waves-and-final-approach", func(t *testing.T) {
		trial := newLastArrayPickupTrial(t)
		// Deduplicated serials across observation restart.
		trial.pickup(0x0aefecb1, nil)
		trial.pickup(0x0aefecb1, nil)
		trial.send("strike.observation.restarted", nil)
		trial.pickup(0x0aefecb2, nil)
		if trial.snapshot().State["recoveredGhosts"] != float64(1) {
			t.Fatal("duplicate or pre-ready pickup incremented count")
		}
		trial.send("strike.scene.ready", map[string]any{"id": "skywatch"})
		trial.pickup(0x0aefecb1, nil)
		trial.pickup(0x0aefecb2, nil)
		trial.pickup(0x0aefecb3, nil)
		trial.requirePhase("station")
		if !trial.hasCommand("encounter.activate", "ghosts_recovered") || !trial.hasCommand("objective.activate", "station") {
			t.Fatal("recovery did not emit ghosts_recovered and station objective")
		}

		trial.send("strike.scene.ready", map[string]any{"id": "array"})
		if !trial.hasCommand("encounter.activate", "route") {
			t.Fatal("array entry did not emit route cohort")
		}
		monitor := func(name string) {
			trial.send("last-array.monitor", map[string]any{"name": name, "count": 1, "revision": trial.snapshot().State["arrayMonitorRevision"]})
		}
		clear := func(name string, quota []int) {
			trial.send("strike.squad", map[string]any{"name": name, "authorityGeneration": 1, "generation": 1, "quota": quota, "consumedByTemplate": quota})
		}
		monitor("station")
		clear("sq_fallen_controlentrance01", []int{3, 2})
		clear("sq_fallen_controlentrance_shanks", []int{4})
		clear("sq_fallen_controlentrance_guards", []int{1, 1})
		trial.requirePhase("terminal")

		trial.send("strike.trigger", map[string]any{"name": "finish_approach", "serial": 1354288194})
		trial.send("strike.interaction", map[string]any{"name": "terminal"})
		monitor("assault")
		waves := [][]string{
			{"sq_hive_assault_thrall_first1", "sq_hive_assault_thrall_first2", "sq_hive_assault_heavy01a"},
			{"sq_hive_assault_trooper02a", "sq_hive_assault_trooper02b", "sq_hive_assault_heavy02a"},
			{"sq_hive_assault_trooper03a", "sq_hive_assault_trooper03b", "sq_hive_assault_trooper03c", "sq_hive_assault_heavy03a"},
		}
		for idx, wave := range waves {
			for m, name := range wave {
				count := 2
				if idx == 0 {
					count = 3
				}
				if m == len(wave)-1 {
					count = 1
				}
				clear(name, []int{count})
			}
		}
		trial.requirePhase("finish")
		trial.send("strike.interaction", map[string]any{"name": "finish"})
		trial.send("strike.trigger", map[string]any{"name": "finish_approach", "observationEpoch": -1})
		if trial.completed() {
			t.Fatal("stale final approach completed mission")
		}
		trial.send("strike.observation.restarted", nil)
		trial.send("strike.scene.ready", map[string]any{"id": "array"})
		trial.send("strike.trigger", map[string]any{"name": "finish_approach", "serial": 1354288195})
		trial.send("strike.trigger", map[string]any{"name": "finish_approach", "serial": 1354288195})
		trial.requirePhase("mission_complete")
		if trial.commandCount("activity.complete", "") != 1 {
			t.Fatal("final approach did not complete once")
		}
	})
}

func TestLastArrayRecoverySupplyAndOptionalSkirmish(t *testing.T) {
	t.Run("exhaustion-and-interrupted-respawn", func(t *testing.T) {
		trial := newLastArrayPickupTrial(t)
		trial.pickup(31, nil)
		trial.pickup(32, nil)
		trial.send("strike.squad", map[string]any{"name": "recovery_vandals", "authorityGeneration": 1, "generation": 1, "quota": []int{3}, "consumedByTemplate": []int{3}})
		trial.send("strike.observation.restarted", nil)
		trial.send("strike.scene.ready", map[string]any{"id": "skywatch"})
		if trial.hasCommand("encounter.activate", "recover_ghosts_retry") {
			t.Fatal("reconnect replenished supply")
		}
		// Remaining pending drop can still finish recovery.
		trial.pickup(33, nil)
		trial.requirePhase("station")

		// Interrupted personal respawn restarts only remaining supply (quota=1).
		r := newLastArrayPickupTrial(t)
		r.pickup(31, nil)
		r.pickup(32, nil)
		r.send("player.respawned", nil)
		if r.hasCommand("encounter.activate", "recover_ghosts_retry") {
			t.Fatal("uninterrupted respawn restarted supply")
		}
		r.send("combat.report", map[string]any{"kind": "death", "solo": true})
		r.send("player.respawned", map[string]any{"scene": "array"})
		r.send("player.respawned", nil)
		r.send("player.respawned", nil)
		if r.commandCount("encounter.activate", "recover_ghosts_retry") != 1 || r.snapshot().State["recoveryQuota"] != float64(1) {
			t.Fatal("personal respawn did not request single finite supply retry")
		}
		r.pickup(31, nil)
		if r.snapshot().State["recoveredGhosts"] != float64(2) {
			t.Fatal("respawn lost pickup serial deduplication")
		}
	})

	t.Run("lunar-skirmish-is-optional", func(t *testing.T) {
		h := openMission(t, game.LastArrayDefinition())
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "lunar_upper"})
		h.dispatch("strike.scene.ready", map[string]any{"id": "lunar_upper"})
		if h.commandCount("encounter.activate", "lunar-skirmish") != 1 {
			t.Fatal("fresh lunar admission did not emit lunar-skirmish once")
		}
		h.dispatch("strike.scene.ready", map[string]any{"id": "skywatch"})
		h.dispatch("strike.trigger", map[string]any{"name": "find_ghosts"})
		h.requirePhase("recover_ghosts")
	})
}
