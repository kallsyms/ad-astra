package bap

import (
	"encoding/binary"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Establish only offline earned policy facts, then the tests below send the
// independent complete native actor lifecycle through actual production Input.
func gardensSpireEarnPrimus(t *testing.T, policy *earnedCheckpointTrial) {
	t.Helper()
	policy.send("strike.scene.ready", map[string]any{"id": "rubicon"})
	policy.send("strike.trigger", map[string]any{"name": "rubicon"})
	policy.send("strike.scene.ready", map[string]any{"id": "mesa"})
	policy.send("strike.trigger", map[string]any{"name": "mesa"})
	policy.send("strike.interaction", map[string]any{"name": "tower"})
	policy.send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	policy.send("strike.trigger", map[string]any{"name": "gatehouse"})
	policy.send("strike.trigger", map[string]any{"name": "wall"})
	for _, name := range []string{"wave1-psion1", "wave1-psion2", "wave1-leg1", "wave1-leg2"} {
		policy.send("strike.actor", map[string]any{"name": name, "generation": 1,
			"authorityGeneration": 1, "bodyVitality": 15, "retired": false})
		baseline := policy.serial
		policy.send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1,
			"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true,
			"terminalSerial": 1000 + baseline, "currentLifetimeSequence": baseline})
		policy.send("strike.actor", map[string]any{"name": name, "generation": 1,
			"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	}
	clear := func(id string) {
		for _, group := range gardensSpireCohorts[id].Groups {
			positive := false
			for _, count := range group.Counts {
				positive = positive || count > 0
			}
			if positive {
				policy.send("strike.squad", map[string]any{"name": group.Name, "generation": 1,
					"authorityGeneration": 1, "quota": group.Counts, "consumedByTemplate": group.Counts})
			}
		}
	}
	clear("ambush-1")
	clear("ambush-2")
	clear("ambush-3")
	policy.send("strike.interaction", map[string]any{"name": "gate"})
	policy.send("strike.scene.ready", map[string]any{"id": "warbase"})
	policy.send("strike.trigger", map[string]any{"name": "warbase"})
	policy.send("strike.trigger", map[string]any{"name": "preboss"})
	clear("preboss")
	policy.send("strike.trigger", map[string]any{"name": "ascend"})
	policy.send("strike.interaction", map[string]any{"name": "wake"})
}

// The ordinary one-shot fixture supplies an independent complete native getter
// and incident layout. Keys/identities below explicitly encode197 test values;
// these are offline Input tests, not a historical197 gameplay capture.
func gardensSpirePrimusInputTrial(t *testing.T) (*actorCohortTrial, actorLifecycleCase, StorySensorKey) {
	t.Helper()
	fixture := loadActorLifecycleFixture(t)
	var captured actorLifecycleCase
	for _, candidate := range fixture.Cases {
		if candidate.Name == "gate-knight" {
			captured = candidate
		}
	}
	if captured.Name == "" || captured.PriorIntermediate {
		t.Fatal("independent full-health ordinary lifecycle fixture is absent")
	}
	definition, spec := gardensSpireDefinition(), gardensSpireSpec()
	policy := newEarnedCheckpointTrial(t, definition, spec)
	gardensSpireEarnPrimus(t, policy)
	if state := policy.runtime.Snapshot().State; state["phase"] != "primus" || state["completed"] == true {
		t.Fatal("production policy fixture did not retain only the unearned primus", state)
	}
	// The preceding policy events construct the test's earned starting state;
	// they are not native transport inputs. Consume only that offline setup
	// outbox before constructing this fresh actor's actual Input/write trial.
	if err := policy.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	old := newActorLifecycleTrial(t, captured)
	core := old.session.selectedCore
	key := StorySensorKey{gardensSpireWarbase, 2, 26}
	binding := policy.scenes[224].bindings[key]
	if binding.ID != "primus" || !binding.RequireDeathWitness || binding.MemberNameHash != 0x5cfe4c22 || binding.CombatantHash != 0x3b95390b {
		t.Fatal("actual resolved197 primus binding differs from the source fixture")
	}
	core.Catalog, core.Selection, core.Definition = definition.Catalog, marsGardensSpireActivity, definition.Global
	scene, err := destinationPackageScene(definition.Catalog, 224)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core.Admission = &layout
	core.Join.ServiceToken = 197001
	binary.BigEndian.PutUint64(old.session.serviceToken[:], core.Join.ServiceToken)
	core.MissionAuthority = nil
	if err := definition.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	core.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
	playerRequest := startupPlayerSensorRequest(t, SelectedAccountRequest{}, core.primaryPlayerSensorKey(), 28, 1, true, true)
	player, err := DecodeStorySense(playerRequest.Body)
	if err != nil || len(player.Records) != 1 {
		t.Fatal("encoded current197 player", err)
	}
	core.Senses = map[StorySensorKey]StorySenseRecord{core.primaryPlayerSensorKey(): player.Records[0]}
	old.activity.kind, old.activity.selection, old.activity.game = definition.Kind, marsGardensSpireActivity, policy.runtime
	old.activity.policy = &definition
	old.session.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, old.session)
	old.session.restorationWire().current = &bubbleReference{Index: 224, Ordinal: 28}
	// This test begins inside admitted combat. The newly reconstructed roar
	// now projects through the normal finite-presentation guard as well, so
	// supply its omitted current player/gameplay-clock boundary explicitly.
	admitStrikePresentationSceneForTest(t, old.session)
	trial := &actorCohortTrial{activity: old.activity, primary: old.session, scene: policy.scenes[224],
		scenes: policy.scenes, keys: []StorySensorKey{key}}
	return trial, captured, old.key
}

func TestGardensSpireActualInputAcceptsSparseAndFullHealthPrimusOneShot(t *testing.T) {
	t.Parallel()
	for _, fullBody := range []bool{false, true} {
		t.Run(map[bool]string{false: "native_sparse", true: "encoded_BODY15"}[fullBody], func(t *testing.T) {
			trial, captured, source := gardensSpirePrimusInputTrial(t)
			var override *uint64
			if fullBody {
				override = resourcePointer(uint64(15))
			}
			trial.nativeSenseBody(t, actorLifecycleRequest(t, captured.Initial).Body, source, 10, override, trial.keys...)
			trial.nativeSense(t, actorLifecycleRequest(t, captured.Before).Body, source, 11, trial.keys...)
			before := trial.activity.game.Snapshot().State["actors"].(map[string]any)["primus"].(map[string]any)
			if before["boundWitness"] == true || fullBody && before["bodyVitality"] != float64(15) {
				t.Fatal("ordinary primus fixture invented intermediate damage", before)
			}
			terminal := gardensSpireEncodedPrimusTerminal(t, captured, 0x5cfe4c22)
			trial.input(t, terminal)
			trial.input(t, terminal)
			if trial.activity.game.Snapshot().State["phase"] != "primus" {
				t.Fatal("terminal exposed Claim the Eye before newer current-life retirement")
			}
			trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 12, trial.keys...)
			state := trial.activity.game.Snapshot().State
			actor := state["actors"].(map[string]any)["primus"].(map[string]any)
			if state["phase"] != "claim" || state["completed"] == true || actor["boundWitness"] == true || actor["killTerminalSequence"] != float64(11) {
				t.Fatal("actual normal input lost one-shot death or completed without Claim the Eye", state)
			}
		})
	}
}

