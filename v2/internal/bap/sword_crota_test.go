package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSwordCrotaInstalledPhasesAndDistinctFixedIdentities(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261011-sword-crota-source/source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source worldsGraveSourceContract
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	definition := swordCrotaDefinition()
	if definition.Global.ActivityIndex != 175 || swordCrotaSelection.ActivityHash != 0xdd37b121 ||
		definition.MissionLevel != 8 || definition.Global.PrimaryChecksum != 0xaa6d440e ||
		definition.Global.InitialInsertion != 8 || definition.Adapter.Startup.CinematicName != "" || len(source.Phases) != 6 {
		t.Fatal("ordinary Sword identity borrowed another mission or alias")
	}
	for i, phase := range source.Phases {
		if phase.Index != i || fmt.Sprintf("%08x", swordCrotaLifetime(int32(i)).PhaseHash) != phase.Hash {
			t.Fatal("phase differs from raw8080073f row", i)
		}
	}
	seen := map[string]bool{}
	for _, actor := range swordCrotaFixedActors {
		matched := false
		for _, row := range source.Actors {
			if row.Registry == "502ef696" && row.Squad == actor.Squad && row.Member == fmt.Sprintf("%08x", actor.Member) && row.Combatant == fmt.Sprintf("%08x", actor.Combatant) {
				matched = true
			}
		}
		pair := fmt.Sprintf("%08x/%08x", actor.Combatant, actor.Member)
		if !matched || seen[pair] {
			t.Fatal("fixed actor lost source identity or distinct pair", actor.ID)
		}
		seen[pair] = true
	}
}

func TestSwordCrotaEveryDeclaredConstructorRespectsServiceScope(t *testing.T) {
	definition := swordCrotaDefinition()
	scenes, err := swordCrotaSpec().resolve()
	if err != nil || len(scenes) != 13 {
		t.Fatal("finite scene resolution", len(scenes), err)
	}
	for index, resolved := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			scene, err := destinationPackageScene(definition.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: swordCrotaSelection,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal("own source scope refused", err)
			}
			for _, sensor := range scene.Sensors {
				key, err := sensor.sensorKey()
				if err != nil {
					t.Fatal(err)
				}
				if core.MissionAuthority[key] != nil && !core.ownsSensorResource(sensor) {
					t.Fatal("constructor published foreign service", key)
				}
				if actor, ok := core.MissionAuthority[key].(ActorSensorState); ok && actor.Enabled {
					t.Fatal("constructor enabled a fixed boss before fresh admission")
				}
			}
			if index == 16 {
				binding := resolved.bindings[StorySensorKey{swordCrotaHenge, 1, 53}]
				if binding.ID != "banuk" || binding.sourceRole() != 2 || binding.Catalog != "moon_world" || binding.QuestCombatantHash != swordCrotaBanuk {
					t.Fatal("Banuk borrowed primary or ambient quota identity")
				}
			} else if index == 96 {
				sword := core.MissionAuthority[StorySensorKey{swordCrotaRoom, 4, 59}].(ObjectInitialState)
				if sword.Enabled || len(sword.Arguments) != 1 || !sword.Arguments[0].ReportBoundEntity {
					t.Fatal("relic omitted its singleton parent getter or enabled before intro")
				}
				carry := swordCrotaSpec().Carries[0]
				if !carry.RecoveryOnly || carry.HolderFilter != "" || carry.Interaction != "" {
					t.Fatal("Sword invented a deposit or token pickup capability")
				}
			}
		})
	}
}

func TestSwordCrotaFixedAndDynamicPopulationRemainSeparate(t *testing.T) {
	for _, actor := range swordCrotaFixedActors {
		commands, err := swordCrotaFixedCommands(actor.ID, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if state, ok := command.State.(SquadSensorState); ok {
				if state.MemberSelection == nil || state.MemberSelection.CandidateSet != 0 {
					t.Fatal("fixed tier0 identity lost candidate set")
				}
				for _, count := range *state.DesiredMemberCounts {
					if count != 0 {
						t.Fatal("fixed member duplicated through positive demand")
					}
				}
			}
		}
	}
	for _, id := range swordCrotaSupportStages {
		commands, err := swordCrotaSupportCommands(id, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Family == 2 {
				t.Fatal("finite supports also enabled fixed residents")
			}
		}
	}
	commands, err := swordCrotaBanukCommands(false)
	if err != nil || len(commands) == 0 {
		t.Fatal("exact source world cohort failed", err)
	}
	for _, command := range commands {
		if command.Role != 2 || !command.RetainWorld {
			t.Fatal("Banuk projection changed service owner")
		}
	}
}

