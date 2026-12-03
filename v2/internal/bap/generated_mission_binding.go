package bap

import (
	"context"
	"fmt"
	"maps"
)

// Generated mission ownership is selected by the admitted primary service
// lease. Auxiliary joins cannot claim a mission's command/reward socket.
func (s *Session) attachGeneratedMission(kind string) error {
	main := s.associatedMain()
	if main == nil {
		return fmt.Errorf("generated mission has no investment owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	s.mu.Lock()
	join := s.resourceJoin
	core := s.selectedCore
	s.mu.Unlock()
	if core == nil || core.Role != SelectedAccountPrimaryStream {
		return fmt.Errorf("mission commands require admitted primary stream")
	}
	if join != nil {
		if err := s.validateActivityServiceLease(*join); err != nil {
			return err
		}
	}
	existing := s.missionInstance()
	a := main.missionInstance()
	if existing != nil && existing != a {
		return fmt.Errorf("generated mission belongs to a retired selection")
	}
	if a == nil || a.kind != kind {
		return fmt.Errorf("admitted selection has no matching mission instance")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired {
		return fmt.Errorf("mission instance retired")
	}
	if a.sockets[0] != nil && a.sockets[0] != s {
		return fmt.Errorf("mission primary was not transferred by validated admission")
	}
	a.sockets[0] = s
	s.mu.Lock()
	s.activity = a
	s.restorationSocket = 1
	s.mu.Unlock()
	return nil
}

// resumeGeneratedMission transfers in-memory mission ownership before sending
// the replacement's first membership. The service lease has already been
// validated under main.resourcePublishMu. A new selection never enters here.
func (s *Session) resumeGeneratedMission(ctx context.Context, main *Session, core *selectedAccountCore) error {
	if core.Role != SelectedAccountPrimaryStream || (core.Guardian == nil && core.City == nil && core.Story == nil && core.Startup == nil) {
		return nil
	}
	a := main.missionInstance()
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	previous := a.sockets[0]
	if previous == nil || previous == s {
		return nil
	}
	previous.mu.Lock()
	old := previous.selectedCore
	if !previous.closed.Load() || a.retired || old == nil || old.Catalog != core.Catalog || old.Join.Identity.AccountKey != core.Join.Identity.AccountKey || old.Join.Identity.CharacterKey != core.Join.Identity.CharacterKey || previous.resourceJoinGeneration != s.resourceJoinGeneration {
		previous.mu.Unlock()
		return fmt.Errorf("replacement mission does not match retired primary ownership")
	}
	// Player authority is keyed by the authenticated participant slot. Retain
	// it before resetting readmission readiness; a guest is never player zero.
	core.MissionGroupSlot, core.MissionRoomKey = old.MissionGroupSlot, old.MissionRoomKey
	core.MissionGroup, core.MissionProjection = old.MissionGroup, old.MissionProjection
	core.MissionParticipantRecorded = old.MissionParticipantRecorded
	core.Definition = old.Definition
	core.Globals, core.Load, core.World = old.Globals, old.Load, old.World
	core.Membership.Load = core.Load.Marshal()
	core.MissionAuthority, core.SensorAuthority = old.MissionAuthority, old.SensorAuthority
	core.cinematicLifecycle = maps.Clone(old.cinematicLifecycle)
	core.passengerSenseRetired = maps.Clone(old.passengerSenseRetired)
	core.MissionClock, core.MissionSeed = old.MissionClock, old.MissionSeed
	// MissionSeed is the original world admission token. Same-world transport
	// replacement does not change the subject of already frozen activity events.
	core.ActivityEvents = old.ActivityEvents.clone()
	core.PhaseScenes = old.PhaseScenes
	if old.PlayerEntry != nil {
		core.PlayerEntry = resourcePointer(*old.PlayerEntry)
		if !core.PlayerEntry.published {
			core.PlayerEntry.eligible = false
			if core.Publication.loadBaseline == nil {
				core.Publication.loadBaseline = &selectedAccountPreparedPublication{}
			}
		}
	}
	core.VisitedScenes = old.VisitedScenes
	core.ResumedMission = true
	core.ResumedScene = old.Globals.ReferenceIndex
	if previous.towerBubble.current != nil && previous.towerBubble.current.Index >= 0 && core.ResumedScene >= 0 {
		core.ResumedScene = previous.towerBubble.current.Index
	}
	if old.Guardian != nil {
		state := *old.Guardian
		state.observed = maps.Clone(old.Guardian.observed)
		state.Started = map[StorySensorKey]bool{}
		state.LastIncident = map[StorySensorKey]uint32{}
		core.Guardian = &state
	}
	if old.Story != nil {
		state := *old.Story
		// Readiness belongs to this transport's player admission, not the
		// retained encounter. Its fresh C06 must be acknowledged even when the
		// mission has moved beyond the original insertion point.
		state.PlayerReadmission = state.PlayerReadmission || state.Started
		if state.PlayerReadmission {
			state.Ready, state.Started = false, false
		}
		core.Story = &state
		playerKey := core.primaryPlayerSensorKey()
		if player, ok := old.MissionAuthority[playerKey].(missionPlayerState); ok && state.PlayerReadmission {
			core.MissionAuthority = maps.Clone(old.MissionAuthority)
			player.Core = initialPlayerSensorState(player.CharacterKey).Core
			player.Unknown44 = 0
			core.MissionAuthority[playerKey] = player
		}
	}
	if old.City != nil {
		state := *old.City
		state.observed = maps.Clone(old.City.observed)
		for i := range state.Movies {
			state.Movies[i].Unknown18 = append([]uint64(nil), state.Movies[i].Unknown18...)
			state.Movies[i].Unknown9C = append([]uint64(nil), state.Movies[i].Unknown9C...)
		}
		state.LoadReady, state.loadRevision = false, 0
		state.Started = [2]bool{}
		state.StartAcknowledged = false
		state.LastIncident = [2]*uint32{}
		core.City = &state
	}
	if old.Startup != nil {
		state := *old.Startup
		state.observed = maps.Clone(old.Startup.observed)
		state.LastIncident = nil
		state.Cinematic.Unknown18 = append([]uint64(nil), state.Cinematic.Unknown18...)
		state.Cinematic.Unknown9C = append([]uint64(nil), state.Cinematic.Unknown9C...)
		if state.Objective != nil {
			objective := *state.Objective
			if objective.Waypoints != nil {
				waypoints := *objective.Waypoints
				objective.Waypoints = &waypoints
			}
			state.Objective = &objective
		}
		core.Startup = &state
	}
	// Preparation reserves application bytes, but only a whole-write receipt
	// releases startup. Reopen the earliest unreceived load boundary on a new
	// manager and preserve any following transition in order. A late successful
	// receipt already removed its prepared publication from the old core.
	var loads []selectedAccountLoadTransition
	if prepared := old.Publication.prepared; prepared != nil && prepared.data.load != nil {
		loads = append(loads, *prepared.data.load)
	}
	if pending := old.Publication.pending.load; pending != nil {
		loads = append(loads, *pending)
	}
	loads = append(loads, old.Publication.loadBacklog...)
	if len(loads) != 0 {
		core.Load = loads[0].before
		core.Membership.Load = core.Load.Marshal()
		core.Publication.loadBaseline = &selectedAccountPreparedPublication{}
		core.Publication.loadBacklog = loads
		core.Publication.retainNextLoad()
		if core.Startup != nil && !core.Startup.PlayableRequested {
			core.Startup.InitialLoadComplete = core.Load.GoalPhase == 0
		}
	} else if core.Story != nil && core.Story.PlayerReadmission && core.Load.Phase == 0 && core.Load.GoalPhase == 0 {
		// The retired manager's idle load is not admission of this new one.
		// Native003adf8c requests the local avatar through0072932c when
		// the slice handshake completes. Merely restoring sensors leaves a
		// player without an avatar after a checkpoint with restricted respawns.
		// Reopen ordinary loading, preserving the reset epoch and encounter.
		goal := core.Load.Goal
		if goal.Index != core.ResumedScene {
			goal = WorldLoadReference{Unknown00: 2, Index: core.ResumedScene, Hash: EmptyDefinitionHash}
		}
		core.Load.GoalPhase, core.Load.Goal = 2, goal
		core.Globals.ReferenceIndex, core.Globals.ReferenceHash = goal.Index, goal.Hash
		core.Membership.Load = core.Load.Marshal()
	}
	core.Publication.recovery = retainReplicationRecovery(old)
	if core.Publication.recovery != nil && core.Publication.loadBaseline == nil {
		core.Publication.loadBaseline = &selectedAccountPreparedPublication{}
	}
	if core.City != nil && core.City.Phase <= 1 && core.Publication.loadBaseline == nil {
		core.Publication.loadBaseline = &selectedAccountPreparedPublication{}
	}
	if err := a.resumeStoryDelivery(previous, s, core, 1, core.ResumedScene); err != nil {
		previous.mu.Unlock()
		return err
	}
	if adapter := a.activityAdapter(); adapter != nil && adapter.Resume != nil {
		if err := adapter.Resume(ctx, a, s.id); err != nil {
			previous.mu.Unlock()
			return err
		}
	}
	prevRestorationSent := previous.restorationSent
	var prevGuardian *guardianSessionState
	if previous.guardian != nil {
		prevGuardian = &guardianSessionState{
			sceneStarted:  previous.guardian.sceneStarted,
			lightsStarted: previous.guardian.lightsStarted,
			dockStarted:   previous.guardian.dockStarted,
			dropships:     previous.guardian.dropships,
			shipGoalReady: previous.guardian.shipGoalReady,
		}
	}
	prevEpoch := previous.towerBubble.epoch
	prevSensorEpoch := previous.towerBubble.sensorEpoch
	prevSensorOwners := previous.towerBubble.sensorOwners
	prevSensorSequence := previous.towerBubble.sensorSequence
	prevSensorClockAt := previous.towerBubble.sensorClockAt
	prevSensorClockFrame := previous.towerBubble.sensorClockFrame
	previous.mu.Unlock()
	s.mu.Lock()
	s.activity, s.restorationSocket = a, 1
	s.restorationSent = prevRestorationSent
	s.guardian = prevGuardian
	// Checkpoint retries advance the native scene lifetime. A replacement
	// transport must publish into that lifetime; epoch zero leaves the client
	// waiting for every initial record after an otherwise successful rejoin.
	s.towerBubble.epoch = prevEpoch
	s.towerBubble.sensorEpoch = prevSensorEpoch
	s.towerBubble.sensorOwners = prevSensorOwners
	s.towerBubble.sensorSequence = prevSensorSequence
	s.towerBubble.sensorClockAt = prevSensorClockAt
	s.towerBubble.sensorClockFrame = prevSensorClockFrame
	s.mu.Unlock()
	a.sockets[0] = s
	main.mu.Lock()
	delete(main.activityServiceLeases, previous.id)
	main.mu.Unlock()
	return nil
}
