package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The ordinary one-shot fixture supplies an independent complete native getter
// and incident layout. Keys/identities below explicitly encode195 test values;
// these are offline Input tests, not a historical195 gameplay capture.
func buriedCityMajorInputTrial(t *testing.T) (*actorCohortTrial, actorLifecycleCase, StorySensorKey) {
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
	definition, spec := buriedCityDefinition(), buriedCitySpec()
	policy := newEarnedCheckpointTrial(t, definition, spec)
	policy.send("strike.scene.ready", map[string]any{"id": "hollows"})
	policy.send("strike.trigger", map[string]any{"name": "city"})
	policy.send("strike.trigger", map[string]any{"name": "signal"})
	policy.send("strike.interaction", map[string]any{"name": "feed"})
	policy.send("strike.scene.ready", map[string]any{"id": "atrium"})
	policy.send("strike.trigger", map[string]any{"name": "atrium-entry"})
	clear := func(id string) {
		for _, group := range buriedCityCohorts[id].Groups {
			policy.send("strike.squad", map[string]any{"name": group.Name, "generation": 1, "authorityGeneration": 1,
				"quota": group.Counts, "consumedByTemplate": group.Counts})
		}
	}
	clear("office")
	policy.send("strike.trigger", map[string]any{"name": "atrium-exit"})
	policy.send("strike.scene.ready", map[string]any{"id": "penthouse"})
	policy.send("strike.trigger", map[string]any{"name": "overwatch"})
	policy.send("strike.trigger", map[string]any{"name": "recon"})
	clear("room-1")
	policy.send("strike.trigger", map[string]any{"name": "room-2"})
	clear("room-2")
	policy.send("strike.trigger", map[string]any{"name": "room-3"})
	clear("wave-1")
	clear("wave-2")
	policy.send("strike.trigger", map[string]any{"name": "major-entry"})
	clear("wave-3")
	if state := policy.runtime.Snapshot().State; state["phase"] != "wave-3" || state["completed"] == true {
		t.Fatal("production policy fixture did not retain only the unearned major", state)
	}
	// The preceding policy events construct the test's earned starting state;
	// they are not native transport inputs. Consume only that offline setup
	// outbox before constructing this fresh actor's actual Input/write trial.
	if err := policy.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	old := newActorLifecycleTrial(t, captured)
	core := old.session.selectedCore
	key := StorySensorKey{buriedCityPenthouse, 2, 21}
	binding := policy.scenes[136].bindings[key]
	if binding.ID != "major" || !binding.RequireDeathWitness || binding.MemberNameHash != 0x1a40f1fa || binding.CombatantHash != 0x39b7aab6 {
		t.Fatal("actual resolved195 major binding differs from the source fixture")
	}
	core.Catalog, core.Selection, core.Definition = definition.Catalog, marsBuriedCityActivity, definition.Global
	scene, err := destinationPackageScene(definition.Catalog, 136)
	if err != nil {
		t.Fatal(err)
	}
	core.MissionAuthority = nil
	if err := definition.Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	core.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
	playerRequest := startupPlayerSensorRequest(t, SelectedAccountRequest{}, core.primaryPlayerSensorKey(), 17, 1, true, true)
	player, err := DecodeStorySense(playerRequest.Body)
	if err != nil || len(player.Records) != 1 {
		t.Fatal("encoded current195 player", err)
	}
	core.Senses = map[StorySensorKey]StorySenseRecord{core.primaryPlayerSensorKey(): player.Records[0]}
	old.activity.kind, old.activity.selection, old.activity.game = definition.Kind, marsBuriedCityActivity, policy.runtime
	old.activity.policy = &definition
	old.session.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, old.session)
	old.session.restorationWire().current = &bubbleReference{Index: 136, Ordinal: 17}
	// The newly earned machine line uses the normal admitted source scene.
	// This actor-only fixture must supply that production readiness boundary.
	core.Join.ServiceToken = 1951
	admitStrikePresentationSceneForTest(t, old.session)
	trial := &actorCohortTrial{activity: old.activity, primary: old.session, scene: policy.scenes[136],
		scenes: policy.scenes, keys: []StorySensorKey{key}}
	return trial, captured, old.key
}

