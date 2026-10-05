package bap

import (
	"fmt"
	"math"
	"time"
)

// Respawn is explicit local policy, not a recovered retail timer. Each authored
// controller gets one active candidate. Native placement selection remains in
// the client; generation changes remove/recreate the object (September 11).
const collectibleRespawnDelay = 4 * time.Minute

type publicCollectibleState struct {
	Definition collectibleController
	Authority  ObjectInitialState
	Observed   bool
	Candidate  int32
	Claimed    bool
	RespawnAt  time.Time
}

// Called while PublicWorld.mu is held, once for each authored scene.
func (core *selectedAccountCore) initializePublicCollectibles(scene packageSceneDefinition, state *publicSceneState) error {
	catalogs, err := collectibleCatalogs()
	if err != nil {
		return err
	}
	world := core.PublicWorld
	if world.Collectibles == nil {
		world.Collectibles = map[StorySensorKey]*publicCollectibleState{}
	}
	index := scene.MapBubble*8 + scene.StateIndex
	for _, definition := range catalogs[core.Catalog].Controllers {
		if !collectibleInScene(definition.Scopes, index) {
			continue
		}
		sensor, err := scene.sensorNamed(definition.Key, definition.Name, 4)
		if err != nil || sensor.Index != definition.Index || !sensorResourceScopeAllows(sensor, core.Role) {
			return fmt.Errorf("collectible controller outside authored resource scope: %s", definition.Name)
		}
		key := definition.Sensor
		retained := world.Collectibles[key]
		if retained == nil {
			retained = &publicCollectibleState{Definition: definition, Authority: ObjectInitialState{Generation: 1, Enabled: true}, Candidate: -1}
			world.Collectibles[key] = retained
		}
		state.Authority[key] = retained.Authority
	}
	return nil
}

// Called with the session and world mutexes held. The retained generation is
// shared across adjacent scenes and replacement admissions, never rerolled by
// reconnect or refresh. New authority is also copied into the current core.
func (core *selectedAccountCore) advancePublicCollectiblesLocked(index int32, now time.Time) map[StorySensorKey]int32 {
	changed := map[StorySensorKey]int32{}
	world := core.PublicWorld
	if core.MissionAuthority == nil {
		core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}
	for key, collectible := range world.Collectibles {
		if !collectibleInScene(collectible.Definition.Scopes, index) {
			continue
		}
		if collectible.Claimed && !now.Before(collectible.RespawnAt) && collectible.Authority.Generation < math.MaxInt32 {
			collectible.Authority.Generation++
			collectible.Authority.Enabled = true
			collectible.Claimed, collectible.Observed = false, false
			collectible.Candidate = -1
			collectible.RespawnAt = time.Time{}
		}
		if previous, ok := core.MissionAuthority[key].(ObjectInitialState); !ok || previous.Generation != collectible.Authority.Generation || previous.Enabled != collectible.Authority.Enabled {
			changed[key] = index
		}
		core.MissionAuthority[key] = collectible.Authority
		for _, scene := range world.Scenes {
			if _, exists := scene.Authority[key]; exists {
				scene.Authority[key] = collectible.Authority
			}
		}
	}
	return changed
}

// An owned C06 identifies the native-selected candidate, but cannot authorize
// a grant. Awards separately require an owned interaction at that placement.
func (core *selectedAccountCore) observePublicCollectible(owner *Session, index int32, record StorySenseRecord) {
	world := core.PublicWorld
	if world == nil || record.Sensor.Variant != 4 {
		return
	}
	world.mu.Lock()
	defer world.mu.Unlock()
	if !world.Owners[index].matches(owner, core) || owner.closed.Load() {
		return
	}
	collectible := world.Collectibles[record.Sensor]
	if collectible == nil || collectible.Claimed || record.State != collectible.Authority.Generation || record.Counter < 0 || int(record.Counter) >= len(collectible.Definition.Candidates) {
		return
	}
	collectible.Observed, collectible.Candidate = true, record.Counter
}

func (core *selectedAccountCore) advancePublicCollectibles(owner *Session, index int32, now time.Time) map[StorySensorKey]int32 {
	world := core.PublicWorld
	if world == nil {
		return nil
	}
	world.mu.Lock()
	defer world.mu.Unlock()
	if !world.Owners[index].matches(owner, core) || owner.closed.Load() {
		return nil
	}
	return core.advancePublicCollectiblesLocked(index, now)
}
