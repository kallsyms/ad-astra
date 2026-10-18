package bap

import (
	"context"
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Independent retail handoffs keep the source alive while the target stream
// reports that source as Current. Only the target's Requested belongs to it.
func TestPublicWorldAuxiliaryHandoffKeepsSeparateSceneOwners(t *testing.T) {
	for _, test := range []struct {
		name           string
		selection      DirectorSelection
		source, target int32
		role           SelectedAccountStreamRole
	}{
		{"ishtar", venusIshtarActivity, 80, 224, SelectedAccountCurrentWorldStream},
		{"patrol", cosmodromePatrolActivity, 56, 48, SelectedAccountCurrentWorldStream},
		{"ishtar-target", venusIshtarActivity, 80, 224, SelectedAccountTargetWorldStream},
		{"patrol-target", cosmodromePatrolActivity, 56, 48, SelectedAccountTargetWorldStream},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				main, source := admittedPublicWorldForTest(t, test.selection)
				target, _ := admitGeneratedMissionForTest(t, main, "target", test.selection)
				target.selectedCore.Role = test.role
				localGroup := 0
				var foreignGroup towerGroup
				if test.selection == cosmodromePatrolActivity {
					localGroup = 1
					membership := &target.selectedCore.Membership
					membership.Slots[1] = membership.Slots[0]
					foreign := target.selectedCore.Join
					foreign.Identity.CharacterKey++
					foreignGroup = newSelectedAccountGroup(foreign)
					membership.Slots[0] = foreignGroup
					connected := uint32(3)
					membership.Counters[0], membership.Counters[1] = &connected, &connected
				}
				current := &worldReference{bubbleReference: bubbleReference{Index: test.source, Kind: 1}, Peer: &worldPeer{Owner: source.selectedCore.Join.ServiceToken}}
				requested := &worldReference{bubbleReference: bubbleReference{Index: test.target, Kind: 1}, Peer: &worldPeer{}}
				source.selectedCore.Membership.Slots[0].Authority = &worldAuthority{Current: current, Requested: requested}
				source.towerBubble.current = &current.bubbleReference
				source.towerBubble.sensorSequence = 1234
				source.selectedCore.Published, source.selectedCore.ClientSceneInitialized = true, true
				if err := source.claimPublicScene(source.selectedCore, test.source); err != nil {
					t.Fatal(err)
				}
				if _, err := target.publishSelectedAccountCore(NewSelectedAccountRequest(target.serviceToken, SASendClientHeartbeat, nil, 0)); err != nil {
					t.Fatal(err)
				}
				target.outbound = make(chan outboundBatch, 16)
				target.conn = &missionLevelWriteConn{}
				target.crypto, target.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
				var sensorPublications atomic.Int32
				writerDone := make(chan struct{})
				go func() {
					defer close(writerDone)
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-target.outbound:
							err := target.writeMessages(batch.messages)
							if err == nil {
								for _, message := range batch.messages {
									row, parseErr := ParseSelectedAccountResponse(message.payload)
									if parseErr != nil {
										err = parseErr
										break
									}
									if row.RowKind == SASensorAuthUpdate {
										sensorPublications.Add(1)
									}
								}
							}
							if batch.done != nil {
								batch.done <- err
							}
						}
					}
				}()
				defer func() { target.retireSelectedAccountCore(); cancel(); <-writerDone }()
				update := func(authority worldAuthority) {
					t.Helper()
					var w SchemaBitWriter
					w.WriteBit(true)
					writeWorldDelta(&w, authority)
					req := NewSelectedAccountRequest(target.serviceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0)
					if handled, err := target.handleSelectedAccountCore(ctx, req); !handled || err != nil {
						t.Fatalf("authority update: handled=%v err=%v", handled, err)
					}
					synctest.Wait()
					if localGroup != 0 && !reflect.DeepEqual(target.selectedCore.Membership.Slots[0], foreignGroup) {
						t.Fatal("local authority changed foreign group")
					}
					if slot, ok := target.selectedCore.localMembershipGroup(); !ok || slot != localGroup {
						t.Fatalf("lost local group: %d %v", slot, ok)
					}
				}
				state := int8(3)
				update(worldAuthority{WorldPresent: true, Current: current, Requested: requested, State: &state})
				core := target.selectedCore
				if core.PublicWorld.Owners[test.source].session != source || core.PublicWorld.Owners[test.target].session != target {
					t.Fatal("overlap lost separate owners")
				}
				if core.ClientSceneInitialized || target.towerBubble.active || core.VisitedScenes[test.source] || !core.VisitedScenes[test.target] {
					t.Fatal("foreign Current committed or initialized source scene")
				}
				ownedTarget := *requested
				ownedTarget.Peer = &worldPeer{Owner: core.Join.ServiceToken}
				update(worldAuthority{WorldPresent: true, Requested: &ownedTarget})
				update(worldAuthority{State: &state}) // sparse input retains owner selection
				ref, committed := core.sceneReference(&target.towerBubble)
				if ref == nil || ref.Index != test.target || committed {
					t.Fatal("sparse update lost pending target")
				}
				if ref, committed := source.selectedCore.sceneReference(&source.towerBubble); ref == nil || ref.Index != test.source || !committed {
					t.Fatal("target stole source's active scene")
				}
				rows, err := target.destinationCoreSensorSnapshot(NewSelectedAccountRequest(target.serviceToken, SAActivityClientRequestRefresh, nil, 0))
				if err != nil || len(rows) != 1 {
					t.Fatalf("target refresh: rows=%d err=%v", len(rows), err)
				}
				if core.VisitedScenes[test.source] {
					t.Fatal("refresh initialized foreign source")
				}
				scene, err := destinationPackageScene(core.Catalog, test.target)
				if err != nil {
					t.Fatal(err)
				}
				allowed := map[StorySensorKey]bool{}
				for _, definition := range scene.Sensors {
					key, err := definition.sensorKey()
					if err != nil {
						t.Fatal(err)
					}
					allowed[key] = sensorResourceScopeAllows(definition, core.Role) && definition.Global
					if !definition.Global && core.VisitedSensors[key] {
						t.Fatalf("preload marked deferred local sensor visited: %v", key)
					}
				}
				records, err := readInitialSensorRecords(rows[0].Body)
				if err != nil {
					t.Fatal(err)
				}
				for key := range records {
					if !allowed[key] {
						t.Fatalf("refresh emitted foreign scene sensor %v", key)
					}
				}
				musicKey := StorySensorKey{0x726e51de, 5, 19}
				retainedMusic := SequenceSensorState{StartTick: 901, Marker: SequenceStoppedMarker, Source: SensorReference{Registry: 1, Family: 5, Index: 2}}
				if test.selection == venusIshtarActivity {
					assertPublicSequenceAuthority(t, records[musicKey], SequenceSensorState{Source: nullSensorReference()})
					core.retainMissionSensorState(musicKey, retainedMusic)
				}
				// An admitted preload already owns the map namespace. Empty
				// source abdication precedes the target's owned Current in
				// retail Ishtar; a sparse readiness update must not reacquire
				// it or replay preload initialization.
				sourceSlot, ok := sensorSlotForBubble(test.source)
				if !ok {
					t.Fatal("invalid source map")
				}
				owner := target.towerBubble.sensorOwners[sourceSlot]
				if target.towerBubble.sensorOwner == 0 || !owner.enabled || owner.owner != target.towerBubble.sensorOwner {
					t.Fatal("test admission did not acquire the source map with its nonzero owner")
				}
				generation := target.towerBubble.sensorOwners[sourceSlot].generation
				release := NewSelectedAccountRequest(target.serviceToken, 0x20, authorityTestBody(byte(sourceSlot), 0, false), 0)
				if handled, err := target.handleSelectedAccountCore(ctx, release); !handled || err != nil {
					t.Fatalf("preload abdication: handled=%v err=%v", handled, err)
				}
				if target.towerBubble.sensorOwners[sourceSlot].enabled || !target.towerBubble.sensorReleased[sourceSlot] || !target.towerBubble.handoff {
					t.Fatal("admitted C20 did not withdraw the owned source map")
				}
				beforeSparse := sensorPublications.Load()
				loading := int8(2)
				update(worldAuthority{State: &loading})
				if sensorPublications.Load() != beforeSparse {
					t.Fatal("sparse preload update republished sensor initialization")
				}
				if target.towerBubble.sensorOwners[sourceSlot].enabled || !target.towerBubble.sensorReleased[sourceSlot] || !target.towerBubble.handoff {
					t.Fatal("sparse preload update prematurely reacquired source ownership")
				}
				update(worldAuthority{WorldPresent: true, Current: &ownedTarget})
				if !target.towerBubble.sensorOwners[sourceSlot].enabled || target.towerBubble.sensorReleased[sourceSlot] || target.towerBubble.sensorOwners[sourceSlot].generation != generation+1 {
					t.Fatal("committed target did not reacquire source exactly once")
				}
				if !core.ClientSceneInitialized || !target.towerBubble.active {
					t.Fatal("own Current did not commit target")
				}
				localVisited := false
				for _, definition := range scene.Sensors {
					key, err := definition.sensorKey()
					if err != nil {
						t.Fatal(err)
					}
					if !definition.Global && sensorResourceScopeAllows(definition, core.Role) && core.VisitedSensors[key] {
						localVisited = true
					}
				}
				if !localVisited {
					t.Fatal("committed scene omitted local initialization")
				}
				// Both membership references can become foreign while this
				// service retains its resident global registry.
				update(worldAuthority{WorldPresent: true, Current: current, Requested: current})
				if core.ClientSceneInitialized || target.towerBubble.active {
					t.Fatal("foreign Current retained committed-client state")
				}
				reference, committed := core.sceneReference(&target.towerBubble)
				if reference == nil || reference.Index != test.target || committed {
					t.Fatal("foreign membership discarded or changed admitted scene binding")
				}
				rows, err = target.destinationCoreSensorSnapshot(NewSelectedAccountRequest(target.serviceToken, SAActivityClientRequestRefresh, nil, 0))
				if err != nil || len(rows) != 1 {
					t.Fatalf("resident global refresh: %d %v", len(rows), err)
				}
				records, err = readInitialSensorRecords(rows[0].Body)
				if err != nil {
					t.Fatal(err)
				}
				for key := range records {
					if !allowed[key] {
						t.Fatalf("resident refresh emitted local/foreign sensor %v", key)
					}
				}
				update(worldAuthority{WorldPresent: true, Current: &ownedTarget})
				if !core.ClientSceneInitialized || !target.towerBubble.active {
					t.Fatal("owned re-entry did not initialize manager")
				}
				if test.selection == venusIshtarActivity {
					assertPublicSequenceAuthority(t, records[musicKey], retainedMusic)
					if !reflect.DeepEqual(core.MissionAuthority[musicKey], retainedMusic) {
						t.Fatal("owned re-entry restarted ambient music")
					}
				}

				if source.towerBubble.sensorSequence != 1234 || !source.selectedCore.ClientSceneInitialized {
					t.Fatal("target handoff changed source clock or scene lifetime")
				}
				conflict, _ := admitGeneratedMissionForTest(t, main, "conflict", test.selection)
				if err := conflict.claimPublicScene(conflict.selectedCore, test.target); err == nil {
					t.Fatal("simultaneous scene conflict accepted")
				}
			})
		})
	}
}

