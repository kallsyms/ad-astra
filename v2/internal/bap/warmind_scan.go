package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Native world role 4 releases each scanned object/cage about 9, 10 and 11
// seconds after activation. These are owned interaction deadlines, not a mission
// replay clock. A later objective still requires its own native player input.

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
	if endpoint == "" {
		a.scheduleMissionDeadline(ctx, nil, a.scheduleWarmindScan)
		return
	}
	a.scheduleMissionDeadline(ctx, &missionDeadline{
		At: deadline, RequiredStreams: []int{0, 3},
		Event: game.Event{ID: fmt.Sprintf("warmind-scan/%s/%d/%d", endpoint, stage, deadline),
			Type: "warmind.scan.elapsed", Data: map[string]any{"endpoint": endpoint, "stage": stage}},
	}, a.scheduleWarmindScan)
}
