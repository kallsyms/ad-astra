package bap

import "testing"

func TestStoryPublishedAuthoritySeparatesRolesAndReceipts(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0xd7f68da0, 4, 53}
	primary, world := &Session{resourceJoinGeneration: 3}, &Session{resourceJoinGeneration: 4}
	primaryCore := &selectedAccountCore{Published: true, MissionAuthority: map[StorySensorKey]missionSensorState{key: ObjectInitialState{Generation: 11}}}
	worldCore := &selectedAccountCore{Published: true, MissionAuthority: map[StorySensorKey]missionSensorState{key: ObjectInitialState{Generation: 22}}}
	primaryReceipt, worldReceipt := &missionPublicationReceipt{}, &missionPublicationReceipt{}
	primaryReceipt.written.Store(true)
	plan := &storyDeliveryPlan{
		owners: map[int]*storyDeliveryOwner{
			1: {target: primary, core: primaryCore, generation: 3, baseline: map[StorySensorKey]missionSensorState{key: ObjectInitialState{Generation: 10}}},
			2: {target: world, core: worldCore, generation: 4, baseline: map[StorySensorKey]missionSensorState{key: ObjectInitialState{Generation: 20}}},
		},
		batches: []*storyDeliveryBatch{
			{role: 1, after: map[StorySensorKey]missionSensorState{key: ObjectInitialState{Generation: 11}}, receipt: primaryReceipt},
			{role: 2, after: map[StorySensorKey]missionSensorState{key: ObjectInitialState{Generation: 22}}, receipt: worldReceipt},
		},
	}
	a := &activityInstance{storyPending: map[string]*storyDeliveryPlan{"frozen": plan}}
	assert := func(session *Session, core *selectedAccountCore, want int32) {
		t.Helper()
		got, ok := a.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState)
		if !ok || got.Generation != want {
			t.Fatal("publication crossed stream ownership or write receipt", want, got)
		}
		object, present := a.publishedObjectState(session, core, key)
		if !present || object.Generation != want {
			t.Fatal("published object lookup disagrees with successful authority", want, object)
		}
	}
	assert(primary, primaryCore, 11)
	assert(world, worldCore, 20)
	// A frozen retry with no new whole-write receipt cannot advance authority.
	assert(world, worldCore, 20)
	worldReceipt.written.Store(true)
	assert(world, worldCore, 22)
	assert(primary, primaryCore, 11)
	// Stale owners do not donate a baseline to another join/core.
	world.resourceJoinGeneration++
	assert(world, worldCore, 22)
	world.resourceJoinGeneration--
	for _, mode := range []string{"duplicate role", "duplicate plan"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "duplicate role" {
				plan.owners[3] = plan.owners[2]
				defer delete(plan.owners, 3)
			} else {
				a.storyPending["duplicate"] = plan
				defer delete(a.storyPending, "duplicate")
			}
			if a.publishedStrikeCaptureAuthority(world, worldCore, key) != nil {
				t.Fatal("ambiguous owner acquired authority")
			}
			if _, present := a.publishedObjectState(world, worldCore, key); present {
				t.Fatal("annotation fallback bypassed ambiguous ownership")
			}
		})
	}
}

func TestStoryPublishedObjectAnnotationUsesMatchingRoleBaseline(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0xd7f68da0, 4, 53}
	session := &Session{resourceJoinGeneration: 7}
	core := &selectedAccountCore{Published: true, SensorAuthority: map[StorySensorKey]SensorInitialState{
		key: {Object: &ObjectInitialState{Generation: 9}},
	}}
	a := &activityInstance{storyPending: map[string]*storyDeliveryPlan{"reset": {
		owners: map[int]*storyDeliveryOwner{2: {target: session, core: core, generation: 7,
			initial: map[StorySensorKey]SensorInitialState{key: {Object: &ObjectInitialState{Generation: 4}}}}},
	}}}
	object, present := a.publishedObjectState(session, core, key)
	if !present || object.Generation != 4 {
		t.Fatal("prepared annotation replaced auxiliary baseline", object, present)
	}
	delete(a.storyPending["reset"].owners[2].initial, key)
	if _, present := a.publishedObjectState(session, core, key); present {
		t.Fatal("introduced uncommitted annotation counted as published")
	}
}
