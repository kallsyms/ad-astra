package bap

import "testing"

func TestROIRaidFoundryUseDeadlineOnlySchedulesPendingCurrentStage(t *testing.T) {
	state := map[string]any{"phase": "foundry", "started": true, "sceneEpoch": float64(1),
		"foundry": map[string]any{"stage": "voltage", "nativeStationUses": map[string]any{
			"pending":    map[string]any{"status": "pending", "deadline": float64(1200)},
			"expired":    map[string]any{"status": "expired", "deadline": float64(1000)},
			"attributed": map[string]any{"status": "attributed", "deadline": float64(1100)},
		}}}
	deadline := roiRaidNextDeadline(state)
	if deadline == nil || deadline.At != 1200 || deadline.Event.Type != "roi.elapsed" {
		t.Fatal("pending use did not wake its original attribution deadline", deadline)
	}
	foundry := state["foundry"].(map[string]any)
	foundry["stage"] = "charges"
	if next := roiRaidNextDeadline(state); next != nil {
		t.Fatal("old attribution deadline kept waking a later encounter stage", next)
	}
	foundry["stage"] = "voltage"
	foundry["nativeStationUses"].(map[string]any)["pending"].(map[string]any)["status"] = "expired"
	if next := roiRaidNextDeadline(state); next != nil {
		t.Fatal("terminal observation history caused a deadline loop", next)
	}
}

func TestROIRaidFoundryBeaconClockOnlySchedulesUnfulfilledCurrentOffers(t *testing.T) {
	state := map[string]any{"phase": "foundry", "started": true, "sceneEpoch": float64(1),
		"foundry": map[string]any{"stage": "voltage", "beaconRetired": map[string]any{
			"5":  map[string]any{"dueAt": float64(15000)},
			"17": map[string]any{"dueAt": float64(14000), "nextCheck": float64(16000)},
			"34": map[string]any{"dueAt": float64(1000), "replacement": float64(35)},
		}}}
	if next := roiRaidNextDeadline(state); next == nil || next.At != 15000 {
		t.Fatal("refill did not retain the earliest outstanding cooldown", next)
	}
	foundry := state["foundry"].(map[string]any)
	foundry["beaconRetired"].(map[string]any)["5"].(map[string]any)["replacement"] = float64(6)
	if next := roiRaidNextDeadline(state); next == nil || next.At != 16000 {
		t.Fatal("fulfilled cooldown or an earlier failed selection caused a busy loop", next)
	}
	foundry["stage"] = "charges"
	if next := roiRaidNextDeadline(state); next != nil {
		t.Fatal("voltage refill clock kept waking the charge stage", next)
	}
}
