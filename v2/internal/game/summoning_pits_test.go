package game_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSummoningPitsOlderEarnedSnapshotAddsOnlyEmptyCampingObservations(t *testing.T) {
	data, err := os.ReadFile("testdata/summoning-pits-earned-arena-20261009.json")
	if err != nil {
		t.Fatal(err)
	}
	var saved game.Snapshot
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	definition := game.SummoningPitsDefinition()
	definition.ActivityHash = saved.ActivityHash
	probe, err := game.OpenDefinition(t.Context(), "capability-migration", saved.Owner, definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The new optional command capability requires an explicit migration.
	// All earned state below stays exactly as the independent native save.
	saved.DefinitionHash = probe.Snapshot().DefinitionHash
	data, err = json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	store := &definitionStore{state: data}
	runtime, err := game.OpenDefinition(t.Context(), saved.ID, saved.Owner, definition, store)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "fresh-observer", Type: "strike.observation.restarted"}); err != nil {
		t.Fatal(err)
	}
	state := runtime.Snapshot().State
	if state["gateComplete"] != true || state["phase"] != "phogoth-chained" ||
		state["stats"].(map[string]any)["kills"] != float64(17) || len(runtime.Snapshot().Pending) != 0 ||
		len(state["campMonitors"].(map[string]any)) != 0 || len(state["travelCleared"].(map[string]any)) != 0 {
		t.Fatal("older snapshot lost earned state or inferred fresh population", state)
	}
	for name, value := range state["antiCamp"].(map[string]any) {
		if value.(map[string]any)["active"] != false {
			t.Fatal("older snapshot invented a live camping cohort", name)
		}
	}
}

func TestSummoningPitsGateBossAndResults(t *testing.T) {
	runtime, send := pitsTrial(t)
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase=%v, want %s", got, want)
		}
	}
	clear := func(name string, generation int) {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": generation,
			"authorityGeneration": 3, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "pits"})
	send("strike.actor.killed", map[string]any{"name": "phogoth", "authorityGeneration": 3, "killed": true})
	phase("reach-gate") // An out-of-order arena visit cannot skip the gate.
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	send("strike.interaction", map[string]any{"name": "wrong-object"})
	phase("deploy-ghost")
	send("strike.interaction", map[string]any{"name": "gate-ghost"})
	clear("sq_wave_right01", 3) // A later wave cannot advance the first.
	clear("sq_wave_left01", 3)
	clear("sq_wave_left_sustain01", 2)
	if runtime.Snapshot().State["gateWave"] != float64(1) {
		t.Fatal("stale generation advanced gate wave")
	}
	send("strike.observation.restarted", nil)
	clear("sq_wave_left_sustain01", 3)
	if runtime.Snapshot().State["gateWave"] != float64(2) {
		t.Fatal("observer replacement lost earned first group")
	}
	for _, name := range []string{"sq_wave_right01", "sq_wave_right_sustain01", "sq_wave_left03", "sq_wave_right03", "sq_wave_rear03", "sq_wave_boss"} {
		clear(name, 3)
	}
	phase("reach-phogoth")
	send("strike.scene.ready", map[string]any{"id": "pits"})
	phase("phogoth-chained")
	send("strike.actor", map[string]any{"name": "phogoth", "sequence": 1, "generation": 3, "authorityGeneration": 3, "bodyVitality": 0, "retired": true})
	phase("phogoth-chained") // Failed allocation/retirement is not a kill.
	send("strike.actor", map[string]any{"name": "phogoth", "sequence": 2, "generation": 3, "authorityGeneration": 3, "bodyVitality": 14, "retired": false})
	phase("phogoth")
	send("strike.actor.killed", map[string]any{"name": "phogoth", "authorityGeneration": 3, "killed": true})
	phase("mission_complete") // Optional reinforcements cannot trap boss completion.
	send("strike.actor.killed", map[string]any{"name": "phogoth", "authorityGeneration": 3, "killed": true})
	send("mission.countdown.elapsed", nil)
	send("mission.countdown.elapsed", nil)
	phase("postgame")
	counts := map[string]int{}
	for _, command := range runtime.Snapshot().Pending {
		counts[command.Type]++
	}
	if counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
		t.Fatalf("completion/results not exactly once: %v", counts)
	}
}

