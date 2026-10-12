package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCaydeStashNormalInputDecodesMatchedLiftBoarding(t *testing.T) {
	definition := caydeStashDefinition()
	adapter := *definition.Mission
	definition.Mission = &adapter
	trial := newEarnedCheckpointTrial(t, definition, caydeStashSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "blast"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ship"})
	trial.send("strike.scene.ready", map[string]any{"id": "spire"})
	trial.send("strike.trigger", map[string]any{"name": "goto-ball"})
	trial.send("strike.squad", map[string]any{"name": "optional:elevator_squad", "authorityGeneration": 4, "generation": 4,
		"quota": []int{1, 1, 1, 1, 1, 1, 1}, "consumedByTemplate": []int{1, 1, 1, 1, 1, 1, 1}})
	if trial.runtime.Snapshot().State["elevatorCleared"] != true {
		t.Fatal("ordinary quota fixture did not clear the lift encounter")
	}
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	main.lifetime, main.outbound = ctx, make(chan outboundBatch, 8)
	main.conn, main.cryptoReady, main.crypto = &storyPartialWriteConn{}, true,
		newSessionCryptoFromPlaintext(sessionPlaintext())
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-main.outbound:
				err := main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-writerDone })
	if _, err := main.resourceActivity.selectActivity(caydeStashSelection); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: definition.Kind, selection: caydeStashSelection,
		policy: &definition, game: trial.runtime}
	main.activity = activity
	session, join := admitGeneratedMissionForTest(t, main, "lift-primary", caydeStashSelection)
	session.lifetime, session.outbound = ctx, make(chan outboundBatch, 8)
	activity.sockets[0], session.activity = session, activity
	runCheckpointExpiryRequest(t, session, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := session.selectedCore
	scene, err := destinationPackageScene("cayde-stash", 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	if player := core.currentMissionPlayer(core.primaryPlayerSensorKey()); len(player.ObjectTokens) != 0 ||
		player.CharacterKey != core.Join.Identity.CharacterKey {
		t.Fatal("cold scene construction invented cache authorization or lost the owned player")
	}
	core.ClientSceneInitialized = true
	core.Story.Ready, core.Story.Started = true, true
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 1, Unknown08: true, Unknown09: true}
	playerKey := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 2, PlayerState: &player}}
	session.selectedCoreOwned, session.restorationSocket = true, 1
	session.resourceJoinGeneration = 3
	session.towerBubble.active = true
	session.towerBubble.current = &bubbleReference{Index: 8, Ordinal: 1, Hash: EmptyDefinitionHash}
	key := StorySensorKey{caydeStashBall, 28, 57} // Independently bound car b bottom.
	revision, err := caydeStashLiftRevision(trial.runtime.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	core.MissionAuthority[key] = PlayerMonitorState{Filter: nullSensorReference(), Unknown08: revision}
	var projected []storySensorCommand
	adapter.Project = func(_ context.Context, _ *activityInstance, command game.Command, state map[string]any) error {
		commands, err := caydeStashEffects(command, state)
		projected = append(projected, commands...)
		return err
	}
	request := func(echo int32, sequence uint32) SelectedAccountRequest {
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
		state := bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[28]), Fields: bapwire.SchemaFields{
			0: {Scalar: 1}, 1: {Scalar: 1}, 2: {Scalar: 0x80000001},
			3: {Scalar: uint64(uint32(echo) ^ 0x80000000)},
		}}
		if err := state.WriteTo(&writer); err != nil {
			t.Fatal(err)
		}
		writer.WriteUint(uint64(sequence), 32)
		writer.WriteBit(false)
		body := writer.Bytes()
		decoded, err := DecodeStorySense(body)
		if err != nil || len(decoded.Records) != 1 || decoded.Records[0].Sensor != key {
			t.Fatal("complete encoded F28 lost its authored identity", err)
		}
		return NewSelectedAccountRequest([8]byte{}, SAKind06, body, 0)
	}
	if err := adapter.Input(ctx, activity, session, request(revision-1, 3)); err != nil {
		t.Fatal(err)
	}
	if len(projected) != 0 || trial.runtime.Snapshot().State["selectedLift"] != "" {
		t.Fatal("normal input accepted an old applied monitor challenge")
	}
	if err := adapter.Input(ctx, activity, session, request(revision, 4)); err != nil {
		t.Fatal(err)
	}
	state := trial.runtime.Snapshot().State
	if state["selectedLift"] != "b" || state["liftMode"] != "ascending" || state["phase"] != "elevator" {
		t.Fatal("normal definition Input did not select only the occupied car", state)
	}
	carCommands := 0
	for _, command := range projected {
		if command.Family == 22 && strings.HasSuffix(command.Name, ".d_elevator") {
			carCommands++
			want := float32(0)
			if command.Name == "specops_ball_elevator_b.d_elevator" {
				want = 1
			}
			if command.DeviceTargets[0].Target != want {
				t.Fatal("normal input moved an unoccupied car", command.Name)
			}
		}
	}
	if carCommands != 3 {
		t.Fatal("normal input omitted matched physical car commands", carCommands)
	}
}

