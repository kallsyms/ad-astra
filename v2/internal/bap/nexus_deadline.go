package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (a *activityInstance) scheduleNexusDeadline(ctx context.Context) {
	if a.game == nil {
		return
	}
	state := a.game.Snapshot().State
	at, pending := state["enforcerDeadline"].(float64)
	if !pending || state["phase"] != "boss" || state["interrupted"] == true || state["completed"] == true {
		a.scheduleMissionDeadline(ctx, nil, a.scheduleNexusDeadline)
		return
	}
	deadline := int64(at)
	a.scheduleMissionDeadline(ctx, &missionDeadline{At: deadline, RequiredStreams: []int{0},
		Event: game.Event{ID: fmt.Sprintf("nexus/enforcer/%v/%v/%d", state["sceneEpoch"], state["enforcerRevision"], deadline),
			Type: "strike.enforcer.elapsed", Data: map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
				"revision": state["enforcerRevision"], "deadline": at}},
	}, a.scheduleNexusDeadline)
}
