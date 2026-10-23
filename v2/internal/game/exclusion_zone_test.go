package game_test

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var exclusionAssaultQuotas = []map[string][]int{
	{"sq_base_phalanx": {2}, "sq_base_legionary_a": {1}, "sq_base_legionary_b": {1}, "sq_base_legionary_c": {1}},
	{"sq_sand_legionary_a": {3}, "sq_sand_legionary_b": {3}, "sq_sand_legionary_c": {3}, "sq_anchor_centurion": {1}},
}

func exclusionBunkerTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := authoredMissionTrial(t, game.ExclusionZoneDefinition())
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "bunker"})
	return run, send
}

func exclusionAssaultClear(send func(string, map[string]any), groups map[string][]int) {
	for name, quota := range groups {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1,
			"authorityGeneration": 1, "quota": quota, "consumedByTemplate": quota})
	}
}

// Native path and passenger reports are separate declared VM contracts here.
// The BAP AV tests independently decode the original C06s through the adapter.
func exclusionRelease(send func(string, map[string]any), name string) {
	path := 1
	if name == "boss" {
		path = 3
	}
	for sequence, ack := range []int{0, 1, 2, 3, 4} {
		send("exclusion.transport", map[string]any{"name": name, "sequence": sequence + 1, "generation": 1,
			"authorityGeneration": 1, "path": path, "passengers": ack})
	}
}

func exclusionClearBackups(send func(string, map[string]any)) {
	exclusionAssaultClear(send, map[string][]int{"sq_backup_legionary_a": {3}, "sq_backup_legionary_b": {3}})
}

func exclusionCheckpointTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	run, send := exclusionBunkerTrial(t)
	send("strike.interaction", map[string]any{"name": "vent"})
	send("strike.interaction", map[string]any{"name": "control"})
	exclusionRelease(send, "base")
	exclusionAssaultClear(send, exclusionAssaultQuotas[0])
	send("strike.trigger", map[string]any{"name": "assault-door"})
	exclusionRelease(send, "sand")
	exclusionAssaultClear(send, exclusionAssaultQuotas[1])
	exclusionClearBackups(send)
	send("strike.scene.ready", map[string]any{"id": "checkpoint"})
	send("strike.trigger", map[string]any{"name": "checkpoint-road"})
	send("strike.trigger", map[string]any{"name": "checkpoint-bunker"})
	send("strike.interaction", map[string]any{"name": "console"})
	exclusionRelease(send, "boss")
	return run, send
}

func exclusionBracusKill(send func(string, map[string]any)) {
	send("strike.actor", map[string]any{"name": "bracus", "sequence": 1, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "bracus", "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	send("strike.actor", map[string]any{"name": "bracus", "sequence": 2, "generation": 1,
		"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func exclusionKey(send func(string, map[string]any), serial int, changes map[string]any) {
	data := map[string]any{"name": "key", "trusted": true, "target": uint32(0x0cd4d5f7), "mapBubble": 3, "serial": serial}
	for key, value := range changes {
		data[key] = value
	}
	send("strike.pickup", data)
}

func TestExclusionZoneOrderedGhostsAndBothActualAssaultCohorts(t *testing.T) {
	run, send := exclusionBunkerTrial(t)
	send("strike.interaction", map[string]any{"name": "control"})
	exclusionAssaultClear(send, exclusionAssaultQuotas[0])
	if run.Snapshot().State["controlHacked"] == true || run.Snapshot().State["assaultWave"] != float64(0) {
		t.Fatal("control or quota bypassed the vent interaction")
	}
	send("strike.interaction", map[string]any{"name": "vent", "epoch": -1})
	if run.Snapshot().State["ventOpened"] == true {
		t.Fatal("stale vent opened the bunker")
	}
	send("strike.interaction", map[string]any{"name": "vent"})
	send("strike.interaction", map[string]any{"name": "control"})
	exclusionAssaultClear(send, exclusionAssaultQuotas[1])
	if run.Snapshot().State["assaultWave"] != float64(1) || len(run.Snapshot().State["clearedGroups"].(map[string]any)) != 0 {
		t.Fatal("future wave reports were credited before allocation")
	}
	exclusionRelease(send, "base")
	exclusionAssaultClear(send, exclusionAssaultQuotas[0])
	if run.Snapshot().State["assaultWave"] != float64(1) {
		t.Fatal("clear bypassed the original door input")
	}
	send("strike.trigger", map[string]any{"name": "assault-door"})
	if run.Snapshot().State["assaultWave"] != float64(2) || run.Snapshot().State["assaultComplete"] == true {
		t.Fatal("first wave skipped the second")
	}
	exclusionRelease(send, "sand")
	exclusionAssaultClear(send, exclusionAssaultQuotas[1])
	if run.Snapshot().State["assaultComplete"] == true {
		t.Fatal("uncleared attached backups were ignored")
	}
	exclusionClearBackups(send)
	if state := run.Snapshot().State; state["phase"] != "reach-checkpoint" || state["assaultComplete"] != true || state["completed"] == true {
		t.Fatal("both assault waves did not release only the next route", state)
	}
}

func TestExclusionZoneBracusAndKeyRequireBothProofsInEitherOrder(t *testing.T) {
	for _, pickupFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "terminal_first", true: "pickup_first"}[pickupFirst], func(t *testing.T) {
			run, send := exclusionCheckpointTrial(t)
			if pickupFirst {
				exclusionKey(send, 17, nil)
			} else {
				exclusionBracusKill(send)
			}
			if run.Snapshot().State["keyEarned"] == true {
				t.Fatal("one partial proof granted the access key")
			}
			if pickupFirst {
				exclusionBracusKill(send)
			} else {
				exclusionKey(send, 17, nil)
			}
			if state := run.Snapshot().State; state["keyEarned"] != true || state["phase"] != "reach-valley" || state["completed"] == true {
				t.Fatal("paired key proof skipped or failed the final survey route", state)
			}
		})
	}
}