func TestCaydeStashColdSpireInitializerKeepsCacheDisabledWithoutTokenUpdate(t *testing.T) {
	definition := caydeStashDefinition()
	scene, err := destinationPackageScene("cayde-stash", 8)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "cayde-stash", Selection: caydeStashSelection,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream}
	if err := definition.Mission.InitializeScene(core, scene); err != nil {
		t.Fatal("cold resident scene initializer depends on earlier player authority", err)
	}
	key := StorySensorKey{caydeStashMission, 4, 33}
	object, found := core.MissionAuthority[key].(ObjectInitialState)
	if !found || object.Enabled || len(core.currentMissionPlayer(core.primaryPlayerSensorKey()).ObjectTokens) != 0 {
		t.Fatal("cold initialization enabled the unearned cache", object, found)
	}
}

func TestCaydeStashLiftEarnedArrivalReentryRestoresGantrySpawn(t *testing.T) {
	definition := caydeStashDefinition()
	adapter := *definition.Mission
	definition.Mission = &adapter
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", adapter.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	sequence := 0
	send := func(kind string, fields map[string]any) {
		t.Helper()
		sequence++
		state := runtime.Snapshot().State
		data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
			"observationEpoch": state["observationEpoch"], "sequence": sequence}
		for key, value := range fields {
			data[key] = value
		}
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(sequence), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "blast"})
	send("strike.trigger", map[string]any{"name": "goto-ship"})
	send("strike.scene.ready", map[string]any{"id": "spire"})
	send("strike.trigger", map[string]any{"name": "goto-ball"})
	send("strike.squad", map[string]any{"name": "optional:elevator_squad", "authorityGeneration": 1, "generation": 1,
		"quota": []int{1, 1, 1, 1, 1, 1, 1}, "consumedByTemplate": []int{1, 1, 1, 1, 1, 1, 1}})
	revision := runtime.Snapshot().State["liftRevision"]
	send("cayde.lift.monitor", map[string]any{"name": "a:bottom", "revision": revision, "count": 1})
	send("cayde.lift.monitor", map[string]any{"name": "a:top", "revision": revision, "count": 1})
	if runtime.Snapshot().State["phase"] != "bridge" {
		t.Fatal("independent quota/boarding/top fixture did not earn arrival")
	}
	if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: definition.Catalog, Selection: caydeStashSelection,
		Definition: definition.Global, Role: SelectedAccountPrimaryStream,
		ClientSceneInitialized: true, Story: &storyMissionState{Started: true}}
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 1, Unknown08: true, Unknown09: true}
	key := core.primaryPlayerSensorKey()
	core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, Sequence: 1, PlayerState: &player}}
	session := &Session{selectedCore: core, selectedCoreOwned: true, restorationSocket: 1}
	session.towerBubble.current = &bubbleReference{Index: 8, Ordinal: 1, Hash: EmptyDefinitionHash}
	activity := &activityInstance{kind: definition.Kind, selection: caydeStashSelection,
		policy: &definition, game: runtime, sockets: [4]*Session{session}}
	session.activity = activity
	var projected []storySensorCommand
	adapter.Project = func(_ context.Context, _ *activityInstance, command game.Command, state map[string]any) error {
		commands, err := caydeStashEffects(command, state)
		projected = append(projected, commands...)
		return err
	}
	if err := adapter.Resume(t.Context(), activity, "fresh-bridge"); err != nil {
		t.Fatal(err)
	}
	if runtime.Snapshot().State["scene"] != "" || len(projected) != 0 {
		t.Fatal("Resume projected before actual scene readiness")
	}
	if err := adapter.ReconcileScene(t.Context(), activity, session); err != nil {
		t.Fatal(err)
	}
	var life ActivityLifetimeState
	for _, command := range projected {
		if command.Family == 16 {
			life = command.State.(ActivityLifetimeState)
		}
	}
	state := runtime.Snapshot().State
	if state["phase"] != "bridge" || state["liftArrived"] != true ||
		life.Phase != ActivityLifetimePlaying || life.PhaseIndex != 1 || life.MapBubble != 1 ||
		life.SpawnOverrideSlice != 8 || life.SpawnPointName != 0x4fbe0667 {
		t.Fatal("earned bridge reentry omitted its objective/lifetime/gantry recovery", state, life)
	}
	send("cayde.lift.monitor", map[string]any{"name": "b:bottom", "revision": revision, "count": 1})
	if runtime.Snapshot().State["selectedLift"] != "a" {
		t.Fatal("old monitor changed earned arrival after fresh scene admission")
	}
}

