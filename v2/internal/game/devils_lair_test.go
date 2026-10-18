package game_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type strikeHarness struct {
	t      *testing.T
	i      *game.Instance
	serial int
	epoch  int
	scene  string
	seq    map[string]int
}

func newStrike(t *testing.T, store game.Store) *strikeHarness {
	t.Helper()
	i, e := game.OpenDefinition(context.Background(), "strike-test", "owner", game.DevilsLairDefinition(), store)
	if e != nil {
		t.Fatal(e)
	}
	return &strikeHarness{t: t, i: i, seq: map[string]int{}}
}
func (h *strikeHarness) send(kind string, data map[string]any) game.Event {
	h.t.Helper()
	h.serial++
	e := game.Event{ID: fmt.Sprintf("event%d", h.serial), Type: kind, Data: data}
	h.dispatch(e)
	return e
}
func (h *strikeHarness) dispatch(e game.Event) {
	h.t.Helper()
	if err := h.i.Dispatch(context.Background(), e); err != nil {
		h.t.Fatal(err)
	}
}
func (h *strikeHarness) phase(want string) {
	h.t.Helper()
	if got := h.i.Snapshot().State["phase"]; got != want {
		h.t.Fatalf("phase=%v want%s", got, want)
	}
}
func (h *strikeHarness) arrival(scene string, epoch int) {
	h.scene, h.epoch = scene, epoch
	h.seq = map[string]int{}
	h.send("strike.route.arrived", map[string]any{"id": scene, "epoch": epoch})
}
func (h *strikeHarness) state(name string, state int) {
	h.t.Helper()
	h.seq[name]++
	data := map[string]any{"scene": h.scene, "epoch": h.epoch, "name": name, "state": state, "sequence": h.seq[name]}
	if h.scene == "refinery" {
		if state == 3 || state == 4 {
			data["memberCount"] = 1
		}
		if state == 2 {
			data["memberCount"] = 0
		}
	}
	h.send("strike.squad.state", data)
}
func (h *strikeHarness) clear(names ...string) {
	for _, n := range names {
		h.state(n, 4)
		h.state(n, 2)
	}
}
func (h *strikeHarness) startRefinery() {
	h.send("activity.ready", nil)
	h.arrival("refinery", 1)
	h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 1})
}
func (h *strikeHarness) stage(want string) {
	h.t.Helper()
	if got := h.i.Snapshot().State["stage"]; got != want {
		h.t.Fatalf("stage=%v want%s", got, want)
	}
}

var strikeStages = [][]string{
	{"sq_objective_fallen01a", "sq_objective_fallen01b"}, {"sq_objective_fallen01c"}, {"sq_objective_fallen01d", "sq_objective_fallen01e"},
	{"sq_objective_fallen02b", "sq_objective_fallen02c"}, {"sq_objective_fallen02d", "sq_objective_fallen02e"},
	{"sq_objective_hive01", "sq_objective_hive02", "sq_objective_fallen03a", "sq_objective_fallen03b"},
	{"sq_objective_hive03", "sq_objective_hive04"}, {"sq_objective_fallen01d", "sq_objective_fallen01e"}, {"sq_objective_fallen02d", "sq_objective_fallen02e"},
	{"sq_objective_fallen03c"},
}
var strikeStageNames = []string{"1a", "1b", "1c", "2a", "2b", "3a", "3b", "3c", "3d", "3e"}

func (h *strikeHarness) refinery() {
	for n, g := range strikeStages {
		h.stage(strikeStageNames[n])
		h.clear(g...)
	}
}
func countStrike(i *game.Instance, kind, name string) int {
	n := 0
	for _, c := range i.Snapshot().Pending {
		if c.Type == kind && c.Objective == name {
			n++
		}
	}
	return n
}

