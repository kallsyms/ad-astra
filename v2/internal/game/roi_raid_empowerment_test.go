package game_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"testing"
)

func (h *roiRaidHarness) observeNativeParty(count int) {
	h.t.Helper()
	for id := range count {
		h.send("player.observed", map[string]any{"player": fmt.Sprint(id), "participant": fmt.Sprint(id),
			"admission": fmt.Sprintf("%064x", id+1), "source": fmt.Sprintf("player/native/%d", id)})
	}
}

func (h *roiRaidHarness) breakAksisShield() {
	h.t.Helper()
	boss := h.actor("aksis", "aksis", "")
	for id := range 3 {
		charge := h.cannonCharge(fmt.Sprint(id), "1")
		maps.Copy(charge, boss)
		charge["nativeImpact"] = true
		h.send("charge.impact", charge)
	}
}

func (h *roiRaidHarness) empowerment(revision int) map[string]any {
	h.t.Helper()
	assignments, _ := h.mechanic("aksis")["empowermentAssignments"].(map[string]any)
	assignment, _ := assignments[fmt.Sprint(revision)].(map[string]any)
	return assignment
}

func TestROIRaidEmpowermentPreparesAvailableNativeLivesAndWaitsForPublication(t *testing.T) {
	h := openROIRaid(t, "guard-boss")
	h.breakAksisShield()
	if h.empowerment(1) != nil {
		t.Fatal("unqualified presence created native empowerment ownership")
	}
	h.observeNativeParty(2)
	assignment := h.empowerment(1)
	if assignment == nil || len(assignment["players"].([]any)) != 1 || assignment["status"] != "prepared" || h.mechanic("aksis")["empowermentRevision"] != float64(0) {
		t.Fatal("first admitted life did not prepare an unpublished immutable assignment", assignment)
	}
	for _, raw := range assignment["players"].([]any) {
		id := raw.(map[string]any)["id"].(string)
		if h.playerState(id)["empoweredRevision"] != nil {
			t.Fatal("preparing a source holder granted ownership before publication")
		}
	}
	before, err := json.Marshal(assignment)
	if err != nil {
		t.Fatal(err)
	}
	h.reopen()
	h.observeNativeParty(6)
	after, err := json.Marshal(h.empowerment(1))
	if err != nil || string(before) != string(after) {
		t.Fatal("reopen or newer roster retargeted an immutable pending assignment", err)
	}
	h.send("aksis.empowered", map[string]any{"revision": 1, "players": assignment["players"]})
	if h.mechanic("aksis")["empowermentRevision"] != float64(0) {
		t.Fatal("unpublished assignment became empowered")
	}
	h.send("aksis.empowered", map[string]any{"revision": 1, "players": assignment["players"], "nativePublished": true})
	if h.mechanic("aksis")["empowermentRevision"] != float64(1) || h.empowerment(1)["status"] != "published" {
		t.Fatal("exact actual publication did not commit the prepared owners")
	}
}

func TestROIRaidEmpowermentUsesOneToThreeDistinctCurrentLives(t *testing.T) {
	for _, size := range []int{1, 2, 3, 6} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			h := openROIRaid(t, "guard-boss")
			h.observeNativeParty(size)
			h.breakAksisShield()
			for stun := range 3 {
				revision := stun + 1
				assignment := h.empowerment(revision)
				if assignment == nil {
					t.Fatal("current native roster could not prepare empowerment", size, stun)
				}
				people := assignment["players"].([]any)
				if len(people) != min(3, size) {
					t.Fatal("assignment invented or omitted an available target", people)
				}
				seen := map[string]bool{}
				for _, raw := range people {
					person := raw.(map[string]any)
					id := person["id"].(string)
					if seen[id] || h.playerState(id)["life"] != person["life"] {
						t.Fatal("assignment duplicated or replaced a real life", people)
					}
					seen[id] = true
				}
				h.send("aksis.empowered", map[string]any{"revision": revision, "players": people, "nativePublished": true})
				h.send("aksis.teleport", map[string]any{"position": stun, "deadline": h.at + 1000})
				person := people[0].(map[string]any)
				h.send("aksis.stun", map[string]any{"player": person["id"], "playerLife": person["life"],
					"position": stun, "nativeInteraction": true})
				if h.mechanic("aksis")["stun"] != float64(revision) {
					t.Fatal("a real published owner could not make the next accepted back use", size, revision)
				}
			}
		})
	}
}

func TestROIRaidEmpowermentRejectsPartialOrExpandedPreparedRecipients(t *testing.T) {
	for _, size := range []int{1, 2, 3, 6} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			h := openROIRaid(t, "guard-boss")
			h.observeNativeParty(size)
			h.breakAksisShield()
			people := h.empowerment(1)["players"].([]any)
			for _, changed := range [][]any{people[:len(people)-1], append(append([]any{}, people...), people[0])} {
				h.send("aksis.empowered", map[string]any{"revision": 1, "players": changed, "nativePublished": true})
				if h.mechanic("aksis")["empowermentRevision"] != float64(0) {
					t.Fatal("a different recipient count borrowed the frozen native publication")
				}
			}
		})
	}
}

