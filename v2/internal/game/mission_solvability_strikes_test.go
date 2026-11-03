package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The ordinary Director policies include presentation/music capabilities absent
// from the compatibility factories used by older mechanic tests. Keep these
// cold seeds on those actual policies, including an earned checkpoint and its
// legal continuation. Quota/actor/object inputs remain domain assumptions; they
// do not establish allocated population, physical access or native terminals.
func solvabilityQuota(trial *offlinePrimaryTrial, generation int, names ...string) {
	trial.t.Helper()
	for _, name := range names {
		trial.send("strike.squad", map[string]any{"name": name,
			"generation": generation, "authorityGeneration": generation,
			"quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func solvabilityActor(trial *offlinePrimaryTrial, name string, generation, sequence, vitality int) {
	trial.t.Helper()
	trial.send("strike.actor", map[string]any{"name": name,
		"generation": generation, "authorityGeneration": generation, "sequence": sequence,
		"bodyVitality": vitality, "retired": false})
}

func solvabilityKill(trial *offlinePrimaryTrial, name string, generation, sequence, serial int) {
	trial.t.Helper()
	trial.send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": generation,
		"killed": true, "requiresDeathWitness": true,
		"currentLifetimeSequence": sequence, "terminalSerial": serial})
}

func solvabilityCommittedRetry(trial *offlinePrimaryTrial) float64 {
	trial.t.Helper()
	before := trial.run.Snapshot().State
	epoch := before["sceneEpoch"].(float64)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false,
		"teamWipe": true, "checkpointWipe": true})
	if trial.run.Snapshot().State["interrupted"] != true {
		trial.t.Fatal("qualified checkpoint wipe did not interrupt the earned encounter")
	}
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": epoch})
	if trial.run.Snapshot().State["interrupted"] != true {
		trial.t.Fatal("old epoch released the checkpoint")
	}
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	state := trial.run.Snapshot().State
	if state["sceneEpoch"] != epoch+1 || state["interrupted"] != false || state["completed"] == true {
		trial.t.Fatal("owned consecutive checkpoint failed to restore an unfinished attempt", state)
	}
	return epoch
}

func solvabilityStrikeResults(trial *offlinePrimaryTrial) {
	trial.t.Helper()
	trial.phase("mission_complete")
	if trial.commandCount("activity.complete") != 1 || trial.commandCount("activity.results") != 0 {
		trial.t.Fatal("completion/results boundary was premature or duplicated")
	}
	trial.send("mission.countdown.elapsed", nil)
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("postgame")
	if trial.commandCount("activity.complete") != 1 || trial.commandCount("activity.results") != 1 {
		trial.t.Fatal("completion and Results must remain once-only")
	}
}

func TestMissionSolvabilityDustPalaceDirectorColdCheckpointToResults(t *testing.T) {
	trial := newOfflinePrimaryTrial(t, game.DustPalaceDirectorMusicDefinition())
	trial.send("activity.created", nil)
	advanceDustPalaceToFlayers(t, trial.run, trial.send)
	trial.phase("flayers")
	solvabilityActor(trial, "arc-flayer", 7, 100, 15)
	solvabilityActor(trial, "arc-flayer", 7, 101, 0)
	solvabilityKill(trial, "arc-flayer", 7, 101, 1)
	oldEpoch := solvabilityCommittedRetry(trial)
	trial.phase("clear-approach")
	state := trial.run.Snapshot().State
	if state["doorsOpened"] != float64(3) || len(state["deadFlayers"].(map[string]any)) != 0 {
		t.Fatal("checkpoint lost earned doors or retained failed Flayer deaths", state)
	}
	trial.send("strike.interaction", map[string]any{"name": "console-4", "epoch": oldEpoch})
	trial.phase("clear-approach")
	solvabilityQuota(trial, 8, "sq_courtyard_cabal01a", "sq_courtyard_cabal01b", "sq_courtyard_cabal02")
	trial.send("strike.interaction", map[string]any{"name": "console-4"})
	trial.phase("flayers")
	for index, name := range []string{"arc-flayer", "solar-flayer", "void-flayer"} {
		solvabilityActor(trial, name, 8, 100, 15)
		solvabilityActor(trial, name, 8, 101, 0)
		if trial.commandCount("activity.complete") != 0 {
			t.Fatal("zero getter or incomplete trio completed the strike")
		}
		solvabilityKill(trial, name, 8, 101, index+2)
	}
	solvabilityKill(trial, "void-flayer", 8, 101, 4)
	solvabilityStrikeResults(trial)
}

