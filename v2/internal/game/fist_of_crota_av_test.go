package game_test

import "testing"

func TestFistOfCrotaRitualLocalAdmissionPreservesLiveAcolytesAndSwordTerminal(t *testing.T) {
	run, send := fistCrotaTrial(t)
	send("strike.scene.ready", map[string]any{"id": "refinery"})
	monitor := func(changes map[string]any) {
		data := map[string]any{"name": "ritual_approach", "count": 1, "sequence": 10}
		for key, value := range changes {
			data[key] = value
		}
		send("strike.monitor", data)
	}
	for _, negative := range []map[string]any{
		{"scene": "blast"}, {"epoch": -1}, {"observationEpoch": -1},
		{"name": "pm_refinery"}, {"count": -1}, {"count": 0.5}, {"sequence": 0},
	} {
		monitor(negative)
		if run.Snapshot().State["phase"] != "ritual" {
			t.Fatal("unearned local ritual admission", negative)
		}
	}
	monitor(map[string]any{"count": 0})
	monitor(map[string]any{"sequence": 9})
	if run.Snapshot().State["phase"] != "ritual" {
		t.Fatal("old positive monitor replaced a newer empty observation")
	}
	monitor(map[string]any{"sequence": 11})
	state := run.Snapshot().State
	if state["phase"] != "blade" || state["ritualAdmitted"] != true || state["ritualCleared"] == true {
		t.Fatal("local approach did not preserve live Acolytes while releasing Blade", state)
	}
	monitor(map[string]any{"sequence": 12})
	fistCrotaActor(send, "blade", 1, 0, true, nil)
	fistCrotaKill(send, "blade", 1)
	if run.Snapshot().State["bladeDefeated"] == true {
		t.Fatal("approach permission replaced the native lifetime/death witness")
	}
	// A later complete cohort still retires its own finite supply, without
	// publishing a second Blade activation or fabricating a personal kill.
	fistCrotaClearRitual(send, map[string]any{"sequence": 20})
	count := 0
	for _, command := range run.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "blade" {
			count++
		}
	}
	if count != 1 || run.Snapshot().State["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("late cohort clear replayed Blade or invented kills", count)
	}
	fistCrotaActor(send, "blade", 2, 14, false, nil)
	fistCrotaKill(send, "blade", 2)
	fistCrotaActor(send, "blade", 3, 0, true, nil)
	if run.Snapshot().State["phase"] != "passage" {
		t.Fatal("qualified native Blade terminal no longer releases passage")
	}
}

func TestFistOfCrotaTunnelVoiceWaitsForEarnedTravelAndDoesNotReplay(t *testing.T) {
	run, send := fistCrotaTrial(t)
	send("strike.scene.ready", map[string]any{"id": "grotto"})
	send("strike.scene.ready", map[string]any{"id": "refinery"})
	fistCrotaClearRitual(send, nil)
	fistCrotaActor(send, "blade", 1, 14, false, nil)
	fistCrotaKill(send, "blade", 1)
	fistCrotaActor(send, "blade", 2, 0, true, nil)
	countVoice := func() int {
		count := 0
		for _, command := range run.Snapshot().Pending {
			if command.Type == "encounter.activate" && command.Objective == "presentation/grotto" {
				count++
			}
		}
		return count
	}
	if countVoice() != 0 || run.Snapshot().State["presentationGrottoPending"] != true {
		t.Fatal("Blade terminal still emitted the later tunnel warning")
	}
	send("strike.scene.ready", map[string]any{"id": "grotto", "epoch": -1})
	if countVoice() != 0 {
		t.Fatal("stale travel consumed the earned warning")
	}
	send("strike.scene.ready", map[string]any{"id": "grotto"})
	send("strike.scene.ready", map[string]any{"id": "grotto"})
	send("strike.observation.restarted", nil)
	send("strike.scene.ready", map[string]any{"id": "grotto"})
	if countVoice() != 1 || run.Snapshot().State["presentationGrottoPending"] != false {
		t.Fatal("earned travel warning was missing or duplicated", countVoice())
	}
}
