package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func chamberNightRegisterForTest(t *testing.T) {
	t.Helper()
	prior, existed := activityDefinitions[chamberNightSelection]
	activityDefinitions[chamberNightSelection] = chamberNightDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[chamberNightSelection] = prior
		} else {
			delete(activityDefinitions, chamberNightSelection)
		}
	})
}

func TestChamberNightSourceIdentityDistinctWitchesAndFinalToken(t *testing.T) {
	raw, err := os.ReadFile("testdata/chamber-night-source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source worldsGraveSourceContract
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	definition := chamberNightDefinition()
	if definition.Global.ActivityIndex != 177 || chamberNightSelection.ActivityHash != 0xdd37b120 ||
		definition.Global.PrimaryChecksum != 0x281235cc || definition.MissionLevel != 9 ||
		definition.Global.InitialInsertion != 8 || definition.Adapter.Startup.CinematicName != "" || len(source.Phases) != 8 {
		t.Fatal("ordinary177 identity borrowed a prior mission or heroic alias")
	}
	for i, phase := range source.Phases {
		if phase.Index != i || fmt.Sprintf("%08x", chamberNightLifetime(int32(i)).PhaseHash) != phase.Hash {
			t.Fatal("phase differs from exact8080073f source", i)
		}
	}
	seen := map[uint32]bool{}
	scenes, err := chamberNightSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, witch := range chamberNightWitches {
		matched := false
		for _, row := range source.Actors {
			if row.Registry == "d53aaa20" && row.Squad == "sq_dark_ritual" &&
				row.Member == fmt.Sprintf("%08x", witch.Member) && row.Combatant == "5c8cc608" {
				matched = true
			}
		}
		if !matched || seen[witch.Member] {
			t.Fatal("Witch identity lost the source's distinct member", witch.ID)
		}
		seen[witch.Member] = true
		resolved := false
		for _, binding := range scenes[88].bindings {
			if binding.ID == witch.ID {
				resolved = binding.MemberNameHash == witch.Member && binding.CombatantHash == 0x5c8cc608 && binding.RequireDeathWitness
			}
		}
		if !resolved {
			t.Fatal("native terminal binding differs from the fixed source member", witch.ID)
		}
	}
	if source.word(t, "80d566e6", 820+0x34) != chamberNightShardToken {
		t.Fatal("final Ghost target differs from the source object token")
	}
	movie := definition.Adapter.Cinematics
	if len(movie) != 1 || movie[0].Scene.Index != 25 || movie[0].Return == nil || movie[0].Return.Index != 24 ||
		movie[0].PhaseIndex != 3 || movie[0].PhaseHash != chamberNightPhases[3] {
		t.Fatal("gate movie lost its own source state/ordinary return")
	}
}

func TestChamberNightAllFourteenConstructorsKeepSourceServiceScope(t *testing.T) {
	chamberNightRegisterForTest(t)
	definition := chamberNightDefinition()
	scenes, err := chamberNightSpec().resolve()
	if err != nil || len(scenes) != 14 {
		t.Fatal("finite scene resolution", len(scenes), err)
	}
	for index := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			scene, err := destinationPackageScene(definition.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: chamberNightSelection,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal("constructor crossed source service scope", err)
			}
			for _, sensor := range scene.Sensors {
				key, err := sensor.sensorKey()
				if err != nil {
					t.Fatal(err)
				}
				if core.MissionAuthority[key] != nil && !core.ownsSensorResource(sensor) {
					t.Fatal("primary acquired a foreign-service controller", key)
				}
				if actor, ok := core.MissionAuthority[key].(ActorSensorState); ok && actor.Enabled {
					t.Fatal("constructor enabled a Witch before current native admission")
				}
			}
		})
	}
	for _, scene := range scenes {
		for _, binding := range scene.bindings {
			if binding.ID == "crack-a" || binding.ID == "crack-b" {
				if binding.sourceRole() != 2 || binding.Catalog != "moon_world" {
					t.Fatal("public crack did not use its source world service")
				}
			} else if binding.sourceRole() != 1 {
				t.Fatal("private mission controller moved to the world socket")
			}
		}
	}
}

func TestChamberNightOrdinaryC03StartupPublishesReadyBeforeStarted(t *testing.T) {
	chamberNightRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(chamberNightSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, chamberNightSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "chamber-primary", 177)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 8, EmptyDefinitionHash))
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 1, true, false))
	if core.Story.Started || activity.game.Snapshot().State["phase"] != "loading" ||
		core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState).Phase != ActivityLifetimeReady {
		t.Fatal("ordinary Ready-only boundary was bypassed or circular")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 2, true, true))
	if !core.Story.Started || activity.game.Snapshot().State["scene"] != "route-1" || activity.game.Snapshot().State["phase"] != "scan-cracks" {
		t.Fatal("normal177 startup did not settle through actual handlers")
	}
}

