package bap

import "testing"

func TestAuthoredCollectibleRequiresUniqueOwnedEnabledPlacement(t *testing.T) {
	t.Parallel()
	const character = uint64(0x60000021f0009001)
	key := StorySensorKey{shadowCallSpire, 4, 0}
	placement := authoredStrikeCollectible{Target: 0xb2033053, Position: [3]float32{-143.3568878, -512.9852905, 512.2797241}}
	for _, test := range []struct {
		name   string
		modify func(*resolvedStrikeScene, map[StorySensorKey]missionSensorState, *CollectibleIncident)
		accept bool
	}{
		{name: "owned chest", accept: true},
		{name: "foreign actor", modify: func(_ *resolvedStrikeScene, _ map[StorySensorKey]missionSensorState, r *CollectibleIncident) {
			r.Actor.CharacterKey++
		}},
		{name: "foreign subject", modify: func(_ *resolvedStrikeScene, _ map[StorySensorKey]missionSensorState, r *CollectibleIncident) {
			r.Header.Subject.Key++
		}},
		{name: "wrong target", modify: func(_ *resolvedStrikeScene, _ map[StorySensorKey]missionSensorState, r *CollectibleIncident) {
			r.Target++
		}},
		{name: "wrong position", modify: func(_ *resolvedStrikeScene, _ map[StorySensorKey]missionSensorState, r *CollectibleIncident) {
			r.Position[0] += 5
		}},
		{name: "wrong scene", modify: func(_ *resolvedStrikeScene, _ map[StorySensorKey]missionSensorState, r *CollectibleIncident) {
			r.MapBubble++
		}},
		{name: "disabled", modify: func(_ *resolvedStrikeScene, authority map[StorySensorKey]missionSensorState, _ *CollectibleIncident) {
			authority[key] = ObjectInitialState{Generation: 7}
		}},
		{name: "unallocated", modify: func(_ *resolvedStrikeScene, authority map[StorySensorKey]missionSensorState, _ *CollectibleIncident) {
			authority[key] = ObjectInitialState{Enabled: true}
		}},
		{name: "missing authority", modify: func(_ *resolvedStrikeScene, authority map[StorySensorKey]missionSensorState, _ *CollectibleIncident) {
			delete(authority, key)
		}},
		{name: "overlapping disabled placement", modify: func(scene *resolvedStrikeScene, _ map[StorySensorKey]missionSensorState, _ *CollectibleIncident) {
			other := scene.bindings[key]
			other.ID = "overlapping"
			scene.bindings[StorySensorKey{shadowCallSpire, 4, 1}] = other
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			binding := resolvedStrikeBinding{authoredStrikeBinding: authoredStrikeBinding{ID: "chest", Family: 4, Collectible: &placement}}
			scene := resolvedStrikeScene{authoredStrikeScene: authoredStrikeScene{Index: 8}, bindings: map[StorySensorKey]resolvedStrikeBinding{key: binding}}
			authority := map[StorySensorKey]missionSensorState{key: ObjectInitialState{Enabled: true, Generation: 7}}
			report := CollectibleIncident{Header: SensorIncidentHeader{Subject: IncidentSubject{Kind: 1, Key: character}},
				Actor: CollectibleActorSnapshot{CharacterKey: character}, Target: placement.Target, Position: placement.Position, MapBubble: 1}
			if test.modify != nil {
				test.modify(&scene, authority, &report)
			}
			found, generation, accepted := authoredStrikeCollectedObject(scene, authority, report, character)
			if accepted != test.accept || accepted && (found.ID != "chest" || generation != 7) {
				t.Fatalf("accepted=%v generation=%d binding=%s", accepted, generation, found.ID)
			}
		})
	}
}