func TestSummoningPitsReentryAndCheckpointHaveDifferentLifetimes(t *testing.T) {
	runtime, send := pitsTrial(t)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	send("strike.interaction", map[string]any{"name": "gate-ghost"})
	send("strike.squad", map[string]any{"name": "sq_wave_left01", "sequence": 1,
		"generation": 3, "authorityGeneration": 3, "quota": []int{1}, "consumedByTemplate": []int{1}})
	send("strike.scene.ready", map[string]any{"id": "route-2"})
	beforeReturn := len(runtime.Snapshot().Pending)
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	if runtime.Snapshot().State["phase"] != "gate-defense" || runtime.Snapshot().State["gateWave"] != float64(1) {
		t.Fatal("ordinary reentry restarted the scan or lost its wave")
	}
	cleared := runtime.Snapshot().State["clearedGroups"].(map[string]any)
	if cleared["sq_wave_left01"] != true {
		t.Fatal("reentry forgot an earned cohort clear")
	}
	restored := false
	for _, command := range runtime.Snapshot().Pending[beforeReturn:] {
		if command.Type == "encounter.activate" && command.Objective == "gate-restore-1" {
			restored = true
		}
	}
	if !restored {
		t.Fatal("reentry retained only its phase without reconstructing unfinished cohorts")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("one fireteam death interrupted shared encounter")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	state := runtime.Snapshot().State
	if state["interrupted"] != true {
		t.Fatal("solo death did not allow checkpoint recovery")
	}
	send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	if runtime.Snapshot().State["phase"] != "deploy-ghost" || runtime.Snapshot().State["gateWave"] != float64(0) {
		t.Fatal("checkpoint did not restore fresh gate interaction")
	}
}

func pitsTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	return authoredMissionTrial(t, game.SummoningPitsDefinition())
}

func pitsArenaTrial(t *testing.T) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, send := pitsTrial(t)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	send("strike.interaction", map[string]any{"name": "gate-ghost"})
	for _, name := range []string{"sq_wave_left01", "sq_wave_left_sustain01", "sq_wave_right01", "sq_wave_right_sustain01", "sq_wave_left03", "sq_wave_right03", "sq_wave_rear03", "sq_wave_boss"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 3,
			"authorityGeneration": 3, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("strike.scene.ready", map[string]any{"id": "pits"})
	return runtime, send
}

func TestSummoningPitsCampingOccupancyQuotaAndRecurrence(t *testing.T) {
	runtime, send := pitsArenaTrial(t)
	group := func(name string) map[string]any {
		return runtime.Snapshot().State["antiCamp"].(map[string]any)[name].(map[string]any)
	}
	monitor := func(name string, sequence, count int) {
		send("strike.monitor", map[string]any{"name": name, "sequence": sequence, "count": count})
	}
	clear := func(generation int, at int64) {
		sequence := 2
		if generation != 3 {
			sequence = 1
		}
		send("strike.squad", map[string]any{"name": "sq_anti_camp_2", "sequence": sequence,
			"generation": generation, "authorityGeneration": 3, "quota": []int{1},
			"consumedByTemplate": []int{1}, "atUnixMilli": at})
	}
	monitor("pm_anti_camp", 1, 0)
	if group("sq_anti_camp")["active"] == true || group("sq_anti_camp_2")["active"] == true {
		t.Fatal("empty camping volume created enemies")
	}
	monitor("pm_anti_camp", 2, 2)
	if group("sq_anti_camp")["active"] != true || group("sq_anti_camp_2")["active"] != true || group("sq_anti_camp_upper")["active"] == true {
		t.Fatal("entry occupancy did not select exactly its own two groups")
	}
	clear(2, 1000)
	if group("sq_anti_camp_2")["active"] != true {
		t.Fatal("old generation cleared a current camping cohort")
	}
	clear(3, 1000)
	deadline := group("sq_anti_camp_2")["deadline"]
	if deadline != float64(31000) {
		t.Fatal("real quota clear did not start recurrence", group("sq_anti_camp_2"))
	}
	monitor("pm_anti_camp", 3, 1)
	monitor("pm_anti_camp", 4, 1)
	clear(3, 2000)
	if group("sq_anti_camp_2")["deadline"] != deadline || group("sq_anti_camp")["revision"] != float64(1) {
		t.Fatal("partial party exit or repeated occupancy postponed or duplicated a cohort")
	}
	send("strike.anti-camp.elapsed", map[string]any{"name": "sq_anti_camp_2", "revision": 1, "deadline": deadline, "atUnixMilli": 30999})
	if group("sq_anti_camp_2")["active"] == true {
		t.Fatal("early deadline spawned")
	}
	send("strike.anti-camp.elapsed", map[string]any{"name": "sq_anti_camp_2", "revision": 1, "deadline": deadline, "atUnixMilli": 31000})
	if group("sq_anti_camp_2")["active"] != true || group("sq_anti_camp_2")["revision"] != float64(2) {
		t.Fatal("occupied volume failed recurrence")
	}
	monitor("pm_anti_camp", 5, 0)
	if group("sq_anti_camp")["active"] != true || group("sq_anti_camp_2")["active"] != true {
		t.Fatal("volume exit despawned pursuing live enemies")
	}
	clear(3, 40000)
	if _, pending := group("sq_anti_camp_2")["deadline"]; pending {
		t.Fatal("empty volume scheduled a new threat")
	}
	monitor("pm_anti_camp", 4, 1)
	if group("sq_anti_camp_2")["active"] == true {
		t.Fatal("stale positive occupancy recreated enemies")
	}
	monitor("pm_anti_camp", 6, 1)
	if group("sq_anti_camp_2")["active"] != true {
		t.Fatal("fresh return failed to recreate a cleared threat")
	}
}

