package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestMissionStatsOutboxDoesNotReenterRuntimeLock(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	g, err := game.Open(ctx, "stats-outbox", "titan", "dark-within", game.DarkWithinScript, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.Dispatch(ctx, game.Event{ID: "death", Type: "combat.report", Data: map[string]any{"kind": "death"}}); err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{game: g}
	result := make(chan error, 1)
	go func() { result <- a.drain(ctx) }()
	select {
	case err = <-result:
		if err == nil {
			t.Fatal("missing primary should retain outbox")
		}
	case <-ctx.Done():
		t.Fatal("stats projection deadlocked while draining runtime outbox")
	}
	if len(g.Snapshot().Pending) != 1 {
		t.Fatal("lost pending stats after delivery error")
	}
	primary := &Session{outbound: make(chan outboundBatch, 1)}
	a.sockets[0] = primary
	go func() {
		select {
		case batch := <-primary.outbound:
			if batch.done != nil {
				batch.done <- nil
			}
		case <-ctx.Done():
		}
	}()
	if err = a.drain(ctx); err != nil {
		t.Fatal(err)
	}
	if len(g.Snapshot().Pending) != 0 {
		t.Fatal("stats delivery was not acknowledged")
	}
}

func TestMissionCombatHardwareCounts(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]missionStats{"dark-within": {Kills: 39, Precision: 11, Primary: 28}, "warmind": {Kills: 63, Precision: 6, Deaths: 2, Primary: 27}} {
		raw, err := os.ReadFile("../../../captures/ps3/analysis/20260912-mission-reconciliation/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var input struct {
			Incidents []struct {
				Events    []uint16 `json:"events"`
				Payload   string   `json:"payload_hex"`
				Duplicate bool     `json:"duplicate"`
			} `json:"incidents"`
		}
		if err = json.Unmarshal(raw, &input); err != nil {
			t.Fatal(err)
		}
		var got missionStats
		wizardReports := 0
		for _, row := range input.Incidents {
			payload, e := hex.DecodeString(row.Payload)
			if e != nil {
				t.Fatal(e)
			}
			incident := StoryIncident{Events: row.Events, Payload: payload}
			if darkWithinWizardKill(incident) {
				wizardReports++
			}
			kind, serial, precision := classifyMissionCombat(incident)
			if kind == "" || len(serial) != 8 {
				t.Fatal("missed native combat report")
			}
			if row.Duplicate {
				continue
			}
			if kind == "kill" {
				got.Kills++
				if missionPrimaryWeaponKill(incident) {
					got.Primary++
				}
				if precision {
					got.Precision++
				}
			} else {
				got.Deaths++
			}
		}
		if name == "dark-within" && wizardReports != 1 {
			t.Fatalf("expected one final Wizard report, got %d", wizardReports)
		}
		if got != want {
			t.Fatalf("%s: got %+v want %+v", name, got, want)
		}
	}
}

func TestMissionStatsWireCounters(t *testing.T) {
	t.Parallel()
	raw, err := buildMissionStatsSensorState(activityScoreboardKey, missionStats{Kills: 63, Precision: 6, Deaths: 2, Primary: 27}, false)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(raw)
	r.u(8)
	r.absent()
	r.u(32)
	r.absent()
	if !r.bit() || r.u(32) != 0x4786c0e0 || r.u(7) != 16 || r.u(16) != 32768 {
		t.Fatal("wrong stats sensor")
	}
	n := r.u(32)
	start := r.BitOffset()
	r.absent()
	listPresent, countPresent := r.bit(), r.bit()
	if !listPresent || !countPresent || r.u(5) != 1 {
		t.Fatal("missing player list")
	}
	r.absent()
	r.absent()
	if !r.bit() || r.u(7) != 23 {
		t.Fatal("wrong stat capacity")
	}
	got := map[int]float32{}
	for i := 0; i < 23; i++ {
		if r.bit() {
			got[i] = math.Float32frombits(uint32(r.u(32)))
		}
	}
	if len(got) != 7 || got[10] != 27 || math.Abs(float64(got[11])-27.0/63) > 1e-7 || got[0] != 63 || got[18] != 6 || got[20] != 2 || got[22] != 2 || math.Abs(float64(got[4])-6.0/63) > 1e-7 {
		t.Fatalf("decoded counters %+v", got)
	}
	for i := 0; i < 6; i++ {
		r.absent()
	}
	if uint64(r.BitOffset()-start) != n {
		t.Fatal("wrong record bit length")
	}
	r.absent()
	if !r.padding() {
		t.Fatal("invalid record tail")
	}
	if _, e := buildMissionStatsSensorState(activityScoreboardKey, missionStats{Kills: 1, Precision: 2}, false); e == nil {
		t.Fatal("accepted impossible precision total")
	}
}

