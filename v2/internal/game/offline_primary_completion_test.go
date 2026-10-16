package game_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These cold domain scenarios use the existing adapter input contracts. They
// do not seed mission state, reopen a restored suffix, or claim that synthetic
// scene/combat inputs are physically producible by the client.
type offlinePrimaryTrial struct {
	t      *testing.T
	run    *game.Instance
	serial int
}

func newOfflinePrimaryTrial(t *testing.T, definition game.Definition) *offlinePrimaryTrial {
	t.Helper()
	run, err := game.OpenDefinition(t.Context(), t.Name(), "offline-owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &offlinePrimaryTrial{t: t, run: run}
}

func (trial *offlinePrimaryTrial) send(kind string, data map[string]any) {
	trial.t.Helper()
	trial.serial++
	if data == nil {
		data = map[string]any{}
	}
	state := trial.run.Snapshot().State
	for key, value := range map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": trial.serial} {
		if _, present := data[key]; !present {
			data[key] = value
		}
	}
	event := game.Event{ID: fmt.Sprint(trial.serial), Type: kind, Data: data}
	if err := trial.run.Dispatch(trial.t.Context(), event); err != nil {
		trial.t.Fatal(err)
	}
	before := trial.run.Snapshot()
	if err := trial.run.Dispatch(trial.t.Context(), event); err != nil {
		trial.t.Fatal(err)
	}
	if !reflect.DeepEqual(before, trial.run.Snapshot()) {
		trial.t.Fatalf("exact retransmission changed snapshot/outbox: %s", kind)
	}
}

func (trial *offlinePrimaryTrial) phase(want string) {
	trial.t.Helper()
	if got := trial.run.Snapshot().State["phase"]; got != want {
		trial.t.Fatalf("phase=%v, want %s", got, want)
	}
}

func (trial *offlinePrimaryTrial) commandCount(kind string) int {
	count := 0
	for _, command := range trial.run.Snapshot().Pending {
		if command.Type == kind {
			count++
		}
	}
	return count
}

func TestOfflineRestorationColdCompletionRequiresFinalArchonGroup(t *testing.T) {
	trial := newOfflinePrimaryTrial(t, game.RestorationDefinition())
	trial.send("activity.ready", nil)
	ghost := func() {
		for _, data := range []map[string]any{{"incident": 2934}, {"incident": 2805}, {"sensor": true}} {
			trial.send("interaction.evidence", data)
		}
	}
	// The same incidents 2934/2805 plus typed object-sense contract is retained
	// in restoration_mission.go and the original scan/respawn fixtures. The
	// 28/30-second scan stages are disclosed empirical server policy.
	ghost()
	trial.phase("ship_scan")
	trial.send("restoration.scan.elapsed", map[string]any{"stage": "return", "atUnixMilli": 28000})
	trial.send("restoration.scan.elapsed", map[string]any{"stage": "network", "atUnixMilli": 30000})
	trial.phase("access_cosmodrome_network")
	ghost()
	trial.phase("find_warp_drive")
	trial.send("sensor.signal", map[string]any{"sensor": "dock_entry"})
	trial.phase("dock_combat")
	group := func(name string, state int) {
		trial.send("encounter.state", map[string]any{"group": name, "state": state})
	}
	for _, name := range []string{"dock_5", "dock_6"} {
		group(name, 4)
		group(name, 2)
	}
	trial.phase("archon_combat")
	for _, name := range []string{"archon_2", "archon_4", "archon_6"} {
		group(name, 4)
		group(name, 2)
	}
	// A cleanup-only clear for the remaining group cannot supply its missing
	// live activation. Premature countdown also cannot present Results.
	group("archon_8", 2)
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("archon_combat")
	if trial.commandCount("activity.complete") != 0 || trial.commandCount("activity.results") != 0 {
		t.Fatal("missing final activation/clear released completion")
	}
	group("archon_8", 4)
	trial.phase("archon_combat")
	group("archon_8", 2)
	trial.phase("fallen_cleared")
	if trial.commandCount("activity.complete") != 1 {
		t.Fatal("final Archon group did not complete exactly once")
	}
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("postgame")
	trial.send("mission.countdown.elapsed", nil)
	if trial.commandCount("activity.complete") != 1 || trial.commandCount("activity.results") != 1 {
		t.Fatal("completion/results were lost or duplicated")
	}
}

func TestOfflineIshtarColdCompletionRequiresCoreAllWavesAndReturn(t *testing.T) {
	trial := newOfflinePrimaryTrial(t, game.IshtarCollectiveDefinition())
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
	clear := func(name string, quota []int) {
		trial.send("strike.squad", map[string]any{"name": name, "authorityGeneration": 1, "generation": 1, "quota": quota, "consumedByTemplate": quota})
	}
	clear("cyclops", []int{1})
	trial.phase("collect_core")
	// The real accepted pickup target/serial/map tuple comes from the retained
	// owned-core fixture. Quota completion alone must not grant the pickup.
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	trial.send("strike.interaction", map[string]any{"name": "analyze"})
	trial.send("strike.trigger", map[string]any{"name": "return_ghost"})
	if trial.commandCount("activity.complete") != 0 {
		t.Fatal("travel/interaction bypassed actual core pickup")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
	trial.send("strike.pickup", map[string]any{
		"name": "core_pickup", "trusted": true,
		"target": uint32(0x8c52c41d), "serial": uint32(0x534ddbcc), "mapBubble": 10,
		"position": []float64{-223.124755859375, -704.749755859375, 16.233062744140625},
	})
	trial.phase("campus")
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	trial.phase("clear_site")
	// These are the current ordinary preservation counts, separately disclosed
	// in ishtar_collective_population.go; they are not recovered retail demand.
	for _, group := range []struct {
		name  string
		quota []int
	}{
		{"sq_fallen01", []int{2, 1}},
		{"sq_fallen02", []int{1, 1}},
		{"sq_fallen06", []int{1, 1}},
	} {
		clear(group.name, group.quota)
	}
	trial.phase("analyze")
	trial.send("strike.interaction", map[string]any{"name": "analyze"})
	for _, wave := range [][]struct {
		name  string
		quota []int
	}{
		{{"sq_wave1_v1", []int{2}}, {"sq_wave1_v3", []int{3}}},
		{{"sq_wave2_v3", []int{3}}, {"sq_wave2_v6", []int{2}}},
	} {
		for _, group := range wave {
			clear(group.name, group.quota)
		}
	}
	trial.phase("defense")
	clear("sq_wave3_v1", []int{2})
	trial.send("strike.trigger", map[string]any{"name": "return_ghost"})
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("defense")
	if trial.commandCount("activity.complete") != 0 || trial.commandCount("activity.results") != 0 {
		t.Fatal("missing final wave group released completion")
	}
	clear("sq_wave3_v3", []int{2})
	trial.phase("return_ghost")
	if trial.commandCount("activity.complete") != 0 {
		t.Fatal("defense completion fabricated the required return trigger")
	}
	trial.send("strike.trigger", map[string]any{"name": "return_ghost"})
	trial.phase("mission_complete")
	if trial.commandCount("activity.complete") != 1 {
		t.Fatal("owned return trigger did not complete exactly once")
	}
	trial.send("mission.countdown.elapsed", nil)
	trial.phase("postgame")
	trial.send("strike.trigger", map[string]any{"name": "return_ghost"})
	trial.send("mission.countdown.elapsed", nil)
	if trial.commandCount("activity.complete") != 1 || trial.commandCount("activity.results") != 1 {
		t.Fatal("completion/results were lost or duplicated")
	}
}