func TestSummoningPitsCampingReplacementWipeAndCompletion(t *testing.T) {
	runtime, send := pitsArenaTrial(t)
	send("strike.monitor", map[string]any{"name": "pm_anti_camp_upper", "sequence": 1, "count": 1})
	send("strike.squad", map[string]any{"name": "sq_anti_camp_upper", "sequence": 1,
		"generation": 3, "authorityGeneration": 3, "quota": []int{1}, "consumedByTemplate": []int{1}, "atUnixMilli": 1000})
	old := runtime.Snapshot().State
	send("strike.observation.restarted", nil)
	send("strike.anti-camp.elapsed", map[string]any{"name": "sq_anti_camp_upper", "revision": 1, "deadline": 31000,
		"atUnixMilli": 31000, "observationEpoch": old["observationEpoch"]})
	groups := runtime.Snapshot().State["antiCamp"].(map[string]any)
	if groups["sq_anti_camp_upper"].(map[string]any)["active"] == true {
		t.Fatal("replacement accepted prior occupancy or deadline")
	}
	send("strike.monitor", map[string]any{"name": "pm_anti_camp_upper", "sequence": 1, "count": 1})
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("one teammate death interrupted camping lifecycle")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	send("strike.monitor", map[string]any{"name": "pm_anti_camp", "sequence": 2, "count": 1})
	state := runtime.Snapshot().State
	send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	groups = runtime.Snapshot().State["antiCamp"].(map[string]any)
	for name, raw := range groups {
		if raw.(map[string]any)["active"] == true {
			t.Fatal("wipe restored stale camping demand", name)
		}
	}
	send("strike.monitor", map[string]any{"name": "pm_anti_camp", "sequence": 1, "count": 1})
	send("strike.scene.ready", map[string]any{"id": "route-5"})
	send("strike.scene.ready", map[string]any{"id": "pits"})
	if len(runtime.Snapshot().State["campMonitors"].(map[string]any)) != 0 {
		t.Fatal("scene return restored old occupancy")
	}
	send("strike.monitor", map[string]any{"name": "pm_anti_camp", "sequence": 1, "count": 1})
	send("strike.actor.killed", map[string]any{"name": "phogoth", "authorityGeneration": 3, "killed": true})
	before := len(runtime.Snapshot().Pending)
	send("strike.monitor", map[string]any{"name": "pm_anti_camp", "sequence": 2, "count": 1})
	send("strike.anti-camp.elapsed", map[string]any{"name": "sq_anti_camp_2", "revision": 1, "deadline": 31000, "atUnixMilli": 31000})
	if runtime.Snapshot().State["phase"] != "mission_complete" || len(runtime.Snapshot().Pending) != before {
		t.Fatal("camping recreated after boss completion")
	}
}

func authoredMissionTrial(t *testing.T, definition game.Definition) (*game.Instance, func(string, map[string]any)) {
	return authoredMissionTrialWithID(t, definition, t.Name())
}

func authoredMissionTrialWithID(t *testing.T, definition game.Definition, instanceID string) (*game.Instance, func(string, map[string]any)) {
	t.Helper()
	runtime, err := game.OpenDefinition(t.Context(), instanceID, "guardian", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	serial := 0
	return runtime, func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		for _, key := range []string{"scene", "epoch", "observationEpoch"} {
			if _, exists := data[key]; !exists {
				stateKey := key
				if key == "epoch" {
					stateKey = "sceneEpoch"
				}
				data[key] = state[stateKey]
			}
		}
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
}
