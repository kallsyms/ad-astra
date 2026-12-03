package bap

import (
	"context"
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Deadlines belong to the durable policy, not a native phase-complete callback.
// The common scheduler supplies a wakeup and retries the same event/outbox after
// delivery failures. Original absolute deadlines survive reconnects and reopen.
func roiRaidNextDeadline(state map[string]any) *missionDeadline {
	epoch, valid := state["sceneEpoch"].(float64)
	if !valid || epoch < 1 || epoch > 1<<53-1 || epoch != math.Trunc(epoch) ||
		state["started"] != true || state["interrupted"] == true || state["completed"] == true {
		return nil
	}
	var earliest int64
	consider := func(raw any) {
		value, ok := raw.(float64)
		if !ok || math.IsNaN(value) || math.IsInf(value, 0) || value < 1 || value > 1<<53-1 || value != math.Trunc(value) {
			return
		}
		at := int64(value)
		if earliest == 0 || at < earliest {
			earliest = at
		}
	}
	players, _ := state["players"].(map[string]any)
	for _, raw := range players {
		player, _ := raw.(map[string]any)
		consider(player["voltageDeadline"])
	}
	switch state["phase"] {
	case "foundry":
		foundry, _ := state["foundry"].(map[string]any)
		if foundry["stage"] == "charges" {
			consider(foundry["refillAt"])
		}
		if foundry["stage"] == "voltage" {
			offers, _ := foundry["beaconOffers"].(map[string]any)
			for _, raw := range offers {
				offer, _ := raw.(map[string]any)
				consider(offer["recoveryDueAt"])
			}
			retirements, _ := foundry["beaconRetired"].(map[string]any)
			for _, raw := range retirements {
				retired, _ := raw.(map[string]any)
				if retired["replacement"] != nil {
					continue
				}
				if retired["nextCheck"] != nil {
					consider(retired["nextCheck"])
				} else {
					consider(retired["dueAt"])
				}
			}
			uses, _ := foundry["nativeStationUses"].(map[string]any)
			for _, raw := range uses {
				use, _ := raw.(map[string]any)
				if use["status"] == "pending" {
					consider(use["deadline"])
				}
			}
		}
		if foundry["stage"] == "voltage" || foundry["stage"] == "charges" {
			receipts, _ := foundry["nativeSivaReceipts"].(map[string]any)
			for _, raw := range receipts {
				receipt, _ := raw.(map[string]any)
				if receipt["status"] == "pending" {
					consider(receipt["deadline"])
				}
			}
		}
	case "nest-boss":
		vosik, _ := state["vosik"].(map[string]any)
		if state["phaseCleared"] == true {
			break
		}
		consider(vosik["dispenserDeadline"])
		consider(vosik["monitorDeadline"])
		if vosik["stage"] == "damage" {
			consider(vosik["damageDeadline"])
		}
		if vosik["stage"] == "density" {
			consider(vosik["densityDeadline"])
			consider(vosik["nativeRoomQueryDeadline"])
		}
	case "horizon":
		siege, _ := state["siege"].(map[string]any)
		if siege["stage"] == "repair" {
			consider(siege["deadline"])
		}
	case "guard-boss":
		aksis, _ := state["aksis"].(map[string]any)
		switch aksis["stage"] {
		case "teleport":
			consider(aksis["stunDeadline"])
		case "density":
			consider(aksis["densityDeadline"])
		case "final-stand":
			consider(aksis["finalDeadline"])
		}
	}
	if earliest == 0 {
		return nil
	}
	return &missionDeadline{At: earliest, RequiredStreams: []int{0}, Event: game.Event{
		ID: fmt.Sprintf("roi/deadline/%v/%v/%d", state["phase"], epoch, earliest), Type: "roi.elapsed",
		Data: map[string]any{"epoch": epoch, "source": "raid-clock", "generation": epoch, "sequence": earliest},
	}}
}

func (activity *activityInstance) scheduleROIRaidDeadline(ctx context.Context) {
	if activity.game == nil {
		return
	}
	state := activity.game.Snapshot().State
	deadline := roiRaidNextDeadline(state)
	for _, query := range []*missionDeadline{activity.roiRaidAksisPillarDeadline(state), activity.roiRaidAksisScheduleDeadline(state), activity.roiRaidFoundryStationDeadline(state)} {
		if query != nil && (deadline == nil || query.At < deadline.At) {
			deadline = query
		}
	}
	activity.scheduleMissionDeadline(context.WithoutCancel(ctx), deadline, activity.scheduleROIRaidDeadline)
}
