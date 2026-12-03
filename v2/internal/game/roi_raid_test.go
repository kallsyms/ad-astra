package game_test

import (
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These are trusted-adapter policy fixtures, not native gameplay evidence.
// No Director registration or fabricated BAP completion is installed by them.
type roiRaidHarness struct {
	*missionHarness
	at int64
}

func openROIRaid(t *testing.T, phase string) *roiRaidHarness {
	t.Helper()
	h := &roiRaidHarness{missionHarness: openMission(t, game.ROIRaidDefinition()), at: 1000000}
	h.dispatch("activity.created", nil)
	if phase != "foundry" {
		h.dispatch("activity.checkpoint.admitted", map[string]any{"phase": phase})
	}
	h.dispatch("activity.ready", nil)
	for i := range 6 {
		h.send("player.present", map[string]any{"player": fmt.Sprint(i), "playerLife": 1})
	}
	h.drain()
	return h
}

func (h *roiRaidHarness) send(kind string, data map[string]any) {
	h.t.Helper()
	h.at++
	payload := map[string]any{"source": kind, "generation": 1, "atUnixMilli": h.at}
	maps.Copy(payload, data)
	h.dispatch("roi."+kind, payload)
}

func (h *roiRaidHarness) actor(id, kind, element string) map[string]any {
	h.t.Helper()
	data := map[string]any{"actor": id, "actorGeneration": 1, "kind": kind, "element": element}
	h.send("actor.spawned", data)
	return data
}

func (h *roiRaidHarness) terminal(data map[string]any) {
	h.t.Helper()
	payload := maps.Clone(data)
	payload["nativeTerminal"] = true
	h.send("actor.terminal", payload)
}

func (h *roiRaidHarness) createTake(id, kind, owner string, extra map[string]any) map[string]any {
	h.t.Helper()
	data := map[string]any{"pickup": id, "pickupGeneration": 1, "kind": kind}
	maps.Copy(data, extra)
	data["kind"] = kind
	h.send("pickup.created", data)
	data["player"], data["playerLife"] = owner, h.playerState(owner)["life"]
	h.send("pickup.taken", data)
	return data
}

func (h *roiRaidHarness) playerState(id string) map[string]any {
	h.t.Helper()
	return h.snapshot().State["players"].(map[string]any)["id:"+id].(map[string]any)
}

func (h *roiRaidHarness) mechanic(name string) map[string]any {
	h.t.Helper()
	return h.snapshot().State[name].(map[string]any)
}

func (h *roiRaidHarness) advanceTravel() {
	h.t.Helper()
	phase := h.phase()
	h.send("travel.completed", map[string]any{"phase": phase, "nativeCrossing": true})
	h.send("phase.exited", map[string]any{"phase": phase})
}

func (h *roiRaidHarness) chargeBoss(id, owner string, boss map[string]any, extra map[string]any) {
	h.t.Helper()
	data := h.createTake(id, "charge", owner, nil)
	maps.Copy(data, boss)
	maps.Copy(data, extra)
	data["nativeImpact"] = true
	h.send("charge.impact", data)
}

func TestROIRaidSharedPartyWipeAndReloadUseActualServerEventShape(t *testing.T) {
	for _, phase := range []string{"nest-boss", "horizon", "guard", "guard-boss"} {
		t.Run(phase, func(t *testing.T) {
			h := openROIRaid(t, phase)
			h.dispatch("combat.report", map[string]any{"kind": "death", "participant": "guest", "checkpointWipe": false})
			if h.snapshot().State["interrupted"] == true {
				t.Fatal("one living-party member's death forced a wipe")
			}
			index := map[string]int{"nest-boss": 192, "horizon": 184, "guard": 72, "guard-boss": 72}[phase]
			target := map[string]any{"scene": phase, "phase": phase, "index": index, "epoch": 1}
			h.dispatch("combat.report", map[string]any{"kind": "death", "participant": "owner", "checkpointWipe": true, "checkpointTarget": target})
			if h.snapshot().State["interrupted"] != true || h.snapshot().State["checkpointRequired"] == true {
				t.Fatal("qualified party wipe was lost or became an uncancellable mechanic failure")
			}
			h.dispatch("roi.checkpoint.reloaded", map[string]any{"scene": "foreign", "epoch": 2})
			if h.snapshot().State["sceneEpoch"] != float64(1) {
				t.Fatal("foreign checkpoint recovered this encounter")
			}
			h.dispatch("player.respawned", map[string]any{"scene": phase, "epoch": 1, "checkpointCancelled": true})
			if h.snapshot().State["interrupted"] != false || h.snapshot().State["sceneEpoch"] != float64(1) {
				t.Fatal("real cancelled reset reconstructed the shared encounter")
			}
			h.dispatch("combat.report", map[string]any{"kind": "death", "participant": "owner", "checkpointWipe": true, "checkpointTarget": target})
			h.dispatch("roi.checkpoint.reloaded", map[string]any{"scene": phase, "epoch": 2})
			if state := h.snapshot().State; state["interrupted"] != false || state["sceneEpoch"] != float64(2) || state["phase"] != phase || state["checkpointTarget"] != nil {
				t.Fatal("owned reload did not begin exactly one clean attempt", state)
			}
		})
	}
}

func TestROIRaidFoundryVoltageHasPersonalOwnershipAndExpiry(t *testing.T) {
	h := openROIRaid(t, "foundry")
	for i := range 3 {
		h.send("foundry.voltage", map[string]any{"player": "0", "playerLife": 1, "source": fmt.Sprintf("beacon/%d", i)})
	}
	h.send("foundry.deposit", map[string]any{"player": "1", "playerLife": 1, "station": 0})
	h.send("foundry.deposit", map[string]any{"player": "0", "playerLife": 1, "station": 0})
	if got := h.mechanic("foundry")["stations"].([]any)[0]; got != float64(0) {
		t.Fatal("partial or another player's voltage charged a station")
	}
	h.send("foundry.voltage", map[string]any{"player": "0", "playerLife": 1, "source": "beacon/3"})
	h.send("foundry.deposit", map[string]any{"player": "0", "playerLife": 1, "station": 0})
	if got := h.mechanic("foundry")["stations"].([]any)[0]; got != float64(1) {
		t.Fatal("four owned charges did not deposit")
	}
	h.send("foundry.voltage", map[string]any{"player": "2", "playerLife": 1})
	h.reopen()
	h.at += 15000
	h.send("elapsed", nil)
	if h.playerState("2")["alive"] != false || h.playerState("1")["alive"] != true {
		t.Fatal("voltage expiry did not retain its personal scope through reopen")
	}
	h.send("player.present", map[string]any{"player": "2", "playerLife": 1})
	if h.playerState("2")["alive"] != false {
		t.Fatal("same-life late presence revived an expired player")
	}
	h.send("player.present", map[string]any{"player": "2", "playerLife": 2})
	if h.playerState("2")["alive"] != true {
		t.Fatal("fresh native life was not admitted")
	}
}

func TestROIRaidFoundryRetreatRequiresChargeShieldAndAdmittedDamage(t *testing.T) {
	h := openROIRaid(t, "foundry")
	boss := h.actor("foundry-vosik", "vosik", "")
	for station := range 3 {
		for delivery := range 4 {
			for charge := range 4 {
				h.send("foundry.voltage", map[string]any{"player": fmt.Sprint(station), "playerLife": 1,
					"source": fmt.Sprintf("beacon/%d/%d/%d", station, delivery, charge)})
			}
			h.send("foundry.deposit", map[string]any{"player": fmt.Sprint(station), "playerLife": 1, "station": station})
		}
	}
	if h.mechanic("foundry")["stage"] != "charges" {
		t.Fatal("three fully charged spinners did not produce charges")
	}
	h.chargeBoss("foundry-charge", "0", boss, nil)
	foundryShieldSample(h, boss, 8, nil)
	foundryShieldSample(h, boss, 0, nil)
	damage := maps.Clone(boss)
	damage["health"], damage["nativeDamage"] = .1, true
	h.send("boss.damage", damage)
	if h.snapshot().State["phaseCleared"] != true {
		t.Fatal("admitted damage below retail retreat threshold did not drive server retreat policy")
	}
	h.send("phase.exited", map[string]any{"phase": "foundry"})
	h.requirePhase("nest")
	h.advanceTravel()
	h.requirePhase("nest-boss")
	if h.commandCount("objective.complete", "foundry") != 1 {
		t.Fatal("foundry clear was not once-only")
	}
}

func TestROIRaidVosikCurrentRoomsAndPersonalSurvival(t *testing.T) {
	h := openROIRaid(t, "nest-boss")
	boss := h.actor("nest-vosik", "vosik", "")
	for batch := 1; batch <= 3; batch++ {
		h.send("vosik.charges", map[string]any{"batch": batch})
		for lane := range 3 {
			h.chargeBoss(fmt.Sprintf("charge/%d/%d", batch, lane), fmt.Sprint(lane), boss,
				map[string]any{"batch": batch, "lane": lane})
		}
	}
	shield := maps.Clone(boss)
	shield["depleted"] = true
	h.send("vosik.shield", shield)
	if h.mechanic("vosik")["stage"] != "damage" {
		t.Fatal("nine effective native impacts and shield depletion did not admit damage")
	}
	h.send("vosik.density", map[string]any{"rooms": []int{0, 2}, "deadline": h.at + 1000})
	deadline := h.mechanic("vosik")["densityDeadline"]
	// Disclosed trusted-adapter fixtures for the complete native personal
	// query. The BAP suite independently proves its actual whole-write/echo.
	for _, target := range []struct {
		player string
		room   int
		stale  bool
	}{{"0", 0, false}, {"1", 2, false}, {"2", 0, true}} {
		h.send("player.observed", map[string]any{"player": target.player, "participant": "fixture/" + target.player, "admission": strings.Repeat("a", 64)})
		expires := deadline.(float64)
		if target.stale {
			expires--
		}
		h.send("vosik.room.sampled", map[string]any{"player": target.player, "playerLife": h.playerState(target.player)["life"],
			"room": target.room, "round": h.mechanic("vosik")["round"], "challenge": 1,
			"admission": strings.Repeat("a", 64), "sourceAdmission": strings.Repeat("b", 64), "sourceJoin": "0000000000000001", "expiresAtUnixMilli": expires})
	}
	h.send("vosik.room.closed", map[string]any{"room": 0, "nativeClosed": true})
	h.reopen()
	h.at += 1100
	h.send("elapsed", nil)
	if h.playerState("0")["alive"] != true || h.playerState("1")["alive"] != false || h.playerState("2")["alive"] != false || h.mechanic("vosik")["stage"] != "charges" {
		t.Fatal("an unclosed room protected players or a closed room did not")
	}
	h.send("vosik.density", map[string]any{"rooms": []int{0}, "deadline": h.at + 1000})
	if h.mechanic("vosik")["stage"] != "charges" {
		t.Fatal("used clean room was reused")
	}
}

func TestROIRaidSiegePartsRequireHandoffsMatchingSocketsAndMeksis(t *testing.T) {
	h := openROIRaid(t, "horizon")
	premature := h.actor("premature-parts-captain", "parts-captain", "")
	h.terminal(premature)
	if h.commandCount("encounter.activate", "siege-parts") != 0 {
		t.Fatal("parts were enabled before the repair stage")
	}
	h.send("siege.breach", map[string]any{"nativeBreach": true})
	if h.mechanic("siege")["stage"] != "turrets" {
		t.Fatal("core breach bypassed two actual turrets")
	}
	for turret := range 2 {
		h.send("siege.turret", map[string]any{"turret": turret, "nativeTerminal": true})
	}
	h.send("siege.breach", map[string]any{"nativeBreach": true})
	h.send("siege.repair", map[string]any{"nativeWallCrossing": true, "deadline": h.at + 100000})
	carrier := h.actor("parts-captain", "parts-captain", "")
	h.terminal(carrier)
	h.terminal(carrier)
	if h.commandCount("encounter.activate", "siege-parts") != 1 {
		t.Fatal("earned parts-captain terminal did not enable one durable part projection")
	}
	part := maps.Clone(carrier)
	part["part"], part["carryDeadline"] = 0, h.at+1000
	held := h.createTake("part/0", "part", "0", part)
	install := maps.Clone(held)
	install["socket"], install["nativeInstalled"] = 0, true
	h.send("siege.install", install)
	if h.mechanic("siege")["installed"].([]any)[0] != false {
		t.Fatal("part installation bypassed Meksis")
	}
	// A simultaneous second carrier cannot take the same actual object.
	other := maps.Clone(held)
	other["player"] = "1"
	h.send("pickup.taken", other)
	if h.playerState("1")["held"] != nil {
		t.Fatal("two players owned one repair part")
	}
	release := maps.Clone(held)
	release["exhaustedUntil"] = h.at + 1000
	h.send("pickup.released", release)
	h.send("pickup.taken", held)
	if h.playerState("0")["held"] != nil {
		t.Fatal("exhausted carrier immediately picked the part back up")
	}
	other["carryDeadline"] = h.at + 1000
	h.send("pickup.taken", other)
	meksis := h.actor("meksis", "meksis", "")
	h.terminal(meksis)
	other["socket"], other["nativeInstalled"] = 1, true
	h.send("siege.install", other)
	if h.mechanic("siege")["installed"].([]any)[1] != false {
		t.Fatal("drive part fit an unrelated repair socket")
	}
	other["socket"] = 0
	h.send("siege.install", other)
	for socket := 1; socket < 3; socket++ {
		payload := maps.Clone(carrier)
		payload["part"], payload["carryDeadline"] = socket, h.at+1000
		item := h.createTake(fmt.Sprintf("part/%d", socket), "part", fmt.Sprint(socket+1), payload)
		item["socket"], item["nativeInstalled"] = socket, true
		h.send("siege.install", item)
	}
	if h.mechanic("siege")["stage"] != "operational" {
		t.Fatal("three distinct installed parts did not repair Siege Engine")
	}
	h.send("siege.departed", map[string]any{"nativeFinalWallCrossing": true})
	h.send("phase.exited", map[string]any{"phase": "horizon"})
	h.requirePhase("horizon-trench")
}

func (h *roiRaidHarness) cannonCharge(id, owner string) map[string]any {
	h.t.Helper()
	captain := h.actor("captain/"+id, "cannon-captain", "arc")
	h.terminal(captain)
	cannon := h.createTake("cannon/"+id, "cannon", "0", captain)
	servitor := h.actor("servitor/"+id, "servitor", "arc")
	terminal := maps.Clone(servitor)
	maps.Copy(terminal, cannon)
	terminal["actor"], terminal["actorGeneration"], terminal["kind"] = "servitor/"+id, 1, "servitor"
	terminal["weaponPickup"], terminal["weaponElement"] = cannon["pickup"], "arc"
	h.terminal(terminal)
	h.send("pickup.released", cannon)
	charge := h.createTake("charge/"+id, "charge", owner, servitor)
	return charge
}

func TestROIRaidCannonLockoutAndNoSyntheticServitorPickup(t *testing.T) {
	h := openROIRaid(t, "guard")
	captain := h.actor("captain", "cannon-captain", "solar")
	h.terminal(captain)
	cannon := h.createTake("cannon", "cannon", "0", captain)
	servitor := h.actor("servitor", "servitor", "arc")
	wrong := maps.Clone(servitor)
	maps.Copy(wrong, cannon)
	wrong["actor"], wrong["actorGeneration"] = "servitor", 1
	wrong["weaponPickup"], wrong["weaponElement"] = "cannon", "solar"
	h.terminal(wrong)
	h.createTake("invalid-charge", "charge", "1", servitor)
	if h.playerState("1")["held"] != nil {
		t.Fatal("unmatched cannon terminal fabricated a SIVA charge")
	}
	h.send("pickup.released", cannon)
	if got := h.playerState("0")["chargeLockoutUntil"].(float64); got <= float64(h.at) {
		t.Fatal("dropping a cannon did not apply personal charge lockout")
	}
	// Matching source terminal still requires its separate native pickup.
	servitor = h.actor("matched-servitor", "servitor", "solar")
	h.at += 31000
	h.send("pickup.taken", cannon)
	correct := maps.Clone(wrong)
	correct["actor"] = "matched-servitor"
	h.terminal(correct)
	if h.playerState("1")["held"] != nil {
		t.Fatal("boss or servitor kill synthesized a pickup")
	}
	h.createTake("real-charge", "charge", "1", servitor)
	if h.playerState("1")["held"] != "real-charge" {
		t.Fatal("separately witnessed current-life pickup was not usable")
	}
	h.createTake("duplicate-charge", "charge", "2", servitor)
	if h.playerState("2")["held"] != nil {
		t.Fatal("one servitor terminal produced two SIVA charges")
	}
}

func TestROIRaidAksisContainmentNeedsAllDistinctRoundTargets(t *testing.T) {
	h := openROIRaid(t, "guard")
	for round, count := range []int{2, 3, 7} {
		nodes := make([]int, count)
		for i := range nodes {
			nodes[i] = i
		}
		h.send("containment.targets", map[string]any{"round": round, "nodes": nodes})
		for node := range count {
			charge := h.cannonCharge(fmt.Sprintf("%d/%d", round, node), "1")
			charge["round"], charge["node"], charge["nativeImpact"] = round, node, true
			h.send("containment.node", charge)
		}
	}
	if h.mechanic("containment")["stage"] != "cleared" || h.snapshot().State["phaseCleared"] != true {
		t.Fatal("2/3/7 separately produced charge impacts did not clear containment")
	}
	if h.completed() {
		t.Fatal("Aksis containment phase was reported as the whole raid")
	}
}

func TestROIRaidAksisEmpowermentShiftsAndCompletionDeliverySurvivesFailure(t *testing.T) {
	h := openROIRaid(t, "guard-boss")
	h.observeNativeParty(6)
	boss := h.actor("aksis", "aksis", "")
	for i := range 3 {
		charge := h.cannonCharge(fmt.Sprint(i), "1")
		maps.Copy(charge, boss)
		charge["nativeImpact"] = true
		h.send("charge.impact", charge)
	}
	for stun := 1; stun <= 3; stun++ {
		assignment := h.mechanic("aksis")["empowermentAssignments"].(map[string]any)[fmt.Sprint(stun)].(map[string]any)
		h.send("aksis.empowered", map[string]any{"revision": stun, "players": assignment["players"], "nativePublished": true})
		h.send("aksis.teleport", map[string]any{"position": 2, "deadline": h.at + 1000})
		people := assignment["players"].([]any)
		stunner := people[0].(map[string]any)["id"].(string)
		outsider := "0"
		for _, person := range people {
			if person.(map[string]any)["id"] == outsider {
				outsider = "5"
			}
		}
		h.send("aksis.stun", map[string]any{"player": outsider, "playerLife": h.playerState(outsider)["life"], "position": 2, "nativeInteraction": true})
		if h.mechanic("aksis")["stage"] != "teleport" {
			t.Fatal("unempowered player stunned Aksis")
		}
		h.send("aksis.stun", map[string]any{"player": stunner, "playerLife": h.playerState(stunner)["life"], "position": 2, "nativeInteraction": true})
		if h.mechanic("aksis")["stage"] != "damage" {
			t.Fatal("current empowered player's native interaction did not stun")
		}
	}
	damage := maps.Clone(boss)
	damage["nativeDamage"], damage["health"] = true, .04
	h.send("boss.damage", damage)
	if h.mechanic("aksis")["stage"] != "final-stand" {
		t.Fatal("admitted health did not drive server-owned final stand")
	}
	h.terminal(boss)
	if !h.completed() {
		t.Fatal("qualified current Aksis final-stand terminal did not complete")
	}
	if err := h.run.Drain(t.Context(), func(game.Command) error { return errors.New("failed whole write") }); err == nil {
		t.Fatal("failed publication was discarded")
	}
	h.reopen()
	if h.commandCount("activity.complete", "wrath-of-the-machine") != 1 || h.commandCount("activity.results", "wrath-of-the-machine") != 0 {
		t.Fatal("reopen did not retain the completion while Results awaited the countdown")
	}
	for range 2 {
		if err := h.run.Dispatch(t.Context(), game.Event{ID: "results-countdown", Type: "mission.countdown.elapsed"}); err != nil {
			t.Fatal(err)
		}
	}
	if h.commandCount("activity.complete", "wrath-of-the-machine") != 1 || h.commandCount("activity.results", "wrath-of-the-machine") != 1 {
		t.Fatal("reopen did not deliver original once-only completion and results")
	}
	h.terminal(boss)
	if h.commandCount("activity.complete", "wrath-of-the-machine") != 1 {
		t.Fatal("duplicate native terminal repeated completion")
	}
}

func TestROIRaidWipeInvalidatesOldGenerationHandsAndLateReports(t *testing.T) {
	h := openROIRaid(t, "guard-boss")
	before := h.snapshot().State["sceneEpoch"]
	h.send("wipe", map[string]any{"qualifiedPartyWipe": true})
	h.send("checkpoint.retry", map[string]any{"phase": "guard-boss", "epoch": 2, "nativeReloadReady": true})
	if h.snapshot().State["sceneEpoch"] == before || h.playerState("0")["alive"] != false {
		t.Fatal("retry reused a player's pre-wipe native life")
	}
	h.send("aksis.empowered", map[string]any{"epoch": 1, "revision": 1, "players": []string{"0", "1", "2"}})
	if h.mechanic("aksis")["empowermentRevision"] != float64(0) {
		t.Fatal("stale pre-wipe report changed current empowerment")
	}
	h.send("player.present", map[string]any{"player": "0", "playerLife": 1})
	if h.playerState("0")["alive"] != false {
		t.Fatal("old native life survived reset")
	}
	if h.completed() || h.commandCount("activity.complete", "wrath-of-the-machine") != 0 {
		t.Fatal("wipe or retry manufactured raid completion")
	}
}
