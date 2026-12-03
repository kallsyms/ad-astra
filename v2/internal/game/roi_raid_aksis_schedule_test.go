package game_test

import (
	"fmt"
	"maps"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidAksisScheduleProjectsTargetsOnlyAfterAcceptedSelectionAndImpact(t *testing.T) {
	h := openROIRaid(t, "guard")
	h.send("containment.targets", map[string]any{"round": 0, "nodes": []int{1, 5}})
	if h.commandCount("encounter.activate", "aksis-containment-targets-0-34") != 1 {
		t.Fatal("accepted two-target selection did not publish its exact frozen mask")
	}
	h.send("containment.targets", map[string]any{"round": 0, "nodes": []int{0, 6}})
	h.send("containment.node", map[string]any{"round": 0, "node": 1, "nativeImpact": true})
	if h.commandCount("encounter.activate", "aksis-containment-targets-0-34") != 1 ||
		h.commandCount("encounter.activate", "aksis-containment-targets-0-32") != 0 {
		t.Fatal("rejected retarget or impact without a held charge changed the target mask")
	}
	charge := h.cannonCharge("actual-target-fixture", "1")
	charge["round"], charge["node"], charge["nativeImpact"] = 0, 1, true
	h.send("containment.node", charge)
	if h.commandCount("encounter.activate", "aksis-containment-targets-0-32") != 1 {
		t.Fatal("accepted held-charge impact did not withdraw only its consumed target")
	}
	h.reopen()
	h.send("containment.node", charge)
	if h.commandCount("encounter.activate", "aksis-containment-targets-0-32") != 1 {
		t.Fatal("reopen or duplicate impact republished a consumed target")
	}
	if h.mechanic("containment")["round"] != float64(0) || h.snapshot().State["completed"] == true {
		t.Fatal("target publication supplied progression credit")
	}
}

func roiRaidAksisScheduledBackFixture(t *testing.T, count int) *roiRaidHarness {
	t.Helper()
	h := openROIRaid(t, "guard-boss")
	h.observeNativeParty(1)
	h.breakAksisShield()
	for stun := range count {
		assignment := h.empowerment(stun + 1)
		h.send("aksis.empowered", map[string]any{"revision": stun + 1, "players": assignment["players"], "nativePublished": true})
		h.send("aksis.teleport", map[string]any{"position": stun, "deadline": h.at + 1000})
		person := assignment["players"].([]any)[0].(map[string]any)
		h.send("aksis.stun", map[string]any{"player": person["id"], "playerLife": person["life"],
			"position": stun, "nativeInteraction": true, "source": "aksis/back/source/join"})
	}
	return h
}

func TestROIRaidAksisSchedulePersistsOnlyAcceptedBackDamageWindows(t *testing.T) {
	for _, count := range []int{1, 2, 3} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			h := roiRaidAksisScheduledBackFixture(t, count)
			value := h.mechanic("aksis")
			duration := game.ROIRaidAksisShortDamageMillis
			if count == 3 {
				duration = game.ROIRaidAksisLongDamageMillis
			}
			if value["damageDeadline"] != float64(h.at+duration) || value["damageWindow"].(map[string]any)["stun"] != float64(count) {
				t.Fatal("accepted back did not record its original short/long cutoff", value)
			}
			window := maps.Clone(value["damageWindow"].(map[string]any))
			h.reopen()
			h.send("aksis.stun", map[string]any{"player": "0", "playerLife": 1,
				"position": count - 1, "nativeInteraction": true, "source": "aksis/back/source/join"})
			if !reflect.DeepEqual(window, h.mechanic("aksis")["damageWindow"]) {
				t.Fatal("duplicate back during damage retimed the persisted window")
			}
		})
	}
}

func TestROIRaidAksisMissedStunAllowsOnlyCurrentNativePillarRecovery(t *testing.T) {
	for _, safe := range []bool{false, true} {
		t.Run(fmt.Sprint(safe), func(t *testing.T) {
			h := openROIRaid(t, "guard-boss")
			h.observeNativeParty(1)
			h.breakAksisShield()
			assignment := h.empowerment(1)
			h.send("aksis.empowered", map[string]any{"revision": 1, "players": assignment["players"], "nativePublished": true})
			stunCutoff := h.at + 1000
			h.send("aksis.teleport", map[string]any{"position": 2, "deadline": stunCutoff})
			h.at = stunCutoff
			h.send("elapsed", nil)
			value := h.mechanic("aksis")
			deadline := stunCutoff + game.ROIRaidAksisDensityWindowMillis
			if value["stage"] != "density" || value["stun"] != float64(0) || value["densityDeadline"] != float64(deadline) || h.snapshot().State["interrupted"] == true {
				t.Fatal("missed back fabricated a stun, immediate wipe, or new recovery cutoff", value)
			}
			h.reopen()
			if safe {
				h.at = deadline - 1000
				h.pillarSample("0", 0, true, deadline, nil)
			}
			h.at = deadline
			h.send("elapsed", nil)
			if recovered := h.mechanic("aksis")["stage"] == "charges"; recovered != safe {
				t.Fatal("recovery did not require a genuine current pillar receipt", recovered, safe)
			}
			if safe && (h.mechanic("aksis")["cycle"] != float64(1) || len(h.mechanic("aksis")["usedPillars"].([]any)) != 1) {
				t.Fatal("successful recovery did not consume exactly its actually occupied pillar")
			}
			if safe {
				// Recovery expires the missed permission separately. It must
				// not invent either of the unperformed back uses in this cycle.
				h.actor("next-cycle-captain", "cannon-captain", "arc")
				fresh := h.empowerment(2)
				if fresh == nil || fresh["status"] != "prepared" || fresh["cycle"] != float64(1) ||
					h.mechanic("aksis")["stun"] != float64(0) || h.mechanic("aksis")["stunnedRevision"] != nil ||
					h.mechanic("aksis")["expiredEmpowermentRevision"] != float64(1) {
					t.Fatal("earned missed-stun recovery could not prepare its next real assignment", h.mechanic("aksis"))
				}
				h.send("aksis.empowered", map[string]any{"revision": 2, "players": fresh["players"], "nativePublished": true})
				if h.mechanic("aksis")["empowermentRevision"] != float64(2) {
					t.Fatal("new cycle could not publish its distinct current permission")
				}
			}
		})
	}
}

func TestROIRaidAksisLateMissedStunCannotGainANewPillarWindow(t *testing.T) {
	h := openROIRaid(t, "guard-boss")
	h.observeNativeParty(1)
	h.breakAksisShield()
	assignment := h.empowerment(1)
	h.send("aksis.empowered", map[string]any{"revision": 1, "players": assignment["players"], "nativePublished": true})
	cutoff := h.at + 1000
	h.send("aksis.teleport", map[string]any{"position": 2, "deadline": cutoff})
	h.at = cutoff + game.ROIRaidAksisDensityWindowMillis + 5000
	h.send("elapsed", nil)
	if h.snapshot().State["failure"] != "aksis-density" || h.mechanic("aksis")["stun"] != float64(0) {
		t.Fatal("late timeout extended recovery or credited an unperformed back use")
	}
}