func TestDarkWithinXPMatchesEveryNativeSnapshot(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../../captures/ps3/analysis/20260912-mission-reconciliation/dark-within.json")
	if err != nil {
		t.Fatal(err)
	}
	var input struct {
		Incidents []struct {
			Events    []uint16 `json:"events"`
			Payload   string   `json:"payload_hex"`
			Duplicate bool     `json:"duplicate"`
			Time      float64  `json:"time"`
		} `json:"incidents"`
		Updates []struct {
			Frame  int     `json:"frame_order"`
			Time   float64 `json:"time"`
			Values []int32 `json:"values"`
		} `json:"xp_updates"`
	}
	if err = json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	if len(input.Updates) != 5 {
		t.Fatal("missing reference XP checkpoints")
	}
	for _, u := range input.Updates {
		var total int32
		for _, x := range input.Incidents {
			if x.Duplicate || x.Time > u.Time {
				continue
			}
			p, e := hex.DecodeString(x.Payload)
			if e != nil {
				t.Fatal(e)
			}
			total += darkWithinCombatXP(StoryIncident{Events: x.Events, Payload: p})
		}
		if u.Frame == 51408 {
			if total != 935 {
				t.Fatal("combat total", total)
			}
			total += 3500
		}
		if total != u.Values[0] {
			t.Fatalf("frame%d: XP%d want%d", u.Frame, total, u.Values[0])
		}
	}
}

func TestMissionInitializationClearsAllInheritedPlayerCounters(t *testing.T) {
	t.Parallel()
	body, err := buildMissionStatsSensorState(activityScoreboardKey, missionStats{}, true)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(body)
	r.u(42)
	r.bit()
	r.u(32)
	r.u(7)
	r.u(16)
	r.u(32)
	r.absent()
	r.bit()
	r.bit()
	r.u(5)
	r.absent()
	r.absent()
	r.bit()
	if r.u(7) != 23 {
		t.Fatal("wrong counter count")
	}
	for i := 0; i < 23; i++ {
		if !r.bit() || r.u(32) != 0 {
			t.Fatalf("startup counter%d was inherited", i)
		}
	}
}

func TestMissionStatsReassertsOwnedCountersAfterSceneReset(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	primary := &Session{outbound: make(chan outboundBatch, 1)}
	a := &activityInstance{}
	a.sockets[0] = primary
	// The native Dock entry reset this sensor after the first public-area
	// projection. Both the first and every subsequent projection must replace
	// all captured counters, not merely the known nonzero ones.
	for _, kills := range []int{3, 13} {
		result := make(chan error, 1)
		go func() { result <- a.projectMissionStatsState(ctx, missionStats{Kills: kills, Primary: kills}) }()
		var batch outboundBatch
		select {
		case batch = <-primary.outbound:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		batch.done <- nil
		if err := <-result; err != nil {
			t.Fatal(err)
		}
		if len(batch.messages) != 1 {
			t.Fatalf("messages=%d", len(batch.messages))
		}
		response, err := ParseSelectedAccountResponse(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		want, err := buildMissionStatsSensorState(activityScoreboardKey, missionStats{Kills: kills, Primary: kills}, true)
		if err != nil {
			t.Fatal(err)
		}
		// Only the live transport epoch and sequence may differ.
		got := append([]byte(nil), response.Body...)
		got[0] = 0
		writeMSBUintBits(got, 9, 32, 0)
		if hex.EncodeToString(got) != hex.EncodeToString(want) {
			t.Fatal("projection retained inherited scene statistics")
		}
	}
}