func chamberNightPolicy(t *testing.T, phase string, identity ...string) *game.Instance {
	t.Helper()
	id, owner := t.Name(), "owner"
	if len(identity) == 2 {
		id, owner = identity[0], identity[1]
	}
	run, err := game.OpenDefinition(t.Context(), id, owner, game.ChamberNightDefinition(), nil)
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
		state := run.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := run.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "hellmouth"})
	if phase != "cracks" {
		for _, name := range []string{"crack-a", "crack-b"} {
			send("strike.interaction", map[string]any{"name": name})
		}
		send("strike.scene.ready", map[string]any{"id": "temple"})
		if phase != "gate" {
			send("strike.trigger", map[string]any{"name": "gate-approach"})
			send("chamber-night.gate-cinematic-retired", nil)
		}
	}
	if phase != "cracks" && phase != "temple" && phase != "gate" {
		send("strike.scene.ready", map[string]any{"id": "grave"})
		send("strike.trigger", map[string]any{"name": "ritual-approach"})
		if phase != "witches" {
			for _, witch := range chamberNightWitches {
				send("strike.actor", map[string]any{"name": witch.ID, "sequence": 1, "generation": 1,
					"authorityGeneration": 1, "bodyVitality": 14, "retired": false})
				send("strike.actor.killed", map[string]any{"name": witch.ID, "authorityGeneration": 1,
					"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
				send("strike.actor", map[string]any{"name": witch.ID, "sequence": 2, "generation": 1,
					"authorityGeneration": 1, "bodyVitality": 0, "retired": true})
			}
		}
		if phase == "shard" {
			for _, id := range []string{"wave-1", "wave-2", "wave-3"} {
				for _, group := range chamberNightEncounters[id].Groups {
					name := group.Name
					if name == "sq_minibosses" {
						name = "telthor"
						send("strike.quest.kill", map[string]any{"name": name, "combatantHash": uint32(0x1ba8ebe4), "authorityGeneration": 1})
					}
					send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1,
						"authorityGeneration": 1, "quota": group.Counts, "consumedByTemplate": group.Counts})
				}
			}
			if run.Snapshot().State["phase"] != "investigate-shard" {
				t.Fatal("actual policy did not earn final Ghost availability")
			}
		}
	}
	if err := run.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	return run
}

