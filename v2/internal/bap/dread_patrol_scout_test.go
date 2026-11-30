package bap

import (
	"context"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDreadPatrolNormalInputRequiresPublishedCurrentScoutChallenge(t *testing.T) {
	t.Parallel()
	definition := dreadPatrolDefinition()
	adapter := *definition.Adapter
	definition.Adapter = &adapter
	trial := newEarnedCheckpointTrial(t, definition, dreadPatrolSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	trial.send("strike.object", map[string]any{"name": "beacon0", "generation": 3, "authorityGeneration": 3,
		"hasLiveEntity": true, "authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	revision := int32(trial.runtime.Snapshot().State["scoutRevision"].(float64))
	key := StorySensorKey{dreadPatrolMission, 28, 47}
	core := &selectedAccountCore{
		Role: SelectedAccountPrimaryStream, Catalog: "dread-patrol", Selection: dreadPatrolSelection,
		Published: true, ClientSceneInitialized: true,
		Story: &storyMissionState{Ready: true, Started: true},
		MissionAuthority: map[StorySensorKey]missionSensorState{key: PlayerMonitorState{
			Filter: nullSensorReference(), Unknown08: revision,
		}},
		Senses: make(map[StorySensorKey]StorySenseRecord),
	}
	playerKey := core.primaryPlayerSensorKey()
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 1, Unknown08: true, Unknown09: true}
	core.Senses[playerKey] = StorySenseRecord{Sensor: playerKey, Sequence: 2, PlayerState: &player}
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1, resourceJoinGeneration: 3}
	activity := &activityInstance{kind: definition.Kind, selection: dreadPatrolSelection, policy: &definition, game: trial.runtime}
	activity.sockets[0], session.activity = session, activity
	wire := session.restorationWire()
	wire.active = true
	wire.current = &bubbleReference{Index: 8, Ordinal: 1, Hash: EmptyDefinitionHash}
	adapter.Project = func(_ context.Context, _ *activityInstance, command game.Command, state map[string]any) error {
		_, err := dreadPatrolEffects(command, state)
		return err
	}
	t.Cleanup(activity.cancelMissionDeadline)
	request := func(echo int32, count uint32, sequence uint32) SelectedAccountRequest {
		t.Helper()
		schemas, err := loadSensedSchemas()
		if err != nil {
			t.Fatal(err)
		}
		var writer SchemaBitWriter
		writer.WriteUint(0, 10)
		writer.WriteBit(true)
		writer.WriteUint(uint64(key.Key), 32)
		writer.WriteUint(uint64(key.Variant+1), 7)
		writer.WriteUint(uint64(key.Index+32768), 16)
		writer.WriteBit(true)
		any := uint64(0)
		if count > 0 {
			any = 1
		}
		record := bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[28]), Fields: bapwire.SchemaFields{
			0: {Scalar: any}, 1: {Scalar: 1}, 2: {Scalar: uint64(count ^ 0x80000000)},
			3: {Scalar: uint64(uint32(echo) ^ 0x80000000)},
		}}
		if err := record.WriteTo(&writer); err != nil {
			t.Fatal(err)
		}
		writer.WriteUint(uint64(sequence), 32)
		writer.WriteBit(false)
		return NewSelectedAccountRequest([8]byte{}, SAKind06, writer.Bytes(), 0)
	}
	for _, test := range []struct {
		name   string
		before func()
		after  func()
		echo   int32
	}{
		{"old challenge", func() {}, func() {}, revision - 1},
		{"unsettled load", func() { core.Load.GoalPhase = 1 }, func() { core.Load.GoalPhase = 0 }, revision},
		{"withdrawn peer", func() { core.PeerWithdrawn = true }, func() { core.PeerWithdrawn = false }, revision},
		{"unowned stream", func() { session.selectedCoreOwned = false }, func() { session.selectedCoreOwned = true }, revision},
		{"player not started", func() { core.Story.Started = false }, func() { core.Story.Started = true }, revision},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.before()
			defer test.after()
			input := request(test.echo, 1, uint32(3+len(test.name)))
			update, err := DecodeStorySense(input.Body)
			if err != nil {
				t.Fatal(err)
			}
			core.Senses[key] = update.Records[0]
			if err := adapter.Input(t.Context(), activity, session, input); err != nil {
				t.Fatal(err)
			}
			if trial.runtime.Snapshot().State["scoutDeadline"] != float64(0) {
				t.Fatal("ineligible monitor started scouting")
			}
		})
	}
	apply := func(count uint32, sequence uint32) {
		t.Helper()
		input := request(revision, count, sequence)
		update, err := DecodeStorySense(input.Body)
		if err != nil {
			t.Fatal(err)
		}
		core.Senses[key] = update.Records[0]
		if err := adapter.Input(t.Context(), activity, session, input); err != nil {
			t.Fatal(err)
		}
	}
	apply(0, 104)
	if trial.runtime.Snapshot().State["scoutDeadline"] != float64(0) {
		t.Fatal("empty AllMatched monitor started scouting")
	}
	apply(1, 105)
	if trial.runtime.Snapshot().State["scoutDeadline"].(float64) <= 0 {
		t.Fatal("normal owned current positive native monitor did not start deadline")
	}
	apply(0, 106)
	if trial.runtime.Snapshot().State["scoutDeadline"] != float64(0) {
		t.Fatal("leaving the source volume did not cancel continuous scouting")
	}
}
