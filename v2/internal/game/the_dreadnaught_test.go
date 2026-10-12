package game

import (
	"fmt"
	"testing"
)

type dreadnaughtTrial struct {
	t       *testing.T
	runtime *Instance
	serial  int
}

func newDreadnaughtTrial(t *testing.T) *dreadnaughtTrial {
	t.Helper()
	runtime, err := OpenDefinition(t.Context(), t.Name(), "guardian", TheDreadnaughtDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &dreadnaughtTrial{t: t, runtime: runtime}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "landing"})
	return trial
}

func (trial *dreadnaughtTrial) send(kind string, values map[string]any) {
	trial.t.Helper()
	trial.serial++
	state := trial.runtime.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
		"observationEpoch": state["observationEpoch"], "sequence": trial.serial}
	for key, value := range values {
		data[key] = value
	}
	if err := trial.runtime.Dispatch(trial.t.Context(), Event{ID: fmt.Sprint(trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *dreadnaughtTrial) phase(want string) {
	trial.t.Helper()
	if got := trial.runtime.Snapshot().State["phase"]; got != want {
		trial.t.Fatalf("phase=%v, want %s", got, want)
	}
}

func (trial *dreadnaughtTrial) scan(name string, values map[string]any) {
	trial.t.Helper()
	revision := trial.runtime.Snapshot().State["scanRevision"]
	data := map[string]any{"name": "scan:" + name, "authorityRevision": revision,
		"restartRevision": revision, "scanning": false, "normalizedProgress": 1}
	for key, value := range values {
		data[key] = value
	}
	trial.send("strike.ghost-link", data)
}

func (trial *dreadnaughtTrial) object(name string, live, dead bool, generation int) {
	trial.send("strike.object", map[string]any{"name": name, "authorityGeneration": generation,
		"generation": generation, "hasLiveEntity": live, "boundDead": dead})
}

func (trial *dreadnaughtTrial) destroyCores() {
	trial.t.Helper()
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	for _, name := range []string{"breech", "passage", "wall"} {
		trial.object(name, true, false, 3)
		trial.scan(name, nil)
		trial.object(name, false, true, 3)
	}
	trial.phase("beacon")
}

func TestTheDreadnaughtRequiresScansCoreDeathsBeaconTankAndMovie(t *testing.T) {
	trial := newDreadnaughtTrial(t)
	trial.send("the-dreadnaught.dustoff.retired", nil)
	trial.phase("infiltrate")
	trial.destroyCores()
	trial.send("strike.interaction", map[string]any{"name": "beacon"})
	trial.phase("beacon") // Hull interaction cannot be credited in the cores scene.
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	trial.send("strike.interaction", map[string]any{"name": "beacon"})
	trial.phase("tank")
	trial.send("strike.actor", map[string]any{"name": "goliath", "authorityGeneration": 4,
		"generation": 4, "bodyVitality": 0, "retired": true})
	trial.send("strike.actor.killed", map[string]any{"name": "goliath", "authorityGeneration": 4,
		"killed": true, "requiresDeathWitness": true})
	trial.phase("tank")
	trial.send("strike.actor", map[string]any{"name": "goliath", "authorityGeneration": 4,
		"generation": 4, "bodyVitality": 0, "retired": false})
	trial.phase("outro")
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("outro")
	trial.send("the-dreadnaught.dustoff.retired", nil)
	trial.send("the-dreadnaught.dustoff.retired", nil)
	trial.phase("mission_complete")
	trial.send("mission.countdown.elapsed", nil)
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("postgame")
	counts := map[string]int{}
	for _, command := range trial.runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["strike.quest.credit"] != 1 ||
		counts["cinematic.activate"] != 1 || counts["activity.results"] != 1 || counts["activity.xp"] != 0 {
		t.Fatal("completion duplicated or invented an XP award", counts)
	}
}

func TestTheDreadnaughtCoreAbsenceAndTurretQuotaCannotSubstituteForDestruction(t *testing.T) {
	trial := newDreadnaughtTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	trial.scan("breech", nil)
	trial.object("breech", false, true, 3)
	if trial.runtime.Snapshot().State["coreDead"].(map[string]any)["breech"] == true {
		t.Fatal("never-live cold getter credited a core")
	}
	trial.object("breech", true, false, 3)
	trial.object("breech", false, false, 3)
	trial.object("breech", false, true, 4)
	trial.send("strike.squad", map[string]any{"name": "optional:phase_touchdown_disable_core.breech_turret_squad",
		"authorityGeneration": 2, "generation": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	if trial.runtime.Snapshot().State["coreDead"].(map[string]any)["breech"] == true {
		t.Fatal("absence, replacement or turret quota credited physical core destruction")
	}
	trial.object("breech", true, false, 4)
	trial.object("breech", false, true, 4)
	if trial.runtime.Snapshot().State["coreDead"].(map[string]any)["breech"] != true {
		t.Fatal("fresh live-to-bound-dead getter after scan did not credit its core")
	}
	trial.phase("cores")
}

func TestTheDreadnaughtScanRejectsOldRevisionForeignEpochAndPartialProgress(t *testing.T) {
	trial := newDreadnaughtTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	trial.object("breech", true, false, 3)
	for _, values := range []map[string]any{
		{"normalizedProgress": .99}, {"authorityRevision": 0, "restartRevision": 0},
		{"restartRevision": 0}, {"scene": "landing"}, {"epoch": 0}, {"observationEpoch": 99},
	} {
		trial.scan("breech", values)
	}
	trial.object("breech", false, true, 3)
	if trial.runtime.Snapshot().State["coreDead"].(map[string]any)["breech"] == true {
		t.Fatal("partial or foreign scan armed core destruction")
	}
	trial.scan("breech", nil)
	if trial.runtime.Snapshot().State["coreDead"].(map[string]any)["breech"] == true {
		t.Fatal("completed scan retroactively consumed a pre-scan death sample")
	}
	trial.object("breech", false, true, 3)
	if trial.runtime.Snapshot().State["coreDead"].(map[string]any)["breech"] != true {
		t.Fatal("new post-scan death getter was not accepted")
	}
}

func TestTheDreadnaughtReconnectRetainsEarnedCoresButRequiresFreshLiveProof(t *testing.T) {
	trial := newDreadnaughtTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	trial.object("breech", true, false, 3)
	trial.scan("breech", nil)
	trial.object("breech", false, true, 3)
	trial.object("passage", true, false, 3)
	trial.scan("passage", nil)
	before := trial.runtime.Snapshot()
	trial.send("strike.observation.restarted", nil)
	trial.send("activity.ready", nil)
	if len(trial.runtime.Snapshot().Pending) != len(before.Pending) || trial.runtime.Snapshot().State["scene"] != "" {
		t.Fatal("replacement projected effects before real admission")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	trial.object("passage", false, true, 3)
	state := trial.runtime.Snapshot().State
	if state["coreDead"].(map[string]any)["breech"] != true ||
		state["coreDead"].(map[string]any)["passage"] == true || state["scanRevision"] != float64(2) {
		t.Fatal("replacement lost earned destruction or reused old live proof", state)
	}
	trial.object("passage", true, false, 3)
	trial.object("passage", false, true, 3)
	if trial.runtime.Snapshot().State["coreDead"].(map[string]any)["passage"] != true {
		t.Fatal("freshly admitted live/dead pair did not preserve the earned scan")
	}
}

func TestTheDreadnaughtRetryDropsLiveProofAndPreservesScan(t *testing.T) {
	trial := newDreadnaughtTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	trial.object("breech", true, false, 3)
	trial.scan("breech", nil)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	state := trial.runtime.Snapshot().State
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	trial.object("breech", false, true, 3)
	state = trial.runtime.Snapshot().State
	if state["interrupted"] != false || state["coreScanned"].(map[string]any)["breech"] != true ||
		state["coreDead"].(map[string]any)["breech"] == true {
		t.Fatal("retry discarded earned scan or reused a pre-death live observation", state)
	}
}

func TestTheDreadnaughtTraversalOlderSnapshotPreservesFactsUntilFreshAdmission(t *testing.T) {
	trial := newDreadnaughtTrial(t)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	// Independent older-state fixture: the retained mission predates the
	// traversal producer fields. Hash migration/clone guards are separate.
	delete(trial.runtime.snapshot.State, "traversalRevision")
	delete(trial.runtime.snapshot.State, "traversalSequences")
	delete(trial.runtime.snapshot.State, "traversalReports")
	before := trial.runtime.Snapshot()
	trial.send("strike.observation.restarted", nil)
	state := trial.runtime.Snapshot().State
	if state["scene"] != "" || state["traversalRevision"] != nil ||
		len(trial.runtime.Snapshot().Pending) != len(before.Pending) {
		t.Fatal("older replacement projected traversal before fresh admission", state)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "landing"})
	state = trial.runtime.Snapshot().State
	if state["traversalRevision"] != float64(1) || state["phase"] != "infiltrate" ||
		state["stats"].(map[string]any)["deaths"] != float64(1) ||
		len(state["coreScanned"].(map[string]any)) != 0 || len(state["coreDead"].(map[string]any)) != 0 ||
		state["completed"] != false {
		t.Fatal("fresh traversal initialization lost older earned facts or imported future credit", state)
	}
}
