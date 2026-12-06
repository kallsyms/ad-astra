package game_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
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
	i, err := game.OpenDefinition(context.Background(), "strike-test", "owner", game.DevilsLairDefinition(), store)
	if err != nil {
		t.Fatal(err)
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
		h.t.Fatalf("phase=%v want %s", got, want)
	}
}

func (h *strikeHarness) stage(want string) {
	h.t.Helper()
	if got := h.i.Snapshot().State["stage"]; got != want {
		h.t.Fatalf("stage=%v want %s", got, want)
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

var strikeStages = [][]string{
	{"sq_objective_fallen01a", "sq_objective_fallen01b"}, {"sq_objective_fallen01c"}, {"sq_objective_fallen01d", "sq_objective_fallen01e"},
	{"sq_objective_fallen02b", "sq_objective_fallen02c"}, {"sq_objective_fallen02d", "sq_objective_fallen02e"},
	{"sq_objective_hive01", "sq_objective_hive02", "sq_objective_fallen03a", "sq_objective_fallen03b"},
	{"sq_objective_hive03", "sq_objective_hive04"}, {"sq_objective_fallen01d", "sq_objective_fallen01e"}, {"sq_objective_fallen02d", "sq_objective_fallen02e"},
	{"sq_objective_fallen03c"},
}
var strikeStageNames = []string{"1a", "1b", "1c", "2a", "2b", "3a", "3b", "3c", "3d", "3e"}
var lairGuardNames = []string{"sq_bossbattle_fallen01", "sq_bossbattle_fallen02", "sq_bossbattle_fallen03", "sq_bossbattle_fallen04"}
var sepiksAddNames = []string{"sq_bossbattle_reinf01", "sq_bossbattle_reinf02"}

func (h *strikeHarness) refinery() {
	for n, g := range strikeStages {
		h.stage(strikeStageNames[n])
		h.clear(g...)
	}
}

func (h *strikeHarness) sepiksGuards() {
	h.phase("sepiks_guards")
	h.clear(lairGuardNames...)
	h.phase("sepiks")
}

func (h *strikeHarness) startWalker() {
	h.startRefinery()
	h.refinery()
	h.arrival("blast", 2)
	h.phase("walker")
}

func (h *strikeHarness) walkerReport(name string, value, sequence int) game.Event {
	return h.send("strike.walker.report", map[string]any{"scene": "blast", "epoch": h.epoch, "name": name, "value": value, "sequence": sequence})
}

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

func reinforcementBoss(t *testing.T, store game.Store) *strikeHarness {
	h := lairGuardCheckpoint(t, store)
	h.clear(lairGuardNames...)
	h.phase("sepiks")
	return h
}

func vitality(h *strikeHarness, seq, raw int) game.Event {
	return h.send("strike.sepiks.vitality", map[string]any{"scene": "lair", "epoch": h.epoch, "sequence": seq, "raw": raw})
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
	for n, g := range strikeStages {
		h.stage(strikeStageNames[n])
		for _, name := range g {
			h.state(name, 2)
		}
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
	h.phase("reach_blast")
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
	h.send("strike.checkpoint.retry", map[string]any{"scene": "lair", "epoch": 4})
	h.phase("mission_complete")
	h.send("mission.countdown.elapsed", nil)
	h.send("mission.countdown.elapsed", nil)
	h.phase("postgame")
	if countStrike(h.i, "activity.complete", "devils-lair") != 1 || countStrike(h.i, "activity.results", "devils-lair") != 1 {
		t.Fatal("completion/results not once-only")
	}
}

func TestDevilsLairScopeWatermarksAndBlastApproach(t *testing.T) {
	t.Run("nonclear-and-scope-guards", func(t *testing.T) {
		h := newStrike(t, nil)
		h.startRefinery()
		a, b := strikeStages[0][0], strikeStages[0][1]
		h.clear(a)
		h.state(a, 4)
		h.clear(b)
		h.stage("1a")
		for _, data := range []map[string]any{
			{"scene": "refinery", "epoch": 1, "name": a, "state": 2, "sequence": 4294967296},
			{"scene": "refinery", "epoch": 1, "name": a, "state": 2, "sequence": 8, "state_bad": true},
			{"scene": "blast", "epoch": 1, "name": a, "state": 2, "sequence": 99},
			{"scene": "refinery", "epoch": 2, "name": a, "state": 2, "sequence": 99},
			{"scene": "refinery", "epoch": 1, "name": "foreign", "state": 2, "sequence": 99},
			{"scene": "refinery", "epoch": 1, "name": a, "state": 2, "sequence": 2},
		} {
			if data["state_bad"] == true {
				delete(data, "state_bad")
				data["state"] = 8
			}
			h.send("strike.squad.state", data)
			h.stage("1a")
		}
		h.state(a, 2)
		h.stage("1b")
	})

	t.Run("blast-approach-publishes-durably", func(t *testing.T) {
		store := newMissionMemStore()
		h := newStrike(t, store)
		h.startRefinery()
		signal := func(epoch int) game.Event {
			return h.send("strike.sensor.signal", map[string]any{"name": "blast_approach", "epoch": epoch})
		}
		signal(1)
		if countStrike(h.i, "objective.activate", "devils_lair_walker") != 0 {
			t.Fatal("early objective emitted")
		}
		h.refinery()
		h.phase("reach_blast")
		signal(0)
		signal(2)
		if countStrike(h.i, "objective.activate", "devils_lair_walker") != 0 {
			t.Fatal("stale/future epoch emitted objective")
		}
		ev := signal(1)
		if countStrike(h.i, "objective.activate", "devils_lair_walker") != 1 || countStrike(h.i, "encounter.activate", "devils_lair_walker") != 0 {
			t.Fatal("routing and encounter not separated")
		}
		pending := len(h.i.Snapshot().Pending)
		reopened, err := game.OpenDefinition(t.Context(), "strike-test", "owner", game.DevilsLairDefinition(), store)
		if err != nil {
			t.Fatal(err)
		}
		h.i = reopened
		h.dispatch(ev)
		signal(1)
		if len(h.i.Snapshot().Pending) != pending {
			t.Fatal("duplicate after reopen")
		}
		h.arrival("blast", 2)
		h.phase("walker")
		if countStrike(h.i, "objective.activate", "devils_lair_walker") != 1 || countStrike(h.i, "encounter.activate", "devils_lair_walker") != 1 {
			t.Fatal("arrival duplicated objective or missed encounter")
		}
		h.send("combat.report", map[string]any{"kind": "death", "solo": true})
		h.send("strike.checkpoint.retry", map[string]any{"scene": "blast", "epoch": 3})
		if countStrike(h.i, "objective.activate", "devils_lair_walker") != 2 || countStrike(h.i, "encounter.activate", "devils_lair_walker") != 2 {
			t.Fatal("checkpoint retry did not reactivate objective and encounter")
		}
	})
}

func TestDevilsLairCheckpointAndDurableSQLiteOutbox(t *testing.T) {
	t.Run("checkpoint-cleanup-cannot-complete-boss", func(t *testing.T) {
		for _, scene := range []string{"blast", "lair"} {
			t.Run(scene, func(t *testing.T) {
				h := newStrike(t, nil)
				h.startRefinery()
				h.refinery()
				h.arrival("blast", 2)
				name, phase := "sq_tank", "walker"
				if scene == "lair" {
					h.clear(name)
					h.arrival("lair", 3)
					h.sepiksGuards()
					name, phase = "sq_bossbattle_boss01", "sepiks"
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
	})

	t.Run("sqlite-durable-death-witnesses-and-outbox", func(t *testing.T) {
		ctx := context.Background()
		store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "strike.sqlite"), "tower-solo-gold")
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		h := newStrike(t, store)
		reopen := func() {
			t.Helper()
			i, err := game.OpenDefinition(ctx, "strike-test", "owner", game.DevilsLairDefinition(), store)
			if err != nil {
				t.Fatal(err)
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
		reopen()
		h.stage("1a")
		respawn := h.send("player.respawned", map[string]any{"scene": "refinery", "epoch": 1})
		h.state(b, 2)
		h.stage("1a")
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
		h.stage("1a")
		if err := h.i.Drain(ctx, func(game.Command) error { return nil }); err != nil {
			t.Fatal(err)
		}
		h.clear(a)
		h.stage("1b")
		reopen()
		before := h.i.Snapshot()
		if len(before.Pending) != 1 || before.Pending[0].Objective != "devils_lair_refinery_1b" {
			t.Fatalf("outbox=%+v", before.Pending)
		}
		if err := h.i.Drain(ctx, func(game.Command) error { return errors.New("transport down") }); err == nil {
			t.Fatal("missing transport error")
		}
		reopen()
		if got := h.i.Snapshot().Pending; len(got) != 1 || got[0].ID != before.Pending[0].ID {
			t.Fatal("retry changed command")
		}
		n := 0
		if err := h.i.Drain(ctx, func(game.Command) error { n++; return nil }); err != nil {
			t.Fatal(err)
		}
		reopen()
		if n != 1 || len(h.i.Snapshot().Pending) != 0 {
			t.Fatal("command duplicated")
		}
		if _, err := game.OpenDefinition(ctx, "strike-test", "foreign", game.DevilsLairDefinition(), store); err == nil {
			t.Fatal("foreign owner recovered mission")
		}
	})
}

func TestDevilsLairWalkerArrivalReports(t *testing.T) {
	reports := []struct {
		name            string
		value, sequence int
		command         string
	}{
		{"skiff_passenger", 1, 1, "route_0"},
		{"walker_dropship", 2, 41, "route_1"},
		{"walker_dropship", 3, 57, "release"},
		{"skiff_passenger", 2, 2, "depart"},
		{"walker_dropship", 5, 65, "depart_0"},
		{"walker_dropship", 6, 69, "depart_1"},
		{"walker_tank", 9, 71, "support"},
	}

	t.Run("ordered-idempotent", func(t *testing.T) {
		h := newStrike(t, nil)
		h.startWalker()
		for _, r := range reports {
			ev := h.walkerReport(r.name, r.value, r.sequence)
			h.dispatch(ev)
			h.walkerReport(r.name, r.value, r.sequence)
			if got := countStrike(h.i, "encounter.activate", "devils_lair_walker_"+r.command); got != 1 {
				t.Fatalf("%s emitted %d", r.command, got)
			}
		}
		h.phase("walker")
	})

	t.Run("ordering-death-and-outbox-retry", func(t *testing.T) {
		store := newMissionMemStore()
		h := newStrike(t, store)
		h.startWalker()
		h.walkerReport("walker_dropship", 2, 41) // future report ignored
		h.walkerReport("skiff_passenger", 1, 1)
		h.walkerReport("walker_dropship", 2, 40) // stale
		if countStrike(h.i, "encounter.activate", "devils_lair_walker_route_1") != 0 {
			t.Fatal("stale/future report advanced")
		}
		h.walkerReport("walker_dropship", 2, 42)
		h.send("combat.report", map[string]any{"kind": "death", "solo": true})
		h.walkerReport("walker_dropship", 3, 57)
		h.send("player.respawned", map[string]any{"scene": "blast", "epoch": 2})
		h.walkerReport("walker_dropship", 3, 57)
		if countStrike(h.i, "encounter.activate", "devils_lair_walker_release") != 0 {
			t.Fatal("dead report replay advanced")
		}
		h.walkerReport("walker_dropship", 3, 58)
		if countStrike(h.i, "encounter.activate", "devils_lair_walker_release") != 1 {
			t.Fatal("fresh resumed report missing")
		}
		// Checkpoint retry resets Walker arrival.
		h.send("strike.checkpoint.retry", map[string]any{"scene": "blast", "epoch": 3})
		h.epoch = 3
		h.walkerReport("skiff_passenger", 1, 1)
		if countStrike(h.i, "encounter.activate", "devils_lair_walker_route_0") != 2 {
			t.Fatal("new lifetime did not reset arrival")
		}
	})
}

func TestDevilsLairSepiksGuardsAndReinforcements(t *testing.T) {
	vitality := func(h *strikeHarness, seq, raw int) game.Event {
		return h.send("strike.sepiks.vitality", map[string]any{"scene": "lair", "epoch": h.epoch, "sequence": seq, "raw": raw})
	}
	reinfCount := func(h *strikeHarness, round int) int {
		name := "devils_lair_sepiks_reinforcements_1"
		if round == 2 {
			name = "devils_lair_sepiks_reinforcements_2"
		}
		return countStrike(h.i, "encounter.activate", name)
	}

	t.Run("guards-ignore-boss-until-cleared", func(t *testing.T) {
		h := newStrike(t, nil)
		h.startRefinery()
		h.refinery()
		h.arrival("blast", 2)
		h.clear("sq_tank")
		h.arrival("lair", 3)
		for _, name := range lairGuardNames {
			h.state(name, 2)
		}
		h.clear("sq_bossbattle_boss01")
		h.phase("sepiks_guards")
		h.clear(lairGuardNames[:3]...)
		h.send("combat.report", map[string]any{"kind": "death", "solo": true})
		h.clear(lairGuardNames[3])
		h.phase("sepiks_guards")
		h.send("player.respawned", map[string]any{"scene": "lair", "epoch": h.epoch})
		h.clear(lairGuardNames[3])
		h.phase("sepiks")
		if countStrike(h.i, "encounter.activate", "devils_lair_sepiks") != 1 {
			t.Fatal("boss activation missing or duplicate")
		}
		h.state("sq_bossbattle_boss01", 2)
		h.phase("sepiks")
		h.clear("sq_bossbattle_boss01")
		h.phase("mission_complete")
	})

	t.Run("reinforcements-health-thresholds-death-and-retry", func(t *testing.T) {
		store := newMissionMemStore()
		h := lairGuardCheckpoint(t, store)
		vitality(h, 50, 6) // pre-boss guard health ignored
		h.clear(lairGuardNames...)
		h.phase("sepiks")
		vitality(h, 49, 6)
		vitality(h, 51, 11)
		if reinfCount(h, 1) != 0 {
			t.Fatal("early or stale health spawned round 1")
		}
		vitality(h, 52, 10)
		vitality(h, 53, 6)
		if reinfCount(h, 1) != 1 || reinfCount(h, 2) != 0 {
			t.Fatal("round 1 missing or overlapped round 2")
		}
		// Clearing round 1 adds releases round 2.
		for _, n := range sepiksAddNames {
			lairGuardReport(h, n, 14, 3, 1)
			lairGuardReport(h, n, 15, 2, nil)
		}
		if reinfCount(h, 2) != 0 {
			t.Fatal("weak witness without zero released round 2")
		}
		for _, n := range sepiksAddNames {
			lairGuardReport(h, n, 16, 2, 0)
		}
		if reinfCount(h, 2) != 1 {
			t.Fatal("actual clears did not release round 2")
		}
		// Checkpoint retry clears reinforcement state for new lifetime.
		h.send("combat.report", map[string]any{"kind": "death", "solo": true})
		h.send("strike.checkpoint.retry", map[string]any{"scene": "lair", "epoch": h.epoch + 1})
		h.epoch++
		h.seq = map[string]int{}
		h.clear(lairGuardNames...)
		vitality(h, 1, 10)
		if reinfCount(h, 1) != 2 {
			t.Fatal("new lifetime could not start round 1")
		}
		// Boss completion never requires adds to die.
		h.clear("sq_bossbattle_boss01")
		h.phase("mission_complete")
	})
}
