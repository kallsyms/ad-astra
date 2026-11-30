package bap

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Exercise resolved adapter metadata instead of hand-authoring the death
// witness flag in a JavaScript-only test.
func TestDreadnaughtTerminalActorsRequireNativeDeathWitness(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name string
		spec authoredStrikeSpec
	}{
		{"sunless", sunlessCellSpec()},
		{"shield", shieldBrothersSpec()},
	} {
		t.Run(trial.name, func(t *testing.T) {
			scenes, err := trial.spec.resolve()
			if err != nil {
				t.Fatal(err)
			}
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", trial.spec.Definition(), nil)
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
				if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			clear := func(names ...string) {
				for _, name := range names {
					send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
				}
			}
			bindingFor := func(current int32, name string) resolvedStrikeBinding {
				t.Helper()
				for _, binding := range scenes[current].bindings {
					if binding.ID == name {
						return binding
					}
				}
				t.Fatalf("Current%d lacks actor %s", current, name)
				return resolvedStrikeBinding{}
			}
			sense := func(binding resolvedStrikeBinding, body uint64, retired bool) {
				t.Helper()
				retiredValue := uint64(0)
				if retired {
					retiredValue = 1
				}
				kind, data, accepted := authoredStrikeSenseData(StorySenseRecord{
					Sensor: binding.key, Sequence: uint32(serial + 1),
					NativeFields: map[int]uint64{0: 4, 8: body, 9: 0, 10: retiredValue},
				}, ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(4))})
				if !accepted || kind != "actor" {
					t.Fatal("native actor sense was not admitted")
				}
				data["name"] = binding.ID
				send("strike."+kind, data)
			}
			kill := func(current int32, binding resolvedStrikeBinding) {
				t.Helper()
				combatant, member := binding.CombatantHash, binding.MemberNameHash
				admitted, generation, found := authoredStrikeReportedActor(scenes[current], map[StorySensorKey]missionSensorState{
					binding.key: ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(4))},
				}, CombatActor{Identity: CombatActorIdentity{CombatantNameHash: &combatant}, Unknown10: &member})
				if !found || !admitted.RequireDeathWitness {
					t.Fatal("resolved terminal producer omitted the native death witness")
				}
				send("strike.actor.killed", map[string]any{"name": admitted.ID, "authorityGeneration": generation, "killed": true, "requiresDeathWitness": admitted.RequireDeathWitness})
			}
			send("activity.ready", nil)
			if trial.name == "sunless" {
				send("strike.scene.ready", map[string]any{"id": "founts"})
				clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
				send("strike.scene.ready", map[string]any{"id": "asylum"})
				for _, name := range []string{"rune_left", "rune_right"} {
					send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
				}
				clear("sq_terrace_left", "sq_terrace_right", "sq_suppress_left", "sq_suppress_right", "sq_stormers_weak", "sq_stormers_strong", "sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
				send("strike.scene.ready", map[string]any{"id": "crypts"})
				send("strike.trigger", map[string]any{"name": "descended"})
				boss := bindingFor(24, "darkblade")
				sense(boss, 15, false)
				kill(24, boss)
				sense(boss, 0, true)
				if runtime.Snapshot().State["completed"] == true {
					t.Fatal("healthy or retired boss completed Sunless")
				}
				sense(boss, 0, false)
				if runtime.Snapshot().State["completed"] != true {
					t.Fatal("terminal incident plus bound native zero did not complete Sunless")
				}
				return
			}
			send("strike.scene.ready", map[string]any{"id": "hold"})
			tank := bindingFor(96, "tank")
			sense(tank, 15, false)
			kill(96, tank)
			if runtime.Snapshot().State["tankComplete"] == true {
				t.Fatal("healthy tank opened the Hold")
			}
			sense(tank, 0, true)
			if runtime.Snapshot().State["tankComplete"] == true {
				t.Fatal("tank retirement without prior intermediate live vitality opened the Hold")
			}
			sense(tank, 0, false)
			if runtime.Snapshot().State["tankComplete"] != true {
				t.Fatal("terminal tank plus bound zero did not open the Hold")
			}
			send("strike.scene.ready", map[string]any{"id": "narthex"})
			clear("sq_psions01", "sq_phalanx01", "sq_legionary01")
			send("strike.object", map[string]any{"name": "scan", "generation": 3, "authorityGeneration": 3, "authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
			melee, mortar := bindingFor(80, "melee"), bindingFor(80, "mortar")
			sense(melee, 7, false)
			clear("sq_enforcers_lite01", "sq_legionary02")
			sense(mortar, 7, false)
			clear("sq_enforcers_heavy01", "sq_centurion01")
			for _, brother := range []resolvedStrikeBinding{melee, mortar} {
				sense(brother, 15, false)
				kill(80, brother)
				deaths := runtime.Snapshot().State["brotherDeaths"].(map[string]any)
				if deaths[brother.ID] == true {
					t.Fatalf("healthy %s brother counted as dead", brother.ID)
				}
				sense(brother, 0, true)
				deaths = runtime.Snapshot().State["brotherDeaths"].(map[string]any)
				if deaths[brother.ID] == true {
					t.Fatal("ordinary terminal with prior live vitality accepted retirement without the special native death producer")
				}
				sense(brother, 0, false)
			}
			if runtime.Snapshot().State["completed"] != true {
				t.Fatal("both terminal incidents plus bound zeros did not complete Shield")
			}
		})
	}
}
