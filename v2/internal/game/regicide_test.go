package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func regicideTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.RegicideDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	return run, send
}

func regicideClear(send func(string, map[string]any), name string, sequence int) {
	send("strike.squad", map[string]any{"name": name, "sequence": sequence,
		"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
}

func regicideAsylum(t *testing.T, send func(string, map[string]any)) {
	t.Helper()
	send("strike.trigger", map[string]any{"name": "wall-arrival"})
	send("strike.trigger", map[string]any{"name": "wall-enter"})
	send("strike.scene.ready", map[string]any{"id": "founts"})
	send("strike.scene.ready", map[string]any{"id": "asylum"})
	send("strike.trigger", map[string]any{"name": "tower-arrival"})
}

func regicideClearAsylum(send func(string, map[string]any), sequence int) {
	for _, kind := range []struct {
		name  string
		count int
	}{{"minion", 8}, {"anchor", 3}} {
		for i := 1; i <= kind.count; i++ {
			regicideClear(send, fmt.Sprintf("asylum:door_%s%d_squad", kind.name, i), sequence)
		}
	}
}

func regicideActor(send func(string, map[string]any), name string, sequence, body int, retired bool, extra map[string]any) {
	data := map[string]any{"name": name, "sequence": sequence, "authorityGeneration": 1,
		"generation": 1, "bodyVitality": body, "retired": retired}
	for key, value := range extra {
		data[key] = value
	}
	send("strike.actor", data)
}

func regicideTerminal(send func(string, map[string]any), name string, liveSequence, serial int) {
	send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1, "killed": true,
		"requiresDeathWitness": true, "terminalSerial": serial, "currentLifetimeSequence": liveSequence})
}

func regicideKill(send func(string, map[string]any), name string, serial int) {
	// Ordinary one-shot ordering: full health is the first current getter.
	regicideActor(send, name, 1, 15, false, nil)
	regicideTerminal(send, name, 1, serial)
	regicideActor(send, name, 2, 0, true, nil)
}

func TestRegicideOrdinaryBossOrdersReachOnlyEarnedOutroAndResults(t *testing.T) {
	for _, first := range []string{"taaun", "baxx"} {
		t.Run(first+"-first", func(t *testing.T) {
			run, send := regicideTrial(t)
			regicideAsylum(t, send)
			regicideClearAsylum(send, 1)
			send("strike.trigger", map[string]any{"name": "henchmen"})
			second := "taaun"
			if first == second {
				second = "baxx"
			}
			if first == "baxx" {
				regicideActor(send, "taaun", 1, 9, false, nil)
			}
			beforeKill := len(run.Snapshot().Pending)
			regicideKill(send, first, 101)
			if run.Snapshot().State["phase"] != "henchmen" {
				t.Fatal("one boss incorrectly finished the pair")
			}
			pending := run.Snapshot().Pending
			restores := 0
			for _, command := range pending[beforeKill:] {
				if command.Type == "encounter.activate" && command.Objective == "restore" {
					restores++
				}
			}
			if restores != 1 {
				t.Fatal("first earned boss death did not withdraw its spawn authority")
			}
			beforeDuplicate := len(pending)
			regicideActor(send, first, 3, 0, true, nil)
			if len(run.Snapshot().Pending) != beforeDuplicate {
				t.Fatal("duplicate retirement reprojected the completed boss")
			}
			regicideKill(send, second, 102)
			if run.Snapshot().State["phase"] != "tower-portal" {
				t.Fatal("sequential full-health one-shot order softlocked", run.Snapshot().State)
			}
			send("strike.trigger", map[string]any{"name": "tower-enter"})
			send("strike.scene.ready", map[string]any{"id": "trenchway"})
			send("strike.trigger", map[string]any{"name": "bridge"})
			send("strike.trigger", map[string]any{"name": "orb-arrival"})
			send("strike.scene.ready", map[string]any{"id": "altar"})
			send("regicide.outro.retired", nil)
			if run.Snapshot().State["completed"] == true {
				t.Fatal("outro alone replaced Oryx")
			}
			send("strike.trigger", map[string]any{"name": "oryx-line"})
			// Adds never gate a timed Oryx attack or invent a mist threshold.
			regicideKill(send, "oryx", 103)
			if run.Snapshot().State["phase"] != "outro" || run.Snapshot().State["completed"] == true {
				t.Fatal("Oryx death must request and await the authored movie")
			}
			send("mission.countdown.elapsed", nil)
			send("regicide.outro.retired", nil)
			send("regicide.outro.retired", nil)
			send("mission.countdown.elapsed", nil)
			send("mission.countdown.elapsed", nil)
			counts := map[string]int{}
			for _, command := range run.Snapshot().Pending {
				counts[command.Type]++
			}
			if counts["activity.complete"] != 1 || counts["activity.results"] != 1 || counts["strike.quest.credit"] != 1 ||
				counts["cinematic.activate"] != 1 || counts["activity.xp"] != 0 || run.Snapshot().State["phase"] != "postgame" {
				t.Fatal("completion/results must be once-only with no inferred XP", counts)
			}
		})
	}
}