func TestBuriedCityActualInputAcceptsSparseAndFullHealthMajorOneShot(t *testing.T) {
	t.Parallel()
	for _, fullBody := range []bool{false, true} {
		t.Run(map[bool]string{false: "native_sparse", true: "encoded_BODY15"}[fullBody], func(t *testing.T) {
			trial, captured, source := buriedCityMajorInputTrial(t)
			var override *uint64
			if fullBody {
				override = resourcePointer(uint64(15))
			}
			trial.nativeSenseBody(t, actorLifecycleRequest(t, captured.Initial).Body, source, 10, override, trial.keys...)
			trial.nativeSense(t, actorLifecycleRequest(t, captured.Before).Body, source, 11, trial.keys...)
			before := trial.activity.game.Snapshot().State["actors"].(map[string]any)["major"].(map[string]any)
			if before["boundWitness"] == true || fullBody && before["bodyVitality"] != float64(15) {
				t.Fatal("ordinary major fixture invented intermediate damage", before)
			}
			terminal := buriedCityEncodedMajorTerminal(t, captured, 0x1a40f1fa)
			trial.input(t, terminal)
			trial.input(t, terminal)
			if trial.activity.game.Snapshot().State["phase"] != "wave-3" {
				t.Fatal("terminal exposed the machine before newer current-life retirement")
			}
			trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 12, trial.keys...)
			state := trial.activity.game.Snapshot().State
			actor := state["actors"].(map[string]any)["major"].(map[string]any)
			if state["phase"] != "machine" || state["completed"] == true || actor["boundWitness"] == true || actor["killTerminalSequence"] != float64(11) {
				t.Fatal("actual normal input lost one-shot death or completed without the machine", state)
			}
		})
	}
}

func TestBuriedCityActualMajorInputRejectsUnboundZeroForeignMemberAndStaleGeneration(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"first_zero", "foreign_member", "stale_generation"} {
		t.Run(name, func(t *testing.T) {
			trial, captured, source := buriedCityMajorInputTrial(t)
			if name == "first_zero" {
				trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 10, trial.keys...)
			} else {
				trial.nativeSenseBody(t, actorLifecycleRequest(t, captured.Initial).Body, source, 10, resourcePointer(uint64(15)), trial.keys...)
				trial.nativeSense(t, actorLifecycleRequest(t, captured.Before).Body, source, 11, trial.keys...)
			}
			member := uint32(0x1a40f1fa)
			if name == "foreign_member" {
				member++
			} else if name == "stale_generation" {
				trial.primary.selectedCore.MissionAuthority[trial.keys[0]] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(2))}
			}
			trial.input(t, buriedCityEncodedMajorTerminal(t, captured, member))
			trial.nativeSense(t, actorLifecycleRequest(t, captured.After).Body, source, 12, trial.keys...)
			if state := trial.activity.game.Snapshot().State; state["phase"] != "wave-3" || state["clearedActors"].(map[string]any)["major"] == true {
				t.Fatal("unqualified input acquired a source/current-life major terminal", state)
			}
		})
	}
}

func buriedCityEncodedMajorTerminal(t *testing.T, captured actorLifecycleCase, memberHash uint32) SelectedAccountRequest {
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
	writeField(combatantOffset, 0x39b7aab6)
	writeField(memberOffset, memberHash)
	updated, err := DecodeCombatIncident(incident)
	if err != nil || *updated.Victim.Identity.CombatantNameHash != 0x39b7aab6 || *updated.Victim.Unknown10 != memberHash {
		t.Fatal("encoded source-qualified victim fields failed complete independent decoding", err)
	}
	report.Victim.Identity.CombatantNameHash = resourcePointer(uint32(0x39b7aab6))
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
