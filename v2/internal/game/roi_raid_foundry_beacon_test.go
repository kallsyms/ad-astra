package game_test

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func foundryBeaconObserve(h *roiRaidHarness, index, generation, sequence int, live, bound bool) {
	h.t.Helper()
	h.send("foundry.beacon.observed", map[string]any{
		"source": fmt.Sprintf("9248431d:4:%d", index), "beacon": index,
		"generation": generation, "sequence": sequence, "admission": strings.Repeat("a", 64),
		"join": "0000000000000001", "nativeObservation": true,
		"hasLiveEntity": live, "boundEntityPresent": bound, "hasParent": false,
	})
}

func foundryBeaconClock(h *roiRaidHarness, at int64) {
	h.t.Helper()
	h.at = at
	h.send("elapsed", map[string]any{"source": "raid-clock", "sequence": at, "atUnixMilli": at})
}

func foundryBeaconReplacementCommands(snapshot game.Snapshot) []game.Command {
	var replacements []game.Command
	for _, command := range snapshot.Pending {
		if command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "foundry-beacon-next-") {
			replacements = append(replacements, command)
		}
	}
	return replacements
}

func TestROIRaidFoundryNativeRetirementReplenishesWithoutPersonalCredit(t *testing.T) {
	h := openROIRaid(t, "foundry")
	opening := h.mechanic("foundry")["beaconOpening"].([]any)
	if len(opening) != 9 {
		t.Fatal("normal opening lost its multiple local offers", opening)
	}
	origin := int(opening[0].(float64))
	foundryBeaconObserve(h, origin, 1, 1, false, false)
	if len(foundryBeaconReplacementCommands(h.snapshot())) != 0 {
		t.Fatal("a cold zero manufactured a refill")
	}
	foundryBeaconObserve(h, origin, 1, 2, true, true)
	h.send("player.lost", map[string]any{"player": "0", "playerLife": 1})
	foundryBeaconObserve(h, origin, 1, 3, false, false)
	value := h.mechanic("foundry")
	retired := value["beaconRetired"].(map[string]any)[strconv.Itoa(origin)].(map[string]any)
	due := int64(retired["dueAt"].(float64))
	if due != int64(retired["at"].(float64))+15000 || len(foundryBeaconReplacementCommands(h.snapshot())) != 0 {
		t.Fatal("retirement ignored its disclosed refill cooldown", retired)
	}
	foundryBeaconObserve(h, origin, 1, 4, false, false)
	foundryBeaconObserve(h, origin, 2, 1, false, false)
	witness := h.mechanic("foundry")["nativeBeacons"].(map[string]any)[fmt.Sprintf("9248431d:4:%d", origin)].(map[string]any)
	if witness["generation"] != float64(1) || witness["retiredSequence"] != float64(3) {
		t.Fatal("a disabled or cold allocation overwrote the original native retirement", witness)
	}
	h.drain()
	foundryBeaconClock(h, due-1)
	if len(foundryBeaconReplacementCommands(h.snapshot())) != 0 {
		t.Fatal("clock granted an early refill")
	}
	foundryBeaconClock(h, due)
	pending := foundryBeaconReplacementCommands(h.snapshot())
	if len(pending) != 1 || pending[0].DeadlineUnixMilli != due {
		t.Fatal("one qualified retirement did not freeze one publication", pending)
	}
	value = h.mechanic("foundry")
	offers := value["beaconOffers"].(map[string]any)
	if len(offers) != 9 {
		t.Fatal("retirement lost a normal offer slot", offers)
	}
	rearmed, _ := offers[strconv.Itoa(origin)].(map[string]any)
	if rearmed["originGeneration"] != float64(1) || rearmed["originSequence"] != float64(3) ||
		rearmed["deadline"] != float64(due) {
		t.Fatal("same-site rearm lost its original native lifetime fence", rearmed)
	}
	for _, raw := range opening[1:] {
		if offers[strconv.Itoa(int(raw.(float64)))] == nil {
			t.Fatal("replacement removed an unrelated live offer", offers)
		}
	}
	failure := errors.New("intentional publication failure")
	if err := h.run.Drain(t.Context(), func(game.Command) error { return failure }); !errors.Is(err, failure) {
		t.Fatal("failed writer did not retain the outbox", err)
	}
	h.reopen()
	if got := foundryBeaconReplacementCommands(h.snapshot()); !reflect.DeepEqual(got, pending) {
		t.Fatal("reopen retargeted the frozen refill", got, pending)
	}
	for _, person := range h.snapshot().State["players"].(map[string]any) {
		if person.(map[string]any)["voltage"] != nil {
			t.Fatal("global refill assigned a personal charge")
		}
	}
	for _, quarter := range h.mechanic("foundry")["stations"].([]any) {
		if quarter != float64(0) {
			t.Fatal("global refill charged a spinner")
		}
	}
	if h.completed() {
		t.Fatal("refill completed the activity")
	}
}

