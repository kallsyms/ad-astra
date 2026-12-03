package game_test

import "testing"

func TestROIRaidSourceFilteredEaterArrivalsDrainOnceAndRejoinNeedsEmptyWitness(t *testing.T) {
	h := openROIRaid(t, "foundry")
	for range 3 {
		for range 4 {
			h.send("foundry.voltage", map[string]any{"player": "0", "playerLife": 1})
		}
		h.send("foundry.deposit", map[string]any{"player": "0", "playerLife": 1, "station": 0})
	}
	station := func() any { return h.mechanic("foundry")["stations"].([]any)[0] }
	observe := func(source string, count int) {
		h.send("foundry.eaters.observed", map[string]any{"source": source, "station": 0, "count": count})
	}
	observe("native-owner-a", 1)
	if station() != float64(3) {
		t.Fatal("first occupied observation manufactured a new arrival")
	}
	observe("native-owner-a", 0)
	observe("native-owner-a", 2)
	if station() != float64(1) {
		t.Fatal("two new source-filtered arrivals did not drain two stored charges")
	}
	observe("native-owner-a", 2)
	observe("native-owner-a", 2)
	if station() != float64(1) {
		t.Fatal("stationary reports invented a drain cadence")
	}
	observe("native-owner-b", 2)
	observe("native-owner-b", 3)
	if station() != float64(1) {
		t.Fatal("replacement simulator borrowed its predecessor's empty witness")
	}
	observe("native-owner-b", 0)
	observe("native-owner-b", 1)
	if station() != float64(0) {
		t.Fatal("new simulator's qualified empty-to-occupied transition did not drain")
	}
}
