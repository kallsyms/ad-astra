package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var siegeWarmindHallGroups = []string{"sq_hall_trooper_a", "sq_hall_trooper_b", "sq_hall_knight_a", "sq_hall_knight_b",
	"sq_hall_thrall_a", "sq_hall_thrall_b", "sq_hall_thrall_c"}
var siegeWarmindControlGroups = []string{"sq_control_knight", "sq_control_thrall", "sq_control_thrall2", "sq_control_trooper_a", "sq_control_trooper_b"}

func siegeWarmindTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.SiegeOfTheWarmindDefinition())
	send("activity.ready", nil)
	return run, send
}

func siegeWarmindClear(send func(string, map[string]any), name string, sequence int, changes map[string]any) {
	quota := []int{1}
	switch name {
	case "sq_control_thrall", "sq_control_thrall2", "sq_hall_thrall_a", "sq_hall_thrall_b", "sq_hall_thrall_c":
		quota = []int{1, 1}
	}
	event := map[string]any{"name": name, "sequence": sequence, "authorityGeneration": 1,
		"generation": 1, "quota": quota, "consumedByTemplate": quota}
	for key, value := range changes {
		event[key] = value
	}
	send("strike.squad", event)
}

func siegeWarmindActor(send func(string, map[string]any), name string, sequence, body int, retired bool, changes map[string]any) {
	event := map[string]any{"name": name, "sequence": sequence, "generation": 1, "authorityGeneration": 1,
		"bodyVitality": body, "retired": retired}
	for key, value := range changes {
		event[key] = value
	}
	send("strike.actor", event)
}

func siegeWarmindKill(send func(string, map[string]any), name string, sequence int) {
	send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1, "killed": true,
		"requiresDeathWitness": true, "allowsRetiredDeathWitness": true, "terminalSerial": 91,
		"currentLifetimeSequence": sequence})
}

func siegeWarmindEarnConsole(t *testing.T, run *game.Instance, send func(string, map[string]any)) {
	t.Helper()
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	send("strike.trigger", map[string]any{"name": "bunker_approach"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	for _, name := range siegeWarmindHallGroups {
		siegeWarmindClear(send, name, 1, nil)
	}
	for _, name := range siegeWarmindControlGroups {
		siegeWarmindClear(send, name, 1, nil)
	}
	if run.Snapshot().State["phase"] != "console" {
		t.Fatal("source Hive and Hallowed Knight quotas did not arm console")
	}
	send("strike.trigger", map[string]any{"name": "console_approach"})
}

func siegeWarmindClearIntro(send func(string, map[string]any)) {
	for _, suffix := range []string{"", "_1", "_2", "_3", "_4", "_5"} {
		siegeWarmindClear(send, "sq_minions_init_thrall"+suffix, 1, nil)
	}
}

func siegeWarmindClearPortals(send func(string, map[string]any), first, end int) {
	for portal := first; portal < end; portal++ {
		for _, kind := range []string{"wizard", "a", "b", "c", "d"} {
			siegeWarmindClear(send, fmt.Sprintf("sq_minions_%s%d", kind, portal), 1, nil)
		}
	}
}

func siegeWarmindBossTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := siegeWarmindTrial(t)
	siegeWarmindEarnConsole(t, run, send)
	siegeWarmindActor(send, "omnigul", 1, 10, false, nil)
	siegeWarmindClearIntro(send)
	siegeWarmindClearPortals(send, 0, 1)
	siegeWarmindClearPortals(send, 1, 3)
	siegeWarmindClearPortals(send, 3, 6)
	if run.Snapshot().State["phase"] != "boss" || run.Snapshot().State["wavesCleared"] != float64(3) {
		t.Fatal("three increasing source portal waves did not release unique Might")
	}
	return run, send
}

func TestSiegeOfTheWarmindApproachGatesRejectEarlyAndStaleReports(t *testing.T) {
	run, send := siegeWarmindTrial(t)
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "console_approach"})
	siegeWarmindClear(send, "sq_control_knight", 1, nil)
	if run.Snapshot().State["consoleActivated"] == true || run.Snapshot().State["hallCleared"] == true {
		t.Fatal("premature Vault visit banked an approach or quota")
	}
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	send("strike.trigger", map[string]any{"name": "bunker_approach", "epoch": -1})
	if run.Snapshot().State["bunkerOpened"] == true {
		t.Fatal("stale approach opened bunker")
	}
	send("strike.trigger", map[string]any{"name": "bunker_approach"})
	send("strike.trigger", map[string]any{"name": "bunker_approach"})
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "console_approach"})
	for _, name := range siegeWarmindHallGroups {
		siegeWarmindClear(send, name, 1, nil)
	}
	send("strike.trigger", map[string]any{"name": "console_approach"})
	for _, name := range siegeWarmindControlGroups {
		if name != "sq_control_knight" {
			siegeWarmindClear(send, name, 1, nil)
		}
	}
	if run.Snapshot().State["phase"] != "control" {
		t.Fatal("missing Hallowed Knight clear did not retain the core gate")
	}
	for _, negative := range []map[string]any{{"epoch": -1}, {"observationEpoch": -1},
		{"generation": 2}, {"consumedByTemplate": []int{0}}} {
		siegeWarmindClear(send, "sq_control_knight", 2, negative)
		if run.Snapshot().State["phase"] != "control" {
			t.Fatal("unearned Hallowed Knight report armed core", negative)
		}
	}
	siegeWarmindClear(send, "sq_control_knight", 3, nil)
	old := run.Snapshot().State["observationEpoch"]
	send("strike.observation.restarted", nil)
	send("strike.trigger", map[string]any{"name": "console_approach"})
	if run.Snapshot().State["consoleActivated"] == true {
		t.Fatal("replacement report before scene qualification started console")
	}
	send("strike.scene.ready", map[string]any{"id": "vault"})
	send("strike.trigger", map[string]any{"name": "console_approach", "observationEpoch": old})
	if run.Snapshot().State["consoleActivated"] == true {
		t.Fatal("prior reporter activated resumed console")
	}
	send("strike.trigger", map[string]any{"name": "console_approach"})
	send("strike.trigger", map[string]any{"name": "console_approach"})
	if run.Snapshot().State["phase"] != "intro" {
		t.Fatal("fresh phase-armed approach did not start native console sequence")
	}
	count := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "intro" {
			count++
		}
	}
	if count != 1 {
		t.Fatal("duplicate console entry recreated intro", count)
	}
}