// This policy fixture earns prerequisites through the actual definition, not
// assigned saved state. Native startup/parent ingress is exercised separately.
func swordCrotaEarnedPolicy(t *testing.T) *game.Instance {
	t.Helper()
	run, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.SwordCrotaDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	next := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		next++
		if data == nil {
			data = map[string]any{}
		}
		state := run.Snapshot().State
		for key, value := range map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]} {
			if _, exists := data[key]; !exists {
				data[key] = value
			}
		}
		if err := run.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(next), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "hellmouth"})
	send("strike.quest.kill", map[string]any{"name": "banuk", "combatantHash": swordCrotaBanuk, "authorityGeneration": 1})
	send("strike.squad", map[string]any{"name": "banuk", "sequence": 1, "generation": 1, "authorityGeneration": 1, "quota": []int{2, 1}, "consumedByTemplate": []int{0, 1}})
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	for _, name := range []string{"overlook-knight", "wizard"} {
		send("strike.actor", map[string]any{"name": name, "sequence": 1, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
		send("strike.actor", map[string]any{"name": name, "sequence": 2, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	}
	for name, counts := range map[string][]int{"sq_chainroom_melee1": {1, 1}, "sq_chainroom_support1": {1}} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1, "authorityGeneration": 1, "quota": counts, "consumedByTemplate": counts})
	}
	if run.Snapshot().State["introCleared"] != true {
		t.Fatal("actual policy did not earn introduction")
	}
	if err := run.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	return run
}

func TestSwordCrotaColdResumeWaitsFreshStartedAndRetriesIdenticalWholePublication(t *testing.T) {
	run := swordCrotaEarnedPolicy(t)
	definition := swordCrotaDefinition()
	adapter := *definition.Adapter
	definition.Adapter = &adapter
	scene, err := destinationPackageScene(definition.Catalog, 96)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: swordCrotaSelection, Definition: definition.Global,
		Role: SelectedAccountPrimaryStream, Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
	if err := adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	if _, err := core.buildDestinationSensorSnapshot(96, true, true); err != nil {
		t.Fatal("actual cold common-controller admission", err)
	}
	cold := maps.Clone(core.MissionAuthority)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1, resourceJoinGeneration: 1, outbound: make(chan outboundBatch, 1)}
	session.lifetime = ctx
	session.conn = &storyPartialWriteConn{fail: true}
	session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	activity := &activityInstance{kind: definition.Kind, selection: swordCrotaSelection, policy: &definition, game: run, sockets: [4]*Session{session}}
	session.activity = activity
	first := make(chan []outboundMessage, 1)
	retried := make(chan []outboundMessage, 1)
	go func() {
		failed := false
		for {
			select {
			case batch := <-session.outbound:
				if !failed {
					failed = true
					first <- batch.messages
					batch.done <- session.writeMessages(batch.messages)
					session.conn.(*storyPartialWriteConn).fail = false
				} else {
					select {
					case retried <- batch.messages:
					default:
					}
					batch.done <- session.writeMessages(batch.messages)
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
		commands, err := swordCrotaEffects(command, state)
		if err != nil {
			return err
		}
		return activity.projectStoryCommands(ctx, command.ID, commands)
	}
	if err := adapter.Resume(ctx, activity, "fresh-primary"); err != nil {
		t.Fatal(err)
	}
	if err := adapter.ReconcileScene(ctx, activity, session); err != nil || !reflect.DeepEqual(cold, core.MissionAuthority) {
		t.Fatal("Resume borrowed old Current", err)
	}
	session.restorationWire().current = resourcePointer(phaseSceneReferenceForTest(t, definition.Catalog, 96))
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 12, Unknown08: true}
	key := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
	if err := adapter.ReconcileScene(ctx, activity, session); err != nil || !reflect.DeepEqual(cold, core.MissionAuthority) {
		t.Fatal("Ready-only borrowed Started", err)
	}
	player.Core.Unknown09 = true
	if err := adapter.ReconcileScene(ctx, activity, session); err == nil {
		t.Fatal("failed whole publication was acknowledged")
	}
	if !core.MissionPublishing || len(activity.storyPending) == 0 {
		t.Fatal("failed whole write lost its held delivery plan")
	}
	preparedSword := core.MissionAuthority[StorySensorKey{swordCrotaRoom, 4, 59}].(ObjectInitialState)
	failedMessages := <-first
	if len(failedMessages) == 0 || len(run.Snapshot().Pending) == 0 {
		t.Fatal("whole-write refusal lost pending reconstruction")
	}
	if err := activity.drain(ctx); err != nil {
		t.Fatal("ordinary frozen retry", err)
	}
	if !reflect.DeepEqual(failedMessages, <-retried) {
		t.Fatal("whole-write retry changed the frozen native publication")
	}
	if core.MissionPublishing || len(activity.storyPending) != 0 ||
		core.MissionAuthority[StorySensorKey{swordCrotaRoom, 4, 59}].(ObjectInitialState).Generation != preparedSword.Generation {
		t.Fatal("retry did not commit once without recreating the relic")
	}
	for i, name := range swordCrotaGateNames {
		key, err := (storySensorCommand{Registry: swordCrotaRoom, Name: name, Family: 4}).sensorKey(definition.Catalog)
		if err != nil {
			t.Fatal(err)
		}
		gate := core.MissionAuthority[key].(ObjectInitialState)
		if i == 0 {
			if !gate.Enabled || len(gate.Arguments) != 1 || gate.Arguments[0].Fields == nil || gate.Arguments[0].Fields.Channel2Target != 1 {
				t.Fatal("cold earned DeviceGroup passage missing")
			}
		} else if gate.Enabled || len(gate.Arguments) != 0 {
			t.Fatal("Basic lock received unsupported motion or stayed enabled")
		}
	}
	if !core.MissionAuthority[StorySensorKey{swordCrotaRoom, 4, 59}].(ObjectInitialState).Enabled {
		t.Fatal("cold earned Sword missing")
	}
	if run.Snapshot().State["scene"] != "gatehouse" || run.Snapshot().State["needsRestore"] != false {
		t.Fatal("same-scene Resume was not reconciled")
	}
}

func TestSwordCrotaOrdinaryC03StartupConsumesReadyBeforeStarted(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(swordCrotaSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, swordCrotaSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	primary, join := admitTriggerReporter(t, main, "sword-primary", 1234)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 8, Index: 8, Hash: EmptyDefinitionHash}}})
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, current.Bytes(), 0))
	core := primary.selectedCore
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 1, true, false))
	if core.Story.Started || activity.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("Ready-only skipped normal initial transition")
	}
	life := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	if life.Phase != ActivityLifetimeReady {
		t.Fatal("Ready-only could not publish ordinary Ready")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 1, 2, true, true))
	if !core.Story.Started || activity.game.Snapshot().State["scene"] != "route-1" || activity.game.Snapshot().State["phase"] != "reach-hellmouth" {
		t.Fatal("actual normal startup did not settle")
	}
}

