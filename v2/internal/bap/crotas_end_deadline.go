package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The durable script owns the stage and deadline. This timer merely delivers
// elapsed-time input under the same activity lock as player input. Reopening
// or replacing a stream must not restart the defense or reset its duration.
// All raid encounter controllers belong to the primary stream. Private raid
// scenes do not open Warmind's separate current-world stream.
func (a *activityInstance) scheduleCrotasEndDeadline(ctx context.Context) {
	if !a.isCrotasEnd() || a.game == nil {
		return
	}
	state := a.game.Snapshot().State
	if state["phase"] == "finale" && state["interrupted"] != true {
		finale, _ := state["crota"].(map[string]any)
		if at, ok := finale["deadline"].(float64); ok {
			deadline := int64(at)
			a.scheduleMissionDeadline(ctx, &missionDeadline{At: deadline, RequiredStreams: []int{0},
				Event: game.Event{ID: a.crotasEndAttemptID(fmt.Sprintf("finale/%v/%d", finale["revision"], deadline)),
					Type: "raid.finale.elapsed", Data: map[string]any{"revision": finale["revision"], "epoch": state["sceneEpoch"]}},
			}, a.scheduleCrotasEndDeadline)
			return
		}
	}
	if state["phase"] == "council" && state["interrupted"] != true {
		council, _ := state["council"].(map[string]any)
		if at, ok := council["deadline"].(float64); ok {
			deadline := int64(at)
			a.scheduleMissionDeadline(ctx, &missionDeadline{At: deadline, RequiredStreams: []int{0},
				Event: game.Event{ID: a.crotasEndAttemptID(fmt.Sprintf("council/%v/%d", council["deadlineStage"], deadline)),
					Type: "raid.council.elapsed", Data: map[string]any{
						"stage": council["deadlineStage"], "deadline": at, "epoch": state["sceneEpoch"]}},
			}, a.scheduleCrotasEndDeadline)
			return
		}
	}
	if state["phase"] == "hall" && state["interrupted"] != true {
		hall, _ := state["hall"].(map[string]any)
		if at, ok := hall["deadline"].(float64); ok {
			deadline := int64(at)
			a.scheduleMissionDeadline(ctx, &missionDeadline{At: deadline, RequiredStreams: []int{0},
				Event: game.Event{ID: a.crotasEndAttemptID(fmt.Sprintf("hall/chest/%d", deadline)),
					Type: "raid.hall.elapsed", Data: map[string]any{"deadline": at, "epoch": state["sceneEpoch"]}},
			}, a.scheduleCrotasEndDeadline)
			return
		}
	}
	if state["phase"] == "bridge" && state["interrupted"] != true {
		// A replacement manager initially has empty occupancy. Its retained
		// bridge can retract without a new monitor report, but publications
		// must wait for the replacement scene's initialization.
		s := a.sockets[0]
		ready := false
		if s != nil && !s.closed.Load() {
			s.mu.Lock()
			core, wire := s.selectedCore, s.restorationWire()
			ready = core != nil && core.ClientSceneInitialized && wire.current != nil &&
				wire.current.Index == 32 && wire.pendingScene == nil
			s.mu.Unlock()
		}
		if !ready {
			a.cancelMissionDeadline()
			return
		}
		bridge, _ := state["lensBridge"].(map[string]any)
		if at, ok := bridge["deadline"].(float64); ok {
			deadline := int64(at)
			a.scheduleMissionDeadline(ctx, &missionDeadline{
				At: deadline, RequiredStreams: []int{0},
				Event: game.Event{ID: a.crotasEndAttemptID(fmt.Sprintf("bridge/%v/%d", bridge["revision"], deadline)),
					Type: "raid.bridge.elapsed", Data: map[string]any{"revision": bridge["revision"], "epoch": state["sceneEpoch"]}},
			}, a.scheduleCrotasEndDeadline)
			return
		}
	}
	finale, _ := state["abyssFinale"].(map[string]any)
	stage, stageOK := finale["stage"].(float64)
	at, deadlineOK := finale["deadline"].(float64)
	if state["phase"] != "abyss" || state["interrupted"] == true || !stageOK || !deadlineOK || stage < 0 || stage >= 7 {
		a.scheduleMissionDeadline(ctx, nil, a.scheduleCrotasEndDeadline)
		return
	}
	deadline := int64(at)
	a.scheduleMissionDeadline(ctx, &missionDeadline{
		At: deadline, RequiredStreams: []int{0},
		Event: game.Event{ID: a.crotasEndAttemptID(fmt.Sprintf("abyss-defense/%d/%d", int(stage), deadline)),
			Type: "raid.abyss.elapsed", Data: map[string]any{"stage": int(stage), "epoch": state["sceneEpoch"]}},
	}, a.scheduleCrotasEndDeadline)
}
