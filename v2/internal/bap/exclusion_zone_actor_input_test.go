package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The native one-shot Knight supplies complete independent getter/incident
// layouts. This fixture explicitly encodes Bracus's source key/identities and
// BODY15; it is neither a native193 capture nor a mission-completion stimulus.
func exclusionZoneSingletonInputTrial(t *testing.T) (*actorCohortTrial, actorLifecycleCase, StorySensorKey) {
	t.Helper()
	fixture := loadActorLifecycleFixture(t)
	var captured actorLifecycleCase
	for _, candidate := range fixture.Cases {
		if candidate.Name == "gate-knight" {
			captured = candidate
		}
	}
	if captured.Name == "" || captured.PriorIntermediate {
		t.Fatal("independent ordinary one-shot lifecycle fixture is missing")
	}
	old := newActorLifecycleTrial(t, captured)
	core := old.session.selectedCore
	definition := exclusionZoneDefinition()
	scenes, err := exclusionZoneSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{exclusionZoneCheckpoint, 2, 15}
	binding := scenes[24].bindings[key]
	if !binding.RequireDeathWitness || binding.MemberNameHash != 0x5cfe4c22 || binding.CombatantHash != 0x4bec41ac {
		t.Fatal("singleton fixture is not the actual source-qualified Bracus binding")
	}
	policy := game.Definition{Activity: "exclusion-zone-singleton-input-test", Source: game.AuthoredStrikeScript(`(function(ctx) {
    function check() { if (AuthoredStrikeCommon.actorDead(ctx.state, "bracus")) ctx.state.cleared = true; }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        AuthoredStrikeCommon.enterScene(ctx.state, "checkpoint");
        ctx.state.cleared = false;
    });
    ctx.on("strike.actor", function(event) { AuthoredStrikeCommon.observeActor(ctx.state, event); check(); });
    ctx.on("strike.actor.killed", function(event) { AuthoredStrikeCommon.observeKill(ctx.state, event); check(); });
})`)}
	runtime, err := game.OpenDefinition(t.Context(), t.Name()+"-bracus", "isolated-owned-fixture", policy, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	core.Catalog, core.Selection, core.Definition = definition.Catalog, marsExclusionZoneActivity, definition.Global
	core.MissionAuthority = map[StorySensorKey]missionSensorState{key: ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}}
	old.activity.kind, old.activity.selection, old.activity.game = definition.Kind, marsExclusionZoneActivity, runtime
	old.activity.policy = &definition
	trial := &actorCohortTrial{activity: old.activity, primary: old.session, scene: scenes[24], scenes: scenes, keys: []StorySensorKey{key}}
	return trial, captured, old.key
}

func exclusionZoneEncodedTerminal(t *testing.T, captured actorLifecycleCase, memberHash uint32) SelectedAccountRequest {
	t.Helper()
	request := actorLifecycleRequest(t, captured.Terminal)
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) || report.Victim.Identity.CombatantNameHash == nil || report.Victim.Unknown10 == nil {
		t.Fatal("independent terminal is not an owned ordinary fixed actor kill", err)
	}
	// Locate only the victim's two optional fields in the decoded80800986 /
	// 80803020 prefix. The same hash also occurs in the native terminal tail;
	// replacing every matching bit string would alter unrelated evidence.
	reader := newBubbleReader(incident.Payload)
	readCombatContext(reader)
	readCombatActor(reader)
	reader.u(3) // Victim identity flags.
	if !reader.bit() {
		t.Fatal("captured victim has no combatant identity field")
	}
	combatantOffset := reader.Position
	if uint32(reader.u(32)) != *report.Victim.Identity.CombatantNameHash {
		t.Fatal("victim combatant field span disagrees with the independent decoder")
	}
	reader.u(3)
	reader.u(2)
	reader.u(6)
	reader.u(2)
	if reader.bit() { // Optional native+0c precedes the member identity.
		reader.u(32)
	}
	if !reader.bit() {
		t.Fatal("captured victim has no member identity field")
	}
	memberOffset := reader.Position
	if uint32(reader.u(32)) != *report.Victim.Unknown10 || reader.err != nil {
		t.Fatal("victim member field span disagrees with the independent decoder", reader.err)
	}
	writeField := func(offset int, value uint32) {
		for index := 0; index < 32; index++ {
			bit := offset + index
			mask := byte(1 << (7 - bit%8))
			incident.Payload[bit/8] &^= mask
			if value&(1<<uint(31-index)) != 0 {
				incident.Payload[bit/8] |= mask
			}
		}
	}
	writeField(combatantOffset, 0x4bec41ac)
	writeField(memberOffset, memberHash)
	updated, err := DecodeCombatIncident(incident)
	if err != nil || *updated.Victim.Identity.CombatantNameHash != 0x4bec41ac || *updated.Victim.Unknown10 != memberHash {
		t.Fatal("encoded source-qualified victim fields failed complete independent decoding", err)
	}
	report.Victim.Identity.CombatantNameHash = resourcePointer(uint32(0x4bec41ac))
	report.Victim.Unknown10 = resourcePointer(memberHash)
	if !reflect.DeepEqual(report, updated) {
		t.Fatal("victim identity encoding changed another captured combat field")
	}
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return SelectedAccountRequest{Kind: SAIncident, Body: raw}
}

