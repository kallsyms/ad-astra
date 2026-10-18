package game_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var restorationSupportNames = []string{"archon_4", "archon_6", "archon_8"}

func restorationPopulationTrial(t *testing.T) *offlinePrimaryTrial {
	t.Helper()
	trial := newOfflinePrimaryTrial(t, game.RestorationDefinition())
	trial.send("activity.ready", nil)
	ghost := func() {
		for _, data := range []map[string]any{{"incident": 2934}, {"incident": 2805}, {"sensor": true}} {
			trial.send("interaction.evidence", data)
		}
	}
	ghost()
	trial.send("restoration.scan.elapsed", map[string]any{"stage": "return", "atUnixMilli": 28000})
	trial.send("restoration.scan.elapsed", map[string]any{"stage": "network", "atUnixMilli": 30000})
	ghost()
	trial.send("sensor.signal", map[string]any{"sensor": "dock_entry"})
	for _, name := range []string{"dock_5", "dock_6"} {
		restorationPopulationGroup(trial, name, 4, 0)
		restorationPopulationGroup(trial, name, 2, 0)
	}
	trial.phase("archon_combat")
	trial.send("restoration.observation.entered", map[string]any{"scope": "owned-primary/1/13"})
	restorationPopulationGroup(trial, "archon_2", 4, 1)
	return trial
}

func restorationPopulationGroup(trial *offlinePrimaryTrial, name string, state, generation int) {
	event := map[string]any{"group": name, "state": state}
	if generation == 0 {
		event["initialConstructor"] = true
	} else {
		event["generation"], event["authorityGeneration"] = generation, generation
	}
	trial.send("encounter.state", event)
}

func restorationPopulationClearSupports(trial *offlinePrimaryTrial, generation int) {
	for _, name := range restorationSupportNames {
		restorationPopulationGroup(trial, name, 4, generation)
		restorationPopulationGroup(trial, name, 2, generation)
	}
}

func restorationPopulationState(trial *offlinePrimaryTrial) map[string]any {
	return trial.run.Snapshot().State["archonSupports"].(map[string]any)
}

func restorationPopulationBody(trial *offlinePrimaryTrial, sequence, body int, changes map[string]any) {
	observation := restorationPopulationState(trial)["observation"].(map[string]any)
	event := map[string]any{"name": "riksis", "generation": 1, "authorityGeneration": 1,
		"bodyVitality": body, "retired": false, "sequence": sequence, "scene": observation["scene"],
		"epoch": observation["sceneEpoch"], "observationEpoch": observation["observationEpoch"]}
	for key, value := range changes {
		event[key] = value
	}
	trial.send("restoration.riksis", event)
}

func restorationPopulationRefills(trial *offlinePrimaryTrial) []string {
	var result []string
	for _, command := range trial.run.Snapshot().Pending {
		if command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "restoration_archon_reinforcements_") &&
			command.Objective != "restoration_archon_reinforcements_retire" {
			result = append(result, command.Objective)
		}
	}
	return result
}

func TestRestorationRefillsRequireQualifiedHealthAndFreeFixedSlots(t *testing.T) {
	early := newOfflinePrimaryTrial(t, game.RestorationDefinition())
	early.send("activity.ready", nil)
	early.send("restoration.riksis", map[string]any{"name": "riksis", "bodyVitality": 6,
		"generation": 1, "authorityGeneration": 1, "sequence": 1})
	if early.run.Snapshot().State["archonSupports"] != nil {
		t.Fatal("pre-Dock health created an unearned encounter")
	}
	for _, test := range []struct {
		name    string
		body    int
		changes map[string]any
	}{
		{"above seventy percent", 11, nil},
		{"full unbound default", 15, nil},
		{"zero default", 0, nil},
		{"retired actor", 6, map[string]any{"retired": true}},
		{"foreign generation", 6, map[string]any{"generation": 2}},
		{"stale observation", 6, map[string]any{"observationEpoch": -1}},
		{"wrong scene", 6, map[string]any{"scene": "steppes"}},
		{"wrong actor", 6, map[string]any{"name": "vandal"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			trial := restorationPopulationTrial(t)
			restorationPopulationClearSupports(trial, 0)
			restorationPopulationBody(trial, 1, 14, nil)
			restorationPopulationBody(trial, 2, test.body, test.changes)
			if len(restorationPopulationRefills(trial)) != 0 {
				t.Fatal("unqualified health released optional supports")
			}
		})
	}
	trial := restorationPopulationTrial(t)
	restorationPopulationBody(trial, 1, 6, nil)
	if restorationPopulationState(trial)["earned"] != float64(2) || len(restorationPopulationRefills(trial)) != 0 {
		t.Fatal("health must earn both crossings without restarting live supports")
	}
	for _, name := range restorationSupportNames[:2] {
		restorationPopulationGroup(trial, name, 4, 0)
		restorationPopulationGroup(trial, name, 2, 0)
	}
	if len(restorationPopulationRefills(trial)) != 0 {
		t.Fatal("one surviving fixed support must prevent a refill")
	}
	restorationPopulationGroup(trial, "archon_8", 2, 0)
	if len(restorationPopulationRefills(trial)) != 0 {
		t.Fatal("cleanup-only clear supplied no live support witness")
	}
	restorationPopulationGroup(trial, "archon_8", 4, 0)
	restorationPopulationGroup(trial, "archon_8", 2, 0)
	if len(restorationPopulationRefills(trial)) != 1 {
		t.Fatal("earned threshold was lost after the last initial support clear")
	}
}