func TestMissionSolvabilityBlightedChaliceDirectorColdCheckpointToResults(t *testing.T) {
	trial := newOfflinePrimaryTrial(t, game.BlightedChaliceDirectorDefinition())
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "pits"})
	solvabilityQuota(trial, 7, "opening-taken-left", "opening-taken-right")
	deposit := func(lock, generation int, changes map[string]any) {
		data := map[string]any{"name": fmt.Sprintf("husk-lock-%d", lock),
			"generation": generation, "authorityGeneration": generation, "hasLiveEntity": true,
			"authorityInteractionRevision": 4, "authorityInteractionActive": false,
			"interactionRevision": 4, "interactionActive": true}
		for key, value := range changes {
			data[key] = value
		}
		trial.send("strike.object", data)
	}
	for wave := 1; wave <= 3; wave++ {
		trial.phase("hive-wave")
		generation := 7
		if wave > 1 {
			generation = 8
		}
		solvabilityQuota(trial, generation, fmt.Sprintf("hive-thrall-%d", wave), fmt.Sprintf("hive-floor-%d", wave))
		if wave > 1 {
			solvabilityQuota(trial, generation, fmt.Sprintf("hive-upper-%d", wave))
		}
		trial.phase("husk-deposit")
		deposit(wave, generation, map[string]any{"authorityInteractionActive": true})
		trial.phase("husk-deposit")
		deposit(wave, generation, nil)
		if wave == 1 {
			oldEpoch := solvabilityCommittedRetry(trial)
			if trial.run.Snapshot().State["locksOpened"] != float64(1) {
				t.Fatal("retry lost the earned first lock")
			}
			deposit(2, 7, map[string]any{"epoch": oldEpoch})
			if trial.run.Snapshot().State["locksOpened"] != float64(1) {
				t.Fatal("failed-attempt deposit advanced the checkpoint")
			}
		}
	}
	trial.phase("hunt")
	for _, scene := range []string{"wormway", "wisdom", "shrine"} {
		trial.send("strike.scene.ready", map[string]any{"id": scene})
	}
	trial.phase("outer-blight")
	trial.send("strike.object", map[string]any{"name": "entrance-blight", "generation": 8,
		"authorityGeneration": 8, "hasLiveEntity": false})
	trial.phase("outer-blight")
	trial.send("strike.object", map[string]any{"name": "entrance-blight", "generation": 8,
		"authorityGeneration": 8, "hasLiveEntity": false, "boundDead": true})
	solvabilityQuota(trial, 8, "shrine-worshipers")
	trial.phase("malok")
	solvabilityActor(trial, "malok", 8, 100, 15)
	solvabilityActor(trial, "malok", 8, 101, 0)
	trial.send("strike.chalice.sense-complete", nil)
	if trial.commandCount("activity.complete") != 0 {
		t.Fatal("Malok zero getter fabricated the terminal witness")
	}
	solvabilityKill(trial, "malok", 8, 101, 1)
	solvabilityKill(trial, "malok", 8, 101, 1)
	solvabilityStrikeResults(trial)
}

