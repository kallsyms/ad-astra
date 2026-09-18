package bap

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Caller holds the activity lock. Only an accepted owned ship interaction can
// create these persisted stages. Native scan/return timing is mission policy,
// not a transport replay delay; the subsequent terminal still requires input.
func (a *activityInstance) scheduleRestorationScan(ctx context.Context) {
	if a.kind != "restoration" || a.game == nil {
		return
	}
	state := a.game.Snapshot().State
	stage, _ := state["shipScanStage"].(string)
	deadline, valid := state["shipScanDeadline"].(float64)
	if a.retired || ctx.Err() != nil || !valid || (stage != "return" && stage != "network" && stage != "finish") {
		if a.restorationScanTimer != nil {
			a.restorationScanTimer.Stop()
		}
		a.restorationScanTimer, a.restorationScanTimerStage = nil, ""
		return
	}
	if a.restorationScanTimer != nil && a.restorationScanTimerStage == stage {
		return
	}
	if a.restorationScanTimer != nil {
		a.restorationScanTimer.Stop()
	}
	a.restorationScanTimerStage = stage
	a.restorationScanTimer = time.AfterFunc(max(time.Duration(0), time.Until(time.UnixMilli(int64(deadline)))), func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.restorationScanTimerStage != stage {
			return
		}
		a.restorationScanTimer, a.restorationScanTimerStage = nil, ""
		if a.retired || ctx.Err() != nil {
			return
		}
		for _, s := range a.sockets[:2] {
			if s == nil || s.closed.Load() {
				return
			}
		}
		now := time.Now().UnixMilli()
		if now < int64(deadline) {
			a.scheduleRestorationScan(ctx)
			return
		}
		err := a.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("ship-scan/%s/%d", stage, int64(deadline)), Type: "restoration.scan.elapsed", Data: map[string]any{"stage": stage, "atUnixMilli": now}})
		if err == nil {
			err = a.drain(ctx)
		}
		if err != nil {
			slog.Warn("Restoration scan stage delivery", "instance_id", a.id, "stage", stage, "error", err)
		}
	})
}