func TestCaydeStashFirstLiftAllocatesIndependentMatchedWrappers(t *testing.T) {
	blob, err := os.ReadFile("testdata/cayde-stash-first-lift.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Current int32 `json:"resident_current"`
		Sources []struct {
			Tag, Raw string
			SHA      string `json:"source_sha256"`
			Hex      string `json:"raw_hex"`
			Bytes    int    `json:"bytes"`
		} `json:"sources"`
		Controllers []struct {
			Name, Key string
			Family    int    `json:"variant"`
			Index     int    `json:"index"`
			Tag       string `json:"config_tag"`
		} `json:"controllers"`
		Volumes []struct {
			Key     string
			Offset  int
			Minimum [3]float32
			Maximum [3]float32
		} `json:"volumes"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil || fixture.Current != 8 {
		t.Fatal("independent resident lift fixture", err)
	}
	sources := map[string][]byte{}
	for _, source := range fixture.Sources {
		raw, err := hex.DecodeString(source.Hex)
		hash := sha256.Sum256(raw)
		if err != nil || len(raw) != source.Bytes || hex.EncodeToString(hash[:]) != source.SHA {
			t.Fatal("raw first-lift source changed", source.Tag)
		}
		sources[source.Tag] = raw
	}
	definitions := map[string]struct {
		key StorySensorKey
		raw []byte
	}{}
	for _, definition := range fixture.Controllers {
		if definition.Key != "9d6d5f70" {
			t.Fatal("foreign lift registry")
		}
		definitions[definition.Name] = struct {
			key StorySensorKey
			raw []byte
		}{StorySensorKey{caydeStashBall, definition.Family, definition.Index}, sources[definition.Tag]}
	}
	scene, err := destinationPackageScene("cayde-stash", 8)
	if err != nil {
		t.Fatal(err)
	}
	_, initial, err := caydeStashInitial(scene)
	if err != nil {
		t.Fatal(err)
	}
	var commands []storySensorCommand
	for _, command := range initial {
		if command.Registry == caydeStashBall && command.Family == 4 && strings.HasPrefix(command.Name, "specops_ball_elevator_") {
			commands = append(commands, command)
		}
	}
	if len(commands) != 9 {
		t.Fatalf("first lift allocated %d wrappers; need three cars and six doors", len(commands))
	}
	for _, command := range commands {
		definition, exists := definitions[command.Name]
		key, err := command.sensorKey("cayde-stash")
		if !exists || err != nil || key != definition.key || !command.State.(ObjectInitialState).Enabled || command.Role != 1 {
			t.Fatal("first lift lacks its authored private allocation", command.Name, err)
		}
		controllerName := strings.Replace(command.Name, ".o_", ".d_", 1)
		controller := definitions[controllerName]
		if !bytes.Equal(definition.raw[1072:1080], controller.raw[520:528]) {
			t.Fatal("F22 controller does not match this physical wrapper", command.Name)
		}
	}
	for _, volume := range fixture.Volumes {
		raw := sources["80cc0e71"][volume.Offset : volume.Offset+240]
		if binary.BigEndian.Uint32(raw[8:12]) != caydeStashBall || raw[12] != 58 ||
			volume.Minimum[2] != 23.044817 && volume.Minimum[2] != 310.023987 {
			t.Fatal("boarding volume lost exact lower/top height")
		}
	}
	for _, definition := range fixture.Controllers {
		if definition.Family != 28 {
			continue
		}
		raw := sources[definition.Tag]
		// Marker root348 +72; payload root352 +68. +424 alone is
		// only the second word, not a complete SensorReference.
		if binary.BigEndian.Uint32(raw[420:424]) != caydeStashBall || raw[424] != 58 {
			t.Fatal("monitor is not bound to its authored player volume")
		}
		matched := false
		for _, volume := range fixture.Volumes {
			if bytes.Equal(raw[420:428], sources["80cc0e71"][volume.Offset+8:volume.Offset+16]) {
				matched = true
			}
		}
		if !matched {
			t.Fatal("monitor references a different boarding volume", definition.Name)
		}
	}
}

func TestCaydeStashLiftProjectionUsesEarnedSelectedCarAndRetiresQuota(t *testing.T) {
	state := map[string]any{"scene": "spire", "phase": "elevator", "liftRevision": float64(2),
		"elevatorCleared": true, "selectedLift": "b", "liftMode": "ascending"}
	commands, err := caydeStashLiftCommands(state)
	if err != nil || len(commands) != 24 {
		t.Fatal("incomplete car/door/monitor projection", len(commands), err)
	}
	for _, command := range commands {
		if _, err := command.sensorKey("cayde-stash"); err != nil {
			t.Fatal(err)
		}
		if command.Family == 28 && command.State != (PlayerMonitorState{Filter: nullSensorReference(), Unknown08: 2}) {
			t.Fatal("monitor challenge does not match this admission")
		}
		if command.Family != 22 {
			continue
		}
		target := command.DeviceTargets[0]
		want := float32(0)
		if strings.HasSuffix(command.Name, ".d_door_bottom") && !strings.Contains(command.Name, "_b.") ||
			command.Name == "specops_ball_elevator_b.d_elevator" {
			want = 1
		}
		if target.Target != want || target.Channel != deviceControllerMotionChannel {
			t.Fatal("a different car/door moved", command.Name, target)
		}
	}
	population, err := caydeStashPopulation("elevator", state)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range population {
		if command.Family == 22 {
			t.Fatal("unmatched mission elevator_device remains the boarding effect")
		}
		if squad, ok := command.State.(SquadSensorState); ok {
			if squad.DesiredMemberCounts == nil {
				t.Fatal("earned quota lacks explicit retirement")
			}
			for _, count := range *squad.DesiredMemberCounts {
				if count != 0 {
					t.Fatal("earned seven-member cohort was recreated")
				}
			}
		}
	}
	state["elevatorCleared"] = false
	if _, err := caydeStashLiftCommands(state); err == nil {
		t.Fatal("selected car moved before earned quota")
	}
	state["scene"] = "blast"
	if _, err := caydeStashLiftCommands(state); err == nil {
		t.Fatal("lift projected before actual Spire admission")
	}
}

func TestCaydeStashLiftIngressRequiresSettledPublishedCurrentChallenge(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*activityInstance, *Session, *StorySenseRecord)
		want   bool
	}{
		{name: "current applied native echo", want: true},
		{name: "pre-write monitor echo", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.selectedCore.MissionPublishing = true }},
		{name: "whole effect pending", change: func(a *activityInstance, _ *Session, _ *StorySenseRecord) {
			a.storyPending = map[string]*storyDeliveryPlan{"lift": {}}
		}},
		{name: "not published", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.selectedCore.Published = false }},
		{name: "old echoed challenge", change: func(_ *activityInstance, _ *Session, r *StorySenseRecord) { r.NativeFields[3] = 0x80000001 }},
		{name: "old retained authority", change: func(_ *activityInstance, s *Session, r *StorySenseRecord) {
			s.selectedCore.MissionAuthority[r.Sensor] = PlayerMonitorState{Filter: nullSensorReference(), Unknown08: 1}
		}},
		{name: "old scene", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.towerBubble.current.Index = 16 }},
		{name: "not current player map", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) {
			s.selectedCore.Senses[s.selectedCore.primaryPlayerSensorKey()].PlayerState.Core.ContentOrdinal = 2
		}},
		{name: "load pending", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.selectedCore.Load.GoalPhase = 2 }},
		{name: "withdrawn", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.selectedCore.PeerWithdrawn = true }},
		{name: "foreign owner", change: func(_ *activityInstance, s *Session, _ *StorySenseRecord) { s.selectedCoreOwned = false }},
		{name: "replacement socket", change: func(a *activityInstance, _ *Session, _ *StorySenseRecord) { a.sockets[0] = &Session{} }},
		{name: "reset sequence", change: func(_ *activityInstance, _ *Session, r *StorySenseRecord) { r.Sequence = 0 }},
		{name: "all matched empty", change: func(_ *activityInstance, _ *Session, r *StorySenseRecord) {
			r.NativeFields[0], r.NativeFields[2] = 0, 0x80000000
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", game.Definition{Activity: "lift-guard-test", Source: `(function(ctx) {
                ctx.on("activity.created", function() { ctx.state.scene="spire"; ctx.state.sceneEpoch=2; ctx.state.observationEpoch=3; ctx.state.liftRevision=2; ctx.state.accepted=0; });
                ctx.on("cayde.lift.monitor", function(event) { if(event.count>0) ctx.state.accepted++; });
            })`}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "create", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{caydeStashBall, 28, 55}
			record := StorySenseRecord{Sensor: key, Sequence: 4, NativeFields: map[int]uint64{0: 1, 1: 1, 2: 0x80000001, 3: 0x80000002}}
			core := &selectedAccountCore{Role: SelectedAccountPrimaryStream, Catalog: "cayde-stash", Published: true, ClientSceneInitialized: true, Story: &storyMissionState{Started: true},
				MissionAuthority: map[StorySensorKey]missionSensorState{key: PlayerMonitorState{Filter: nullSensorReference(), Unknown08: 2}}}
			player := initialPlayerSensorState(0)
			player.Core = PlayerCore{ContentOrdinal: 1, Unknown08: true, Unknown09: true}
			playerKey := core.primaryPlayerSensorKey()
			core.Senses = map[StorySensorKey]StorySenseRecord{playerKey: {Sensor: playerKey, Sequence: 2, PlayerState: &player}}
			session := &Session{selectedCoreOwned: true, selectedCore: core, restorationSocket: 1, resourceJoinGeneration: 3}
			session.towerBubble.active = true
			session.towerBubble.current = &bubbleReference{Index: 8, Ordinal: 1}
			activity := &activityInstance{game: runtime, sockets: [4]*Session{session}}
			if test.change != nil {
				test.change(activity, session, &record)
			}
			if err := activity.caydeStashLiftSense(t.Context(), session, StorySenseUpdate{Records: []StorySenseRecord{record}}); err != nil {
				t.Fatal(err)
			}
			want := float64(0)
			if test.want {
				want = 1
			}
			if runtime.Snapshot().State["accepted"] != want {
				t.Fatal("unsafe monitor ingress", runtime.Snapshot().State)
			}
		})
	}
}