func TestGardensSpireActualPrimusInputRejectsUnboundZeroForeignMemberAndStaleGeneration(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"first_zero", "foreign_member", "stale_generation"} {
		t.Run(name, func(t *testing.T) {
			trial, captured, source := gardensSpirePrimusInputTrial(t)
			if name == "first_zero" {
				trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 10, trial.keys...)
			} else {
				trial.nativeSenseBody(t, actorLifecycleRequest(t, captured.Initial).Body, source, 10, resourcePointer(uint64(15)), trial.keys...)
				trial.nativeSense(t, actorLifecycleRequest(t, captured.Before).Body, source, 11, trial.keys...)
			}
			member := uint32(0x5cfe4c22)
			if name == "foreign_member" {
				member++
			} else if name == "stale_generation" {
				trial.primary.selectedCore.MissionAuthority[trial.keys[0]] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(2))}
			}
			trial.input(t, gardensSpireEncodedPrimusTerminal(t, captured, member))
			trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 12, trial.keys...)
			if state := trial.activity.game.Snapshot().State; state["phase"] != "primus" || state["clearedActors"].(map[string]any)["primus"] == true {
				t.Fatal("unqualified input acquired a source/current-life primus terminal", state)
			}
		})
	}
}

func gardensSpireEncodedPrimusTerminal(t *testing.T, captured actorLifecycleCase, memberHash uint32) SelectedAccountRequest {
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
	writeField(combatantOffset, 0x3b95390b)
	writeField(memberOffset, memberHash)
	updated, err := DecodeCombatIncident(incident)
	if err != nil || *updated.Victim.Identity.CombatantNameHash != 0x3b95390b || *updated.Victim.Unknown10 != memberHash {
		t.Fatal("encoded source-qualified victim fields failed complete independent decoding", err)
	}
	report.Victim.Identity.CombatantNameHash = resourcePointer(uint32(0x3b95390b))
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