func TestRestorationRefillsCrossOnceInOrderWithoutReusingOldClears(t *testing.T) {
	for _, skipFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "separate thresholds", true: "both crossed in one report"}[skipFirst], func(t *testing.T) {
			trial := restorationPopulationTrial(t)
			restorationPopulationClearSupports(trial, 0)
			if !skipFirst {
				restorationPopulationBody(trial, 1, 10, nil)
				restorationPopulationBody(trial, 2, 7, nil)
				if restorationPopulationState(trial)["earned"] != float64(1) {
					t.Fatal("second crossing earned above forty percent")
				}
			}
			restorationPopulationBody(trial, 3, 6, nil)
			restorationPopulationBody(trial, 3, 5, nil)
			restorationPopulationBody(trial, 2, 4, nil)
			for _, generation := range []int{0, 2} {
				restorationPopulationClearSupports(trial, generation)
			}
			if len(restorationPopulationRefills(trial)) != 1 {
				t.Fatal("stale/future support generations released the second round")
			}
			restorationPopulationClearSupports(trial, 1)
			restorationPopulationBody(trial, 4, 5, nil)
			restorationPopulationClearSupports(trial, 2)
			if got := restorationPopulationRefills(trial); !reflect.DeepEqual(got, []string{
				"restoration_archon_reinforcements_1", "restoration_archon_reinforcements_2"}) {
				t.Fatal("crossings duplicated, stacked live actors or changed order", got)
			}
			trial.phase("archon_combat")
		})
	}
}

func TestRestorationBossClearCancelsQueuedRefillsWithoutNewRequiredGates(t *testing.T) {
	for _, initialCleared := range []bool{false, true} {
		t.Run(map[bool]string{false: "initial supports alive", true: "optional refill alive"}[initialCleared], func(t *testing.T) {
			trial := restorationPopulationTrial(t)
			if initialCleared {
				restorationPopulationClearSupports(trial, 0)
			}
			restorationPopulationBody(trial, 1, 6, nil)
			restorationPopulationGroup(trial, "archon_2", 2, 1)
			restorationPopulationBody(trial, 2, 5, nil)
			if !initialCleared {
				trial.phase("archon_combat")
				restorationPopulationClearSupports(trial, 0)
			}
			trial.phase("fallen_cleared")
			want := 0
			if initialCleared {
				want = 1
			}
			if len(restorationPopulationRefills(trial)) != want || trial.commandCount("activity.complete") != 1 {
				t.Fatal("boss clear added a refill or changed the existing mandatory gate")
			}
			retired := 0
			for _, command := range trial.run.Snapshot().Pending {
				if command.Objective == "restoration_archon_reinforcements_retire" {
					retired++
				}
			}
			if retired != want {
				t.Fatal("optional fixed actors were not cleaned up once")
			}
		})
	}
}

func TestRestorationRefillReentryAndPersonalRespawnPreserveEarnedClears(t *testing.T) {
	trial := restorationPopulationTrial(t)
	restorationPopulationClearSupports(trial, 0)
	restorationPopulationBody(trial, 1, 6, nil)
	restorationPopulationGroup(trial, "archon_4", 4, 1)
	restorationPopulationGroup(trial, "archon_4", 2, 1)
	oldEpoch := restorationPopulationState(trial)["observation"].(map[string]any)["observationEpoch"]
	trial.send("combat.report", map[string]any{"kind": "death"})
	restorationPopulationClearSupports(trial, 1)
	restorationPopulationBody(trial, 2, 5, nil)
	trial.send("player.respawned", nil)
	trial.send("restoration.observation.entered", map[string]any{"scope": "replacement-primary/2/13"})
	restorationPopulationGroup(trial, "archon_4", 4, 1)
	restorationPopulationBody(trial, 3, 5, map[string]any{"observationEpoch": oldEpoch})
	if len(restorationPopulationRefills(trial)) != 1 {
		t.Fatal("cleanup or old observation released a replacement round")
	}
	for _, name := range []string{"archon_6", "archon_8"} {
		restorationPopulationGroup(trial, name, 2, 1)
	}
	if len(restorationPopulationRefills(trial)) != 1 {
		t.Fatal("personal respawn fabricated missing live support witnesses")
	}
	for _, name := range []string{"archon_6", "archon_8"} {
		restorationPopulationGroup(trial, name, 4, 1)
		restorationPopulationGroup(trial, name, 2, 1)
	}
	if len(restorationPopulationRefills(trial)) != 2 {
		t.Fatal("reentry lost the earned archon_4 clear or queued threshold")
	}
}

