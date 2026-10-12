package bap

import (
	"fmt"
	"maps"
)

// Explicit mission effects may own controllers omitted from the bounded
// ambient population. Their authority belongs to the same authenticated world
// lifetime, but cannot enter its replacement cache until the whole effect was
// written. It does not enroll a squad in ambient clearing or refill policy.
type publicMissionAuthorityPublication struct {
	world  *publicWorldState
	scene  int32
	states map[StorySensorKey]missionSensorState
}

func (core *selectedAccountCore) newPublicMissionCohort(key StorySensorKey, state missionSensorState) bool {
	squad, ok := state.(SquadSensorState)
	if !ok || squad.DesiredMemberCounts == nil {
		return false
	}
	if retained, ok := core.MissionAuthority[key].(SquadSensorState); ok && retained.Generation != nil {
		return false
	}
	for _, count := range *squad.DesiredMemberCounts {
		if count > 0 {
			return true
		}
	}
	return false
}

// Caller holds Session.mu. Source ownership, actual Current and the scene claim
// must all agree; a requested/preloaded scene is not a publication owner.
func (s *Session) preparePublicMissionAuthority(core *selectedAccountCore, states map[StorySensorKey]missionSensorState) (*publicMissionAuthorityPublication, error) {
	if len(states) == 0 {
		return nil, nil
	}
	if s.selectedCore != core || core.Role != SelectedAccountCurrentWorldStream || core.PublicWorld == nil {
		return nil, fmt.Errorf("retained world authority lacks an admitted public world")
	}
	reference, committed := core.auxiliarySceneReference(nil)
	if !committed || reference == nil || !core.ClientSceneInitialized || core.PeerWithdrawn {
		return nil, fmt.Errorf("%w: retained world authority needs actual initialized Current", errStoryStreamPending)
	}
	scene, err := destinationPackageScene(core.Catalog, reference.Index)
	if err != nil {
		return nil, err
	}
	for key, state := range states {
		owned := false
		for _, definition := range scene.Sensors {
			candidate, err := definition.sensorKey()
			if err != nil {
				return nil, err
			}
			if candidate == key && sensorResourceScopeAllows(definition, core.Role) {
				owned = true
				break
			}
		}
		if !owned || state == nil {
			return nil, fmt.Errorf("retained world authority is outside the current service scene: %v", key)
		}
	}
	publication := &publicMissionAuthorityPublication{world: core.PublicWorld, scene: reference.Index, states: maps.Clone(states)}
	if err := s.validatePublicMissionAuthority(core, publication); err != nil {
		return nil, err
	}
	return publication, nil
}

// Caller holds Session.mu and world.mu. The receipt cannot follow a late writer
// into a different scene, world lifetime or replacement admission.
func (s *Session) ownsPublicMissionAuthority(core *selectedAccountCore, publication *publicMissionAuthorityPublication) bool {
	reference, committed := core.auxiliarySceneReference(nil)
	return s.selectedCore == core && !s.closed.Load() && !core.PeerWithdrawn &&
		core.PublicWorld == publication.world && core.ClientSceneInitialized &&
		committed && reference != nil && reference.Index == publication.scene &&
		publication.world.Scenes[publication.scene] != nil &&
		publication.world.Owners[publication.scene].matches(s, core)
}

func (s *Session) validatePublicMissionAuthority(core *selectedAccountCore, publication *publicMissionAuthorityPublication) error {
	if publication == nil {
		return nil
	}
	publication.world.mu.Lock()
	defer publication.world.mu.Unlock()
	if !s.ownsPublicMissionAuthority(core, publication) {
		return fmt.Errorf("%w: retained world authority owner changed", errStoryStreamPending)
	}
	return nil
}

func (s *Session) commitPublicMissionAuthority(core *selectedAccountCore, publication *publicMissionAuthorityPublication) bool {
	if publication == nil {
		return true
	}
	publication.world.mu.Lock()
	defer publication.world.mu.Unlock()
	if !s.ownsPublicMissionAuthority(core, publication) {
		return false
	}
	scene := publication.world.Scenes[publication.scene]
	for key, state := range publication.states {
		// Existing feedback/clock lifetime preservation also applies to the
		// new replacement baseline; authority values are immutable snapshots.
		state = core.preservePassengerSenseLifetime(key, state)
		state = core.preserveGameplayClock(key, state)
		scene.Authority[key] = state
	}
	return true
}