func TestROIRaidEmpowermentRejectsChangedPreparedOwnershipAndRecoversLostTarget(t *testing.T) {
	for _, field := range []string{"id", "life", "admission", "participant", "lost-target"} {
		t.Run(field, func(t *testing.T) {
			h := openROIRaid(t, "guard-boss")
			h.observeNativeParty(6)
			h.breakAksisShield()
			assignment := h.empowerment(1)
			if assignment == nil {
				t.Fatal("fixture did not prepare a source assignment")
			}
			people := assignment["players"].([]any)
			target := people[0].(map[string]any)
			if field == "lost-target" {
				h.send("player.departed", map[string]any{"player": target["id"], "playerLife": target["life"],
					"admission": target["admission"], "participant": target["participant"]})
				if h.empowerment(1)["status"] != "cancelled" || h.snapshot().State["failure"] != "aksis-empowerment-target-lost" {
					t.Fatal("a departed prepared target stranded an impossible assignment")
				}
			} else {
				changed := make([]any, len(people))
				for index, raw := range people {
					changed[index] = maps.Clone(raw.(map[string]any))
				}
				first := changed[0].(map[string]any)
				if field == "life" {
					first[field] = float64(99)
				} else {
					first[field] = "foreign"
				}
				h.send("aksis.empowered", map[string]any{"revision": 1, "players": changed, "nativePublished": true})
				if !reflect.DeepEqual(h.empowerment(1)["players"], people) {
					t.Fatal("invalid publication rewrote its prepared targets")
				}
			}
			h.send("aksis.empowered", map[string]any{"revision": 1, "players": assignment["players"], "nativePublished": field == "lost-target"})
			if h.mechanic("aksis")["empowermentRevision"] != float64(0) {
				t.Fatal("changed, cancelled or unpublished ownership committed empowerment")
			}
		})
	}
}

func TestROIRaidPreparedEmpowermentCannotInterruptFreshCheckpointAttempt(t *testing.T) {
	h := openROIRaid(t, "guard-boss")
	h.observeNativeParty(6)
	h.actor("captain", "cannon-captain", "arc")
	if h.empowerment(1) == nil {
		t.Fatal("fixture lacks its genuine-player prepared assignment")
	}
	h.send("wipe", map[string]any{"qualifiedPartyWipe": true})
	h.send("checkpoint.retry", map[string]any{"phase": "guard-boss", "epoch": 2, "nativeReloadReady": true})
	state := h.snapshot().State
	if state["interrupted"] != false || state["sceneEpoch"] != float64(2) || len(h.mechanic("aksis")["empowermentAssignments"].(map[string]any)) != 0 {
		t.Fatal("retiring an old prepared life interrupted the new source checkpoint", state)
	}
	if h.playerState("0")["alive"] != false || h.mechanic("aksis")["empowermentRevision"] != float64(0) {
		t.Fatal("checkpoint retained old empowerment or revived a player without native readiness")
	}
}

func TestROIRaidFourEarnedRefugesLeaveFifthDamageCycleWithoutAnotherRefuge(t *testing.T) {
	h := openROIRaid(t, "guard-boss")
	h.observeNativeParty(6)
	boss := h.actor("aksis", "aksis", "")
	for cycle := range 5 {
		for chargeIndex := range 3 {
			charge := h.cannonCharge(fmt.Sprintf("%d/%d", cycle, chargeIndex), "1")
			maps.Copy(charge, boss)
			charge["nativeImpact"] = true
			h.send("charge.impact", charge)
		}
		for stun := range 3 {
			revision := cycle*3 + stun + 1
			assignment := h.empowerment(revision)
			if assignment == nil {
				t.Fatal("an earned damage cycle lost its required three-person empowerment", cycle, stun)
			}
			h.send("aksis.empowered", map[string]any{"revision": revision, "players": assignment["players"], "nativePublished": true})
			h.send("aksis.teleport", map[string]any{"position": cycle % 4, "deadline": h.at + 1000})
			person := assignment["players"].([]any)[0].(map[string]any)
			h.send("aksis.stun", map[string]any{"player": person["id"], "playerLife": person["life"],
				"position": cycle % 4, "nativeInteraction": true})
		}
		if h.mechanic("aksis")["stage"] != "damage" {
			t.Fatal("current published empowerment did not permit the cycle's third genuine stun", cycle)
		}
		if cycle == 4 {
			if h.mechanic("aksis")["empowermentRevision"] != float64(15) || len(h.mechanic("aksis")["usedPillars"].([]any)) != 4 {
				t.Fatal("fifth damage cycle invented a refuge or retained the earlier revision bound")
			}
		}
		h.send("aksis.density", map[string]any{"deadline": h.at + 1000})
		if cycle < 4 {
			for person := range 6 {
				id := fmt.Sprint(person)
				h.pillarSample(id, cycle, true, h.mechanic("aksis")["densityDeadline"], nil)
			}
		}
		h.at += 1000
		h.send("elapsed", nil)
	}
	if state := h.snapshot().State; state["interrupted"] != true || state["failure"] != "aksis-density" || h.completed() {
		t.Fatal("unprotected fifth density neither recovered nor preserved the incomplete boss")
	}
}