func TestRestorationRefillRestoreAndLegacyUpgradeDoNotRespawnEarnedSupport(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(map[bool]string{false: "tracked refill", true: "legacy encounter"}[legacy], func(t *testing.T) {
			trial := restorationPopulationTrial(t)
			if !legacy {
				restorationPopulationClearSupports(trial, 0)
				restorationPopulationBody(trial, 1, 6, nil)
				restorationPopulationGroup(trial, "archon_4", 4, 1)
				restorationPopulationGroup(trial, "archon_4", 2, 1)
			}
			snapshot := trial.run.Snapshot()
			if legacy {
				delete(snapshot.State, "archonSupports")
			}
			raw, err := json.Marshal(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			store := &definitionStore{state: raw}
			trial.run, err = game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, game.RestorationDefinition(), store)
			if err != nil {
				t.Fatal(err)
			}
			before := len(restorationPopulationRefills(trial))
			trial.send("restoration.observation.entered", map[string]any{"scope": "restored-primary/3/13"})
			if legacy {
				trial.send("restoration.riksis", map[string]any{"name": "riksis", "bodyVitality": 6})
				if restorationPopulationState(trial)["legacyUnobserved"] != true {
					t.Fatal("legacy encounter invented optional history")
				}
				restorationPopulationClearSupports(trial, 0)
			} else {
				restorationPopulationBody(trial, 2, 5, nil)
				for _, name := range []string{"archon_6", "archon_8"} {
					restorationPopulationGroup(trial, name, 4, 1)
					restorationPopulationGroup(trial, name, 2, 1)
				}
				if len(restorationPopulationRefills(trial)) != before+1 {
					t.Fatal("restore duplicated a refill or lost its current earned clear")
				}
			}
			// A new observation scope cannot inherit the boss's old active
			// witness. Its genuine fresh active report must precede clear.
			restorationPopulationGroup(trial, "archon_2", 4, 1)
			restorationPopulationGroup(trial, "archon_2", 2, 1)
			trial.phase("fallen_cleared")
			if legacy && len(restorationPopulationRefills(trial)) != before {
				t.Fatal("legacy restore respawned optional supports")
			}
		})
	}
}

func TestRestorationInitialScopeChangePreservesClearsAndRequiresNewActiveWitness(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(map[bool]string{false: "tracked initial wave", true: "legacy initial wave"}[legacy], func(t *testing.T) {
			trial := restorationPopulationTrial(t)
			restorationPopulationGroup(trial, "archon_4", 4, 0)
			restorationPopulationGroup(trial, "archon_4", 2, 0)
			for _, name := range []string{"archon_2", "archon_6", "archon_8"} {
				trial.send("encounter.state", map[string]any{"group": name, "state": 4, "sequence": 100,
					"initialConstructor": name != "archon_2"})
			}
			restorationPopulationBody(trial, 1, 10, nil)
			if legacy {
				snapshot := trial.run.Snapshot()
				delete(snapshot.State, "archonSupports")
				raw, err := json.Marshal(snapshot)
				if err != nil {
					t.Fatal(err)
				}
				trial.run, err = game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, game.RestorationDefinition(), &definitionStore{state: raw})
				if err != nil {
					t.Fatal(err)
				}
			}
			trial.send("restoration.observation.entered", map[string]any{"scope": "new-transport/same-generation/13"})
			for _, name := range []string{"archon_2", "archon_6", "archon_8"} {
				trial.send("encounter.state", map[string]any{"group": name, "state": 2, "sequence": 1,
					"initialConstructor": name != "archon_2"})
			}
			trial.phase("archon_combat")
			if len(restorationPopulationRefills(trial)) != 0 || trial.commandCount("activity.complete") != 0 {
				t.Fatal("new-scope cleanup inherited a previous active witness")
			}
			groups := trial.run.Snapshot().State["groups"].(map[string]any)
			if groups["archon_4"].(map[string]any)["cleared"] != true {
				t.Fatal("scope change erased an earned initial support clear")
			}
			for _, name := range []string{"archon_2", "archon_6", "archon_8"} {
				trial.send("encounter.state", map[string]any{"group": name, "state": 4, "sequence": 2,
					"initialConstructor": name != "archon_2"})
				trial.send("encounter.state", map[string]any{"group": name, "state": 2, "sequence": 3,
					"initialConstructor": name != "archon_2"})
			}
			trial.phase("fallen_cleared")
			if trial.commandCount("activity.complete") != 1 || len(restorationPopulationRefills(trial)) != 0 {
				t.Fatal("fresh reset sequences did not preserve the original completion gate")
			}
		})
	}
}
