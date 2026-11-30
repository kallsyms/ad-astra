package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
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

type worldsGraveSourceContract struct {
	Phases []struct {
		Index int
		Hash  string
	}
	Actors    []struct{ Registry, Squad, Member, Combatant string }
	Resources []struct {
		Tag, SHA256 string
		Spans       []struct {
			Offset, Length int
			Hex            string
		}
	}
}

func worldsGraveSource(t *testing.T) worldsGraveSourceContract {
	t.Helper()
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261011-worlds-grave-source/source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source worldsGraveSourceContract
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	// The immutable older fixture deliberately selected fewer squads. New
	// pool and late Cleaver identities come from an independently exported
	// supplement with entity/component/interface initializer spans.
	extra, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261022-worlds-grave-av/source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var supplement worldsGraveSourceContract
	if err := json.Unmarshal(extra, &supplement); err != nil {
		t.Fatal(err)
	}
	source.Actors = append(source.Actors, supplement.Actors...)
	return source
}

func (source worldsGraveSourceContract) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	for _, resource := range source.Resources {
		if resource.Tag != tag {
			continue
		}
		for _, span := range resource.Spans {
			if span.Offset > offset || span.Offset+span.Length < offset+4 {
				continue
			}
			raw, err := hex.DecodeString(span.Hex)
			if err != nil || len(raw) != span.Length {
				t.Fatal("invalid retained source span", err)
			}
			return binary.BigEndian.Uint32(raw[offset-span.Offset : offset-span.Offset+4])
		}
	}
	t.Fatalf("missing independently reviewed source span %s+%d", tag, offset)
	return 0
}

func TestWorldsGraveInstalledIdentityPhaseFixedMembersAndProducer(t *testing.T) {
	source := worldsGraveSource(t)
	definition := worldsGraveDefinition()
	if definition.Global.ActivityIndex != 173 || worldsGraveSelection.ActivityHash != 0xdd37b126 ||
		definition.Global.PrimaryChecksum != 0x5ebccaa0 || definition.MissionLevel != 8 ||
		definition.Global.InitialInsertion != 8 || definition.Global.InitialLoad == InitialActivityLoadCinematic ||
		definition.Adapter.Startup.CinematicName != "" || len(source.Phases) != len(worldsGravePhases) {
		t.Fatal("normal identity inherited another mission's startup")
	}
	for index, phase := range source.Phases {
		life := worldsGraveLifetime(int32(index))
		if phase.Index != index || fmt.Sprintf("%08x", life.PhaseHash) != phase.Hash {
			t.Fatal("phase differs from raw8080073f order", index)
		}
	}
	for _, actor := range worldsGraveFixedActors {
		matched := false
		for _, row := range source.Actors {
			if row.Registry == fmt.Sprintf("%08x", actor.Registry) && row.Squad == actor.Squad && row.Member == fmt.Sprintf("%08x", actor.Member) {
				matched = row.Combatant == fmt.Sprintf("%08x", actor.Combatant)
				break
			}
		}
		if !matched {
			t.Fatal("fixed member differs from actual typed candidate initializer", actor.ID)
		}
	}
	const root = 492
	if source.word(t, "80d565ee", root+0x48) != 0xffffffff ||
		source.word(t, "80d565ee", root+0x50) != worldsGraveKeyToken ||
		source.word(t, "80d565ee", root+0x68)>>24 != 0 ||
		source.word(t, "80d565ee", root+0x6c) != 0x455a147a {
		t.Fatal("key producer borrowed a physical item/mode2 or another combatant target")
	}
	if source.word(t, "80d565b5", 820+0x34) != worldsGraveConsoleToken {
		t.Fatal("console token differs from the installed object definition")
	}
}

func TestWorldsGraveAllDeclaredSceneConstructorsKeepServiceScope(t *testing.T) {
	scenes, err := worldsGraveSpec().resolve()
	if err != nil || len(scenes) != 13 {
		t.Fatal("finite scene resolution failed", len(scenes), err)
	}
	for index := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			definition := worldsGraveDefinition()
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: worldsGraveSelection,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			scene, err := destinationPackageScene(definition.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal("authored primary constructor refused its own scope", err)
			}
			for _, sensor := range scene.Sensors {
				key, err := sensor.sensorKey()
				if err != nil {
					t.Fatal(err)
				}
				if core.MissionAuthority[key] != nil && !core.ownsSensorResource(sensor) {
					t.Fatal("constructor published another service's resource", key)
				}
			}
			for _, state := range core.MissionAuthority {
				if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("constructor spawned a boss before fresh player admission")
				}
			}
			loot, ok := core.MissionAuthority[StorySensorKey{worldsGraveMission, 35, 9}].(LootSensorState)
			if !ok || loot.Enabled != (index == 40) || loot.Unknown0C != 0 || loot.Source != nullSensorReference() {
				t.Fatal("source producer was omitted before possible boss death or acquired a guessed count", loot)
			}
		})
	}
}

func TestWorldsGravePrivatePickupUsesExplicitPrimaryTransport(t *testing.T) {
	spec := worldsGraveSpec()
	for i := range spec.Scenes {
		for j := range spec.Scenes[i].Bindings {
			binding := &spec.Scenes[i].Bindings[j]
			if binding.ID == "key" {
				binding.ReportRole, binding.PickupToken = 2, worldsGraveKeyToken
			}
		}
	}
	if _, err := spec.resolve(); err == nil || !strings.Contains(err.Error(), "public primary-owned") {
		t.Fatal("public cb6 evidence was generalized to an unproved private reporting socket", err)
	}
	resolved, err := worldsGraveSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding := resolved[40].bindings[StorySensorKey{worldsGraveMission, 35, 9}]
	if binding.ID != "key" || binding.sourceRole() != 1 || binding.ReportRole != 1 || binding.PickupToken != worldsGraveKeyToken {
		t.Fatal("private key callback lost its exact primary reporting capability", binding)
	}
}