func TestDevilsLairNamedFlowAndFreshGroupReuse(t *testing.T) {
	h := newStrike(t, nil)
	h.send("strike.route.arrived", map[string]any{"id": "refinery", "epoch": 1})
	h.phase("loading")
	h.send("activity.ready", nil)
	h.phase("reach_refinery")
	h.send("strike.route.arrived", map[string]any{"id": "lair", "epoch": 1})
	h.phase("reach_refinery")
	h.arrival("refinery", 1)
	h.phase("barrier")
	h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 2})
	h.phase("barrier")
	h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 1})
	h.stage("1a")
	for n, g := range strikeStages {
		h.stage(strikeStageNames[n])
		for _, name := range g {
			h.state(name, 2)
		} // Initial or reused clear cannot win.
		h.stage(strikeStageNames[n])
		h.clear(g...)
	}
	h.phase("reach_blast")
	for w := 1; w <= 3; w++ {
		if countStrike(h.i, "objective.complete", fmt.Sprintf("devils_lair_refinery_wave_%d", w)) != 1 {
			t.Fatal("wave completion missing/duplicated")
		}
	}
	h.arrival("blast", 1)
	h.phase("reach_blast") // New scenes need a new server lifetime.
	h.arrival("blast", 2)
	h.phase("walker")
	h.state("sq_tank", 2)
	h.phase("walker")
	h.clear("sq_tank")
	h.phase("reach_lair")
	h.arrival("lair", 3)
	h.sepiksGuards()
	h.state("sq_bossbattle_boss01", 2)
	h.phase("sepiks")
	h.clear("sq_bossbattle_boss01")
	h.phase("mission_complete")
	if h.i.Snapshot().State["postgameControllerPhase"] != "complete" {
		t.Fatal("missing persisted postgame phase marker")
	}
	h.send("strike.checkpoint.retry", map[string]any{"scene": "lair", "epoch": 4})
	h.phase("mission_complete")
	h.send("mission.countdown.elapsed", nil)
	h.send("mission.countdown.elapsed", nil)
	h.phase("postgame")
	h.clear("sq_bossbattle_boss01")
	if countStrike(h.i, "activity.complete", "devils-lair") != 1 || countStrike(h.i, "activity.results", "devils-lair") != 1 {
		t.Fatal("completion/results not once-only")
	}
}

func TestDevilsLairScopeAndSequenceWatermarks(t *testing.T) {
	for _, nonclear := range []int{0, 1, 3, 4, 5, 6, 7} {
		t.Run(fmt.Sprint(nonclear), func(t *testing.T) {
			h := newStrike(t, nil)
			h.startRefinery()
			a, b := strikeStages[0][0], strikeStages[0][1]
			h.clear(a)
			h.state(a, nonclear)
			h.clear(b)
			h.stage("1a")
			for _, data := range []map[string]any{
				{"scene": "refinery", "epoch": 1, "name": a, "state": 2, "sequence": 4294967296},
				{"scene": "refinery", "epoch": 1, "name": a, "state": 2, "sequence": 3.5},
				{"scene": "refinery", "epoch": 1, "name": a, "state": 8, "sequence": 99},

				{"scene": "blast", "epoch": 1, "name": a, "state": 2, "sequence": 99},
				{"scene": "refinery", "epoch": 2, "name": a, "state": 2, "sequence": 99},
				{"scene": "refinery", "epoch": 1, "name": "foreign", "state": 2, "sequence": 99},
				{"scene": "refinery", "epoch": 1, "name": a, "state": 2, "sequence": 2},
				{"scene": "refinery", "epoch": 1, "name": a, "state": 2, "sequence": 3},
			} {
				h.send("strike.squad.state", data)
				h.stage("1a")
			}
			h.state(a, 2)
			h.stage("1b")
		})
	}
	h := newStrike(t, nil)
	h.startRefinery()
	future := "sq_objective_fallen01c"
	h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": future, "state": 4, "sequence": 99})
	h.clear(strikeStages[0]...)
	h.stage("1b")
	for _, state := range []int{4, 2} {
		h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": future, "state": state, "sequence": 98})
	}
	h.stage("1b")
	h.send("strike.squad.state", map[string]any{"scene": "refinery", "epoch": 1, "name": future, "state": 2, "sequence": 100})
	h.stage("1b")
	h.seq[future] = 100
	h.clear(future)
	h.stage("1c")
}

func TestDevilsLairCheckpointCleanupCannotCompleteBoss(t *testing.T) {
	for _, scene := range []string{"blast", "lair"} {
		t.Run(scene, func(t *testing.T) {
			h := newStrike(t, nil)
			h.startRefinery()
			h.refinery()
			h.arrival("blast", 2)
			name := "sq_tank"
			phase := "walker"
			if scene == "lair" {
				h.clear(name)
				h.arrival("lair", 3)
				h.sepiksGuards()
				name = "sq_bossbattle_boss01"
				phase = "sepiks"
			}
			h.state(name, 4)
			h.send("combat.report", map[string]any{"kind": "death", "solo": true})
			h.state(name, 4)
			h.state(name, 2)
			h.phase(phase)
			oldEpoch := h.epoch
			h.epoch++
			h.send("strike.checkpoint.retry", map[string]any{"scene": scene, "epoch": h.epoch})
			h.seq = map[string]int{}
			if scene == "lair" {
				h.sepiksGuards()
			}
			h.send("strike.squad.state", map[string]any{"scene": scene, "epoch": oldEpoch, "name": name, "state": 2, "sequence": 999})
			h.phase(phase)
			h.state(name, 2)
			h.phase(phase)
			h.clear(name)
			if scene == "blast" {
				h.phase("reach_lair")
			} else {
				h.phase("mission_complete")
			}
		})
	}
	h := newStrike(t, nil)
	h.startRefinery()
	h.clear(strikeStages[0]...)
	h.stage("1b")
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	h.send("strike.checkpoint.retry", map[string]any{"scene": "refinery", "epoch": 2})
	h.phase("barrier")
	h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 1})
	h.phase("barrier")
	h.send("strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 2})
	h.stage("1a")
}

