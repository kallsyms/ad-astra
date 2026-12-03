package game_test

import (
	"fmt"
	"maps"
	"strings"
	"testing"
)

// These are trusted-adapter fixtures for the diagnostic ledger. They do not
// qualify the callback's invocation timing or an original charge allocation.
func roiRaidSivaReceipt(t *testing.T) (*roiRaidHarness, map[string]any) {
	t.Helper()
	h := openROIRaid(t, "foundry")
	h.send("player.observed", map[string]any{"player": "0", "participant": "fixture/0", "admission": strings.Repeat("a", 64), "source": "player/owned"})
	person := h.playerState("0")
	admission, join := strings.Repeat("b", 64), "0000000000000001"
	data := map[string]any{"player": "0", "playerLife": person["life"], "admission": person["admission"],
		"participant": person["participant"], "nativeSource": person["nativeSource"], "sourceAdmission": admission,
		"sourceJoin": join, "source": "f-sh/" + admission + "/" + join, "serial": 0, "sequence": 1,
		"use": admission + "/" + join + "/00000000", "stage": "voltage", "nativeHeldCallback": true}
	h.send("foundry.siva.reported", data)
	return h, data
}

func roiRaidSivaSample(h *roiRaidHarness, receipt map[string]any) map[string]any {
	data := maps.Clone(receipt)
	data["source"] = "f-sh/" + receipt["use"].(string)
	data["generation"], data["sequence"], data["sequences"] = 7, 11, []int{10, 11, 12}
	data["station"], data["effectID"], data["nativeAttachment"] = 1, "244e6500", true
	data["sampledAtUnixMilli"] = h.at
	data["querySourceAdmission"], data["querySourceJoin"] = strings.Repeat("c", 64), "0000000000000002"
	return data
}

func roiRaidSivaEntry(h *roiRaidHarness, receipt map[string]any) map[string]any {
	return h.mechanic("foundry")["nativeSivaReceipts"].(map[string]any)["id:"+receipt["use"].(string)].(map[string]any)
}

func TestROIRaidFoundrySivaSampleRequiresOriginalCurrentTupleAndFreshWholeQuery(t *testing.T) {
	for _, trial := range []string{"observed", "wrong-life", "wrong-admission", "wrong-participant", "wrong-native-source", "wrong-source-admission", "wrong-source-join", "wrong-serial", "wrong-stage", "wrong-result-source", "no-native-proof", "shared-cannon-effect", "wrong-station", "missing-query-source", "partial-query", "zero-sequence", "wrong-selected-sequence", "sample-before-receipt", "sample-in-future", "expired", "replacement-life"} {
		t.Run(trial, func(t *testing.T) {
			h, receipt := roiRaidSivaReceipt(t)
			data := roiRaidSivaSample(h, receipt)
			switch trial {
			case "wrong-life":
				data["playerLife"] = 99
			case "wrong-admission", "wrong-source-admission":
				field := map[string]string{"wrong-admission": "admission", "wrong-source-admission": "sourceAdmission"}[trial]
				data[field] = strings.Repeat("d", 64)
			case "wrong-participant":
				data["participant"] = "foreign"
			case "wrong-native-source":
				data["nativeSource"] = "foreign"
			case "wrong-source-join":
				data["sourceJoin"] = "0000000000000003"
			case "wrong-serial":
				data["serial"] = 1
			case "wrong-stage":
				data["stage"] = "charges"
			case "wrong-result-source":
				data["source"] = "foreign"
			case "no-native-proof":
				data["nativeAttachment"] = false
			case "shared-cannon-effect":
				data["effectID"] = "4d0ea064"
			case "wrong-station":
				data["station"] = 3
			case "missing-query-source":
				delete(data, "querySourceAdmission")
			case "partial-query":
				data["sequences"] = []int{10, 11}
			case "zero-sequence":
				data["sequences"] = []int{0, 11, 12}
			case "wrong-selected-sequence":
				data["sequence"] = 12
			case "sample-before-receipt":
				data["sampledAtUnixMilli"] = h.at - 1
			case "sample-in-future":
				data["sampledAtUnixMilli"] = h.at + 2
			case "expired":
				h.at = int64(roiRaidSivaEntry(h, receipt)["deadline"].(float64))
				h.send("elapsed", nil)
			case "replacement-life":
				h.send("player.observed", map[string]any{"player": "0", "participant": "fixture/0", "admission": strings.Repeat("d", 64)})
			}
			h.send("foundry.siva.observed", data)
			entry := roiRaidSivaEntry(h, receipt)
			if (entry["status"] == "observed") != (trial == "observed") {
				t.Fatal("attachment sample borrowed a stale, partial or different witness", entry)
			}
			for _, quarter := range h.mechanic("foundry")["stations"].([]any) {
				if quarter != float64(0) {
					t.Fatal("attachment sample charged a generator")
				}
			}
			if len(h.snapshot().State["pickups"].(map[string]any)) != 0 || h.playerState("0")["held"] != nil || h.completed() {
				t.Fatal("diagnostic sample gained allocation, ownership or completion")
			}
		})
	}
}

func TestROIRaidFoundrySivaReplayCannotRenewOrReplacePendingLife(t *testing.T) {
	h, receipt := roiRaidSivaReceipt(t)
	deadline := roiRaidSivaEntry(h, receipt)["deadline"]
	h.at += 100
	h.send("foundry.siva.reported", receipt)
	second := maps.Clone(receipt)
	second["serial"], second["sequence"] = 1, 2
	second["use"] = strings.TrimSuffix(receipt["use"].(string), "00000000") + "00000001"
	h.send("foundry.siva.reported", second)
	if entries := h.mechanic("foundry")["nativeSivaReceipts"].(map[string]any); len(entries) != 1 || roiRaidSivaEntry(h, receipt)["deadline"] != deadline {
		t.Fatal("replayed/new callback renewed or replaced an outstanding observation", entries)
	}
	h.send("player.lost", map[string]any{"player": "0", "playerLife": receipt["playerLife"]})
	if entry := roiRaidSivaEntry(h, receipt); entry["status"] != "expired" || entry["reason"] != "target-lost" {
		t.Fatal("lost life retained a pending attachment observation", entry)
	}
}

func TestROIRaidFoundrySivaCancellationRequiresOriginalWitness(t *testing.T) {
	for _, reason := range []string{"station-use-priority", "not-matching", "source-lost", "foreign"} {
		t.Run(reason, func(t *testing.T) {
			h, receipt := roiRaidSivaReceipt(t)
			data := roiRaidSivaSample(h, receipt)
			data["nativeCancelled"], data["reason"] = true, reason
			h.send("foundry.siva.cancelled", data)
			entry := roiRaidSivaEntry(h, receipt)
			if (entry["status"] == "cancelled") != (reason != "foreign") || entry["nativeAttachment"] != nil {
				t.Fatal("cancellation gained positive evidence or accepted an unqualified reason", entry)
			}
		})
	}
}

func TestROIRaidFoundrySivaReceiptsExpireWithoutFurtherNativeReports(t *testing.T) {
	h, receipt := roiRaidSivaReceipt(t)
	h.at = int64(roiRaidSivaEntry(h, receipt)["deadline"].(float64))
	h.send("elapsed", nil)
	if entry := roiRaidSivaEntry(h, receipt); entry["status"] != "expired" || entry["reason"] != "timeout" {
		t.Fatal("native silence retained pending diagnostic work", fmt.Sprint(entry))
	}
}
