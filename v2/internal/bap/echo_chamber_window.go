package bap

import (
	"context"
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func echoChamberArenaRoute(state map[string]any) (int, error) {
	route, ok := state["bossRoute"].(float64)
	if !ok || route < 0 || route >= float64(len(echoChamberArenaCharges)) || math.Trunc(route) != route {
		return 0, fmt.Errorf("invalid Echo arena carry route %v", state["bossRoute"])
	}
	return int(route), nil
}

func echoChamberArenaChargeCommands(state map[string]any, restart bool) ([]storySensorCommand, error) {
	route, err := echoChamberArenaRoute(state)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for index, charge := range echoChamberArenaCharges {
		batch := echoChamberChargeCommands(charge, index == route)
		if restart && index == route {
			// Replace an unavailable current attempt without counting a delivery.
			// Enabled+Restart advances once, rather than a disable/enable pair.
			batch[0].Restart = true
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func (activity *activityInstance) scheduleEchoChamberWindow(ctx context.Context) {
	if activity.game == nil {
		return
	}
	state := activity.game.Snapshot().State
	at, pending := state["bossWindowDeadline"].(float64)
	if !pending || at <= 0 || at > 9007199254740991 || math.IsNaN(at) || math.IsInf(at, 0) || math.Trunc(at) != at ||
		state["phase"] != "boss" || state["bossWindowOpen"] != true ||
		state["interrupted"] == true || state["completed"] == true {
		activity.scheduleMissionDeadline(ctx, nil, activity.scheduleEchoChamberWindow)
		return
	}
	deadline := int64(at)
	activity.scheduleMissionDeadline(ctx, &missionDeadline{
		At: deadline, RequiredStreams: []int{0},
		Event: game.Event{
			ID:   fmt.Sprintf("echo/window/%v/%v/%v/%d", state["sceneEpoch"], state["observationEpoch"], state["bossWindowRevision"], deadline),
			Type: "strike.boss.window.elapsed",
			Data: map[string]any{
				"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
				"deadline": at, "revision": state["bossWindowRevision"],
			},
		},
	}, activity.scheduleEchoChamberWindow)
}
