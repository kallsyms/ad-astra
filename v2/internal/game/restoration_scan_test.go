package game_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestRestorationScanDeadlinesSurviveReopen(t *testing.T) {
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "scan.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	open := func() *game.Instance {
		i, e := game.OpenDefinition(ctx, "scan", "titan", game.RestorationDefinition(), store)
		if e != nil {
			t.Fatal(e)
		}
		return i
	}
	i := open()
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if e := i.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data}); e != nil {
			t.Fatal(e)
		}
	}
	send("ready", "activity.ready", nil)
	send("a", "interaction.evidence", map[string]any{"incident": 2934, "atUnixMilli": 1000})
	send("b", "interaction.evidence", map[string]any{"incident": 2805, "atUnixMilli": 1000})
	send("sense", "interaction.evidence", map[string]any{"sensor": true, "atUnixMilli": 1000})
	if i.Snapshot().State["phase"] != "ship_scan" || len(i.Snapshot().Pending) != 1 {
		t.Fatal(i.Snapshot())
	}
	// VM restart recovers both the deadline and outstanding start effect.
	i = open()
	if i.Snapshot().State["shipScanDeadline"] != float64(29000) {
		t.Fatal(i.Snapshot().State)
	}
	send("early", "restoration.scan.elapsed", map[string]any{"stage": "return", "atUnixMilli": 28999})
	if len(i.Snapshot().Pending) != 1 {
		t.Fatal("early event advanced scan")
	}
	for _, s := range []struct {
		name string
		at   int64
	}{{"return", 29000}, {"network", 31000}, {"finish", 37000}} {
		id := "scan/" + s.name
		data := map[string]any{"stage": s.name, "atUnixMilli": s.at}
		send(id, "restoration.scan.elapsed", data)
		rev := i.Snapshot().Revision
		i = open()
		send(id, "restoration.scan.elapsed", data)
		if i.Snapshot().Revision != rev {
			t.Fatal("retry advanced scan")
		}
	}
	snap := i.Snapshot()
	if snap.State["phase"] != "access_cosmodrome_network" || snap.State["shipScanDeadline"] != nil || len(snap.Pending) != 4 {
		t.Fatal(snap)
	}
	for n, c := range snap.Pending {
		if c.Objective != []string{"crash_site", "restoration_ship_scan_return", "access_cosmodrome_network", "restoration_ship_scan"}[n] {
			t.Fatal(c)
		}
	}
	// Scan time alone never fabricates network completion or an award.
	send("late", "restoration.scan.elapsed", map[string]any{"stage": "finish", "atUnixMilli": 99000})
	if len(i.Snapshot().Pending) != 4 {
		t.Fatal("late scan emitted duplicate")
	}
}

func TestRestorationNetworkCompletionCancelsLateShipClose(t *testing.T) {
	ctx := context.Background()
	i, err := game.OpenDefinition(ctx, "cancel", "titan", game.RestorationDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	send := func(id, kind string, data map[string]any) {
		t.Helper()
		if e := i.Dispatch(ctx, game.Event{ID: id, Type: kind, Data: data}); e != nil {
			t.Fatal(e)
		}
	}
	send("ready", "activity.ready", nil)
	ghost := func(prefix string) {
		for n, d := range []map[string]any{{"incident": 2934}, {"incident": 2805}, {"sensor": true}} {
			send(fmt.Sprintf("%s/%d", prefix, n), "interaction.evidence", d)
		}
	}
	ghost("ship")
	for _, s := range []struct {
		name string
		at   int64
	}{{"return", 28000}, {"network", 30000}} {
		send(s.name, "restoration.scan.elapsed", map[string]any{"stage": s.name, "atUnixMilli": s.at})
	}
	ghost("network")
	before := i.Snapshot()
	send("finish", "restoration.scan.elapsed", map[string]any{"stage": "finish", "atUnixMilli": 36000})
	after := i.Snapshot()
	if after.State["phase"] != "find_warp_drive" || after.State["shipScanDeadline"] != nil || len(after.Pending) != len(before.Pending) {
		t.Fatal(after)
	}
}
