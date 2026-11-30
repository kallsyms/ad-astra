package bap

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestGeneratedStoryLeaveCompletesWithoutGameplayAdmission(t *testing.T) {
	t.Parallel()
	for _, selection := range []DirectorSelection{cosmodromePatrolActivity, restorationActivity} {
		main := newPeerPublicationSession(t, NewRegistry(), nil, "story-leave")
		_, _ = main.resourceActivity.selectActivity(selection)
		session, join := admitGeneratedMissionForTest(t, main, "primary", selection)
		leave := NewSelectedAccountRequest(join.ServiceToken, SAPeerLeaveRequest, (SelectedAccountPeerLeaveBody{}).Marshal(), 0)
		if err := session.handleGeneratedStory(t.Context(), leave); err != nil {
			t.Fatal("legitimate departure failed after retiring admission:", err)
		}
		if session.selectedCore != nil || session.resourceJoin != nil || session.closed.Load() {
			t.Fatal("departure kept its admission or closed the transport")
		}
	}
}

func TestGeneratedStoryRejectsRetiredAndUnknownReplayFallback(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "story-ownership")
	_, _ = main.resourceActivity.selectActivity(restorationActivity)
	old := &activityInstance{kind: "restoration", id: "old"}
	main.activity = old
	primary, req := admitGeneratedMissionForTest(t, main, "story", restorationActivity)
	if err := primary.attachGeneratedMission("restoration"); err != nil {
		t.Fatal(err)
	}
	old.retired = true
	_, _ = main.resourceActivity.selectActivity(devilsLairActivity)
	main.activity = &activityInstance{kind: "devils-lair", id: "new"}
	for _, kind := range []SelectedAccountKind{SAClientAuthoritativeDataUpdate, SAKind06, 0x7f} {
		request := NewSelectedAccountRequest(req.ServiceToken, kind, nil, 0)
		if err := primary.handleSelectedAccount(context.Background(), Plaintext{Payload: request.Marshal()}); err == nil {
			t.Fatal("retired generated request was accepted", kind)
		}
	}
	primary.selectedCore = nil
	if !primary.selectedCoreOwned {
		t.Fatal("generated owner latch cleared")
	}
	handled, err := primary.handleSelectedAccountCore(context.Background(), NewSelectedAccountRequest(req.ServiceToken, SAKind06, nil, 0))
	if !handled || err == nil {
		t.Fatal("missing generated core fell through to captured handlers")
	}
}

func TestScopedDestinationAuthorityCannotLeakIntoAnotherRole(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		primary, ambient string
		index            int32
		foreign          StorySensorKey
	}{
		{"guardian", "patrol_world", 8, StorySensorKey{0x8cde803a, 1, 1}},
		{"moon", "moon_world", 16, StorySensorKey{0xbb01bfea, 4, 0}},
		{"mars", "mars_world", 0, StorySensorKey{0x01b383f2, 4, 0}},
		{"venus", "venus_world", 80, StorySensorKey{0xb9d50318, 4, 0}},
	} {
		t.Run(test.primary, func(t *testing.T) {
			primary := selectedAccountCore{Catalog: test.primary, Role: SelectedAccountPrimaryStream, MissionAuthority: map[StorySensorKey]missionSensorState{test.foreign: ObjectInitialState{Enabled: true}}}
			body, err := primary.destinationSensorSnapshot(test.index, true)
			if err != nil {
				t.Fatal(err)
			}
			records, err := readInitialSensorRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			if _, exists := records[test.foreign]; exists {
				t.Fatal("retained auxiliary authority leaked into primary scene")
			}
			if _, exists := records[StorySensorKey{0x4786c0e0, 16, 3}]; !exists {
				t.Fatal("primary common authority disappeared")
			}
			ambient := selectedAccountCore{Catalog: test.ambient, Role: SelectedAccountCurrentWorldStream}
			ambient.Membership = initialSelectedAccountMembership(ambient.Join)
			ambient.Membership.Slots[0].Authority = &worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: test.index}}}

			if hasPublicEncounters(test.ambient) {
				selection := cosmodromePatrolActivity
				for candidate, definition := range activityDefinitions {
					if definition.Catalog == test.primary {
						selection = candidate
						break
					}
				}
				_, owner := admittedPublicWorldForTest(t, selection)
				ambient.PublicWorld = owner.selectedCore.PublicWorld
			}
			body, err = ambient.destinationSensorSnapshot(test.index, true)
			if err != nil {
				t.Fatal(err)
			}
			records, err = readInitialSensorRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			if _, exists := records[test.foreign]; !exists {
				t.Fatal("ambient lost authored authority")
			}
			if _, exists := records[StorySensorKey{0x4786c0e0, 16, 3}]; exists {
				t.Fatal("primary common authority leaked into ambient scene")
			}
		})
	}
	if sensorResourceScopeAllows(SensorInitialDefinition{}, SelectedAccountPrimaryStream) || sensorResourceScopeAllows(SensorInitialDefinition{}, SelectedAccountCurrentWorldStream) {
		t.Fatal("missing source provenance grants scope")
	}
}