func TestExclusionZoneActualInputAcceptsSparseAndFullHealthSingletonOneShot(t *testing.T) {
	t.Parallel()
	for _, fullBody := range []bool{false, true} {
		t.Run(map[bool]string{false: "captured_sparse", true: "encoded_BODY15"}[fullBody], func(t *testing.T) {
			trial, captured, source := exclusionZoneSingletonInputTrial(t)
			var override *uint64
			if fullBody {
				override = resourcePointer(uint64(15))
			}
			trial.nativeSenseBody(t, actorLifecycleRequest(t, captured.Initial).Body, source, 10, override, trial.keys...)
			trial.nativeSense(t, actorLifecycleRequest(t, captured.Before).Body, source, 11, trial.keys...)
			before := trial.activity.game.Snapshot().State["actors"].(map[string]any)["bracus"].(map[string]any)
			if before["boundWitness"] == true || fullBody && before["bodyVitality"] != float64(15) {
				t.Fatal("ordinary one-shot precondition invented intermediate damage", before)
			}
			terminal := exclusionZoneEncodedTerminal(t, captured, 0x5cfe4c22)
			trial.input(t, terminal)
			trial.input(t, terminal)
			if trial.activity.game.Snapshot().State["cleared"] == true {
				t.Fatal("terminal completed before a newer current-generation retiredzero getter")
			}
			trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 12, trial.keys...)
			state := trial.activity.game.Snapshot().State
			actor := state["actors"].(map[string]any)["bracus"].(map[string]any)
			if state["cleared"] != true || actor["boundWitness"] == true || actor["killTerminalSequence"] != float64(11) {
				t.Fatal("actual singleton input requires predamage or lost its ordinary terminal sequence", actor)
			}
		})
	}
}

func TestExclusionZoneSingletonInputRejectsUnboundZeroAndForeignMember(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"first_zero", "foreign_member", "stale_generation"} {
		t.Run(name, func(t *testing.T) {
			trial, captured, source := exclusionZoneSingletonInputTrial(t)
			if name == "first_zero" {
				trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 10, trial.keys...)
			} else {
				trial.nativeSenseBody(t, actorLifecycleRequest(t, captured.Initial).Body, source, 10, resourcePointer(uint64(15)), trial.keys...)
				trial.nativeSense(t, actorLifecycleRequest(t, captured.Before).Body, source, 11, trial.keys...)
			}
			memberHash := uint32(0x5cfe4c22)
			if name == "foreign_member" {
				memberHash++
			} else if name == "stale_generation" {
				trial.primary.selectedCore.MissionAuthority[trial.keys[0]] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(2))}
			}
			trial.input(t, exclusionZoneEncodedTerminal(t, captured, memberHash))
			trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 12, trial.keys...)
			if trial.activity.game.Snapshot().State["cleared"] == true {
				t.Fatal("unqualified singleton terminal acquired current actor death proof")
			}
		})
	}
}
