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

//go:embed testdata/devils_lair_z_lair_presence.json
var devilsZLairPresence []byte

var lairGuardNames = []string{"sq_bossbattle_fallen01", "sq_bossbattle_fallen02", "sq_bossbattle_fallen03", "sq_bossbattle_fallen04"}

func lairGuardCheckpoint(t *testing.T, store game.Store) *strikeHarness {
	t.Helper()
	h := newStrike(t, store)
	h.startRefinery()
	h.refinery()
	h.arrival("blast", 2)
	h.clear("sq_tank")
	h.arrival("lair", 3)
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	h.send("strike.checkpoint.retry", map[string]any{"scene": "lair", "epoch": 4})
	h.scene, h.epoch, h.seq = "lair", 4, map[string]int{}
	h.phase("sepiks_guards")
	return h
}

func lairGuardReport(h *strikeHarness, name string, seq, state int, count any) {
	h.t.Helper()
	data := map[string]any{"scene": "lair", "epoch": h.epoch, "name": name, "sequence": seq, "state": state}
	if count != nil {
		data["memberCount"] = count
	}
	h.send("strike.squad.state", data)
}

func TestDevilsLairZGuardPopulationFixture(t *testing.T) {
	var fixture struct {
		Name    string
		Records []struct {
			Frame, Sequence int
			Fields          map[string]int
		}
	}
	if err := json.Unmarshal(devilsZLairPresence, &fixture); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "z.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h := lairGuardCheckpoint(t, store)
	// Other guards are test setup, not claims about their actual Z ordering.
	h.clear(lairGuardNames[0], lairGuardNames[2], lairGuardNames[3])
	for _, r := range fixture.Records {
		data := map[string]any{"scene": "lair", "epoch": 4, "name": fixture.Name, "sequence": r.Sequence, "state": r.Fields["7"]}
		if count, ok := r.Fields["3"]; ok {
			data["memberCount"] = count
		}
		e := game.Event{ID: fmt.Sprintf("Z/%d/%d", r.Frame, r.Sequence), Type: "strike.squad.state", Data: data}
		h.dispatch(e)
		h.dispatch(e)
		squad := h.i.Snapshot().State["squads"].(map[string]any)[fixture.Name].(map[string]any)
		if squad["active"] != (r.Sequence >= 64) {
			t.Fatalf("frame%d squad=%v", r.Frame, squad)
		}
		if r.Sequence == 64 {
			h.i, err = game.OpenDefinition(ctx, "strike-test", "owner", game.DevilsLairDefinition(), store)
			if err != nil {
				t.Fatal(err)
			}
			h.dispatch(e)
		}
		want := "sepiks_guards"
		if r.Sequence == 68 {
			want = "sepiks"
		}
		h.phase(want)
	}
	if countStrike(h.i, "encounter.activate", "devils_lair_sepiks") != 1 {
		t.Fatal("boss not activated exactly once")
	}
	// Guard completion does not supply the boss's own presence witness.
	lairGuardReport(h, "sq_bossbattle_boss01", 100, 2, 0)
	h.phase("sepiks")
}

func TestDevilsLairGuardPopulationScope(t *testing.T) {
	for _, name := range lairGuardNames {
		for _, mode := range []string{"default-clear", "cached-startup", "zero-three", "wrong-epoch", "wrong-scene", "stale", "death", "late-dead", "checkpoint"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				h := lairGuardCheckpoint(t, nil)
				event := map[string]any{"scene": "lair", "epoch": 4, "name": name, "sequence": 10, "state": 3, "memberCount": 1}
				switch mode {
				case "default-clear":
					event["state"] = 2
				case "cached-startup":
					lairGuardReport(h, name, 9, 1, 1)
					delete(event, "memberCount")
				case "zero-three":
					event["memberCount"] = 0
				case "wrong-epoch":
					event["epoch"] = 3
				case "wrong-scene":
					event["scene"] = "blast"
				case "stale":
					lairGuardReport(h, name, 11, 1, nil)
				case "death":
					lairGuardReport(h, name, 9, 3, 1)
					h.send("combat.report", map[string]any{"kind": "death", "solo": true})
				case "late-dead":
					h.send("combat.report", map[string]any{"kind": "death", "solo": true})
				case "checkpoint":
					lairGuardReport(h, name, 9, 3, 1)
					h.send("strike.checkpoint.retry", map[string]any{"scene": "lair", "epoch": 5})
					h.epoch = 5
				}
				h.send("strike.squad.state", event)
				if mode == "death" || mode == "late-dead" {
					h.send("player.respawned", map[string]any{"scene": "lair", "epoch": 4})
				}
				lairGuardReport(h, name, 12, 2, 0)
				for _, other := range lairGuardNames {
					if other != name {
						h.clear(other)
					}
				}
				h.phase("sepiks_guards")
				lairGuardReport(h, name, 13, 3, 1)
				lairGuardReport(h, name, 14, 2, nil)
				h.phase("sepiks_guards")
				lairGuardReport(h, name, 15, 2, 0)
				h.phase("sepiks")
			})
		}
	}
}

func TestDevilsLairGuardPopulationReopensPreservedClear(t *testing.T) {
	for _, death := range []bool{false, true} {
		h := lairGuardCheckpoint(t, nil)
		name := lairGuardNames[0]
		lairGuardReport(h, name, 1, 4, nil)
		lairGuardReport(h, name, 2, 2, nil)
		if death {
			h.send("combat.report", map[string]any{"kind": "death", "solo": true})
			h.send("player.respawned", map[string]any{"scene": "lair", "epoch": 4})
		}
		lairGuardReport(h, name, 3, 3, 1)
		lairGuardReport(h, name, 4, 2, nil)
		h.clear(lairGuardNames[1:]...)
		h.phase("sepiks_guards")
		lairGuardReport(h, name, 5, 3, 0)
		h.phase("sepiks_guards")
		lairGuardReport(h, name, 6, 2, nil)
		h.phase("sepiks")
	}
}

func TestDevilsLairGuardFourWitnessAndBossScope(t *testing.T) {
	h := lairGuardCheckpoint(t, nil)
	// A pre-stage boss report cannot establish a future boss witness.
	lairGuardReport(h, "sq_bossbattle_boss01", 1, 3, 1)
	for _, name := range lairGuardNames {
		lairGuardReport(h, name, 1, 3, 1)
		lairGuardReport(h, name, 2, 4, nil)
		lairGuardReport(h, name, 3, 3, 1)
		lairGuardReport(h, name, 4, 2, nil) // Never downgrade the stronger4 witness.
	}
	h.phase("sepiks")
	lairGuardReport(h, "sq_bossbattle_boss01", 2, 2, 0)
	h.phase("sepiks")
	// This change is scoped to the four guards, not the boss's victory policy.
	lairGuardReport(h, "sq_bossbattle_boss01", 3, 3, 1)
	lairGuardReport(h, "sq_bossbattle_boss01", 4, 2, 0)
	h.phase("sepiks")
	lairGuardReport(h, "sq_bossbattle_boss01", 5, 4, nil)
	lairGuardReport(h, "sq_bossbattle_boss01", 6, 2, nil)
	h.phase("mission_complete")
}
