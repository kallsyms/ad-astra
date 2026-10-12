package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestBlightedChaliceRequiresEarnedDepositsAndBoundBossDeath(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.BlightedChaliceDefinition())
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase=%v, want %s", got, want)
		}
	}
	creditCount := func() int {
		count := 0
		for _, command := range runtime.Snapshot().Pending {
			if command.Type == "strike.quest.credit" && command.Objective == "chalice.complete" {
				count++
			}
		}
		return count
	}
	clear := func(name string) {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	deposit := func(lock, sequence, revision int, activeAuthority bool) {
		send("strike.object", map[string]any{"name": fmt.Sprintf("husk-lock-%d", lock),
			"sequence": sequence, "generation": 7, "authorityGeneration": 7, "hasLiveEntity": true,
			"authorityInteractionRevision": 4, "authorityInteractionActive": activeAuthority,
			"interactionRevision": revision, "interactionActive": true})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	send("strike.actor.killed", map[string]any{"name": "malok", "authorityGeneration": 7, "killed": true})
	phase("arrival") // An early arena visit cannot bypass the opening gates.
	send("strike.scene.ready", map[string]any{"id": "pits"})
	deposit(1, 1, 4, false)
	phase("opening-taken")
	clear("opening-taken-left")
	clear("opening-taken-right")
	for wave := 1; wave <= 3; wave++ {
		phase("hive-wave")
		clear(fmt.Sprintf("hive-thrall-%d", wave))
		clear(fmt.Sprintf("hive-floor-%d", wave))
		if wave > 1 {
			clear(fmt.Sprintf("hive-upper-%d", wave))
		}
		phase("husk-deposit")
		deposit(wave, 2, 3, false)
		deposit(wave, 3, 4, true)
		phase("husk-deposit") // Old arm revision and authority echo are not deposits.
		deposit(wave, 4, 4, false)
		deposit(wave, 5, 4, false)
		if got := runtime.Snapshot().State["locksOpened"]; got != float64(wave) {
			t.Fatal("duplicate deposit changed the earned lock count", got)
		}
	}
	phase("hunt")
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	send("strike.object", map[string]any{"name": "entrance-blight", "sequence": 1,
		"generation": 7, "authorityGeneration": 7, "hasLiveEntity": false})
	phase("outer-blight") // Streaming absence does not destroy a blight.
	send("strike.object", map[string]any{"name": "entrance-blight", "sequence": 2,
		"generation": 7, "authorityGeneration": 7, "hasLiveEntity": false, "boundDead": true})
	clear("shrine-worshipers")
	phase("malok")
	if creditCount() != 0 {
		t.Fatal("At the Gates credited before the boss fight")
	}
	for index, observation := range []struct {
		vitality, attackPhase, blightCycle int
	}{
		{12, 0, 2}, // 80%: still Boomer, two 10% intervals crossed.
		{11, 1, 2}, // Below 75%: napalm; no additional Blight interval.
		{4, 1, 7},  // Above 25%: a large hit refreshes one current cohort.
		{3, 2, 8},  // Below 25%: Axion Darts.
		{3, 2, 8},  // Repeated vitality cannot replenish enemies again.
		{14, 2, 8}, // Healing cannot rewind attack or replenishment progress.
	} {
		send("strike.actor", map[string]any{"name": "malok", "sequence": index + 1,
			"generation": 7, "authorityGeneration": 7, "bodyVitality": observation.vitality, "retired": false})
		send("strike.chalice.sense-complete", nil)
		state := runtime.Snapshot().State
		if state["malokPhase"] != float64(observation.attackPhase) || state["blightCycle"] != float64(observation.blightCycle) {
			t.Fatalf("vitality %d: attack=%v cycle=%v", observation.vitality, state["malokPhase"], state["blightCycle"])
		}
	}
	send("strike.actor.killed", map[string]any{"name": "malok", "authorityGeneration": 7,
		"requiresDeathWitness": true, "killed": true})
	phase("malok")
	if creditCount() != 0 {
		t.Fatal("At the Gates credited a terminal without its death witness")
	}
	send("strike.actor", map[string]any{"name": "malok", "sequence": 7,
		"generation": 7, "authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	phase("mission_complete")
	if creditCount() != 1 {
		t.Fatal("earned Malok death did not emit one At the Gates credit")
	}
	send("strike.actor.killed", map[string]any{"name": "malok", "authorityGeneration": 7,
		"requiresDeathWitness": true, "killed": true})
	send("strike.actor", map[string]any{"name": "malok", "sequence": 8,
		"generation": 7, "authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	phase("postgame")
	counts := map[string]int{}
	refreshes := 0
	for _, command := range runtime.Snapshot().Pending {
		counts[command.Type]++
		if command.Type == "encounter.activate" && command.Objective == "chalice-blights-refresh" {
			refreshes++
		}
	}
	if refreshes != 3 {
		t.Fatalf("Blight refreshes=%d; repeated/healed vitality or skipped intervals produced extra cohorts", refreshes)
	}
	if creditCount() != 1 || counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("completion and rewards must happen once", counts)
	}
}

func TestBlightedChaliceRetryPreservesOpenedLocks(t *testing.T) {
	runtime, send := authoredMissionTrial(t, game.BlightedChaliceDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "pits"})
	for _, name := range []string{"opening-taken-left", "opening-taken-right", "hive-thrall-1", "hive-floor-1"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 2,
			"authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("strike.object", map[string]any{"name": "husk-lock-1", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("a teammate death must not reset the shared encounter")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	before := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("strike.checkpoint.retry", map[string]any{"epoch": before + 1})
	state := runtime.Snapshot().State
	if state["locksOpened"] != float64(1) || state["phase"] != "hive-wave" || state["interrupted"] == true {
		t.Fatal("retry lost an earned lock or failed to rearm the remaining encounter", state)
	}
	restores := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "chalice-unlock-1" {
			restores++
		}
	}
	if restores != 2 {
		t.Fatalf("earned lock was not restored physically on retry: %d unlock projections", restores)
	}
	send("strike.object", map[string]any{"name": "husk-lock-2", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "epoch": before,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
	if runtime.Snapshot().State["locksOpened"] != float64(1) {
		t.Fatal("a pre-wipe observation advanced the new attempt")
	}
}

func chaliceHuskTrial(t *testing.T, currentLock int) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, send := authoredMissionTrial(t, game.BlightedChaliceDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "pits"})
	clear := func(name string) {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 2,
			"authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	clear("opening-taken-left")
	clear("opening-taken-right")
	for lock := 1; lock <= currentLock; lock++ {
		clear(fmt.Sprintf("hive-thrall-%d", lock))
		clear(fmt.Sprintf("hive-floor-%d", lock))
		if lock > 1 {
			clear(fmt.Sprintf("hive-upper-%d", lock))
		}
		if lock < currentLock {
			send("strike.object", map[string]any{"name": fmt.Sprintf("husk-lock-%d", lock),
				"sequence": 1, "generation": 2, "authorityGeneration": 2,
				"authorityInteractionRevision": 1, "authorityInteractionActive": false,
				"interactionRevision": 1, "interactionActive": true})
		}
	}
	if state := runtime.Snapshot().State; state["phase"] != "husk-deposit" ||
		state["locksOpened"] != float64(currentLock-1) {
		t.Fatal("trial did not earn the current Husk", state)
	}
	return runtime, send
}

func chaliceHuskRecoveryCount(runtime *game.Instance) int {
	count := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "strike.carry.recover" {
			count++
		}
	}
	return count
}

func TestBlightedChaliceRecoversOnlyCurrentRequiredHuskAfterBoundDeath(t *testing.T) {
	for lock := 1; lock <= 3; lock++ {
		t.Run(fmt.Sprintf("lock-%d", lock), func(t *testing.T) {
			runtime, send := chaliceHuskTrial(t, lock)
			name := fmt.Sprintf("husk-%d", lock)
			observe := func(id string, sequence int, live, dead bool) {
				send("strike.object", map[string]any{"name": id, "sequence": sequence,
					"generation": 7, "authorityGeneration": 7, "hasLiveEntity": live, "boundDead": dead})
			}
			batch := func(id string, sequence int) {
				send("strike.carry.batch-complete", map[string]any{"resourceJoin": "0000000000000001",
					"boundDeaths": []map[string]any{{"name": id, "authorityGeneration": 7, "sequence": sequence}}})
			}
			other := fmt.Sprintf("husk-%d", lock%3+1)
			observe(other, 1, true, false)
			observe(other, 2, false, true)
			batch(other, 2)
			observe(name, 1, false, true)
			batch(name, 1)
			observe(name, 2, true, false)
			observe(name, 3, false, false)
			batch(name, 3)
			observe(name, 4, false, true)
			batch(name, 3)
			if chaliceHuskRecoveryCount(runtime) != 0 {
				t.Fatal("wrong Husk, initial absence, streaming absence or unfinished current death requested recovery")
			}
			batch(name, 4)
			batch(name, 4)
			state := runtime.Snapshot().State
			if chaliceHuskRecoveryCount(runtime) != 1 || state["locksOpened"] != float64(lock-1) ||
				state["phase"] != "husk-deposit" || state["huskReady"] != true {
				t.Fatal("required Husk recovery was duplicated or changed earned lock state", state)
			}
		})
	}
}

func TestBlightedChaliceSameBatchDepositWinsOverHuskDestruction(t *testing.T) {
	for lock := 1; lock <= 3; lock++ {
		for _, deathFirst := range []bool{false, true} {
			t.Run(fmt.Sprintf("lock-%d/death-first-%t", lock, deathFirst), func(t *testing.T) {
				runtime, send := chaliceHuskTrial(t, lock)
				name := fmt.Sprintf("husk-%d", lock)
				send("strike.object", map[string]any{"name": name, "sequence": 1,
					"generation": 7, "authorityGeneration": 7, "hasLiveEntity": true})
				death := func() {
					send("strike.object", map[string]any{"name": name, "sequence": 2,
						"generation": 7, "authorityGeneration": 7, "hasLiveEntity": false, "boundDead": true})
				}
				deposit := func() {
					send("strike.object", map[string]any{"name": fmt.Sprintf("husk-lock-%d", lock), "sequence": 1,
						"generation": 7, "authorityGeneration": 7, "authorityInteractionRevision": 1,
						"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
				}
				if deathFirst {
					death()
					deposit()
				} else {
					deposit()
					death()
				}
				send("strike.carry.batch-complete", map[string]any{"resourceJoin": "0000000000000001",
					"boundDeaths": []map[string]any{{"name": name, "authorityGeneration": 7, "sequence": 2}}})
				state := runtime.Snapshot().State
				if chaliceHuskRecoveryCount(runtime) != 0 || state["locksOpened"] != float64(lock) ||
					state["huskReady"] == true {
					t.Fatal("same-batch accepted deposit recreated its spent Husk", state)
				}
			})
		}
	}
}

func chaliceShrineTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, send := chaliceHuskTrial(t, 3)
	send("strike.object", map[string]any{"name": "husk-lock-3", "sequence": 1,
		"generation": 2, "authorityGeneration": 2, "authorityInteractionRevision": 1,
		"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	if state := runtime.Snapshot().State; state["phase"] != "outer-blight" || state["locksOpened"] != float64(3) {
		t.Fatal("trial did not earn shrine access", state)
	}
	return runtime, send
}

func TestBlightedChalicePassageClearsRequireCurrentBoundDeathAndRefreshRearms(t *testing.T) {
	runtime, send := chaliceShrineTrial(t)
	cleared := func(name string) bool {
		t.Helper()
		values := runtime.Snapshot().State["clearedBlights"].(map[string]any)
		return values[name] == true
	}
	send("strike.object", map[string]any{"name": "blight-door", "sequence": 1,
		"generation": 7, "authorityGeneration": 7, "hasLiveEntity": false})
	if cleared("blight-door") {
		t.Fatal("streaming absence cleared the passage")
	}
	send("strike.object", map[string]any{"name": "blight-door", "sequence": 2,
		"generation": 6, "authorityGeneration": 7, "boundDead": true})
	if cleared("blight-door") {
		t.Fatal("old native generation cleared the passage")
	}
	send("strike.object", map[string]any{"name": "blight-door", "sequence": 2,
		"generation": 7, "authorityGeneration": 7, "boundDead": true})
	if !cleared("blight-door") || cleared("blight-reactor") || cleared("blight-outer-tunnel") {
		t.Fatal("a source death cleared an unrelated passage")
	}
	send("strike.object", map[string]any{"name": "entrance-blight", "sequence": 1,
		"generation": 7, "authorityGeneration": 7, "boundDead": true})
	send("strike.squad", map[string]any{"name": "shrine-worshipers", "sequence": 1,
		"generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	send("strike.actor", map[string]any{"name": "malok", "sequence": 1,
		"generation": 7, "authorityGeneration": 7, "bodyVitality": 12, "retired": false})
	send("strike.chalice.sense-complete", nil)
	if cleared("blight-door") {
		t.Fatal("boss refresh retained a cleared replacement source")
	}
	previous := runtime.Snapshot().State["observationEpoch"]
	send("strike.observation.restarted", nil)
	send("strike.object", map[string]any{"name": "blight-door", "sequence": 3,
		"generation": 7, "authorityGeneration": 7, "boundDead": true, "observationEpoch": previous})
	send("strike.object", map[string]any{"name": "blight-door", "sequence": 3,
		"generation": 7, "authorityGeneration": 8, "boundDead": true})
	if cleared("blight-door") {
		t.Fatal("old generation or observation epoch cleared a refreshed source")
	}
	send("strike.object", map[string]any{"name": "blight-door", "sequence": 1,
		"generation": 8, "authorityGeneration": 8, "hasLiveEntity": true})
	send("strike.object", map[string]any{"name": "blight-door", "sequence": 2,
		"generation": 8, "authorityGeneration": 8, "boundDead": true})
	if !cleared("blight-door") {
		t.Fatal("current refreshed source could not clear its passage")
	}
}

func TestBlightedChaliceShrineWipeAndReentryRearmWithoutLosingHuskProgress(t *testing.T) {
	runtime, send := chaliceShrineTrial(t)
	for _, name := range []string{"blight-door", "blight-reactor", "blight-reactor-tunnel", "blight-outer-tunnel"} {
		send("strike.object", map[string]any{"name": name, "sequence": 1,
			"generation": 7, "authorityGeneration": 7, "boundDead": true})
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("strike.checkpoint.retry", map[string]any{"scene": "shrine", "epoch": runtime.Snapshot().State["sceneEpoch"].(float64) + 1})
	for _, scene := range []string{"wormway", "shrine"} {
		send("strike.scene.ready", map[string]any{"id": scene})
	}
	state := runtime.Snapshot().State
	if state["locksOpened"] != float64(3) || state["gateComplete"] != true || state["phase"] != "outer-blight" ||
		len(state["clearedBlights"].(map[string]any)) != 0 {
		t.Fatal("shrine retry/re-entry lost earned locks or retained stale source clears", state)
	}
	approaches := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "chalice-shrine-approach" {
			approaches++
		}
	}
	if approaches != 3 {
		t.Fatalf("shrine approaches=%d, want initial/retry/re-entry", approaches)
	}
}

func TestBlightedChaliceReplacementCancelsDeferredRefresh(t *testing.T) {
	for _, replacement := range []string{"observation", "scene", "retry", "completion"} {
		t.Run(replacement, func(t *testing.T) {
			runtime, send := chaliceShrineTrial(t)
			send("strike.object", map[string]any{"name": "entrance-blight", "sequence": 1,
				"generation": 7, "authorityGeneration": 7, "boundDead": true})
			send("strike.squad", map[string]any{"name": "shrine-worshipers", "sequence": 1,
				"generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
			send("strike.actor", map[string]any{"name": "malok", "sequence": 1,
				"generation": 7, "authorityGeneration": 7, "bodyVitality": 12, "retired": false})
			if runtime.Snapshot().State["blightRefreshPending"] != true {
				t.Fatal("threshold did not defer its refresh")
			}
			switch replacement {
			case "observation":
				send("strike.observation.restarted", nil)
			case "scene":
				send("strike.scene.ready", map[string]any{"id": "wormway"})
			case "retry":
				send("combat.report", map[string]any{"kind": "death", "solo": true})
				send("strike.checkpoint.retry", map[string]any{"epoch": runtime.Snapshot().State["sceneEpoch"].(float64) + 1})
			case "completion":
				send("strike.actor.killed", map[string]any{"name": "malok", "authorityGeneration": 7,
					"requiresDeathWitness": true, "killed": true})
				send("strike.actor", map[string]any{"name": "malok", "sequence": 2,
					"generation": 7, "authorityGeneration": 7, "bodyVitality": 0, "retired": false})
			}
			send("strike.chalice.sense-complete", nil)
			if runtime.Snapshot().State["blightRefreshPending"] == true {
				t.Fatal("replacement retained a deferred refresh")
			}
			for _, command := range runtime.Snapshot().Pending {
				if command.Type == "encounter.activate" && command.Objective == "chalice-blights-refresh" {
					t.Fatal("replacement published the obsolete deferred refresh")
				}
			}
		})
	}
}