func TestMissionSolvabilityShieldBrothersDirectorColdCheckpointToResults(t *testing.T) {
	trial := newOfflinePrimaryTrial(t, game.ShieldBrothersDirectorMusicDefinition())
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "hold"})
	trial.send("strike.trigger", map[string]any{"name": "hold-entry"})
	trial.send("strike.trigger", map[string]any{"name": "tank-reveal"})
	solvabilityActor(trial, "tank", 4, 100, 15)
	solvabilityActor(trial, "tank", 4, 101, 0)
	trial.phase("tank")
	solvabilityKill(trial, "tank", 4, 101, 1)
	trial.phase("travel")
	trial.send("strike.scene.ready", map[string]any{"id": "deck"})
	trial.send("strike.trigger", map[string]any{"name": "bridge-entry"})
	trial.send("strike.trigger", map[string]any{"name": "core-approach"})
	trial.send("strike.scene.ready", map[string]any{"id": "narthex"})
	trial.send("strike.trigger", map[string]any{"name": "core-entry"})
	arena := func(generation int) {
		solvabilityQuota(trial, generation, "sq_psions01", "sq_phalanx01", "sq_legionary01")
		trial.phase("scan")
		trial.send("strike.object", map[string]any{"name": "scan", "generation": generation,
			"authorityGeneration": generation, "authorityInteractionRevision": 1,
			"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
		trial.phase("melee")
		solvabilityActor(trial, "melee", generation, 100, 7)
		trial.phase("intermission_1")
		solvabilityQuota(trial, generation, "sq_enforcers_lite01", "sq_legionary02")
		trial.phase("mortar")
		solvabilityActor(trial, "mortar", generation, 100, 7)
		trial.phase("intermission_2")
		solvabilityQuota(trial, generation, "sq_enforcers_heavy01", "sq_centurion01")
		trial.phase("joint")
	}
	arena(4)
	oldEpoch := solvabilityCommittedRetry(trial)
	trial.phase("arena")
	if trial.run.Snapshot().State["tankComplete"] != true {
		t.Fatal("arena retry lost earned Hold completion")
	}
	trial.send("strike.actor.killed", map[string]any{"name": "melee", "authorityGeneration": 4,
		"epoch": oldEpoch, "killed": true, "requiresDeathWitness": true})
	trial.phase("arena")
	arena(5)
	for index, name := range []string{"melee", "mortar"} {
		solvabilityActor(trial, name, 5, 101, 0)
		if trial.commandCount("activity.complete") != 0 {
			t.Fatal("missing current brother terminal completed the joint stage")
		}
		solvabilityKill(trial, name, 5, 101, index+2)
	}
	solvabilityKill(trial, "mortar", 5, 101, 3)
	solvabilityStrikeResults(trial)
}

func TestMissionSolvabilityTakenUndyingNonquestColdCheckpointToResults(t *testing.T) {
	trial := newOfflinePrimaryTrial(t, game.UndyingMindTakenDefinition(false))
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "lower"})
	solvabilityQuota(trial, 2,
		"sq_initial_vex_left_1", "sq_initial_vex_left_2", "sq_initial_vex_right_1",
		"sq_initial_vex_right_2", "sq_initial_vex_sniper", "sq_initial_taken_base",
		"sq_initial_taken_center", "sq_initial_taken_left", "sq_initial_taken_right")
	trial.phase("lower-polyps")
	destroy := func(names ...string) {
		for _, name := range names {
			trial.send("strike.object", map[string]any{"name": name, "generation": 2,
				"authorityGeneration": 2, "boundDead": true})
		}
	}
	destroy("lower-polyp-a", "lower-polyp-b1", "lower-polyp-b2", "lower-polyp-b3")
	solvabilityQuota(trial, 2, "sq_taken_blight_boss_1", "sq_taken_blight_boss_2")
	trial.send("strike.scene.ready", map[string]any{"id": "upper"})
	solvabilityQuota(trial, 2, "sq_initial_taken_1", "sq_initial_taken_2", "sq_initial_vex_1", "sq_initial_vex_2")
	trial.phase("upper-polyps")
	destroy("upper-polyp-1", "upper-polyp-2")
	trial.phase("upper-necro")
	for index, name := range []string{"necromancer", "cyclops"} {
		solvabilityActor(trial, name, 2, 100, 15)
		solvabilityActor(trial, name, 2, 101, 0)
		solvabilityKill(trial, name, 2, 101, index+1)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "boss-room"})
	solvabilityQuota(trial, 2, "sq_hypo_vex_intro", "sq_hypo_vex_gate")
	trial.send("strike.trigger", map[string]any{"name": "boss-start"})
	trial.phase("boss")
	solvabilityActor(trial, "undying-mind", 2, 100, 7)
	oldEpoch := solvabilityCommittedRetry(trial)
	trial.send("strike.actor.killed", map[string]any{"name": "undying-mind", "authorityGeneration": 2,
		"epoch": oldEpoch, "killed": true, "requiresDeathWitness": true})
	if trial.commandCount("activity.complete") != 0 {
		t.Fatal("failed-attempt terminal completed the retry")
	}
	solvabilityQuota(trial, 3, "sq_hypo_vex_intro", "sq_hypo_vex_gate")
	trial.send("strike.trigger", map[string]any{"name": "boss-start"})
	trial.phase("boss")
	solvabilityActor(trial, "undying-mind", 3, 100, 15)
	solvabilityActor(trial, "undying-mind", 3, 101, 0)
	trial.phase("boss")
	solvabilityKill(trial, "undying-mind", 3, 101, 3)
	solvabilityKill(trial, "undying-mind", 3, 101, 3)
	if trial.commandCount("strike.quest.credit") != 0 {
		t.Fatal("nonquest Taken policy fabricated Morgath quest credit")
	}
	solvabilityStrikeResults(trial)
}