func TestExclusionZoneRejectsUnqualifiedKeyCallbacks(t *testing.T) {
	for name, changes := range map[string]map[string]any{
		"untrusted": {"trusted": false}, "target": {"target": uint32(1)}, "scene": {"scene": "valley"},
		"map": {"mapBubble": 26}, "epoch": {"epoch": -1}, "observation": {"observationEpoch": -1},
		"zero_serial": {"serial": 0}, "fractional_serial": {"serial": 1.5},
	} {
		t.Run(name, func(t *testing.T) {
			run, send := exclusionCheckpointTrial(t)
			exclusionBracusKill(send)
			exclusionKey(send, 17, changes)
			if run.Snapshot().State["keyEarned"] == true || run.Snapshot().State["keyReported"] == true {
				t.Fatal("unqualified callback earned the key")
			}
		})
	}
}

func TestExclusionZonePartialKeyCannotCrossObservationRestart(t *testing.T) {
	run, send := exclusionCheckpointTrial(t)
	exclusionKey(send, 17, nil)
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "checkpoint"})
	exclusionBracusKill(send)
	exclusionKey(send, 17, nil)
	if run.Snapshot().State["keyEarned"] == true {
		t.Fatal("old partial pickup borrowed a replacement boss witness")
	}
	exclusionKey(send, 18, nil)
	if run.Snapshot().State["keyEarned"] != true {
		t.Fatal("fresh remaining key report failed after earned boss death")
	}
}

func TestExclusionZoneFinalMonitorAndCountdownCompleteExactlyOnce(t *testing.T) {
	run, send := exclusionCheckpointTrial(t)
	send("strike.interaction", map[string]any{"name": "monitor"})
	exclusionBracusKill(send)
	exclusionKey(send, 17, nil)
	send("strike.scene.ready", map[string]any{"id": "valley"})
	send("strike.interaction", map[string]any{"name": "monitor", "observationEpoch": -1})
	if run.Snapshot().State["completed"] == true {
		t.Fatal("stale final interaction completed the mission")
	}
	send("strike.interaction", map[string]any{"name": "monitor"})
	send("strike.interaction", map[string]any{"name": "monitor"})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, command := range run.Snapshot().Pending {
		counts[command.Type]++
		if command.Type == "strike.quest.credit" || command.Type == "activity.xp" {
			t.Fatal("unbound quest or per-kill XP was manufactured", command)
		}
	}
	if run.Snapshot().State["phase"] != "postgame" || counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatal("final scan or countdown duplicated completion", counts)
	}
}

func TestExclusionZoneSoloRetryPreservesAccessButRestartsPartialFight(t *testing.T) {
	run, send := exclusionBunkerTrial(t)
	send("strike.interaction", map[string]any{"name": "vent"})
	send("strike.interaction", map[string]any{"name": "control"})
	exclusionRelease(send, "base")
	exclusionAssaultClear(send, exclusionAssaultQuotas[0])
	send("strike.trigger", map[string]any{"name": "assault-door"})
	send("combat.report", map[string]any{"kind": "death", "solo": true, "serial": 71, "character": "guardian"})
	before := run.Snapshot().State
	send("strike.checkpoint.retry", map[string]any{"epoch": before["sceneEpoch"].(float64) + 1})
	state := run.Snapshot().State
	if state["ventOpened"] != true || state["controlHacked"] != true || state["assaultWave"] != float64(1) ||
		state["stats"].(map[string]any)["deaths"] != float64(1) || len(state["clearedGroups"].(map[string]any)) != 0 {
		t.Fatal("committed retry erased access or retained partial-attempt deaths", state)
	}
	exclusionRelease(send, "base")
	exclusionAssaultClear(send, exclusionAssaultQuotas[0])
	send("strike.trigger", map[string]any{"name": "assault-door"})
	exclusionRelease(send, "sand")
	exclusionAssaultClear(send, exclusionAssaultQuotas[1])
	exclusionClearBackups(send)
	if run.Snapshot().State["assaultComplete"] != true {
		t.Fatal("restarted fight did not complete from new observations")
	}
}
