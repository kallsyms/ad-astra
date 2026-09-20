package game_test

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

//go:embed testdata/devils_lair_j_sparse_four.json
var devilsJPopulationFixture []byte

func TestDevilsLairJSparseFourPopulationFixture(t *testing.T) {
	var fixture struct {
		FinalRevision int `json:"final_revision"`
		Records       []struct {
			Revision int
			Data     map[string]any
		}
	}
	if err := json.Unmarshal(devilsJPopulationFixture, &fixture); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "j.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h := newStrike(t, store)
	h.startRefinery()
	for _, groups := range strikeStages[:6] {
		h.clear(groups...)
	}
	h.stage("3b")
	for _, r := range fixture.Records {
		event := game.Event{ID: fmt.Sprintf("J/revision/%d", r.Revision), Type: "strike.squad.state", Data: r.Data}
		h.dispatch(event)
		h.dispatch(event)
		want := "3b"
		if r.Revision == fixture.FinalRevision {
			want = "3c"
		}
		h.stage(want)
		if r.Revision == 1501 || r.Revision == 1503 {
			squads := h.i.Snapshot().State["squads"].(map[string]any)
			squad := squads["sq_objective_hive03"].(map[string]any)
			if squad["active"] != (r.Revision == 1503) {
				t.Fatalf("revision%d active=%v", r.Revision, squad["active"])
			}
			reopened, err := game.OpenDefinition(ctx, "strike-test", "owner", game.DevilsLairDefinition(), store)
			if err != nil {
				t.Fatal(err)
			}
			h.i = reopened
			h.dispatch(event) // persisted count/witness and event identity survive reopen.
		}
	}
	if countStrike(h.i, "encounter.activate", "devils_lair_refinery_3c") != 1 {
		t.Fatal("J advancement not exactly once")
	}
}

func TestDevilsLairSparseThreeRejectsOutOfScopeCounts(t *testing.T) {
	for _, mode := range []string{"missing", "latest-zero", "stale-positive", "before-stage", "death", "reopened-clear", "wrong-epoch"} {
		t.Run(mode, func(t *testing.T) {
			h := newStrike(t, nil)
			h.send("activity.ready", nil)
			h.arrival("refinery", 1)
			a, b := strikeStages[0][0], strikeStages[0][1]
			report := func(seq, state int, count any, epoch int) {
				data := map[string]any{"scene": "refinery", "epoch": epoch, "name": a, "sequence": seq, "state": state}
				if count != nil {
					data["memberCount"] = count
				}
				h.send("strike.squad.state", data)
			}
			if mode == "before-stage" {
				report(1, 1, 2, 1)
			}
			h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 1})
			switch mode {
			case "latest-zero":
				report(1, 1, 2, 1)
				report(2, 1, 0, 1)
			case "stale-positive":
				report(2, 1, 0, 1)
				report(1, 1, 2, 1)
			case "death":
				report(1, 1, 2, 1)
				h.send("combat.report", map[string]any{"kind": "death"})
				report(2, 4, 2, 1)
				h.send("player.respawned", map[string]any{"scene": "refinery", "epoch": 1})
			case "reopened-clear":
				report(1, 3, 2, 1)
				report(2, 2, 0, 1)
			case "wrong-epoch":
				report(1, 1, 2, 2)
			}
			report(3, 3, nil, 1)
			report(4, 2, 0, 1)
			h.clear(b)
			h.stage("1a")
			// Fresh positive count plus a later4 remains sufficient after rejection.
			report(5, 1, 2, 1)
			report(6, 4, nil, 1)
			report(7, 2, 0, 1)
			h.stage("1b")
		})
	}
}

func TestDevilsLairSparseThreeDoesNotCarryCountAcrossCheckpoint(t *testing.T) {
	h := newStrike(t, nil)
	h.startRefinery()
	a, b := strikeStages[0][0], strikeStages[0][1]
	report := func(epoch, seq, state int, count any) {
		data := map[string]any{"scene": "refinery", "epoch": epoch, "name": a, "sequence": seq, "state": state}
		if count != nil {
			data["memberCount"] = count
		}
		h.send("strike.squad.state", data)
	}
	report(1, 1, 1, 2)
	h.send("strike.checkpoint.retry", map[string]any{"scene": "refinery", "epoch": 2})
	h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 2})
	h.epoch = 2
	h.seq = map[string]int{}
	report(1, 99, 4, 2) // Old lifetime cannot restore its count or watermark.
	report(2, 1, 3, nil)
	report(2, 2, 2, 0)
	h.clear(b)
	h.stage("1a")
	report(2, 3, 1, 2)
	report(2, 4, 4, nil)
	report(2, 5, 2, 0)
	h.stage("1b")
}