func TestSwordCrotaRelicInputRequiresExactlyOneLiveSelectedParent(t *testing.T) {
	for _, trial := range []struct {
		name          string
		parent        uint64
		live          bool
		copies        int
		oldGeneration bool
		want          bool
	}{
		{"selected", 9, true, 1, false, true}, {"foreign", 10, true, 1, false, false},
		{"dead_first", 9, false, 1, false, false}, {"missing", 9, true, 0, false, false},
		{"duplicate", 9, true, 2, false, false}, {"old_generation", 9, true, 1, true, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			run := swordCrotaEarnedPolicy(t)
			definition := swordCrotaDefinition()
			scene, err := destinationPackageScene(definition.Catalog, 96)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: swordCrotaSelection, Definition: definition.Global,
				Role: SelectedAccountPrimaryStream, Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true},
				Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 9}}}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			layout, err := destinationAdmissionLayout(scene)
			if err != nil {
				t.Fatal(err)
			}
			core.Admission = &layout
			key := StorySensorKey{swordCrotaRoom, 4, 59}
			if _, _, err := core.applyMissionSensorCommand(key, swordCrotaRelic(true).State, false, 1); err != nil {
				t.Fatal(err)
			}
			player := initialPlayerSensorState(0)
			player.Core = PlayerCore{ContentOrdinal: 12, Unknown08: true, Unknown09: true}
			playerKey := core.primaryPlayerSensorKey()
			core.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 1, PlayerState: &player}}
			core.MissionAuthority[playerKey] = missionPlayerState{initialPlayerSensorState(9)}
			session := &Session{selectedCoreOwned: true, selectedCore: core, restorationSocket: 1, resourceJoinGeneration: 1}
			session.restorationWire().current = resourcePointer(phaseSceneReferenceForTest(t, definition.Catalog, 96))
			activity := &activityInstance{selection: swordCrotaSelection, game: run, sockets: [4]*Session{session}, policy: &activityDefinition{Adapter: &activityAdapter{Project: func(context.Context, *activityInstance, game.Command, map[string]any) error { return nil }}}}
			session.activity = activity
			sword := core.MissionAuthority[key].(ObjectInitialState)
			generation := sword.Generation
			if trial.oldGeneration {
				generation++
			}
			record := StorySenseRecord{Sensor: key, State: int32(generation), Enabled: trial.live, Sequence: 1}
			for range trial.copies {
				record.Values = append(record.Values, StoryValue{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{HasParent: true, ParentCharacterKey: trial.parent}})
			}
			scenes, err := swordCrotaSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			request := SelectedAccountRequest{Kind: SAKind06, Body: carryRecoverySenseBatch(record)}
			if err := activity.authoredStrikeInput(t.Context(), session, request, scenes); err != nil {
				t.Fatal(err)
			}
			if (run.Snapshot().State["swordClaimed"] == true) != trial.want {
				t.Fatal("actual typed parent admission differs", run.Snapshot().State["swordClaimed"])
			}
		})
	}
}

func TestSwordCrotaRecoveryOnlyDoesNotAcceptDepositBindings(t *testing.T) {
	spec := swordCrotaSpec()
	spec.Carries[0].Interaction = "pf_sword_relic.o_sword"
	if _, err := spec.resolve(); err == nil || !strings.Contains(err.Error(), "recovery") {
		t.Fatal("recovery-only binding accepted a made-up deposit", err)
	}
}
