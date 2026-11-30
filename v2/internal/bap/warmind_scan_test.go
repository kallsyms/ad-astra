package bap

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWarmindScanTimerRejectsUnavailableLaunch(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"retired", "canceled", "missing-stream", "closed-stream"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			runtime, err := game.OpenDefinition(ctx, mode, "owner", game.WarmindDefinition(), nil)
			if err != nil {
				t.Fatal(err)
			}
			serial := 0
			send := func(kind string, data map[string]any) {
				serial++
				if e := runtime.Dispatch(ctx, game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); e != nil {
					t.Fatal(e)
				}
			}
			interact := func(name string) {
				for _, d := range []map[string]any{{"sensor": name}, {"incident": 2934}, {"incident": 2805}} {
					d["atUnixMilli"] = time.Now().Add(-10 * time.Second).UnixMilli()
					send("interaction.evidence", d)
				}
			}
			send("activity.ready", nil)
			interact("sparrow_link")
			send("sensor.signal", map[string]any{"sensor": "shore_arrival"})
			interact("amplifier_ship")
			a := &activityInstance{kind: "warmind", game: runtime}
			if mode == "retired" {
				a.retired = true
			}
			if mode == "canceled" {
				cancel()
			}
			if mode == "closed-stream" {
				a.sockets[0] = &Session{}
				a.sockets[3] = &Session{}
				a.sockets[3].closed.Store(true)
			}
			before := runtime.Snapshot()
			a.mu.Lock()
			a.scheduleWarmindScan(ctx)
			timer := a.missionTimer
			a.mu.Unlock()
			if mode == "retired" || mode == "canceled" {
				if timer != nil {
					t.Fatal("invalid launch scheduled")
				}
			} else {
				if timer == nil {
					t.Fatal("due stage not scheduled")
				}
				defer timer.Stop()
				until := time.Now().Add(time.Second)
				for {
					a.mu.Lock()
					done := a.missionTimer == nil
					a.mu.Unlock()
					if done {
						break
					}
					if time.Now().After(until) {
						t.Fatal("timer did not settle")
					}
					time.Sleep(time.Millisecond)
				}
			}
			after := runtime.Snapshot()
			if after.Revision != before.Revision || len(after.Pending) != len(before.Pending) {
				t.Fatal("invalid timer advanced launch")
			}
		})
	}
}
