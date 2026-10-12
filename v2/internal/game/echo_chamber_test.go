package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestEchoChamberChargeGatesRequireCurrentNativeDepositAcknowledgement(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.EchoChamberDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		data["sequence"] = serial
		data["atUnixMilli"] = 1700000000000 + serial
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase=%v, want%s", got, want)
		}
	}
	clear := func(names ...string) {
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	deposit := func(name string, generation, revision int, forced bool) {
		send("strike.object", map[string]any{"name": name, "generation": generation, "authorityGeneration": 2,
			"hasLiveEntity": true, "authorityInteractionRevision": 3, "authorityInteractionActive": forced,
			"interactionRevision": revision, "interactionActive": true})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "campus"})
	deposit("southern_deposit_0", 2, 3, false)
	phase("guards")
	clear("sq_charge_guard[0]", "sq_charge_guard[1]")
	phase("southern_charge")
	deposit("southern_deposit_1", 2, 3, false)
	deposit("southern_deposit_0", 1, 3, false)
	deposit("southern_deposit_0", 2, 2, false)
	deposit("southern_deposit_0", 2, 3, true)
	if runtime.Snapshot().State["southernGate"] != float64(0) {
		t.Fatal("unearned deposit opened the first barrier")
	}
	// The transport arms a deposit only for the exact current native parent.
	// Its revision remains the script's contract even if delivery detaches first.
	send("strike.object", map[string]any{"name": "southern_deposit_0_carry", "generation": 2, "authorityGeneration": 2,
		"hasLiveEntity": true, "hasParent": true, "parentCharacterKey": "2000000011f35ec8", "parentIsSelectedCharacter": true,
		"parentPlayerSensor": map[string]any{"registry": 0x4786c0e0, "family": 12, "index": 5}})
	send("strike.object", map[string]any{"name": "southern_deposit_0_carry", "generation": 2, "authorityGeneration": 2,
		"hasLiveEntity": true, "hasParent": false, "parentCharacterKey": "0000000000000000", "parentIsSelectedCharacter": false})
	deposit("southern_deposit_0", 2, 3, false)
	deposit("southern_deposit_0", 2, 3, false)
	if runtime.Snapshot().State["southernGate"] != float64(1) {
		t.Fatal("deposit was lost or counted twice")
	}
	deposit("southern_deposit_1", 2, 3, false)
	deposit("southern_deposit_2", 2, 3, false)
	phase("travel")
	send("strike.scene.ready", map[string]any{"id": "steps"})
	phase("north_charge")
	deposit("north_deposit", 2, 3, false)
	send("strike.scene.ready", map[string]any{"id": "tracker"})
	phase("arena")
	send("strike.actor.killed", map[string]any{"name": "restorative_mind", "authorityGeneration": 2, "killed": true})
	phase("arena")
	clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	phase("initial_charge")
	deposit("initial_deposit", 2, 3, false)
	phase("boss")
	send("strike.actor.killed", map[string]any{"name": "restorative_mind", "authorityGeneration": 2,
		"killed": true, "requiresDeathWitness": true})
	phase("boss")
	send("strike.actor", map[string]any{"name": "restorative_mind", "authorityGeneration": 2,
		"generation": 2, "retired": true, "bodyVitality": 0})
	phase("boss")
	send("strike.actor", map[string]any{"name": "restorative_mind", "authorityGeneration": 2,
		"generation": 2, "retired": false, "bodyVitality": 0})
	phase("mission_complete")
	completed := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "activity.complete" {
			completed++
		}
	}
	if completed != 1 {
		t.Fatalf("completion count%d", completed)
	}
}