func TestSiegeOfTheWarmindOmnigulDamageAndDistinctThreeWaveQuotas(t *testing.T) {
	run, send := siegeWarmindTrial(t)
	siegeWarmindEarnConsole(t, run, send)
	siegeWarmindClearIntro(send)
	siegeWarmindActor(send, "omnigul", 1, 15, false, nil)
	siegeWarmindActor(send, "omnigul_watch", 1, 10, false, nil)
	if run.Snapshot().State["phase"] != "intro" {
		t.Fatal("unbound/full or watch identity replaced the active damage gate")
	}
	siegeWarmindActor(send, "omnigul", 2, 10, false, nil)
	if run.Snapshot().State["phase"] != "wave-1" {
		t.Fatal("bound damage plus finite Thrall clears did not start defense")
	}
	siegeWarmindClearPortals(send, 1, 3)
	if run.Snapshot().State["phase"] != "wave-1" {
		t.Fatal("future portal quotas skipped wave1")
	}
	siegeWarmindClearPortals(send, 0, 1)
	if run.Snapshot().State["phase"] != "wave-2" {
		t.Fatal("distinct first portal did not advance wave2")
	}
	siegeWarmindClearPortals(send, 1, 3)
	if run.Snapshot().State["phase"] != "wave-3" {
		t.Fatal("two distinct portals did not advance wave3")
	}
	for portal := 3; portal < 6; portal++ {
		for _, kind := range []string{"a", "b", "c", "d"} {
			siegeWarmindClear(send, fmt.Sprintf("sq_minions_%s%d", kind, portal), 1, nil)
		}
	}
	siegeWarmindKill(send, "watcher", 1)
	siegeWarmindActor(send, "watcher", 2, 0, true, nil)
	if run.Snapshot().State["phase"] != "wave-3" {
		t.Fatal("one ambiguous Watcher identity cleared three separate quotas")
	}
	for portal := 3; portal < 6; portal++ {
		siegeWarmindClear(send, fmt.Sprintf("sq_minions_wizard%d", portal), 1, nil)
	}
	state := run.Snapshot().State
	if state["phase"] != "boss" || state["wavesCleared"] != float64(3) || state["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("quota progress fabricated kills or failed to release Might")
	}
}