func admittedPublicWorldForTest(t *testing.T, selection DirectorSelection) (*Session, *Session) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "public-world")
	_, _ = main.resourceActivity.selectActivity(selection)
	_, _ = admitGeneratedMissionForTest(t, main, "primary", selection)
	world, _ := admitGeneratedMissionForTest(t, main, "ambient", selection)
	return main, world
}

func TestPublicWorldPopulationRetainsClearedDemandAndOwner(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, test := range []struct {
		selection DirectorSelection
		index     int32
	}{{cosmodromePatrolActivity, 56}, {cosmodromePatrolActivity, 48}, {cosmodromePatrolActivity, 88}, {venusIshtarActivity, 80},
		{moonPatrolActivity, 16}, {marsPatrolActivity, 112}, {venusPatrolActivity, 120}, {installedStrikeActivities[288].Selection, 152}} {
		main, s := admittedPublicWorldForTest(t, test.selection)
		core := s.selectedCore
		if err := s.claimPublicScene(core, test.index); err != nil {
			t.Fatal(err)
		}
		if _, err := core.destinationSensorSnapshot(test.index, true); err != nil {
			t.Fatal(err)
		}
		scene := core.PublicWorld.Scenes[test.index]
		total := 0
		var chosen StorySensorKey
		for key, value := range scene.Authority {
			if squad, ok := value.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
				for _, count := range *squad.DesiredMemberCounts {
					total += int(count)
					if count > 0 {
						chosen = key
					}
				}
			}
		}
		if total == 0 || total > core.PublicWorld.PopulationBudget {
			t.Fatalf("unpopulated or over budget: %d", total)
		}
		before := scene.Authority[chosen].(SquadSensorState)
		// An absent count and an initial empty observation do not clear a spawn.
		core.observePublicPopulation(s, test.index, StorySenseRecord{Sensor: chosen, NativeFields: map[int]uint64{3: 0}})
		if scene.Squads[chosen].Cleared {
			t.Fatal("initial empty state cleared demand")
		}
		core.observePublicPopulation(s, test.index, StorySenseRecord{Sensor: chosen, NativeFields: map[int]uint64{3: 2}})
		core.observePublicPopulation(s, test.index, StorySenseRecord{Sensor: chosen})
		core.observePublicPopulation(s, test.index, StorySenseRecord{Sensor: chosen, NativeFields: map[int]uint64{3: 0}})
		if !scene.Squads[chosen].Cleared {
			t.Fatal("population disappearance not retained")
		}
		for _, reset := range []bool{false, true} {
			if _, err := core.destinationSensorSnapshot(test.index, reset); err != nil {
				t.Fatal(err)
			}
		}
		after := scene.Authority[chosen].(SquadSensorState)
		if *before.Generation != *after.Generation || *before.SpawnSeed != *after.SpawnSeed {
			t.Fatal("clear restarted generation")
		}
		for _, count := range *after.DesiredMemberCounts {
			if count != 0 {
				t.Fatal("refresh resurrected population")
			}
		}
		replacement, _ := admitGeneratedMissionForTest(t, main, "replacement", test.selection)
		if err := replacement.claimPublicScene(replacement.selectedCore, test.index); err == nil {
			t.Fatal("overlapping socket stole world")
		}
		s.closed.Store(true)
		if err := replacement.claimPublicScene(replacement.selectedCore, test.index); err != nil {
			t.Fatal(err)
		}
		if _, err := replacement.selectedCore.destinationSensorSnapshot(test.index, true); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(after, replacement.selectedCore.MissionAuthority[chosen]) {
			t.Fatal("replacement lost cleared state")
		}
		oldWorld := core.PublicWorld
		_, _ = main.resourceActivity.selectActivity(test.selection)
		main.resourceActivity.Generation++ // a new launch, not a duplicate Director request
		_, _ = admitGeneratedMissionForTest(t, main, "fresh", test.selection)
		fresh, _ := admitGeneratedMissionForTest(t, main, "fresh-world", test.selection)
		if fresh.selectedCore.PublicWorld == oldWorld {
			t.Fatal("new selection inherited prior world")
		}
		req := NewSelectedAccountRequest(s.serviceToken, SAActivityClientRequestRefresh, nil, 0)
		if _, err := s.destinationCoreSensorSnapshot(req); err == nil {
			t.Fatal("stale selection kept observation rights")
		}
	}
}

