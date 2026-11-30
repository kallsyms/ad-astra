package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// A domain-only permutation placed a tank terminal scoped to Hold/epoch1
// before Hold admission. Exercise the actual adapter with the independent
// original tank incident: a settled receiver reconciles its scene first, while
// an unsettled receiver cannot supply a current-scoped accepted terminal.
func TestOfflineExplorationTankTerminalCannotPrecedeItsAdmittedScene(t *testing.T) {
	t.Parallel()
	fixture := loadTankDestructionFixture(t)
	request := tankFixtureRequest(t, fixture, 5)
	scenes, err := shieldBrothersSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	_, _, player := loadAuthoredTriggerReportFixture(t)
	player.PlayerState.Core.ContentOrdinal = 12
	definition := game.Definition{Activity: "offline-producer-order", Source: game.AuthoredStrikeScript(`(function(ctx) {
        ctx.on("activity.created", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            ctx.state.accepted = [];
        });
        ctx.on("strike.scene.ready", function(event) {
            AuthoredStrikeCommon.enterScene(ctx.state, event.id);
            ctx.state.accepted.push("scene.ready:" + event.id);
        });
        ctx.on("strike.actor.destroyed", function(event) {
            if (AuthoredStrikeCommon.accept(ctx.state, event))
                ctx.state.accepted.push("actor.destroyed:" + event.name);
        });
    })`)}
	for _, ready := range []bool{false, true} {
		t.Run(map[bool]string{false: "unsettled", true: "settled"}[ready], func(t *testing.T) {
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: "shield-brothers", Role: SelectedAccountPrimaryStream,
				ClientSceneInitialized: true, Published: true, Story: &storyMissionState{Started: ready},
				Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 0x2000000011f35ec8}},
				MissionAuthority: map[StorySensorKey]missionSensorState{{shieldHold, 2, 29}: ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}},
			}
			core.Senses = map[StorySensorKey]StorySenseRecord{core.primaryPlayerSensorKey(): player}
			session := &Session{selectedCoreOwned: true, selectedCore: core, restorationSocket: 1, resourceJoinGeneration: 1}
			session.restorationWire().current = &bubbleReference{Index: 96, Ordinal: 0}
			session.restorationWire().purgeReceived = true
			session.restorationWire().active = true
			activity := &activityInstance{kind: definition.Activity, game: runtime, sockets: [4]*Session{session}}
			if err := activity.authoredStrikeInput(t.Context(), session, request, scenes); err != nil {
				t.Fatal(err)
			}
			state := runtime.Snapshot().State
			want := []any{}
			if ready {
				want = []any{"scene.ready:hold", "actor.destroyed:tank"}
			}
			if !reflect.DeepEqual(state["accepted"], want) {
				t.Fatal("current-scoped terminal bypassed actual scene producer", state)
			}
		})
	}
}

// The same invalid permutation then injected named-brother quest kills into a
// cold Narthex while Tank was unfinished. The real constructor and producer
// exclude those events independently of JavaScript phase/name checks.
func TestOfflineExplorationColdShieldBossesCannotProduceQuestKills(t *testing.T) {
	t.Parallel()
	spec := shieldBrothersVariantSpec(true)
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene(spec.Catalog, 80)
	if err != nil {
		t.Fatal(err)
	}
	annotations, commands, err := shieldBrothersInitialize(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: spec.Catalog, Role: SelectedAccountPrimaryStream}
	if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
		t.Fatal(err)
	}
	for _, combatant := range []uint32{shieldMeleeCombatant, shieldMortarCombatant} {
		if _, _, admitted := authoredStrikeQuestCombatant(scenes[80], core.MissionAuthority, nil, combatant); admitted {
			t.Fatal("cold disabled brother became a quest kill producer", combatant)
		}
	}
	population, err := shieldBrothersPopulation("melee", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range population {
		if command.State == nil {
			continue
		}
		key, err := command.sensorKey(spec.Catalog)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
			t.Fatal(err)
		}
	}
	actor, generation, admitted := authoredStrikeQuestCombatant(scenes[80], core.MissionAuthority, nil, shieldMeleeCombatant)
	if !admitted || actor.ID != "melee" || generation == 0 {
		t.Fatal("positive current boss producer control was ineffective", actor, generation, admitted)
	}
	if _, _, admitted := authoredStrikeQuestCombatant(scenes[80], core.MissionAuthority, nil, shieldMortarCombatant); admitted {
		t.Fatal("unstarted other brother borrowed the first brother's allocation")
	}
}