func worldsGraveEarnedPolicy(t *testing.T) *game.Instance {
	t.Helper()
	run, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.WorldsGraveDefinition(), nil)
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
		for key, value := range map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": next} {
			if _, present := data[key]; !present {
				data[key] = value
			}
		}
		if err := run.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(next), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "circle"})
	send("strike.actor", map[string]any{"name": "kranox", "sequence": 1, "authorityGeneration": 1, "generation": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "kranox", "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	send("strike.actor", map[string]any{"name": "kranox", "sequence": 2, "authorityGeneration": 1, "generation": 1, "bodyVitality": 0, "retired": true})
	// Policy-only stimulus: actual173 callback ingress is still fail-closed.
	send("strike.pickup", map[string]any{"name": "key", "trusted": true, "target": worldsGraveKeyToken, "mapBubble": 5, "serial": 17})
	send("strike.scene.ready", map[string]any{"id": "grave"})
	if run.Snapshot().State["keyEarned"] != true || run.Snapshot().State["phase"] != "console" {
		t.Fatal("policy fixture did not earn the key/console pair")
	}
	if err := run.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	return run
}

func TestWorldsGraveColdReentryRestoresEarnedGatesAndConsoleAfterActualReady(t *testing.T) {
	run := worldsGraveEarnedPolicy(t)
	definition := worldsGraveDefinition()
	adapter := *definition.Adapter
	definition.Adapter = &adapter
	scene, err := destinationPackageScene(definition.Catalog, 88)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: worldsGraveSelection, Definition: definition.Global,
		Role: SelectedAccountPrimaryStream, Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
	if err := adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	cold := maps.Clone(core.MissionAuthority)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1, resourceJoinGeneration: 1,
		outbound: make(chan outboundBatch, 1)}
	activity := &activityInstance{kind: definition.Kind, selection: worldsGraveSelection, policy: &definition, game: run, sockets: [4]*Session{session}}
	session.activity = activity
	go func() {
		for {
			select {
			case batch := <-session.outbound:
				batch.done <- nil
			case <-ctx.Done():
				return
			}
		}
	}()
	adapter.Project = func(ctx context.Context, activity *activityInstance, command game.Command, state map[string]any) error {
		commands, err := worldsGraveEffects(command, state)
		if err != nil {
			return err
		}
		return activity.projectStoryCommands(ctx, command.ID, commands)
	}
	if err := adapter.Resume(ctx, activity, "fresh-primary"); err != nil {
		t.Fatal(err)
	}
	if err := adapter.ReconcileScene(ctx, activity, session); err != nil || !reflect.DeepEqual(core.MissionAuthority, cold) {
		t.Fatal("Resume projected earned gates without Current", err)
	}
	session.restorationWire().current = resourcePointer(phaseSceneReferenceForTest(t, definition.Catalog, 88))
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 11, Unknown08: true}
	key := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
	if err := adapter.ReconcileScene(ctx, activity, session); err != nil || !reflect.DeepEqual(core.MissionAuthority, cold) {
		t.Fatal("Ready-only skipped ordinary Started boundary", err)
	}
	player.Core.Unknown09 = true
	if err := adapter.ReconcileScene(ctx, activity, session); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"o_m3_doors", "o_gate_intro"} {
		gateKey, err := (storySensorCommand{Registry: worldsGraveRoom, Family: 4, Name: name}).sensorKey(definition.Catalog)
		if err != nil {
			t.Fatal(err)
		}
		gate := core.MissionAuthority[gateKey].(ObjectInitialState)
		if !gate.Enabled || len(gate.Arguments) != 1 || gate.Arguments[0].Fields == nil || gate.Arguments[0].Fields.Channel2Target != 1 {
			t.Fatal("earned persistent passage was not reconstructed", name, gate)
		}
	}
	for _, name := range []string{"o_gate_rush", "o_gate_selection", "o_gate_selection_b", "o_m3_console_cage"} {
		gateKey, err := (storySensorCommand{Registry: worldsGraveRoom, Family: 4, Name: name}).sensorKey(definition.Catalog)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(cold[gateKey], core.MissionAuthority[gateKey]) {
			t.Fatal("unqualified unrelated gate was changed", name)
		}
	}
	object := core.MissionAuthority[StorySensorKey{worldsGraveMission, 4, 17}].(ObjectInitialState)
	playerAuthority := core.MissionAuthority[key].(missionPlayerState)
	if !object.Enabled || !reflect.DeepEqual(playerAuthority.ObjectTokens, []uint32{worldsGraveConsoleToken}) {
		t.Fatal("earned Ghost omitted object/filter/player applicability")
	}
	for sensor, authority := range core.MissionAuthority {
		if squad, ok := authority.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
			for _, count := range *squad.DesiredMemberCounts {
				if count != 0 {
					t.Fatal("console started defense before owned interaction", sensor)
				}
			}
		}
	}
	if state := run.Snapshot().State; state["scene"] != "grave" || state["needsRestore"] != false || state["phase"] != "console" {
		t.Fatal("fresh same-scene reconstruction lost earned progress", state)
	}
}