func TestRegicideFutureQuotaAndTriggerCannotBankProgress(t *testing.T) {
	run, send := regicideTrial(t)
	send("strike.trigger", map[string]any{"name": "wall-enter"})
	regicideClearAsylum(send, 1)
	regicideKill(send, "oryx", 9)
	if run.Snapshot().State["phase"] != "wall-approach" {
		t.Fatal("future event skipped the first authored approach")
	}
	regicideAsylum(t, send)
	regicideClearAsylum(send, 2)
	if run.Snapshot().State["phase"] != "henchmen-approach" || run.Snapshot().State["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("future quota poisoned the fresh current-phase observation, or became personal kills")
	}
}

func TestRegicideCurrentBossTerminalNeedsNewerSameGenerationRetirement(t *testing.T) {
	run, send := regicideTrial(t)
	regicideAsylum(t, send)
	regicideClearAsylum(send, 1)
	send("strike.trigger", map[string]any{"name": "henchmen"})
	regicideActor(send, "taaun", 1, 15, false, nil)
	regicideTerminal(send, "taaun", 1, 22)
	regicideActor(send, "taaun", 1, 0, true, nil)
	regicideActor(send, "taaun", 2, 0, true, map[string]any{"generation": 2})
	regicideActor(send, "taaun", 3, 0, true, map[string]any{"epoch": -1})
	if run.Snapshot().State["phase"] != "henchmen" {
		t.Fatal("stale/nonmatching retirement released the Rupture")
	}
	regicideActor(send, "taaun", 4, 0, true, nil)
	if run.Snapshot().State["phase"] != "henchmen" {
		t.Fatal("Ta'aun alone released the second Rupture")
	}
	regicideKill(send, "baxx", 23)
	if run.Snapshot().State["phase"] != "tower-portal" {
		t.Fatal("fresh same-generation terminal/retirement did not close the pair")
	}
}

func TestRegicideDeathAndObserverReplacementResetOnlyPartialBossAttempt(t *testing.T) {
	for _, replacement := range []bool{false, true} {
		t.Run(fmt.Sprint(replacement), func(t *testing.T) {
			run, send := regicideTrial(t)
			regicideAsylum(t, send)
			regicideClearAsylum(send, 1)
			send("strike.trigger", map[string]any{"name": "henchmen"})
			regicideKill(send, "taaun", 1)
			if replacement {
				send("strike.observation.restarted", nil)
				send("strike.scene.ready", map[string]any{"id": "asylum"})
			} else {
				send("combat.report", map[string]any{"kind": "death", "solo": true})
				send("player.respawned", nil)
			}
			regicideKill(send, "baxx", 2)
			if run.Snapshot().State["phase"] != "henchmen" || run.Snapshot().State["asylumCleared"] != true ||
				run.Snapshot().State["wallPortalEntered"] != true {
				t.Fatal("partial boss death was borrowed, or complete travel/quota facts were lost")
			}
			regicideKill(send, "taaun", 3)
			if run.Snapshot().State["phase"] != "henchmen" {
				t.Fatal("future unreleased Baxx terminal was banked across reset")
			}
			regicideKill(send, "baxx", 4)
			if run.Snapshot().State["phase"] != "tower-portal" {
				t.Fatal("fresh retry pair did not complete")
			}
		})
	}
}

func TestRegicidePartialAsylumResetDoesNotBorrowAnEarlierQuotaReceipt(t *testing.T) {
	run, send := regicideTrial(t)
	regicideAsylum(t, send)
	regicideClear(send, "asylum:door_minion1_squad", 1)
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("player.respawned", nil)
	regicideClear(send, "asylum:door_minion1_squad", 2)
	clears := run.Snapshot().State["asylumClears"].(map[string]any)
	if clears["asylum:door_minion1_squad"] == true {
		t.Fatal("a completed earlier-generation receipt requalified after reset")
	}
	for _, kind := range []struct {
		name  string
		count int
	}{{"minion", 8}, {"anchor", 3}} {
		for i := 1; i <= kind.count; i++ {
			send("strike.squad", map[string]any{"name": fmt.Sprintf("asylum:door_%s%d_squad", kind.name, i),
				"sequence": 3, "generation": 2, "authorityGeneration": 2,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	if run.Snapshot().State["phase"] != "henchmen-approach" {
		t.Fatal("fresh authority generation could not clear the rebuilt Asylum")
	}
}