func TestPublicWorldNeedsAdmittedLifetime(t *testing.T) {
	core := selectedAccountCore{Catalog: "patrol_world", Role: SelectedAccountCurrentWorldStream}
	if _, err := core.destinationSensorSnapshot(56, true); err == nil {
		t.Fatal("unowned world generated state")
	}
}

func TestPublicWorldMothyardsBindingUsesAuthoredMap(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, "mothyards-binding")
	_, _ = main.resourceActivity.selectActivity(warmindActivity)
	main.activity = &activityInstance{kind: "warmind"}
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", warmindActivity)
	if err := primary.attachGeneratedMission("warmind"); err != nil {
		t.Fatal(err)
	}
	world, _ := admitGeneratedMissionForTest(t, main, "world", warmindActivity)
	reference := func(index int32) worldAuthority {
		return worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: index}}}
	}
	if err := world.bindStoryWorld(reference(0)); err != nil {
		t.Fatal(err)
	}
	if world.missionInstance() != nil {
		t.Fatal("Skywatch claimed Mothyards route")
	}
	source, _ := admitGeneratedMissionForTest(t, main, "source", warmindActivity)
	handoff := worldAuthority{
		Current:   &worldReference{bubbleReference: bubbleReference{Index: 0}, Peer: &worldPeer{Owner: source.selectedCore.Join.ServiceToken}},
		Requested: &worldReference{bubbleReference: bubbleReference{Index: 48}, Peer: &worldPeer{Owner: world.selectedCore.Join.ServiceToken}},
	}
	if err := world.bindStoryWorld(handoff); err != nil {
		t.Fatal(err)
	}
	if world.restorationSocket != 3 || main.activity.sockets[2] != world {
		t.Fatal("Mothyards owner not bound")
	}
	_, _ = main.resourceActivity.selectActivity(restorationActivity)
	if err := world.bindStoryWorld(reference(48)); err == nil {
		t.Fatal("stale world rebound")
	}
}

