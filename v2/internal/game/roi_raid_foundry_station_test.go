package game_test

import (
	"fmt"
	"maps"
	"strings"
	"testing"
)

func roiRaidStationUse(t *testing.T) (*roiRaidHarness, map[string]any) {
	t.Helper()
	h := openROIRaid(t, "foundry")
	h.send("player.observed", map[string]any{"player": "0", "participant": "fixture/0", "admission": strings.Repeat("a", 64), "source": "player/owned"})
	person := h.playerState("0")
	admission, join := strings.Repeat("b", 64), "0000000000000001"
	use := admission + "/" + join + "/00000000"
	data := map[string]any{"player": "0", "playerLife": person["life"], "admission": person["admission"],
		"participant": person["participant"], "nativeSource": person["nativeSource"], "sourceAdmission": admission,
		"sourceJoin": join, "source": "f-use/" + admission + "/" + join,
		"serial": 0, "sequence": 1, "use": use, "nativeAcceptedUse": true}
	h.send("foundry.use.reported", data)
	return h, data
}

func roiRaidStationAttribution(use map[string]any) map[string]any {
	data := maps.Clone(use)
	data["source"] = "f-query/" + strings.Repeat("c", 64) + "/0000000000000002"
	data["generation"], data["sequence"], data["station"] = 7, 7, 1
	data["nativeStation"] = true
	data["nativeNotExpired"] = true
	data["querySourceAdmission"], data["querySourceJoin"] = strings.Repeat("c", 64), "0000000000000002"
	return data
}

func TestROIRaidFoundryStationAttributionRequiresOriginalCurrentUseAndLife(t *testing.T) {
	for _, trial := range []string{"attributed", "wrong-life", "wrong-admission", "wrong-source-admission", "wrong-source-join", "no-native-proof", "no-expiry-proof", "wrong-station", "expired", "cancelled", "replacement-life"} {
		t.Run(trial, func(t *testing.T) {
			h, use := roiRaidStationUse(t)
			data := roiRaidStationAttribution(use)
			entries := h.mechanic("foundry")["nativeStationUses"].(map[string]any)
			key := "id:" + use["use"].(string)
			entry := entries[key].(map[string]any)
			switch trial {
			case "wrong-life":
				data["playerLife"] = 99
			case "wrong-admission":
				data["admission"] = strings.Repeat("d", 64)
			case "wrong-source-admission":
				data["sourceAdmission"] = strings.Repeat("d", 64)
			case "wrong-source-join":
				data["sourceJoin"] = "0000000000000003"
			case "no-native-proof":
				data["nativeStation"] = false
			case "no-expiry-proof":
				data["nativeNotExpired"] = false
			case "wrong-station":
				data["station"] = 3
			case "expired":
				h.at = int64(entry["deadline"].(float64))
				h.send("elapsed", map[string]any{})
			case "cancelled":
				h.send("foundry.station.use-expired", map[string]any{"use": use["use"], "nativeCancelled": true, "reason": "outside"})
			case "replacement-life":
				h.send("player.observed", map[string]any{"player": "0", "participant": "fixture/0", "admission": strings.Repeat("d", 64)})
			}
			h.send("foundry.station.attributed", data)
			entry = h.mechanic("foundry")["nativeStationUses"].(map[string]any)[key].(map[string]any)
			if (entry["status"] == "attributed") != (trial == "attributed") {
				t.Fatal("station sample borrowed a different use/life/source or expired receipt", entry)
			}
			for _, charge := range h.mechanic("foundry")["stations"].([]any) {
				if charge != float64(0) {
					t.Fatal("candidate attribution promoted unqualified charge eligibility")
				}
			}
			if h.completed() {
				t.Fatal("candidate attribution completed the raid")
			}
		})
	}
}

func TestROIRaidFoundryUseReplayDoesNotRenewAttributionWindow(t *testing.T) {
	h, data := roiRaidStationUse(t)
	key := "id:" + data["use"].(string)
	entry := h.mechanic("foundry")["nativeStationUses"].(map[string]any)[key].(map[string]any)
	deadline := entry["deadline"]
	h.at += 1000
	h.send("foundry.use.reported", data)
	uses := h.mechanic("foundry")["nativeStationUses"].(map[string]any)
	if len(uses) != 1 || uses[key].(map[string]any)["deadline"] != deadline {
		t.Fatal("same native serial changed the original receipt window", fmt.Sprint(uses))
	}
}

func TestROIRaidFoundryPendingUseCannotRetargetOrSurviveItsPlayerLife(t *testing.T) {
	h, original := roiRaidStationUse(t)
	second := maps.Clone(original)
	second["serial"], second["sequence"] = 1, 2
	second["use"] = strings.TrimSuffix(original["use"].(string), "00000000") + "00000001"
	h.send("foundry.use.reported", second)
	uses := h.mechanic("foundry")["nativeStationUses"].(map[string]any)
	key := "id:" + original["use"].(string)
	if len(uses) != 1 || uses[key].(map[string]any)["status"] != "pending" {
		t.Fatal("another receipt replaced the outstanding native use", uses)
	}
	h.send("player.lost", map[string]any{"player": "0", "playerLife": original["playerLife"]})
	use := h.mechanic("foundry")["nativeStationUses"].(map[string]any)[key].(map[string]any)
	if use["status"] != "expired" || use["reason"] != "target-lost" {
		t.Fatal("lost current life retained a live personal query", use)
	}
}
