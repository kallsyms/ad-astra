package game_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestDarkWithinOpeningAndGhost(t *testing.T) {
	ctx := context.Background()
	i, err := game.Open(ctx, "dark-test", "titan", "dark-within", game.DarkWithinScript, nil)
	if err != nil {
		t.Fatal(err)
	}
	dispatch := func(e game.Event) {
		t.Helper()
		if err := i.Dispatch(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	dispatch(game.Event{ID: "ready", Type: "activity.ready"})
	dispatch(game.Event{ID: "arrival", Type: "sensor.signal", Data: map[string]any{"sensor": "ff4a0c1a:29:13"}})
	dispatch(game.Event{ID: "ghost-a", Type: "interaction.evidence", Data: map[string]any{"incident": 2934}})
	dispatch(game.Event{ID: "ghost-sense", Type: "interaction.evidence", Data: map[string]any{"sensor": true}})
	if i.Snapshot().State["phase"] != "deploy_ghost" {
		t.Fatal("advanced before interaction finished")
	}
	dispatch(game.Event{ID: "ghost-b", Type: "interaction.evidence", Data: map[string]any{"incident": 2805}})
	dispatch(game.Event{ID: "ghost-b", Type: "interaction.evidence", Data: map[string]any{"incident": 2805}})
	s := i.Snapshot()
	if s.State["phase"] != "enter_hive" || len(s.Pending) != 3 {
		t.Fatalf("unexpected transition: %+v", s)
	}
	dispatch(game.Event{ID: "inside", Type: "sensor.signal", Data: map[string]any{"sensor": "ff4a0c1a:29:14"}})
	if i.Snapshot().State["phase"] != "combat" || len(i.Snapshot().Pending) != 4 {
		t.Fatal("missing Hive encounter transition")
	}
}

func TestDurableMissionCorrelationAndOutbox(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "mission.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	open := func(id string) *game.Instance {
		i, err := game.Open(ctx, id, "titan", "restoration", game.RestorationScript, store)
		if err != nil {
			t.Fatal(err)
		}
		return i
	}
	i := open("one")
	dispatch := func(e game.Event) {
		if err := i.Dispatch(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	dispatch(game.Event{ID: "ready", Type: "activity.ready"})
	dispatch(game.Event{ID: "sense/2", Type: "interaction.evidence", Data: map[string]any{"sensor": true, "sequence": 2}})
	dispatch(game.Event{ID: "incident/b", Type: "interaction.evidence", Data: map[string]any{"incident": 2805}})
	if i.Snapshot().State["phase"] != "crash_site" {
		t.Fatal("advanced without complete evidence")
	}
	i = open("one") // A new VM recovers evidence, not a JS closure's heap.
	dispatch(game.Event{ID: "incident/a", Type: "interaction.evidence", Data: map[string]any{"incident": 2934}})
	earnedAt := i.Snapshot().Pending[0].IssuedAtUnixMilli
	if earnedAt <= 0 {
		t.Fatal("outbox lacks durable issue time")
	}
	revision := i.Snapshot().Revision
	dispatch(game.Event{ID: "incident/a", Type: "interaction.evidence", Data: map[string]any{"incident": 2934}})
	if i.Snapshot().Revision != revision || len(i.Snapshot().Pending) != 1 {
		t.Fatal("duplicate advanced state")
	}
	if err := i.Drain(ctx, func(game.Command) error { return errors.New("transport down") }); err == nil {
		t.Fatal("lost transport failure")
	}
	i = open("one")
	if len(i.Snapshot().Pending) != 1 {
		t.Fatal("lost durable outbox")
	}
	if i.Snapshot().Pending[0].IssuedAtUnixMilli != earnedAt {
		t.Fatal("reopened outbox changed earned time")
	}
	var commands []game.Command
	if err := i.Drain(ctx, func(c game.Command) error { commands = append(commands, c); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(commands) != 1 || commands[0].Objective != "crash_site" || len(open("one").Snapshot().Pending) != 0 {
		t.Fatalf("commands %+v", commands)
	}
	if open("two").Snapshot().State["phase"] != "loading" {
		t.Fatal("instance state leaked")
	}
}
func TestScriptDeadlineAndRollback(t *testing.T) {
	ctx := context.Background()
	i, err := game.Open(ctx, "test", "titan", "restoration", game.RestorationScript, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = i.Reload(ctx, `(function(ctx){ctx.on("bad",function(){ctx.state.phase="corrupt";while(true){};});})`); err != nil {
		t.Fatal(err)
	}
	before := i.Snapshot()
	if err = i.Dispatch(ctx, game.Event{ID: "bad", Type: "bad"}); err == nil {
		t.Fatal("unbounded handler succeeded")
	}
	if got := i.Snapshot(); got.Revision != before.Revision || got.State["phase"] != "loading" || got.Seen["bad"] {
		t.Fatal("failed event committed")
	}
	if err = i.Reload(ctx, game.RestorationScript); err != nil {
		t.Fatal(err)
	}
	if err = i.Dispatch(ctx, game.Event{ID: "ready", Type: "activity.ready"}); err != nil {
		t.Fatal(err)
	}
	if i.Snapshot().State["phase"] != "crash_site" {
		t.Fatal("runtime not recovered")
	}
	if err = i.Reload(ctx, `while(true){}`); err == nil {
		t.Fatal("unbounded binding succeeded")
	}
	if i.Snapshot().State["phase"] != "crash_site" {
		t.Fatal("reload lost state")
	}
}
func TestConcurrentStoreRevisionConflict(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "mission.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, err := game.Open(ctx, "same", "titan", "restoration", game.RestorationScript, store)
	if err != nil {
		t.Fatal(err)
	}
	b, err := game.Open(ctx, "same", "titan", "restoration", game.RestorationScript, store)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.Dispatch(ctx, game.Event{ID: "ready", Type: "activity.ready"}); err != nil {
		t.Fatal(err)
	}
	if err = b.Dispatch(ctx, game.Event{ID: "ready", Type: "activity.ready"}); err == nil {
		t.Fatal("stale runtime overwrote state")
	}
	if b.Snapshot().Revision != 0 {
		t.Fatal("failed CAS changed memory")
	}
}

func TestMissionCombatPersistsWithoutDuplicateCredit(t *testing.T) {
	for _, name := range []string{"dark-within", "guardian-intro", "restoration", "warmind"} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "combat.sqlite"), "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			open := func(id string) *game.Instance {
				definition, _ := game.BuiltinDefinition(name)
				if name == "warmind" {
					definition = game.WarmindDefinition()
				}
				i, e := game.OpenDefinition(ctx, id, "titan", definition, store)
				if e != nil {
					t.Fatal(e)
				}
				return i
			}
			i := open("mission")
			e := game.Event{ID: "kill/1", Type: "combat.report", Data: map[string]any{"kind": "kill", "precision": true, "primary": true}}
			if err = i.Dispatch(ctx, e); err != nil {
				t.Fatal(err)
			}
			rev := i.Snapshot().Revision
			i = open("mission")
			if err = i.Dispatch(ctx, e); err != nil {
				t.Fatal(err)
			}
			if i.Snapshot().Revision != rev || len(i.Snapshot().Pending) != 1 {
				t.Fatal("duplicate credited")
			}
			stats := i.Snapshot().State["stats"].(map[string]any)
			if stats["kills"] != float64(1) || stats["precision"] != float64(1) || stats["deaths"] != float64(0) || stats["primary"] != float64(1) {
				t.Fatalf("stats=%+v", stats)
			}
			if open("another").Snapshot().State["stats"] != nil {
				t.Fatal("stats crossed activity instances")
			}
			// Non-primary kills and deaths must not inflate the persisted weapon total.
			for _, event := range []game.Event{
				{ID: "kill/2", Type: "combat.report", Data: map[string]any{"kind": "kill"}},
				{ID: "death/1", Type: "combat.report", Data: map[string]any{"kind": "death", "primary": true}},
			} {
				if err := i.Dispatch(ctx, event); err != nil {
					t.Fatal(err)
				}
			}
			stats = open("mission").Snapshot().State["stats"].(map[string]any)
			if stats["primary"] != float64(1) || stats["kills"] != float64(2) || stats["deaths"] != float64(1) {
				t.Fatalf("stats after reopening=%+v", stats)
			}
		})
	}
}

func TestDarkWithinFinalKillRequiresEncounterPhase(t *testing.T) {
	ctx := context.Background()
	i, err := game.Open(ctx, "dark-final", "titan", "dark-within", game.DarkWithinScript, nil)
	if err != nil {
		t.Fatal(err)
	}
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := i.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	boss := map[string]any{"kind": "kill", "encounter": "dark_wizard"}
	send("created", "activity.created", nil)
	send("early", "combat.report", boss)
	if i.Snapshot().State["phase"] == "hive_cleared" {
		t.Fatal("early kill completed encounter")
	}
	send("ready", "activity.ready", nil)
	send("arrival", "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
	send("ghost-a", "interaction.evidence", map[string]any{"incident": 2934})
	send("ghost-b", "interaction.evidence", map[string]any{"incident": 2805})
	send("ghost-sense", "interaction.evidence", map[string]any{"sensor": true})
	send("combat-area", "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:14"})
	send("ordinary", "combat.report", map[string]any{"kind": "kill"})
	if i.Snapshot().State["phase"] != "combat" {
		t.Fatal("ordinary kill completed encounter")
	}
	send("wizard", "combat.report", boss)
	revision := i.Snapshot().Revision
	send("wizard", "combat.report", boss)
	if i.Snapshot().State["phase"] != "hive_cleared" || i.Snapshot().Revision != revision {
		t.Fatal("final kill not idempotent")
	}
	// Super companion kills can arrive after the Wizard report, during the
	// countdown; a death after the results snapshot must not change totals.
	send("companion", "combat.report", map[string]any{"kind": "kill"})
	send("countdown", "mission.countdown.elapsed", nil)
	statsBefore := fmt.Sprint(i.Snapshot().State["stats"])
	send("late-death", "combat.report", map[string]any{"kind": "death"})
	if fmt.Sprint(i.Snapshot().State["stats"]) != statsBefore {
		t.Fatal("postgame report changed final stats")
	}
	completed := 0
	for _, c := range i.Snapshot().Pending {
		if c.Type == "objective.complete" && c.Objective == "dark_hive" {
			completed++
		}
	}
	if completed != 1 {
		t.Fatalf("completion count %d", completed)
	}
}

func TestDarkWithinInteriorTriggersDoNotFabricateCombat(t *testing.T) {
	ctx := context.Background()
	i, err := game.Open(ctx, "dark-triggers", "titan", "dark-within", game.DarkWithinScript, nil)
	if err != nil {
		t.Fatal(err)
	}
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if err := i.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	signal := map[string]any{"sensor": "41d61614:29:48"}
	send("created", "activity.created", nil)
	send("too-early", "sensor.signal", signal)
	send("ready", "activity.ready", nil)
	send("arrival", "sensor.signal", map[string]any{"sensor": "ff4a0c1a:29:13"})
	send("ghost-a", "interaction.evidence", map[string]any{"incident": 2934})
	send("ghost-b", "interaction.evidence", map[string]any{"incident": 2805})
	send("ghost-sense", "interaction.evidence", map[string]any{"sensor": true})
	send("sensor/41d61614:29:48", "sensor.signal", signal)
	send("sensor/41d61614:29:48", "sensor.signal", signal)
	snap := i.Snapshot()
	if snap.State["phase"] != "enter_hive" || snap.State["stats"] != nil {
		t.Fatal("trigger fabricated objective progress or combat")
	}
	count := 0
	for _, c := range snap.Pending {
		if c.Type == "encounter.activate" {
			count++
			if c.Objective != "dark_lunar_48" {
				t.Fatal(c)
			}
		}
	}
	if count != 1 {
		t.Fatalf("encounter activation count %d", count)
	}
}

func TestDarkWithinLaterEncounterSignals(t *testing.T) {
	ctx := context.Background()
	i, err := game.Open(ctx, "dark-later", "titan", "dark-within", game.DarkWithinScript, nil)
	if err != nil {
		t.Fatal(err)
	}
	events := []game.Event{
		{ID: "create", Type: "activity.created"}, {ID: "ready", Type: "activity.ready"},
		{ID: "arrival", Type: "sensor.signal", Data: map[string]any{"sensor": "ff4a0c1a:29:13"}},
		{ID: "ghost-a", Type: "interaction.evidence", Data: map[string]any{"incident": 2934}},
		{ID: "ghost-b", Type: "interaction.evidence", Data: map[string]any{"incident": 2805}},
		{ID: "ghost-c", Type: "interaction.evidence", Data: map[string]any{"sensor": true}},
		{ID: "combat", Type: "sensor.signal", Data: map[string]any{"sensor": "ff4a0c1a:29:14"}},
	}
	for _, e := range events {
		if err := i.Dispatch(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []string{"52", "53", "54", "55"} {
		e := game.Event{ID: "signal/" + n, Type: "sensor.signal", Data: map[string]any{"sensor": "41d61614:29:" + n}}
		for retry := 0; retry < 2; retry++ {
			if err := i.Dispatch(ctx, e); err != nil {
				t.Fatal(err)
			}
		}
	}
	snap := i.Snapshot()
	if snap.State["phase"] != "combat" || snap.State["stats"] != nil {
		t.Fatal(snap.State)
	}
	count := 0
	for _, c := range snap.Pending {
		if c.Type == "encounter.activate" {
			count++
		}
	}
	if count != 4 {
		t.Fatalf("expected four distinct encounter responses, got %d", count)
	}
}

func TestDeployPreservesMissionStateAndOutbox(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "upgrade.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	instance, err := game.Open(ctx, "upgrade", "owner", "restoration", game.RestorationScript, store)
	if err != nil {
		t.Fatal(err)
	}
	ready := game.Event{ID: "ready", Type: "activity.ready"}
	if err := instance.Dispatch(ctx, ready); err != nil {
		t.Fatal(err)
	}
	before := instance.Snapshot()
	source := game.RestorationScript + "\n// compatible deployment\n"
	restored, err := game.Open(ctx, "upgrade", "owner", "restoration", source, store)
	if err != nil {
		t.Fatal(err)
	}
	after := restored.Snapshot()
	if !reflect.DeepEqual(after.State, before.State) || !reflect.DeepEqual(after.Pending, before.Pending) || after.ScriptHash == before.ScriptHash || after.Revision != before.Revision+1 {
		t.Fatalf("deployment lost mission: %+v", after)
	}
	if err := restored.Dispatch(ctx, ready); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(after, restored.Snapshot()) {
		t.Fatal("deployment lost event receipts")
	}
	if _, err := game.Open(ctx, "upgrade", "owner", "restoration", "invalid javascript !!!", store); err == nil {
		t.Fatal("invalid deployment accepted")
	}
	reopened, err := game.Open(ctx, "upgrade", "owner", "restoration", source, store)
	if err != nil || !reflect.DeepEqual(after, reopened.Snapshot()) {
		t.Fatal("failed deployment modified storage", err)
	}
}

func TestDrainDoesNotHoldInstanceLockDuringApply(t *testing.T) {
	ctx := context.Background()
	i, err := game.Open(ctx, "drain-lock", "titan", "dark-within", game.DarkWithinScript, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := i.Dispatch(ctx, game.Event{ID: "kill/1", Type: "combat.report", Data: map[string]any{"kind": "kill"}}); err != nil {
		t.Fatal(err)
	}
	var drained []string
	err = i.Drain(ctx, func(c game.Command) error {
		drained = append(drained, c.ID)
		// Calling Snapshot and Dispatch inside apply would deadlock if i.mu were held.
		_ = i.Snapshot()
		if len(drained) == 1 {
			return i.Dispatch(ctx, game.Event{ID: "kill/2", Type: "combat.report", Data: map[string]any{"kind": "kill"}})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(drained) != 2 {
		t.Fatalf("expected both initial and concurrently dispatched commands to drain, got %v", drained)
	}
	if len(i.Snapshot().Pending) != 0 {
		t.Fatalf("expected empty pending queue after drain, got %+v", i.Snapshot().Pending)
	}
}
