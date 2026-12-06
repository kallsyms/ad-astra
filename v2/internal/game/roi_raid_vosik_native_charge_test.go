package game_test

import "testing"

func TestROIRaidVosikNativeThrowNeedsObservedShieldDamage(t *testing.T) {
	h := openROIRaid(t, "nest-boss")
	boss := h.actor("vosik", "vosik", "")
	h.send("vosik.charges", map[string]any{
		"batch": 1, "round": 0, "layout": 0, "deadline": h.at + 30000, "nativePlan": true,
	})
	h.send("vosik.dispenser.active", map[string]any{
		"source": "vosik-dispenser", "epoch": 1, "batch": 1, "round": 0, "layout": 0,
	})
	charge := h.createTake("charge-1", "charge", "0", map[string]any{"batch": 1, "lane": 0})
	charge["nativeThrow"] = true
	h.send("charge.thrown", charge)
	if h.mechanic("vosik")["impacts"] != float64(0) || h.playerState("0")["held"] != "charge-1" {
		t.Fatal("native release alone advanced Vosik or discarded its pending physical charge")
	}

	shield := map[string]any{
		"actor": boss["actor"], "actorGeneration": 1, "source": boss["actor"],
		"nativeShield": true, "shieldCode": 13, "depleted": false, "retired": false,
		"selectiveOnlyPublished": true,
		"sourceAdmission":        "0000000000000000000000000000000000000000000000000000000000000000",
		"sourceJoin":             "0000000000000001", "loadEpoch": 1, "sequence": 1,
	}
	h.send("vosik.shield", shield)
	if h.mechanic("vosik")["impacts"] != float64(1) || h.playerState("0")["held"] != nil {
		t.Fatal("independent native shield decrease did not consume exactly one pending throw")
	}

	shield["shieldCode"], shield["sequence"] = 12, 2
	h.send("vosik.shield", shield)
	if h.mechanic("vosik")["impacts"] != float64(1) {
		t.Fatal("shield movement without another owned native throw fabricated an impact")
	}
}
