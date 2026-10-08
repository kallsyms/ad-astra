package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type crotaOversoulTrial struct {
	t      *testing.T
	g      *game.Instance
	store  *definitionStore
	now    int64
	serial int
	hard   bool
}

func newCrotaOversoulTrial(t *testing.T) *crotaOversoulTrial {
	return newCrotaFinaleTrial(t, false)
}

func newCrotaFinaleTrial(t *testing.T, hard bool) *crotaOversoulTrial {
	t.Helper()
	trial := newCrotaFinaleSummoningTrial(t, hard)
	trial.now += 8000
	trial.elapsed()
	return trial
}

func newCrotaFinaleSummoningTrial(t *testing.T, hard bool) *crotaOversoulTrial {
	t.Helper()
	trial := &crotaOversoulTrial{t: t, store: &definitionStore{}, now: 1700000200000, hard: hard}
	trial.reopen()
	advanceCrotasTestToFinale(t, trial.g, trial.now)
	trial.now += 201000
	trial.send("raid.finale.gather", map[string]any{"sequence": 1, "count": 1, "all": true})
	return trial
}

func (r *crotaOversoulTrial) reopen() {
	r.t.Helper()
	var err error
	r.g, err = game.OpenDefinition(r.t.Context(), "oversoul", "owner", game.CrotasEndDefinition(r.hard), r.store)
	if err != nil {
		r.t.Fatal(err)
	}
}

func (r *crotaOversoulTrial) send(kind string, data map[string]any) {
	r.t.Helper()
	r.serial++
	data["epoch"], data["atUnixMilli"] = r.g.Snapshot().State["sceneEpoch"], r.now
	if err := r.g.Dispatch(r.t.Context(), game.Event{ID: fmt.Sprintf("oversoul/%d", r.serial), Type: kind, Data: data}); err != nil {
		r.t.Fatal(err)
	}
}

func (r *crotaOversoulTrial) finale() map[string]any {
	return r.g.Snapshot().State["crota"].(map[string]any)
}
func (r *crotaOversoulTrial) elapsed() {
	r.send("raid.finale.elapsed", map[string]any{"revision": r.finale()["revision"]})
}
func (r *crotaOversoulTrial) count(name string) int {
	count := 0
	for _, command := range r.g.Snapshot().Pending {
		if command.Objective == name {
			count++
		}
	}
	return count
}
func (r *crotaOversoulTrial) sense(sequence, generation, authority int, live bool) {
	r.send("raid.finale.oversoul", map[string]any{"sequence": sequence, "generation": generation, "authorityGeneration": authority, "hasLiveEntity": live})
}

func TestCrotasOversoulCancellationRequiresCurrentLiveWitness(t *testing.T) {
	r := newCrotaOversoulTrial(t)
	r.send("combat.report", map[string]any{"kind": "death", "personal": false})
	if r.count("finale-oversoul-start") != 0 {
		t.Fatal("public duplicate started attack")
	}
	r.send("combat.report", map[string]any{"kind": "death", "personal": true})
	r.send("combat.report", map[string]any{"kind": "death", "personal": true})
	if r.count("finale-oversoul-start") != 1 {
		t.Fatal("concurrent deaths overlapped attacks")
	}
	r.sense(1, 3, 4, true)
	r.sense(2, 4, 4, false)
	if r.count("finale-oversoul-clear") != 0 {
		t.Fatal("old generation or initial absence cancelled attack")
	}
	r.sense(3, 4, 4, true)
	r.sense(2, 4, 4, false)
	if r.count("finale-oversoul-clear") != 0 {
		t.Fatal("out-of-order report cancelled attack")
	}
	r.send("raid.observation.restarted", map[string]any{})
	r.reopen()
	r.sense(1, 4, 4, false)
	if r.count("finale-oversoul-clear") != 0 {
		t.Fatal("reconnect borrowed old manager witness")
	}
	r.sense(2, 4, 4, true)
	r.now += 9999
	r.sense(3, 4, 4, false)
	if r.count("finale-oversoul-clear") != 1 {
		t.Fatal("current witnessed destruction did not cancel attack")
	}
	r.now++
	r.elapsed()
	if r.count("finale-oversoul-impact") != 0 {
		t.Fatal("cancelled timer dispatched impact")
	}
	stats := r.g.Snapshot().State["stats"].(map[string]any)
	if stats["kills"] != float64(0) || r.g.Snapshot().State["phase"] != "finale" {
		t.Fatal("object disappearance granted a kill or completion")
	}
}

func TestCrotasOversoulDeadlineSurvivesReconnectAndDoesNotExtend(t *testing.T) {
	r := newCrotaOversoulTrial(t)
	r.send("combat.report", map[string]any{"kind": "death", "personal": true})
	r.sense(1, 1, 1, true)
	r.now += 9000
	r.send("combat.report", map[string]any{"kind": "death", "personal": true})
	r.send("raid.observation.restarted", map[string]any{})
	r.reopen()
	r.now += 999
	r.elapsed()
	if r.count("finale-oversoul-impact") != 0 {
		t.Fatal("early expiry")
	}
	r.now++
	r.sense(2, 1, 1, false)
	r.elapsed()
	r.elapsed()
	if r.count("finale-oversoul-impact") != 1 {
		t.Fatal("deadline was extended or impact repeated")
	}
	if r.g.Snapshot().State["phase"] != "finale" || r.g.Snapshot().State["interrupted"] == true {
		t.Fatal("timer fabricated native death or wipe")
	}
}

func TestCrotasOversoulSoloWipeRetiresAttack(t *testing.T) {
	r := newCrotaOversoulTrial(t)
	r.send("combat.report", map[string]any{"kind": "death", "personal": true})
	r.send("combat.report", map[string]any{"kind": "death", "personal": true, "solo": true})
	r.now += 11000
	r.elapsed()
	if r.count("finale-oversoul-clear") != 1 || r.count("finale-oversoul-impact") != 0 {
		t.Fatal("solo checkpoint fought Oversoul timer")
	}
	if err := r.g.Dispatch(t.Context(), game.Event{ID: "retry", Type: "raid.checkpoint.retry", Data: map[string]any{"epoch": 7, "scene": "finale"}}); err != nil {
		t.Fatal(err)
	}
	if r.finale()["oversoul"] != nil || r.finale()["stage"] != "waiting" {
		t.Fatal("checkpoint retained failed attack")
	}
}

func TestCrotasEnrageReplacesOnlyDestroyedOversoul(t *testing.T) {
	r := newCrotaOversoulTrial(t)
	r.now += 720000
	r.elapsed()
	if r.count("finale-oversoul-start") != 1 {
		t.Fatal("enrage did not summon attack")
	}
	r.sense(1, 1, 1, true)
	r.sense(2, 1, 1, false)
	if r.count("finale-oversoul-start") != 2 || r.count("finale-oversoul-clear") != 1 {
		t.Fatal("enrage did not replace destroyed attack")
	}
	r.sense(3, 1, 2, false)
	r.sense(4, 2, 2, false)
	if r.count("finale-oversoul-clear") != 1 {
		t.Fatal("old attack destruction cleared its fresh replacement")
	}
	r.send("raid.finale.boss", map[string]any{"killed": true})
	r.sense(5, 2, 2, true)
	r.sense(6, 2, 2, false)
	r.now += 10000
	r.elapsed()
	if r.g.Snapshot().State["phase"] != "mission_complete" || r.count("finale-oversoul-start") != 2 || r.count("finale-oversoul-impact") != 0 {
		t.Fatal("completed raid continued Oversoul attacks")
	}
}