func TestStorySceneReentryRetainsClearedEncounterAndSeed(t *testing.T) {
	t.Parallel()
	core := selectedAccountCore{Catalog: "restoration", Role: SelectedAccountPrimaryStream, Story: &storyMissionState{Kind: "restoration"}, MissionSeed: 0x8123456789abcdef}
	if _, err := core.destinationSensorSnapshot(104, true); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{0x7556a7bb, 1, 5}
	squad, ok := core.MissionAuthority[key].(SquadSensorState)
	if !ok || squad.SpawnSeed == nil || squad.Generation == nil {
		t.Fatal("entry did not create owned encounter generation")
	}
	seed, generation := *squad.SpawnSeed, *squad.Generation
	squad.DesiredMemberCounts = resourcePointer([]int16{0, 0})
	core.MissionAuthority[key] = squad
	for _, reset := range []bool{false, true} {
		if _, err := core.destinationSensorSnapshot(104, reset); err != nil {
			t.Fatal(err)
		}
		current := core.MissionAuthority[key].(SquadSensorState)
		if !reflect.DeepEqual(*current.DesiredMemberCounts, []int16{0, 0}) || *current.SpawnSeed != seed || *current.Generation != generation {
			t.Fatal("refresh or re-entry resurrected an encounter")
		}
	}
}

func TestStoryPlayerTokenUpdatePreservesCurrentPlayer(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	a := &activityInstance{kind: "restoration"}
	character := uint64(0xf123456789abcdef)
	key := StorySensorKey{0x4786c0e0, 12, 5}
	live := initialPlayerSensorState(character)
	live.LevelMetric = 37
	live.Core = PlayerCore{ContentOrdinal: 13, DefinitionHash: 0xaabbccdd, Unknown08: true, Unknown09: true}
	live.Adjustments = []PlayerAdjustment{{Unknown00: 3, Unknown04: 4}}
	core := &selectedAccountCore{Catalog: "restoration", Story: &storyMissionState{Kind: "restoration"}, Role: SelectedAccountPrimaryStream, PlayerCharacterKey: character, Senses: map[StorySensorKey]StorySenseRecord{key: {Sensor: key, PlayerState: &live}}}
	target := &Session{selectedCore: core, selectedCoreOwned: true, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 1)}
	a.sockets[0] = target
	go func() {
		select {
		case batch := <-target.outbound:
			batch.done <- nil
		case <-ctx.Done():
		}
	}()
	if err := a.projectStoryCommands(ctx, "tokens", []storySensorCommand{{Role: 1, Registry: key.Key, Name: "players[0]", Family: 12, PlayerTokens: resourcePointer([]uint32{0x12345678})}}); err != nil {
		t.Fatal(err)
	}
	current := core.MissionAuthority[key].(missionPlayerState).PlayerSensorState
	if current.LevelMetric != 37 || current.Core != live.Core || !reflect.DeepEqual(current.Adjustments, live.Adjustments) || current.CharacterKey != character {
		t.Fatal("interaction update replaced current player observations or identity")
	}
	if !reflect.DeepEqual(current.ObjectTokens, []uint32{0x12345678}) {
		t.Fatal("interaction update omitted token")
	}
}

func TestStoryWorldReplacementRetainsAuthorityBeforeScene(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "story-world-resume")
	_, _ = main.resourceActivity.selectActivity(restorationActivity)
	mission := &activityInstance{kind: "restoration", id: "first"}
	main.activity = mission
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", restorationActivity)
	if err := primary.attachGeneratedMission("restoration"); err != nil {
		t.Fatal(err)
	}
	authority := worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Ordinal: 56, Index: 56, Hash: 0x2ea8fb98, Kind: 1}}}
	old, _ := admitGeneratedMissionForTest(t, main, "world", restorationActivity)
	if err := old.bindStoryWorld(authority); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{0xd7f68da0, 4, 52}
	old.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{key: ObjectInitialState{Generation: 3, Enabled: false}}
	seed := old.selectedCore.MissionSeed
	old.towerBubble.sensorSequence = 1234
	overlap, _ := admitGeneratedMissionForTest(t, main, "overlap", restorationActivity)
	if err := overlap.bindStoryWorld(authority); err == nil {
		t.Fatal("overlapping live auxiliary replaced the owner")
	}
	old.closed.Store(true)
	if err := overlap.bindStoryWorld(authority); err != nil {
		t.Fatal(err)
	}
	if overlap.selectedCore.MissionSeed != seed || overlap.towerBubble.sensorSequence != 1234 {
		t.Fatal("replacement discarded instance seed or clock")
	}
	body, err := overlap.selectedCore.destinationSensorSnapshot(56, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := records[key]; ok {
		t.Fatal("replacement published local object before scene commit")
	}
	overlap.selectedCore.Membership.Slots[0].Authority = &authority
	body, err = overlap.selectedCore.buildDestinationSensorSnapshot(56, true, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err = readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := records[key]; !ok {
		t.Fatal("committed replacement omitted retained object")
	}
	state := overlap.selectedCore.MissionAuthority[key].(ObjectInitialState)
	if state.Enabled || state.Generation != 3 {
		t.Fatal("first replacement snapshot resurrected interaction")
	}
	if err := old.validateActivityServiceLease(*old.resourceJoin); err == nil {
		t.Fatal("former auxiliary still owns mutation lease")
	}
	_, _ = main.resourceActivity.selectActivity(warmindActivity)
	if err := old.bindStoryWorld(authority); err == nil {
		t.Fatal("retired auxiliary rebound after selection")
	}
}