func TestDevilsLairDurableDeathWitnessesAndOutbox(t *testing.T) {
	ctx := context.Background()
	store, e := db.Open(ctx, filepath.Join(t.TempDir(), "strike.sqlite"), "tower-solo-gold")
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	h := newStrike(t, store)
	reopen := func() {
		t.Helper()
		i, e := game.OpenDefinition(ctx, "strike-test", "owner", game.DevilsLairDefinition(), store)
		if e != nil {
			t.Fatal(e)
		}
		h.i = i
	}
	h.startRefinery()
	a, b := strikeStages[0][0], strikeStages[0][1]
	h.clear(a)
	h.state(b, 4)
	death := h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	reopen()
	rev := h.i.Snapshot().Revision
	h.dispatch(death)
	if h.i.Snapshot().Revision != rev {
		t.Fatal("duplicate death")
	}
	h.state(b, 4)
	h.state(b, 2)
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	reopen()
	h.stage("1a")
	respawn := h.send("player.respawned", map[string]any{"scene": "refinery", "epoch": 1})
	h.state(b, 2)
	h.stage("1a") // Dead active report did not make a witness.
	h.state(a, 4)
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	h.state(a, 2)
	reopen()
	h.dispatch(respawn)
	if h.i.Snapshot().State["interrupted"] != true {
		t.Fatal("old respawn released new death")
	}
	h.send("player.respawned", map[string]any{"scene": "refinery", "epoch": 1})
	h.clear(b)
	h.stage("1a") // Reopened saved clear was revoked.
	if e := h.i.Drain(ctx, func(game.Command) error { return nil }); e != nil {
		t.Fatal(e)
	}
	h.clear(a)
	h.stage("1b")
	reopen()
	before := h.i.Snapshot()
	if len(before.Pending) != 1 || before.Pending[0].Objective != "devils_lair_refinery_1b" {
		t.Fatalf("outbox=%+v", before.Pending)
	}
	if e := h.i.Drain(ctx, func(game.Command) error { return errors.New("transport down") }); e == nil {
		t.Fatal("missing transport error")
	}
	reopen()
	if got := h.i.Snapshot().Pending; len(got) != 1 || got[0].ID != before.Pending[0].ID {
		t.Fatal("retry changed command")
	}
	n := 0
	if e := h.i.Drain(ctx, func(game.Command) error { n++; return nil }); e != nil {
		t.Fatal(e)
	}
	reopen()
	if n != 1 || len(h.i.Snapshot().Pending) != 0 {
		t.Fatal("command duplicated")
	}
	if _, e := game.OpenDefinition(ctx, "strike-test", "foreign", game.DevilsLairDefinition(), store); e == nil {
		t.Fatal("foreign owner recovered mission")
	}
}

func (h *strikeHarness) sepiksGuards() {
	h.phase("sepiks_guards")
	h.clear("sq_bossbattle_fallen01", "sq_bossbattle_fallen02", "sq_bossbattle_fallen03", "sq_bossbattle_fallen04")
	h.phase("sepiks")
}

func TestDevilsLairSepiksGuardsRequireFreshClearAndIgnoreBoss(t *testing.T) {
	h := newStrike(t, nil)
	h.startRefinery()
	h.refinery()
	h.arrival("blast", 2)
	h.clear("sq_tank")
	h.arrival("lair", 3)
	guards := []string{"sq_bossbattle_fallen01", "sq_bossbattle_fallen02", "sq_bossbattle_fallen03", "sq_bossbattle_fallen04"}
	for _, name := range guards {
		h.state(name, 2)
	}
	h.clear("sq_bossbattle_boss01")
	h.phase("sepiks_guards")
	h.clear(guards[:3]...)
	h.phase("sepiks_guards")
	h.send("combat.report", map[string]any{"kind": "death", "solo": true})
	h.clear(guards[3])
	h.phase("sepiks_guards")
	h.send("player.respawned", map[string]any{"scene": "lair", "epoch": h.epoch})
	h.clear(guards[3])
	h.phase("sepiks")
	if countStrike(h.i, "objective.activate", "devils_lair_sepiks_guards") != 1 || countStrike(h.i, "objective.activate", "devils_lair_sepiks") != 1 {
		h.t.Fatal("guard and boss objectives must activate once each")
	}
	if countStrike(h.i, "encounter.activate", "devils_lair_sepiks") != 1 {
		h.t.Fatal("boss activation missing or duplicate")
	}
	// A boss witness from before shield removal cannot complete the strike.
	h.state("sq_bossbattle_boss01", 2)
	h.phase("sepiks")
	h.clear("sq_bossbattle_boss01")
	h.phase("mission_complete")
}