func TestChamberNightColdReentryRestoresAllEarnedGatesAndRetriesWholeWrite(t *testing.T) {
	for _, phase := range []string{"temple", "witches", "wave", "shard"} {
		t.Run(phase, func(t *testing.T) {
			chamberNightRegisterForTest(t)
			run := chamberNightPolicy(t, phase)
			definition := chamberNightDefinition()
			adapter := *definition.Adapter
			definition.Adapter = &adapter
			index, ordinal := int32(88), int32(11)
			if phase == "temple" {
				index, ordinal = 24, 3
			}
			scene, err := destinationPackageScene(definition.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: chamberNightSelection,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream, Published: true,
				ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
			if err := adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
				t.Fatal("actual cold common-controller admission", err)
			}
			cold := maps.Clone(core.MissionAuthority)
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1,
				resourceJoinGeneration: 1, lifetime: ctx, outbound: make(chan outboundBatch, 1)}
			session.conn = &storyPartialWriteConn{fail: true}
			session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
			activity := &activityInstance{kind: definition.Kind, selection: chamberNightSelection, policy: &definition,
				game: run, sockets: [4]*Session{session}}
			session.activity = activity
			first, retry := make(chan []outboundMessage, 1), make(chan []outboundMessage, 1)
			go func() {
				failed := false
				for {
					select {
					case <-ctx.Done():
						return
					case batch := <-session.outbound:
						if !failed {
							failed = true
							first <- batch.messages
							batch.done <- session.writeMessages(batch.messages)
							session.conn.(*storyPartialWriteConn).fail = false
						} else {
							select {
							case retry <- batch.messages:
							default:
							}
							batch.done <- session.writeMessages(batch.messages)
						}
					}
				}
			}()
			adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
				commands, err := chamberNightEffects(command, state)
				if err != nil {
					return err
				}
				return activity.projectStoryCommands(ctx, command.ID, commands)
			}
			if err := adapter.Resume(ctx, activity, "cold-primary"); err != nil {
				t.Fatal(err)
			}
			if err := adapter.ReconcileScene(ctx, activity, session); err != nil || !reflect.DeepEqual(cold, core.MissionAuthority) {
				t.Fatal("Resume borrowed old Current or gate state", err)
			}
			session.restorationWire().current = resourcePointer(phaseSceneReferenceForTest(t, definition.Catalog, index))
			player := initialPlayerSensorState(0)
			player.Core = PlayerCore{ContentOrdinal: ordinal, Unknown08: true}
			key := core.primaryPlayerSensorKey()
			core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
			if err := adapter.ReconcileScene(ctx, activity, session); err != nil || !reflect.DeepEqual(cold, core.MissionAuthority) {
				t.Fatal("Ready-only published earned reconstruction", err)
			}
			player.Core.Unknown09 = true
			if err := adapter.ReconcileScene(ctx, activity, session); err == nil {
				t.Fatal("failed whole write was acknowledged")
			}
			prepared := maps.Clone(core.MissionAuthority)
			messages := <-first
			if len(messages) == 0 || len(run.Snapshot().Pending) == 0 || !core.MissionPublishing {
				t.Fatal("failed delivery lost its pending reconstruction")
			}
			if err := activity.drain(ctx); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(messages, <-retry) || core.MissionPublishing {
				t.Fatal("whole-write retry changed the frozen authority/generation")
			}
			// Later objective commands intentionally update F12/F16/F32. The
			// failed encounter's object/actor authority must stay byte-identical.
			for key, value := range prepared {
				if key.Variant == 2 || key.Variant == 4 {
					if !reflect.DeepEqual(value, core.MissionAuthority[key]) {
						t.Fatal("retry recreated a prepared actor/object generation", key)
					}
				}
			}
			required := []struct {
				registry uint32
				name     string
			}{
				{chamberNightGrave, "o_m3_doors"}, {chamberNightGrave, "o_gate_intro"}, {chamberNightRitual, "o_gate_intro"},
			}
			if index == 24 {
				required = []struct {
					registry uint32
					name     string
				}{
					{chamberNightTemple, "o_gate_intro"}, {chamberNightTemple, "o_gate_blocker"}, {chamberNightTemple, "o_gate_exit"},
				}
			}
			for _, gateSource := range required {
				gateKey, err := (storySensorCommand{Registry: gateSource.registry, Name: gateSource.name, Family: 4}).sensorKey(definition.Catalog)
				if err != nil {
					t.Fatal(err)
				}
				gate := core.MissionAuthority[gateKey].(ObjectInitialState)
				if !gate.Enabled || len(gate.Arguments) != 1 || gate.Arguments[0].Fields == nil ||
					gate.Arguments[0].Fields.Channel2Target != 1 {
					t.Fatal("required persistent gate remained at constructor default", gateKey)
				}
			}
			if index == 88 {
				for _, name := range []string{"o_gate_selection", "o_gate_selection_b", "o_gate_rush"} {
					gateKey, err := (storySensorCommand{Registry: chamberNightGrave, Name: name, Family: 4}).sensorKey(definition.Catalog)
					if err != nil || !reflect.DeepEqual(cold[gateKey], core.MissionAuthority[gateKey]) {
						t.Fatal("unrelated sibling gate received invented motion", name, err)
					}
				}
				shard := core.MissionAuthority[StorySensorKey{chamberNightMission, 4, 26}].(ObjectInitialState)
				if shard.Enabled != (phase == "shard") {
					t.Fatal("final Ghost availability did not match earned phase")
				}
			}
		})
	}
}

// Reuse a complete captured interaction shape, changing only its source token
// and stable serial. This is a policy-ingress fixture, not native177 acceptance.
func chamberNightCrackRequest(t *testing.T, token uint32, serial uint32) (SelectedAccountRequest, uint64) {
	t.Helper()
	body, character := darkBeyondAnchorInteractionFixture(t)
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	interaction, err := DecodeInteractionIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	interaction.Header.Serial = serial
	var bits SchemaBitWriter
	if err := interaction.Header.write(&bits); err != nil {
		t.Fatal(err)
	}
	if err := interaction.Player.write(&bits); err != nil {
		t.Fatal(err)
	}
	bits.WriteUint(uint64(token), 32)
	for _, coordinate := range interaction.Position {
		bits.WriteUint(uint64(math.Float32bits(coordinate)), 32)
	}
	bits.WriteUint(uint64(interaction.Unknown60), 32)
	incident.Payload = bits.Bytes()
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return SelectedAccountRequest{Kind: SAIncident, Body: body}, character
}