func TestROIRaidFoundryConcurrentRetirementsKeepSeparateSlots(t *testing.T) {
	h := openROIRaid(t, "foundry")
	opening := h.mechanic("foundry")["beaconOpening"].([]any)
	retiredAt := h.at + 10
	for _, raw := range opening[:2] {
		index := int(raw.(float64))
		foundryBeaconObserve(h, index, 1, 1, true, true)
	}
	for _, raw := range opening[:2] {
		index := int(raw.(float64))
		h.at = retiredAt - 1
		foundryBeaconObserve(h, index, 1, 2, false, false)
	}
	foundryBeaconClock(h, retiredAt+15000)
	value := h.mechanic("foundry")
	if len(value["beaconOffers"].(map[string]any)) != 9 || len(foundryBeaconReplacementCommands(h.snapshot())) != 2 {
		t.Fatal("one due retirement swallowed another slot", value)
	}
	for _, raw := range opening[:2] {
		index := strconv.Itoa(int(raw.(float64)))
		offer, exists := value["beaconOffers"].(map[string]any)[index].(map[string]any)
		if !exists || offer["originGeneration"] != float64(1) || offer["originSequence"] != float64(2) {
			t.Fatal("a simultaneous rearm lost its own retirement fence", index, value)
		}
	}
}

func TestROIRaidFoundrySamePadRequiresFreshBoundLifetimeOnEveryReturn(t *testing.T) {
	h := openROIRaid(t, "foundry")
	index := int(h.mechanic("foundry")["beaconOpening"].([]any)[0].(float64))
	source := fmt.Sprintf("9248431d:4:%d", index)
	for generation := 1; generation <= 3; generation++ {
		foundryBeaconObserve(h, index, generation, 2, true, true)
		foundryBeaconObserve(h, index, generation, 3, false, false)
		value := h.mechanic("foundry")
		retired := value["beaconRetired"].(map[string]any)[strconv.Itoa(index)].(map[string]any)
		due := int64(retired["dueAt"].(float64))
		h.drain()
		foundryBeaconClock(h, due)
		foundryBeaconObserve(h, index, generation, 999, true, true)
		foundryBeaconObserve(h, index, generation, 1000, false, false)
		witness := h.mechanic("foundry")["nativeBeacons"].(map[string]any)[source].(map[string]any)
		if witness["retiredSequence"] != float64(3) || witness["generation"] != float64(generation) {
			t.Fatal("same-lifetime replay replaced the actual retirement", witness)
		}
		// Even the next generation must first show a requested bound live
		// object. A new-generation cold zero cannot supply another contact.
		foundryBeaconObserve(h, index, generation+1, 1, false, false)
		if len(h.mechanic("foundry")["beaconRetired"].(map[string]any)) != 0 {
			t.Fatal("cold rearm zero manufactured another retirement")
		}
		h.drain()
	}
	for _, quarter := range h.mechanic("foundry")["stations"].([]any) {
		if quarter != float64(0) {
			t.Fatal("repeated global native lifetimes granted personal station credit")
		}
	}
}

