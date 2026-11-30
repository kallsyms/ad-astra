package bap

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestAuthoredStrikeFixedBindingsRequireDeathWitness(t *testing.T) {
	t.Parallel()
	specs := authoredStrikeSpecsForBindingTests()
	specs = append(specs, sunlessCellVariantSpec(true), shieldBrothersVariantSpec(true), takenUndyingMindPolicy(true).spec())
	fixedActors, questSquads := 0, 0
	for _, spec := range specs {
		scenes, err := spec.resolve()
		if err != nil {
			t.Fatalf("%s: %v", spec.Catalog, err)
		}
		for _, scene := range scenes {
			for key, binding := range scene.bindings {
				if binding.Family == 2 && binding.CombatantHash != 0 {
					fixedActors++
					if !binding.RequireDeathWitness || binding.MemberNameHash == 0 {
						t.Errorf("%s/%s/%s admits a terminal incident without its native death getter", spec.Catalog, scene.ID, binding.ID)
					}
				}
				if binding.Family != 1 || binding.QuestCombatantHash == 0 {
					continue
				}
				questSquads++
				demand := missionRoutedSquadState(SensorReference{binding.Registry, 3, 0}, 0, 0, []int16{1})
				demand.Generation = resourcePointer(uint32(7))
				authority := map[StorySensorKey]missionSensorState{key: demand}
				admitted, generation, found := authoredStrikeQuestCombatant(scene, authority, nil, binding.QuestCombatantHash)
				if !found || admitted.ID != binding.ID || generation != 7 || admitted.RequireDeathWitness {
					t.Errorf("%s/%s/%s lost squad terminal-plus-quota admission: %+v generation=%d found=%v", spec.Catalog, scene.ID, binding.ID, admitted, generation, found)
				}
			}
		}
	}
	if fixedActors == 0 || questSquads == 0 {
		t.Fatalf("survey covered %d fixed actors and %d quest squads", fixedActors, questSquads)
	}
}

// Reuse an independently captured native terminal incident to exercise the
// actual adapter event producer. The test binding's combat and fixed member
// identities are changed to Crota's; its real Nexus controller resolves without an explicit
// RequireDeathWitness flag, as the affected unique-boss factories are authored.
func TestAuthoredStrikeInputRequiresCurrentBoundDeath(t *testing.T) {
	t.Parallel()
	frame := loadFixtureBAPFrameForTest(t, "captures/rpcs3/analysis/20261007-crota-review/crota-terminal-kill-feedback.jsonl", MsgSelectedAccountReq, 2698)
	request, err := ParseSelectedAccountRequest(frame.Payload)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	if !authoredStrikeFixedActorTerminal(incident, report) || authoredStrikeFixedActorCoalescedTerminal(incident, report) {
		t.Fatal("ordinary captured terminal acquired coalesced-retirement authority")
	}
	spec := authoredStrikeSpec{Catalog: "nexus", Scenes: []authoredStrikeScene{
		{ID: "ruins", Index: nexusRuinsScene, Bindings: []authoredStrikeBinding{
			{ID: "sekrion", Registry: nexusRegistry, Name: "ruins_phase.sq_boss__ultra_hydra", Family: 2, CombatantHash: crotasEndCrotaCombatant},
		}},
	}}
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	scene := scenes[nexusRuinsScene]
	var actor StorySensorKey
	for key := range scene.bindings {
		actor = key
	}
	binding := scene.bindings[actor]
	if binding.MemberNameHash != 0xa1c3e84c {
		t.Fatal("Nexus member differs from its raw authored roster", binding.MemberNameHash)
	}
	binding.MemberNameHash = 0x5cfe4c22 // Independently decoded Crota victim+10 in this capture.
	scene.bindings[actor] = binding
	definition := game.Definition{Activity: "fixed-actor-binding-test", Source: game.AuthoredStrikeScript(`(function(ctx) {
        function finish() {
            if (ctx.state.completed || !AuthoredStrikeCommon.actorDead(ctx.state, "sekrion")) return;
            ctx.state.completed = true;
            ctx.state.completions++;
        }
        ctx.on("activity.created", function() {
            AuthoredStrikeCommon.initialize(ctx.state);
            AuthoredStrikeCommon.enterScene(ctx.state, "ruins");
            ctx.state.completions = 0;
        });
        ctx.on("strike.actor", function(event) {
            AuthoredStrikeCommon.observeActor(ctx.state, event);
            finish();
        });
        ctx.on("strike.actor.killed", function(event) {
            AuthoredStrikeCommon.observeKill(ctx.state, event);
            finish();
        });
    })`)}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	demand := ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(7))}
	session := &Session{restorationSocket: 1, selectedCore: &selectedAccountCore{
		Catalog: "nexus", Role: SelectedAccountPrimaryStream, ClientSceneInitialized: true,
		Join:             SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 0x2000000011f35ec8}},
		MissionAuthority: map[StorySensorKey]missionSensorState{actor: demand},
	}}
	session.towerBubble.current = &bubbleReference{Index: nexusRuinsScene, Hash: 0x1234}
	session.towerBubble.purgeReceived = true
	activity := &activityInstance{kind: definition.Activity, game: runtime, sockets: [4]*Session{session}}
	sequence := uint32(0)
	sense := func(generation uint32, body uint8, retired bool) {
		t.Helper()
		sequence++
		retiredField := uint64(0)
		if retired {
			retiredField = 1
		}
		kind, data, accepted := authoredStrikeSenseData(StorySenseRecord{
			Sensor: actor, Sequence: sequence,
			NativeFields: map[int]uint64{0: uint64(generation), 8: uint64(body), 9: 15, 10: retiredField},
		}, demand)
		if !accepted || kind != "actor" {
			t.Fatal("native actor observation rejected before the script", kind)
		}
		state := runtime.Snapshot().State
		data["name"], data["scene"], data["epoch"], data["observationEpoch"] = "sekrion", state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("sense/%d", sequence), Type: "strike.actor", Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	terminal := func() {
		t.Helper()
		if err := activity.authoredStrikeInput(t.Context(), session, request, scenes); err != nil {
			t.Fatal(err)
		}
	}
	wantCompletions := func(want float64) {
		t.Helper()
		if got := runtime.Snapshot().State["completions"]; got != want {
			t.Fatalf("completed %v times, want %v", got, want)
		}
	}

	sense(7, 15, false) // Full vitality can be an unbound native default.
	terminal()
	wantCompletions(0)
	sense(6, 0, false) // A previous allocation's zero cannot corroborate the incident.
	wantCompletions(0)
	sense(7, 0, true) // Without a live bound witness, cleanup cannot prove death.
	wantCompletions(0)
	sense(7, 10, false) // A bound, positive actor still cannot complete after the terminal.
	wantCompletions(0)
	sense(7, 0, true) // Even a prior live witness cannot upgrade an ordinary terminal.
	wantCompletions(0)
	sense(7, 0, false)
	wantCompletions(1)
	terminal()
	sense(7, 0, false)
	wantCompletions(1)
}
