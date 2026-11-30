package bap

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// This builds earned policy through normal game events. It does not assign
// actor clears, scene admission, native observations or pending commands.
func shrineOryxEarnedGhostPolicy(t *testing.T) *game.Instance {
	t.Helper()
	run, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.ShrineOryxDefinition(), nil)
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
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	send("strike.actor", map[string]any{"name": "frigoris", "sequence": 1, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "frigoris", "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	send("strike.actor", map[string]any{"name": "frigoris", "sequence": 2, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	send("strike.trigger", map[string]any{"name": "shrine-approach"})
	for _, name := range []string{"sq_chamber_trooper_a", "sq_chamber_trooper_b"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 1, "authorityGeneration": 1, "quota": []int{1, 1, 1}, "consumedByTemplate": []int{1, 1, 1}})
	}
	if run.Snapshot().State["phase"] != "weaken-shrine" {
		t.Fatal("actual policy did not earn Ghost")
	}
	if err := run.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	return run
}

func TestShrineOryxColdResumeRequiresStartedAndRetriesIdenticalGateGhostWrite(t *testing.T) {
	shrineOryxRegisterForTest(t)
	run := shrineOryxEarnedGhostPolicy(t)
	definition := shrineOryxDefinition()
	adapter := definition.Adapter
	scene, err := destinationPackageScene(definition.Catalog, 72)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: shrineOryxSelection, Definition: definition.Global,
		Role: SelectedAccountPrimaryStream, Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
	if err := adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	if _, err := core.buildDestinationSensorSnapshot(72, true, true); err != nil {
		t.Fatal("actual cold common-controller admission", err)
	}
	cold := maps.Clone(core.MissionAuthority)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1,
		resourceJoinGeneration: 1, lifetime: ctx, outbound: make(chan outboundBatch, 1)}
	session.conn = &storyPartialWriteConn{fail: true}
	session.cryptoReady, session.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	activity := &activityInstance{kind: definition.Kind, selection: shrineOryxSelection, policy: &definition,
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
		commands, err := shrineOryxEffects(command, state)
		if err != nil {
			return err
		}
		return activity.projectStoryCommands(ctx, command.ID, commands)
	}
	if err := adapter.Resume(ctx, activity, "cold-primary"); err != nil {
		t.Fatal(err)
	}
	if err := adapter.ReconcileScene(ctx, activity, session); err != nil || !reflect.DeepEqual(cold, core.MissionAuthority) {
		t.Fatal("Resume borrowed historical admission or gate states", err)
	}
	session.restorationWire().current = resourcePointer(phaseSceneReferenceForTest(t, definition.Catalog, 72))
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 9, Unknown08: true}
	key := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
	if err := adapter.ReconcileScene(ctx, activity, session); err != nil || !reflect.DeepEqual(cold, core.MissionAuthority) {
		t.Fatal("Ready-only published earned Ghost or door", err)
	}
	player.Core.Unknown09 = true
	if err := adapter.ReconcileScene(ctx, activity, session); err == nil {
		t.Fatal("failed whole write was acknowledged")
	}
	prepared := maps.Clone(core.MissionAuthority)
	messages := <-first
	if len(messages) == 0 || len(run.Snapshot().Pending) == 0 || !core.MissionPublishing {
		t.Fatal("failed write lost pending reconstruction")
	}
	if err := activity.drain(ctx); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(messages, <-retry) || core.MissionPublishing {
		t.Fatal("retry changed prepared publication")
	}
	for key, value := range prepared {
		if key.Variant == 2 || key.Variant == 4 {
			if !reflect.DeepEqual(value, core.MissionAuthority[key]) {
				t.Fatal("retry changed object generation", key)
			}
		}
	}
	door := core.MissionAuthority[StorySensorKey{shrineOryxReactor, 4, 2}].(ObjectInitialState)
	if !door.Enabled || len(door.Arguments) != 1 || door.Arguments[0].Fields == nil || door.Arguments[0].Fields.Channel2Target != 1 {
		t.Fatal("cold reconstruction left the earned source door closed")
	}
	ghost := core.MissionAuthority[StorySensorKey{shrineOryxReactor, 4, 42}].(ObjectInitialState)
	if !ghost.Enabled {
		t.Fatal("earned Ghost was not reconstructed")
	}
	for _, index := range []int{0, 1, 45} {
		key := StorySensorKey{shrineOryxReactor, 4, index}
		if !reflect.DeepEqual(cold[key], core.MissionAuthority[key]) {
			t.Fatal("unrelated capacitor/destruction effect changed", key)
		}
	}
	if run.Snapshot().State["completed"] == true {
		t.Fatal("cold recovery invented completion")
	}
}
