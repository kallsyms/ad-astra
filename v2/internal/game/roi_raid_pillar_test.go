package game_test

import (
	"fmt"
	"maps"
	"testing"
)

func roiRaidDensityFixture(t *testing.T, duration int64) *roiRaidHarness {
	t.Helper()
	h := openROIRaid(t, "guard-boss")
	h.observeNativeParty(6)
	h.breakAksisShield()
	for stun := range 3 {
		assignment := h.empowerment(stun + 1)
		if assignment == nil {
			t.Fatal("fixture lacks its three-player prepared assignment")
		}
		h.send("aksis.empowered", map[string]any{"revision": stun + 1, "players": assignment["players"], "nativePublished": true})
		h.send("aksis.teleport", map[string]any{"position": 0, "deadline": h.at + 1000})
		person := assignment["players"].([]any)[0].(map[string]any)
		h.send("aksis.stun", map[string]any{"player": person["id"], "playerLife": person["life"],
			"position": 0, "nativeInteraction": true})
	}
	h.send("aksis.density", map[string]any{"deadline": h.at + duration})
	if h.mechanic("aksis")["stage"] != "density" {
		t.Fatal("trusted native-input policy fixture did not reach density")
	}
	return h
}

// This supplies the disclosed trusted-adapter policy shape. Actual filter,
// whole-write, echo, source/life and aggregate rejection are BAP tests.
func (h *roiRaidHarness) pillarSample(person string, pillar int, inside bool, expires any, changes map[string]any) {
	h.t.Helper()
	owner := h.playerState(person)
	challenge := h.at + 1
	data := map[string]any{"player": person, "playerLife": owner["life"], "admission": owner["admission"],
		"participant": owner["participant"], "pillar": pillar, "inside": inside, "nativeOccupancy": true,
		"cycle": h.mechanic("aksis")["cycle"], "challenge": challenge, "generation": challenge,
		"source": "native-aksis-pillar", "sourceAdmission": fmt.Sprintf("%064x", 90), "sourceJoin": "0000000000000001",
		"expiresAtUnixMilli": expires}
	maps.Copy(data, changes)
	h.send("aksis.pillar", data)
}

func TestROIRaidPillarSafetyRequiresCurrentNativeReceipt(t *testing.T) {
	for _, trial := range []struct {
		name   string
		change map[string]any
	}{
		{"unqualified-entry", map[string]any{"nativeOccupancy": false}},
		{"old-life", map[string]any{"playerLife": 99}},
		{"foreign-admission", map[string]any{"admission": fmt.Sprintf("%064x", 99)}},
		{"foreign-participant", map[string]any{"participant": "another-player"}},
		{"old-cycle", map[string]any{"cycle": 99}},
		{"unpublished-challenge", map[string]any{"generation": 99}},
		{"missing-source-scope", map[string]any{"sourceJoin": ""}},
		{"missing-admission", map[string]any{"admission": nil}},
		{"unknown-membership", map[string]any{"inside": 1}},
		{"unbounded-expiry", map[string]any{"expiresAtUnixMilli": 9000000}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			h := roiRaidDensityFixture(t, 1000)
			h.pillarSample("0", 0, true, h.mechanic("aksis")["densityDeadline"], trial.change)
			if h.playerState("0")["safePillar"] != nil || h.playerState("0")["nativePillarSample"] != nil {
				t.Fatal("unqualified pillar event protected a native player")
			}
		})
	}
}

func TestROIRaidPillarReceiptExpirySurvivesReopenAndLateDeadlineWakeup(t *testing.T) {
	for _, valid := range []bool{false, true} {
		t.Run(fmt.Sprint(valid), func(t *testing.T) {
			h := roiRaidDensityFixture(t, 1000)
			deadline := h.mechanic("aksis")["densityDeadline"].(float64)
			expires := deadline
			if !valid {
				expires--
			}
			h.pillarSample("0", 0, true, expires, nil)
			h.reopen()
			h.at += 1200
			h.send("elapsed", nil)
			if alive := h.playerState("0")["alive"] == true; alive != valid {
				t.Fatal("original receipt expiry or hard density cutoff changed after reopen", alive, valid)
			}
		})
	}
}

func TestROIRaidPillarFreshOutsideReceiptImmediatelyRevokesProtection(t *testing.T) {
	h := roiRaidDensityFixture(t, 1000)
	expires := h.mechanic("aksis")["densityDeadline"]
	h.pillarSample("0", 0, true, expires, nil)
	if h.playerState("0")["safePillar"] != float64(0) {
		t.Fatal("qualified current positive did not preserve its personal pillar")
	}
	h.pillarSample("0", 0, false, expires, nil)
	if h.playerState("0")["safePillar"] != nil {
		t.Fatal("a fresh qualified outside report retained protection")
	}
	h.at += 1000
	h.send("elapsed", nil)
	if h.playerState("0")["alive"] != false {
		t.Fatal("a prior entry survived its later native outside report")
	}
}
