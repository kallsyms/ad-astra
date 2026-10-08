package bap

import (
	"context"
	"fmt"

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
	if !valid || (stage != "return" && stage != "network" && stage != "finish") {
		a.scheduleMissionDeadline(ctx, nil, a.scheduleRestorationScan)
		return
	}
	a.scheduleMissionDeadline(ctx, &missionDeadline{
		At: int64(deadline), RequiredStreams: []int{0, 1},
		Event: game.Event{ID: fmt.Sprintf("ship-scan/%s/%d", stage, int64(deadline)),
			Type: "restoration.scan.elapsed", Data: map[string]any{"stage": stage}},
	}, a.scheduleRestorationScan)
}