func TestChamberNightRealWorldProjectionAndOwnedCrackInput(t *testing.T) {
	for _, trial := range []struct {
		name   string
		mutate func(*activityInstance, *Session, *Session)
		want   bool
	}{
		{name: "owned", want: true},
		{name: "foreign_catalog", mutate: func(_ *activityInstance, _, w *Session) { w.selectedCore.Catalog = "venus_world" }},
		{name: "replaced_world", mutate: func(a *activityInstance, _, _ *Session) { a.sockets[1] = &Session{} }},
		{name: "stale_current", mutate: func(_ *activityInstance, _, w *Session) { w.towerBubble.current.Index = 8 }},
		{name: "foreign_character", mutate: func(_ *activityInstance, _, w *Session) { w.selectedCore.Join.Identity.CharacterKey++ }},
		{name: "ready_only", mutate: func(_ *activityInstance, p, _ *Session) {
			p.selectedCore.Senses[p.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.Unknown09 = false
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			chamberNightRegisterForTest(t)
			run := chamberNightPolicy(t, "cracks")
			definition := chamberNightDefinition()
			first, character := chamberNightCrackRequest(t, chamberNightCracks[0].Token, 17701)
			join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: character}}
			primary := &Session{restorationSocket: 1, selectedCoreOwned: true, selectedCore: &selectedAccountCore{
				Catalog: definition.Catalog, Role: SelectedAccountPrimaryStream, Definition: definition.Global, Selection: chamberNightSelection,
				Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true}, Join: join}}
			primary.towerBubble.current = &bubbleReference{Index: 16}
			player := initialPlayerSensorState(character)
			player.Core = PlayerCore{ContentOrdinal: 2, Unknown08: true, Unknown09: true}
			key := primary.selectedCore.primaryPlayerSensorKey()
			primary.selectedCore.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
			world := &Session{restorationSocket: 2, selectedCoreOwned: true, selectedCore: &selectedAccountCore{
				Catalog: "moon_world", Role: SelectedAccountCurrentWorldStream, Selection: chamberNightSelection, Definition: definition.Global,
				Published: true, ClientSceneInitialized: true, Join: join}}
			world.towerBubble.current = &bubbleReference{Index: 16}
			activity := &activityInstance{kind: definition.Kind, selection: chamberNightSelection, policy: &definition,
				game: run, sockets: [4]*Session{primary, world}}
			primary.activity, world.activity = activity, activity
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			for _, session := range []*Session{primary, world} {
				session.outbound = make(chan outboundBatch, 1)
				go func() {
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-session.outbound:
							batch.done <- nil
						}
					}
				}()
			}
			commands, err := chamberNightObjectiveCommands("cracks", run.Snapshot().State)
			if err != nil {
				t.Fatal(err)
			}
			commands = append(commands, chamberNightCrackCommands(run.Snapshot().State, false)...)
			if err := activity.projectStoryCommands(ctx, "source-cracks", commands); err != nil {
				t.Fatal("actual world projector refused source-owned crack commands", err)
			}
			for i, crack := range chamberNightCracks {
				objectKey := StorySensorKey{chamberNightHellmouth, 4, 55 + i}
				filterKey := StorySensorKey{chamberNightHellmouth, 33, int(crack.Index)}
				object := world.selectedCore.MissionAuthority[objectKey].(ObjectInitialState)
				if !object.Enabled || object.Generation == 0 || primary.selectedCore.MissionAuthority[objectKey] != nil ||
					!reflect.DeepEqual(world.selectedCore.MissionAuthority[filterKey], interactionTokenFilter(crack.Token)) {
					t.Fatal("world object/filter and primary token ownership were mixed")
				}
			}
			scenes, err := chamberNightSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			if trial.mutate != nil {
				trial.mutate(activity, primary, world)
			}
			// The production Input validates the fixture context. Projection
			// after dispatch is suppressed here to keep this ingress test finite.
			policy := definition
			adapter := *definition.Adapter
			adapter.Project = func(context.Context, *activityInstance, game.Command, map[string]any) error { return nil }
			policy.Adapter = &adapter
			activity.policy = &policy
			for range 2 {
				if err := activity.authoredStrikeInput(ctx, world, first, scenes); err != nil {
					t.Fatal(err)
				}
			}
			if (run.Snapshot().State["cracks"].(map[string]any)["crack-a"] == true) != trial.want ||
				run.Snapshot().State["phase"] != "scan-cracks" {
				t.Fatal("owned/stale/duplicate crack admission was incorrect")
			}
		})
	}
}
