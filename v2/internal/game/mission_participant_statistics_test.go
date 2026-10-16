package game_test

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestMissionParticipantStatisticsAndCombatXPRemainPersonal(t *testing.T) {
	runtime, err := game.Open(t.Context(), t.Name(), "host/character", "dark-within", game.DarkWithinScript, nil)
	if err != nil {
		t.Fatal(err)
	}
	host := game.Event{ID: "host-admission/kill/00000001", Type: "combat.report", Data: map[string]any{
		"participant": "host/character", "kind": "kill", "primary": true, "precision": true, "xp": 35}}
	guest := game.Event{ID: "guest-admission/kill/00000001", Type: "combat.report", Data: map[string]any{
		"participant": "guest/character", "kind": "kill", "xp": 20}}
	death := game.Event{ID: "guest-admission/death/00000002", Type: "combat.death-statistics", Data: map[string]any{
		"participant": "guest/character", "kind": "death"}}
	attachedDeath := game.Event{ID: "guest-primary/death/00000002", Type: "combat.report", Data: map[string]any{
		"participant": "guest/character", "kind": "death", "statisticsRecorded": true}}
	for _, event := range []game.Event{host, guest, death, attachedDeath, death, guest, host, attachedDeath} {
		if err := runtime.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	state := runtime.Snapshot().State
	participants := state["participantStats"].(map[string]any)
	for owner, want := range map[string]map[string]any{
		"host/character":  {"kills": float64(1), "primary": float64(1), "precision": float64(1), "deaths": float64(0)},
		"guest/character": {"kills": float64(1), "primary": float64(0), "precision": float64(0), "deaths": float64(1)},
	} {
		if !reflect.DeepEqual(participants[owner], want) {
			t.Fatalf("%s statistics=%v want %v", owner, participants[owner], want)
		}
	}
	aggregate := state["stats"].(map[string]any)
	if aggregate["kills"] != float64(2) || aggregate["deaths"] != float64(1) {
		t.Fatal("shared gameplay counters lost a participant or counted duplicate deaths", aggregate)
	}
	xp := map[string]int32{}
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "activity.xp" {
			xp[command.Participant] += command.Amount
		}
	}
	if !reflect.DeepEqual(xp, map[string]int32{"host/character": 35, "guest/character": 20}) {
		t.Fatal("combat XP lost its personal source", xp)
	}
}

func TestMissionParticipantStatisticsRetainLegacySoloCounters(t *testing.T) {
	runtime, err := game.Open(t.Context(), t.Name(), "host/character", "dark-within", game.DarkWithinScript, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range []game.Event{
		{ID: "old-solo-kill", Type: "combat.report", Data: map[string]any{"kind": "kill", "primary": true}},
		{ID: "old-solo-kill2", Type: "combat.report", Data: map[string]any{"kind": "kill"}},
		{ID: "old-solo-kill3", Type: "combat.report", Data: map[string]any{"kind": "kill"}},
		{ID: "old-solo-kill4", Type: "combat.report", Data: map[string]any{"kind": "kill"}},
		{ID: "old-solo-kill5", Type: "combat.report", Data: map[string]any{"kind": "kill"}},
		{ID: "new-guest-kill", Type: "combat.report", Data: map[string]any{"participant": "guest/character", "kind": "kill"}},
	} {
		if err := runtime.Dispatch(t.Context(), event); err != nil {
			t.Fatal(err)
		}
	}
	state := runtime.Snapshot().State
	personal := state["participantStats"].(map[string]any)
	host, guest := personal["host/character"].(map[string]any), personal["guest/character"].(map[string]any)
	if host["kills"] != float64(5) || host["primary"] != float64(1) || guest["kills"] != float64(1) || guest["primary"] != float64(0) {
		t.Fatal("legacy migration copied aggregate counters to a later participant", personal)
	}
}
