package game_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/db"
	"github.com/kallsyms/d1-server/v2/internal/game"
)

func TestDurableMissionCorrelationAndOutbox(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "mission.sqlite"), "tower-solo-gold")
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
	revision := i.Snapshot().Revision
	dispatch(game.Event{ID: "incident/a", Type: "interaction.evidence", Data: map[string]any{"incident": 2934}})
	if i.Snapshot().Revision != revision || len(i.Snapshot().Pending) != 2 {
		t.Fatal("duplicate advanced state")
	}
	if err := i.Drain(ctx, func(game.Command) error { return errors.New("transport down") }); err == nil {
		t.Fatal("lost transport failure")
	}
	i = open("one")
	if len(i.Snapshot().Pending) != 2 {
		t.Fatal("lost durable outbox")
	}
	var commands []game.Command
	if err := i.Drain(ctx, func(c game.Command) error { commands = append(commands, c); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(commands) != 2 || commands[0].Objective != "crash_site" || commands[1].Objective != "access_cosmodrome_network" || len(open("one").Snapshot().Pending) != 0 {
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
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "mission.sqlite"), "tower-solo-gold")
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
