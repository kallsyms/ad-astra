package bap

import "maps"

// missionSensorApplication separates the change applied by a continuous client
// from the accumulated authority needed by a fresh/reset client. Publication
// includes generated serials and clocks, but keeps optional-field omissions.
type missionSensorApplication struct {
	Retained    missionSensorState
	Publication missionSensorState
}

// missionCommandPreparation isolates a whole effect, including public-world
// mirrors, until every command and payload has been validated. Callers hold the
// owning activity/session locks when preparing and committing.
type missionCommandPreparation struct {
	core    selectedAccountCore
	changed map[StorySensorKey]missionSensorState
}

func (core *selectedAccountCore) prepareMissionCommands() *missionCommandPreparation {
	prepared := &missionCommandPreparation{core: *core, changed: map[StorySensorKey]missionSensorState{}}
	prepared.core.MissionAuthority = maps.Clone(core.MissionAuthority)
	prepared.core.cinematicLifecycle = maps.Clone(core.cinematicLifecycle)
	prepared.core.checkpointObjectGenerations = maps.Clone(core.checkpointObjectGenerations)
	prepared.core.Senses = maps.Clone(core.Senses)
	prepared.core.passengerSquadWritten = maps.Clone(core.passengerSquadWritten)
	prepared.core.passengerSquadProofs = maps.Clone(core.passengerSquadProofs)
	prepared.core.squadGenerationProofs = maps.Clone(core.squadGenerationProofs)
	prepared.core.freshSquadSenseGenerations = maps.Clone(core.freshSquadSenseGenerations)
	prepared.core.actorGenerationProofs = maps.Clone(core.actorGenerationProofs)
	prepared.core.freshActorSenseGenerations = maps.Clone(core.freshActorSenseGenerations)
	prepared.core.passengerSenseRetired = maps.Clone(core.passengerSenseRetired)
	if prepared.core.MissionAuthority == nil {
		prepared.core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}
	// Applying to the private map must not publish into the shared world's
	// scene cache before the rest of this effect has passed validation.
	prepared.core.PublicWorld = nil
	return prepared
}

func (p *missionCommandPreparation) apply(key StorySensorKey, command missionSensorState, restart bool, clock uint32, cinematic ...cinematicCommandIntent) (missionSensorApplication, error) {
	_, result, err := p.core.applyMissionSensorCommand(key, command, restart, clock, cinematic...)
	if err != nil {
		return missionSensorApplication{}, err
	}
	p.retain(key, result.Retained)
	return result, nil
}

func (p *missionCommandPreparation) retain(key StorySensorKey, state missionSensorState) {
	state = p.core.preservePassengerSquadAllocation(key, state)
	p.core.MissionAuthority[key] = state
	p.changed[key] = state
}

func (p *missionCommandPreparation) commit(core *selectedAccountCore) {
	p.commitWithDeferredWorld(core, nil)
}

func (p *missionCommandPreparation) commitWithDeferredWorld(core *selectedAccountCore, deferred map[StorySensorKey]bool) {
	core.retainMissionSensorStatesWithDeferredWorld(p.changed, deferred)
	for key := range p.changed {
		if phase, exists := p.core.cinematicLifecycle[key]; exists {
			core.setCinematicLifecycle(key, phase)
		}
	}
	core.MissionClock = p.core.MissionClock
}

func (core *selectedAccountCore) retainMissionSensorState(key StorySensorKey, state missionSensorState) {
	core.retainMissionSensorStates(map[StorySensorKey]missionSensorState{key: state})
}

func (core *selectedAccountCore) retainMissionSensorStates(states map[StorySensorKey]missionSensorState) {
	core.retainMissionSensorStatesWithDeferredWorld(states, nil)
}

func (core *selectedAccountCore) retainMissionSensorStatesWithDeferredWorld(states map[StorySensorKey]missionSensorState, deferred map[StorySensorKey]bool) {
	if core.MissionAuthority == nil {
		core.MissionAuthority = map[StorySensorKey]missionSensorState{}
	}

	world := core.PublicWorld
	if world != nil {
		world.mu.Lock()
		defer world.mu.Unlock()
	}
	for key, state := range states {
		// Feedback can arrive after effect preparation. It wins over an older
		// prepared fresh-sense annotation, including on a replacement core.
		state = core.preservePassengerSquadAllocation(key, state)
		state = core.preservePassengerSenseLifetime(key, state)
		state = core.preserveGameplayClock(key, state)
		core.invalidateSquadSenseGeneration(key, state)
		core.invalidateActorSenseGeneration(key, state)
		core.MissionAuthority[key] = state
		if world != nil && !deferred[key] {
			for _, scene := range world.Scenes {
				if _, exists := scene.Authority[key]; exists {
					scene.Authority[key] = state
				}
			}
		}
	}
}