func TestSiegeOfTheWarmindReplacementAndDeathRetryKeepEarnedStages(t *testing.T) {
	run, send := siegeWarmindTrial(t)
	siegeWarmindEarnConsole(t, run, send)
	siegeWarmindActor(send, "omnigul", 1, 10, false, nil)
	siegeWarmindClearIntro(send)
	siegeWarmindClearPortals(send, 0, 1)
	siegeWarmindClear(send, "sq_minions_wizard1", 1, nil)
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "vault"})
	state := run.Snapshot().State
	if state["phase"] != "wave-2" || state["wavesCleared"] != float64(1) ||
		state["squads"].(map[string]any)["sq_minions_wizard1"].(map[string]any)["cleared"] != true {
		t.Fatal("replacement lost a completed stage or replenished cleared Watcher")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	siegeWarmindClearPortals(send, 1, 3)
	if run.Snapshot().State["phase"] != "wave-2" {
		t.Fatal("interrupted quota advanced wave")
	}
	send("strike.checkpoint.retry", map[string]any{"scene": "vault", "epoch": state["sceneEpoch"].(float64) + 1})
	state = run.Snapshot().State
	if state["phase"] != "wave-2" || state["wavesCleared"] != float64(1) || state["hallCleared"] != true ||
		state["consoleActivated"] != true || state["introCleared"] != true || state["omnigulRetreated"] != true {
		t.Fatal("owned checkpoint retry replayed already earned rooms", state)
	}
	siegeWarmindClearPortals(send, 1, 3)
	if run.Snapshot().State["phase"] != "wave-3" {
		t.Fatal("fresh retry quota did not restore interrupted wave")
	}
}

func TestSiegeOfTheWarmindMightTerminalEndsAutomaticallyOnce(t *testing.T) {
	run, send := siegeWarmindBossTrial(t)
	siegeWarmindActor(send, "might", 1, 0, true, nil)
	siegeWarmindKill(send, "might", 1)
	if run.Snapshot().State["completed"] == true {
		t.Fatal("first unbound retired zero completed mission")
	}
	siegeWarmindActor(send, "might", 2, 2, false, nil)
	siegeWarmindKill(send, "might", 2)
	if run.Snapshot().State["completed"] == true {
		t.Fatal("terminal without new zero completed")
	}
	siegeWarmindActor(send, "might", 3, 0, true, nil)
	siegeWarmindKill(send, "might", 2)
	siegeWarmindActor(send, "might", 4, 0, true, nil)
	send("strike.trigger", map[string]any{"name": "final_approach"})
	send("object.interacted", map[string]any{"name": "console"})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range run.Snapshot().Pending {
		counts[command.Type]++
	}
	if run.Snapshot().State["phase"] != "postgame" || counts["activity.complete"] != 1 || counts["activity.results"] != 1 ||
		counts["activity.xp"] != 0 || counts["strike.quest.credit"] != 0 {
		t.Fatal("automatic Might ending duplicated or invented credit", counts)
	}
}

func TestSiegeOfTheWarmindMightRejectsForeignOrOldLifetime(t *testing.T) {
	for name, changes := range map[string]map[string]any{
		"wrong_scene": {"scene": "bunker"}, "old_epoch": {"epoch": -1}, "old_observer": {"observationEpoch": -1},
		"wrong_generation": {"generation": 2}, "unbound_retired": {"retired": true, "bodyVitality": 0},
	} {
		t.Run(name, func(t *testing.T) {
			run, send := siegeWarmindBossTrial(t)
			siegeWarmindActor(send, "might", 1, 2, false, changes)
			siegeWarmindKill(send, "might", 1)
			siegeWarmindActor(send, "might", 2, 0, true, nil)
			if run.Snapshot().State["completed"] == true {
				t.Fatal("wrong current lifetime corroborated Might", changes)
			}
		})
	}
}
