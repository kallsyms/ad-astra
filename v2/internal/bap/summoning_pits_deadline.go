package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func (a *activityInstance) scheduleSummoningPitsDeadline(ctx context.Context) {
	var next *missionDeadline
	if a.game != nil {
		state := a.game.Snapshot().State
		phase := state["phase"]
		groups, _ := state["antiCamp"].(map[string]any)
		if state["scene"] == "pits" && (phase == "phogoth" || phase == "phogoth-chained") &&
			state["interrupted"] != true && state["completed"] != true {
			for _, definition := range summoningPitsAntiCamp {
				name := definition.Name
				group, _ := groups[name].(map[string]any)
				at, pending := group["deadline"].(float64)
				if !pending || next != nil && int64(at) >= next.At {
					continue
				}
				next = &missionDeadline{At: int64(at), RequiredStreams: []int{0},
					Event: game.Event{ID: fmt.Sprintf("pits/anti-camp/%v/%s/%v/%d", state["sceneEpoch"], name, group["revision"], int64(at)),
						Type: "strike.anti-camp.elapsed", Data: map[string]any{
							"name": name, "scene": state["scene"], "epoch": state["sceneEpoch"],
							"observationEpoch": state["observationEpoch"], "revision": group["revision"], "deadline": at,
						}}}
			}
		}
	}
	a.scheduleMissionDeadline(ctx, next, a.scheduleSummoningPitsDeadline)
}