func TestPublicWorldRoutingUsesPrimaryAuthorityWithoutAmbientRegistry(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, "shore-routing")
	_, _ = main.resourceActivity.selectActivity(warmindActivity)
	main.activity = &activityInstance{kind: "warmind"}
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", warmindActivity)
	if err := primary.attachGeneratedMission("warmind"); err != nil {
		t.Fatal(err)
	}
	world, _ := admitGeneratedMissionForTest(t, main, "shore", warmindActivity)
	ref := bubbleReference{Index: 88}
	if err := world.bindStoryWorld(worldAuthority{Current: &worldReference{bubbleReference: ref}}); err != nil {
		t.Fatal(err)
	}
	primary.selectedCore.Published, world.selectedCore.Published = true, true
	primary.towerBubble.current, world.towerBubble.current = &ref, &ref
	if err := world.claimPublicScene(world.selectedCore, 88); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{0x79d97fdd, 29, 20}
	// Authority is published by the primary, not by the incident transport.
	for _, endpoint := range []*Session{primary, world} {
		body, err := endpoint.selectedCore.buildDestinationSensorSnapshot(88, true, true)
		if err != nil {
			t.Fatal(err)
		}
		stream, _, _, _ := admissionStreamForTest(t, body)
		for _, record := range stream.Records {
			if endpoint == world && record.Key == key {
				t.Fatal("companion published primary trigger")
			}
		}
		if endpoint == world {
			if _, exists := endpoint.selectedCore.MissionAuthority[key]; exists {
				t.Fatal("companion initialized primary lifetime")
			}
		} else {
			assertMissionTriggerGates(t, []SelectedAccountResponse{{RowKind: SASensorAuthUpdate, Body: body}}, map[StorySensorKey]TriggerInitialState{key: {Enabled: true}})
		}
	}
	a := main.activity
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	runtime, err := game.OpenDefinition(ctx, "shore-routing", "owner", game.WarmindDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	a.game = runtime
	a.owner = account.ID + "/" + character.ID
	for _, endpoint := range []*Session{primary, world} {
		endpoint.outbound = make(chan outboundBatch, 8)
		endpoint.conn = &storyPartialWriteConn{}
		endpoint.cryptoReady, endpoint.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	}
	// Use a real companion incident, changing only its authenticated player.
	row := loadFixtureBAPFrameMatchingForTest(t, restorationFixtureSource, func(row fixtureFrameRow) bool {
		if row.ID != int(MsgSelectedAccountReq) || row.FrameOrder != 56632 {
			return false
		}
		request, err := ParseSelectedAccountRequest(row.Payload)
		return err == nil && request.Kind == SAIncident
	}, "missing Shore arrival incident")
	req, err := ParseSelectedAccountRequest(row.Payload)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	sendArrival := func(player uint64) {
		t.Helper()
		trigger.Header.Subject.Key = player
		trigger.Player.CharacterKey = player
		var payload SchemaBitWriter
		if err := trigger.Header.write(&payload); err != nil {
			t.Fatal(err)
		}
		if err := trigger.Player.write(&payload); err != nil {
			t.Fatal(err)
		}
		if err := trigger.Sensor.write(&payload); err != nil {
			t.Fatal(err)
		}
		payload.WriteUint(uint64(trigger.Unknown48), 32)
		incident.Payload = payload.Bytes()
		body, err := incident.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			done <- a.warmindObjectiveInput(ctx, world, NewSelectedAccountRequest(world.serviceToken, SAIncident, body, 0))
		}()
		for {
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
				return
			case batch := <-primary.outbound:
				if err := finishStoryBatch(primary, batch); err != nil {
					t.Fatal(err)
				}
			case batch := <-world.outbound:
				if err := finishStoryBatch(world, batch); err != nil {
					t.Fatal(err)
				}
			case <-ctx.Done():
				t.Fatal("arrival publication timed out")
			}
		}
	}
	sendArrival(world.selectedCore.PlayerCharacterKey)
	if a.game.Snapshot().State["phase"] != "loading" {
		t.Fatal("arrival bypassed Sparrow prerequisite")
	}
	for i, event := range []game.Event{
		{Type: "activity.ready"},
		{Type: "interaction.evidence", Data: map[string]any{"sensor": "sparrow_link"}},
		{Type: "interaction.evidence", Data: map[string]any{"incident": 2934}},
		{Type: "interaction.evidence", Data: map[string]any{"incident": 2805}},
	} {
		event.ID = fmt.Sprint(i)
		if err := a.game.Dispatch(ctx, event); err != nil {
			t.Fatal(err)
		}
	}
	// The prior interaction is the declared starting state for this route test;
	// its unrelated Sparrow award/publications are covered by their own tests.
	if err := a.game.Drain(ctx, func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	sendArrival(world.selectedCore.PlayerCharacterKey ^ (uint64(1) << 48))
	if a.game.Snapshot().State["phase"] != "reach_shore" {
		t.Fatal("foreign arrival advanced mission")
	}
	sendArrival(world.selectedCore.PlayerCharacterKey)
	if a.game.Snapshot().State["phase"] != "scan_amplifiers" {
		t.Fatal("owned arrival failed to advance")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.ownsRoutedWorldSensor(world, key, world.selectedCore.PlayerCharacterKey) {
		t.Fatal("owned Shore event failed to reach primary")
	}
	for _, character := range []uint64{0, world.selectedCore.PlayerCharacterKey ^ (uint64(1) << 48)} {
		if a.ownsRoutedWorldSensor(world, key, character) {
			t.Fatal("foreign character routed")
		}
	}
	otherMap := bubbleReference{Index: 48}
	primary.towerBubble.current = &otherMap
	if a.ownsRoutedWorldSensor(world, key, world.selectedCore.PlayerCharacterKey) {
		t.Fatal("event crossed world")
	}
	primary.towerBubble.current = &ref
	world.closed.Store(true)
	if a.ownsRoutedWorldSensor(world, key, world.selectedCore.PlayerCharacterKey) {
		t.Fatal("closed sibling routed")
	}
	scene, err := destinationPackageScene(world.selectedCore.Catalog, 88)
	if err != nil {
		t.Fatal(err)
	}
	for _, def := range scene.Sensors {
		candidate, _ := def.sensorKey()
		if candidate == key && sensorResourceScopeAllows(def, world.selectedCore.Role) {
			t.Fatal("mission registry leaked into ambient")
		}
	}
}

func TestPublicEntryEffectsSurviveRefreshAndReplacement(t *testing.T) {
	main, s := admittedPublicWorldForTest(t, cosmodromePatrolActivity)
	const index = 88
	if err := s.claimPublicScene(s.selectedCore, index); err != nil {
		t.Fatal(err)
	}
	if _, err := s.selectedCore.destinationSensorSnapshot(index, true); err != nil {
		t.Fatal(err)
	}
	scene, _ := destinationPackageScene(s.selectedCore.Catalog, index)
	objectDef, err := scene.sensorNamed("96268dc5", "obj_m2_o2b_placement._objects[0]", 4)
	if err != nil {
		t.Fatal(err)
	}
	objectKey, _ := objectDef.sensorKey()
	original := s.selectedCore.MissionAuthority[objectKey].(ObjectInitialState)
	if !original.Enabled || len(original.Arguments) != 2 || original.Arguments[0].Filter == nil {
		t.Fatal("entry interaction lost filter binding")
	}
	var sequenceKey StorySensorKey
	for _, def := range scene.Sensors {
		if def.Variant == 5 && sensorResourceScopeAllows(def, s.selectedCore.Role) {
			sequenceKey, _ = def.sensorKey()
			break
		}
	}
	_, _, err = s.selectedCore.applyMissionSensorCommand(sequenceKey, SequenceSensorState{Marker: 0, Source: nullSensorReference()}, false, 777)
	if err != nil {
		t.Fatal(err)
	}
	original.Enabled = false
	_, _, err = s.selectedCore.applyMissionSensorCommand(objectKey, original, false, 778)
	if err != nil {
		t.Fatal(err)
	}
	s.closed.Store(true)
	replacement, _ := admitGeneratedMissionForTest(t, main, "replacement", cosmodromePatrolActivity)
	if err := replacement.claimPublicScene(replacement.selectedCore, index); err != nil {
		t.Fatal(err)
	}
	for _, reset := range []bool{true, false, true} {
		if _, err := replacement.selectedCore.destinationSensorSnapshot(index, reset); err != nil {
			t.Fatal(err)
		}
		sequence := replacement.selectedCore.MissionAuthority[sequenceKey].(SequenceSensorState)
		object := replacement.selectedCore.MissionAuthority[objectKey].(ObjectInitialState)
		if sequence.Marker != 0 || sequence.StartTick != 777 || object.Enabled {
			t.Fatal("entry defaults overwrote progressed state")
		}
	}
}

func TestPublicTargetAdmissionDoesNotLetSourceStealTargetScene(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	main, source := admittedPublicWorldForTest(t, cosmodromePatrolActivity)
	target, _ := admitGeneratedMissionForTest(t, main, "target", cosmodromePatrolActivity)
	source.towerBubble.current = &bubbleReference{Index: 56, Kind: 1}
	source.selectedCore.Membership.Slots[0].Authority = &worldAuthority{Current: &worldReference{
		bubbleReference: *source.towerBubble.current,
		Peer:            &worldPeer{Owner: source.selectedCore.Join.ServiceToken},
	}}
	for _, session := range []*Session{source, target} {
		session.outbound = make(chan outboundBatch, 8)
		go func(s *Session) {
			for {
				select {
				case <-ctx.Done():
					return
				case batch := <-s.outbound:
					if batch.done != nil {
						batch.done <- nil
					}
				}
			}
		}(session)
		if _, err := session.publishSelectedAccountCore(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0)); err != nil {
			t.Fatal(err)
		}
	}
	targetRef := &worldReference{bubbleReference: bubbleReference{Index: 48, Kind: 1}}
	for _, session := range []*Session{source, target, source} {
		var w SchemaBitWriter
		w.WriteBit(true)
		writeWorldDelta(&w, worldAuthority{Requested: targetRef})
		handled, err := session.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(session.serviceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0))
		if err != nil || !handled {
			t.Fatal("handoff", err)
		}
	}
	world := source.selectedCore.PublicWorld
	if world.Owners[56].session != source || world.Owners[48].session != target {
		t.Fatal("source preload took target observation ownership")
	}
	if !target.selectedCore.VisitedScenes[48] {
		t.Fatal("requested target never received an entry snapshot")
	}
}