func TestROIRaidFoundryColdRearmRecoversSupplyOnlyOnce(t *testing.T) {
	for _, control := range []string{"cold", "late-positive", "wrong-load", "replacement-join", "replacement-connection", "wrong-generation", "opening-zero"} {
		t.Run(control, func(t *testing.T) {
			h := openROIRaid(t, "foundry")
			index := int(h.mechanic("foundry")["beaconOpening"].([]any)[0].(float64))
			site := strconv.Itoa(index)
			receiver := "original-test-connection"
			observe := func(generation, sequence, load int, join string, live bool) {
				h.send("foundry.beacon.observed", map[string]any{
					"source": "9248431d:4:" + site, "beacon": index, "generation": generation,
					"sequence": sequence, "admission": strings.Repeat("a", 64), "join": join,
					"nativeObservation": true, "receiver": receiver, "loadEpoch": load, "coldUnbound": !live,
					"hasLiveEntity": live, "boundEntityPresent": live, "hasParent": false,
				})
			}
			const originalJoin = "0000000000000001"
			offer := func() map[string]any {
				return h.mechanic("foundry")["beaconOffers"].(map[string]any)[site].(map[string]any)
			}
			if control == "opening-zero" {
				observe(1, 1, 0, originalJoin, false)
				foundryBeaconClock(h, h.at+30000)
				if len(foundryBeaconReplacementCommands(h.snapshot())) != 0 || offer()["recovery"] != nil {
					t.Fatal("cold opening manufactured an earned offer recovery")
				}
				return
			}
			observe(1, 1, 0, originalJoin, true)
			observe(1, 2, 0, originalJoin, false)
			retired := h.mechanic("foundry")["beaconRetired"].(map[string]any)[site].(map[string]any)
			foundryBeaconClock(h, int64(retired["dueAt"].(float64)))
			first := foundryBeaconReplacementCommands(h.snapshot())
			if len(first) != 1 || offer()["originSequence"] != float64(2) {
				t.Fatal("ordinary rearm lost original earned proof", first, offer())
			}
			h.drain()

			generation, load, join := 2, 0, originalJoin
			switch control {
			case "wrong-load":
				load = 1
			case "replacement-join":
				join = "0000000000000002"
			case "replacement-connection":
				receiver = "replacement-test-connection"
			case "wrong-generation":
				generation = 3
			}
			observe(generation, 3, load, join, false)
			due := h.at + 15000
			if control == "late-positive" {
				observe(2, 4, 0, originalJoin, true)
			}
			foundryBeaconClock(h, due-1)
			if len(foundryBeaconReplacementCommands(h.snapshot())) != 0 {
				t.Fatal("recovered supply before the full cold cooldown")
			}
			foundryBeaconClock(h, due)
			recovery := foundryBeaconReplacementCommands(h.snapshot())
			if control != "cold" {
				if len(recovery) != 0 || offer()["recovery"] != nil {
					t.Fatal("ineligible cold observation armed recovery", control, offer(), recovery)
				}
				return
			}
			if len(recovery) != 1 || recovery[0].DeadlineUnixMilli <= first[0].DeadlineUnixMilli ||
				recovery[0].Objective != first[0].Objective || offer()["originSequence"] != float64(2) {
				t.Fatal("did not freeze one recovery for the same earned pad", recovery, offer())
			}
			failure := errors.New("recovery write failed")
			if err := h.run.Drain(t.Context(), func(game.Command) error { return failure }); !errors.Is(err, failure) {
				t.Fatal("expected retained recovery outbox", err)
			}
			h.reopen()
			if pending := foundryBeaconReplacementCommands(h.snapshot()); !reflect.DeepEqual(pending, recovery) {
				t.Fatal("reopen changed the recovery publication", pending, recovery)
			}
			h.drain()
			observe(3, 4, 0, originalJoin, false)
			foundryBeaconClock(h, h.at+60000)
			value := h.mechanic("foundry")
			if len(foundryBeaconReplacementCommands(h.snapshot())) != 0 ||
				len(value["beaconRetired"].(map[string]any)) != 0 ||
				h.playerState("0")["voltage"] != nil ||
				!reflect.DeepEqual(value["stations"], []any{float64(0), float64(0), float64(0)}) {
				t.Fatal("cold recovery looped or granted gameplay credit", value)
			}
			observe(3, 5, 0, originalJoin, true)
			observe(3, 6, 0, originalJoin, false)
			earned := h.mechanic("foundry")["beaconRetired"].(map[string]any)[site].(map[string]any)
			if earned["generation"] != float64(3) || earned["sequence"] != float64(6) {
				t.Fatal("genuinely recovered life could not retire normally", earned)
			}
		})
	}
}
