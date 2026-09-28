package bap

import (
	"context"
	"reflect"
	"testing"
)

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
	}{{cosmodromePatrolActivity, 56}, {cosmodromePatrolActivity, 48}, {cosmodromePatrolActivity, 88}, {venusIshtarActivity, 80}} {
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
	if err := world.bindStoryWorld(reference(48)); err != nil {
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
	a := main.activity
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
	if world.Owners[56] != source || world.Owners[48] != target {
		t.Fatal("source preload took target observation ownership")
	}
	if !target.selectedCore.VisitedScenes[48] {
		t.Fatal("requested target never received an entry snapshot")
	}
}