func TestPublicSceneRetirementReleasesOnlyExactAdmission(t *testing.T) {
	ctx := context.Background()
	main, source := admittedPublicWorldForTest(t, cosmodromePatrolActivity)
	target, _ := admitGeneratedMissionForTest(t, main, "live-target", cosmodromePatrolActivity)
	old := source.selectedCore
	world := old.PublicWorld
	for _, claim := range []struct {
		session *Session
		index   int32
	}{{source, 56}, {target, 48}} {
		if err := claim.session.claimPublicScene(claim.session.selectedCore, claim.index); err != nil {
			t.Fatal(err)
		}
	}
	if err := target.claimPublicScene(target.selectedCore, 56); err == nil {
		t.Fatal("concurrent live target stole source scene")
	}
	retained := &publicSceneState{Authority: map[StorySensorKey]missionSensorState{}}
	world.Scenes[56] = retained
	joinBody, err := old.Join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	join := NewSelectedAccountRequest(source.serviceToken, SAJoinRequest, joinBody, 0)
	leave := NewSelectedAccountRequest(source.serviceToken, SAPeerLeaveRequest, (SelectedAccountPeerLeaveBody{}).Marshal(), 0)
	if handled, err := source.handleSelectedAccountCore(ctx, leave); err != nil || !handled {
		t.Fatal("leave", err)
	}
	if source.closed.Load() || source.selectedCore != nil || world.Owners[56].session != nil || !world.Owners[48].matches(target, target.selectedCore) || world.Scenes[56] != retained {
		t.Fatal("leave lost retained world, kept retired claim, or affected live target")
	}
	if err := source.observeResourceJoin(ctx, join.Marshal()); err != nil {
		t.Fatal(err)
	}
	if _, err := source.admitSelectedAccountCore(ctx, join, cosmodromePatrolActivity); err != nil {
		t.Fatal(err)
	}
	fresh := source.selectedCore
	if fresh == old || fresh.PublicWorld != world {
		t.Fatal("readmission lost lifetime distinction")
	}
	if err := source.claimPublicScene(fresh, 56); err != nil {
		t.Fatal(err)
	}
	monitor := StorySensorKey{0x1234, 28, 1}
	retained.InitialMonitorSenses = map[StorySensorKey]PlayerMonitorSense{monitor: {}}
	old.observePublicMonitor(source, 56, StorySenseRecord{Sensor: monitor})
	if _, present := retained.InitialMonitorSenses[monitor]; !present {
		t.Fatal("late old-core observation invalidated the readmitted owner's sensed state")
	}
	fresh.observePublicMonitor(source, 56, StorySenseRecord{Sensor: monitor})
	if _, present := retained.InitialMonitorSenses[monitor]; present {
		t.Fatal("current admission could not update its retained monitor lifetime")
	}
	source.mu.Lock()
	source.releasePublicSceneClaims(old)
	source.mu.Unlock()
	if !world.Owners[56].matches(source, fresh) {
		t.Fatal("late old-admission cleanup released same socket's new claim")
	}
	if err := source.claimPublicScene(old, 56); err == nil {
		t.Fatal("retired core reclaimed ownership")
	}
	if err := target.claimPublicScene(target.selectedCore, 56); err == nil {
		t.Fatal("readmitted owner lost conflict protection")
	}
	source.retireSelectedAccountCore()
	if err := target.claimPublicScene(target.selectedCore, 56); err != nil {
		t.Fatal("retired open socket blocked legitimate replacement", err)
	}
	if world.Scenes[56] != retained {
		t.Fatal("replacement recreated retained scene state")
	}
}

func assertPublicSequenceAuthority(t *testing.T, record initialSensorRecord, expected SequenceSensorState) {
	t.Helper()
	r := newBubbleReader(record.Data)
	r.bit()
	present := r.bit()
	actual := SequenceSensorState{StartTick: int32(uint32(r.u(32)) ^ 0x80000000), Marker: uint8(r.u(8))}
	for count := r.u(2); count > 0; count-- {
		actual.Arguments = append(actual.Arguments, uint32(r.u(32)))
	}
	actual.Source = readSensorReference(r)
	if r.err != nil || !present || r.BitOffset() != record.Bits || !reflect.DeepEqual(actual, expected) {
		t.Fatal("incorrect ambient music authority", actual, expected, r.err)
	}
}

func TestOtherVenusAreaAmbientMusicRemainsStopped(t *testing.T) {
	_, s := admittedPublicWorldForTest(t, venusIshtarActivity)
	body, err := s.selectedCore.destinationSensorSnapshot(32, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	assertPublicSequenceAuthority(t, records[StorySensorKey{0xe7880c24, 5, 16}], SequenceSensorState{StartTick: -1, Marker: SequenceStoppedMarker, Source: nullSensorReference()})
}
