package bap

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Native world role 4 releases each scanned object/cage about 9, 10 and 11
// seconds after activation. These are owned interaction deadlines, not a mission
// replay clock. A later objective still requires its own native player input.
func warmindScanProjectionRows() map[string][]storyProjectionRow {
	return map[string][]storyProjectionRow{
		"objective.activate/warmind_amplifier_ship_release_9":   {{4, 57344, 147}},
		"objective.activate/warmind_amplifier_ship_release_10":  {{4, 57349, 69}},
		"objective.activate/warmind_amplifier_ship_release_11":  {{4, 57357, 147}},
		"objective.activate/warmind_amplifier_coast_release_9":  {{4, 57973, 147}},
		"objective.activate/warmind_amplifier_coast_release_10": {{4, 57981, 69}},
		"objective.activate/warmind_amplifier_coast_release_11": {{4, 57991, 147}},
	}
}

// Caller holds the activity lock. The earliest pending endpoint is scheduled;
// draining its durable outbox re-arms the next deadline, including after reopen.
func (a *activityInstance) scheduleWarmindScan(ctx context.Context) {
	if a.kind != "warmind" || a.game == nil {
		return
	}
	scans, _ := a.game.Snapshot().State["amplifierScans"].(map[string]any)
	endpoint, stage, deadline := "", 0, int64(0)
	for _, name := range []string{"amplifier_ship", "amplifier_coast"} {
		scan, _ := scans[name].(map[string]any)
		n, _ := scan["stage"].(float64)
		at, valid := scan["deadline"].(float64)
		if valid && (n == 9 || n == 10 || n == 11) && (endpoint == "" || int64(at) < deadline) {
			endpoint, stage, deadline = name, int(n), int64(at)
		}
	}
	if a.retired || ctx.Err() != nil || endpoint == "" {
		if a.warmindScanTimer != nil {
			a.warmindScanTimer.Stop()
		}
		a.warmindScanTimer, a.warmindScanTimerID = nil, ""
		return
	}
	id := fmt.Sprintf("warmind-scan/%s/%d/%d", endpoint, stage, deadline)
	if a.warmindScanTimer != nil && a.warmindScanTimerID == id {
		return
	}
	if a.warmindScanTimer != nil {
		a.warmindScanTimer.Stop()
	}
	a.warmindScanTimerID = id
	a.warmindScanTimer = time.AfterFunc(max(time.Duration(0), time.Until(time.UnixMilli(deadline))), func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.warmindScanTimerID != id {
			return
		}
		a.warmindScanTimer, a.warmindScanTimerID = nil, ""
		if a.retired || ctx.Err() != nil {
			return
		}
		for _, role := range []int{0, 3} {
			if a.sockets[role] == nil || a.sockets[role].closed.Load() {
				return
			}
		}
		now := time.Now().UnixMilli()
		if now < deadline {
			a.scheduleWarmindScan(ctx)
			return
		}
		err := a.game.Dispatch(ctx, game.Event{ID: id, Type: "warmind.scan.elapsed", Data: map[string]any{"endpoint": endpoint, "stage": stage, "atUnixMilli": now}})
		if err == nil {
			err = a.drain(ctx)
		}
		if err != nil {
			slog.Warn("Warmind scan release delivery", "instance_id", a.id, "endpoint", endpoint, "stage", stage, "error", err)
		}
	})
}
