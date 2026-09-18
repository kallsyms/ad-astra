package bap

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestRestorationScanTimerRejectsRetiredCanceledAndMissingStreams(t *testing.T) {
	for _, mode := range []string{"retired", "canceled", "missing-stream"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			runtime, err := game.OpenDefinition(ctx, mode, "owner", game.RestorationDefinition(), nil)
			if err != nil {
				t.Fatal(err)
			}
			start := time.Now().Add(-28 * time.Second).UnixMilli()
			events := []game.Event{{ID: "ready", Type: "activity.ready"}}
			for n, d := range []map[string]any{{"incident": 2934}, {"incident": 2805}, {"sensor": true}} {
				d["atUnixMilli"] = start
				events = append(events, game.Event{ID: fmt.Sprint(n), Type: "interaction.evidence", Data: d})
			}
			for _, e := range events {
				if err := runtime.Dispatch(ctx, e); err != nil {
					t.Fatal(err)
				}
			}
			a := &activityInstance{kind: "restoration", game: runtime}
			if mode == "retired" {
				a.retired = true
			}
			if mode == "canceled" {
				cancel()
			}
			before := runtime.Snapshot()
			a.mu.Lock()
			a.scheduleRestorationScan(ctx)
			timer := a.restorationScanTimer
			a.mu.Unlock()
			if mode != "missing-stream" && timer != nil {
				t.Fatal("scheduled invalid activity")
			}
			if mode == "missing-stream" {
				if timer == nil {
					t.Fatal("did not schedule due stage")
				}
				defer timer.Stop()
				until := time.Now().Add(time.Second)
				for {
					a.mu.Lock()
					done := a.restorationScanTimer == nil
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
				t.Fatal("invalid timer advanced mission")
			}
		})
	}
}
