package bap

import (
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
func (s *Session) resumeGeneratedMission(main *Session, core *selectedAccountCore) error {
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
	defer previous.mu.Unlock()
	old := previous.selectedCore
	if !previous.closed.Load() || a.retired || old == nil || old.Catalog != core.Catalog || old.Join.Identity.AccountKey != core.Join.Identity.AccountKey || old.Join.Identity.CharacterKey != core.Join.Identity.CharacterKey || previous.resourceJoinGeneration != s.resourceJoinGeneration {
		return fmt.Errorf("replacement mission does not match retired primary ownership")
	}
	core.Globals, core.Load, core.World = old.Globals, old.Load, old.World
	core.Membership.Load = core.Load.Marshal()
	core.MissionAuthority, core.SensorAuthority = old.MissionAuthority, old.SensorAuthority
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
	core.ResumedScene = old.Globals.InsertionPoint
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
		core.Story = &state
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
	}
	core.Publication.recovery = retainReplicationRecovery(old)
	if core.Publication.recovery != nil && core.Publication.loadBaseline == nil {
		core.Publication.loadBaseline = &selectedAccountPreparedPublication{}
	}
	if core.City != nil && core.City.Phase <= 1 && core.Publication.loadBaseline == nil {
		core.Publication.loadBaseline = &selectedAccountPreparedPublication{}
	}
	if err := a.resumeStoryDelivery(previous, s, core, 1, core.ResumedScene); err != nil {
		return err
	}
	s.mu.Lock()
	s.activity, s.restorationSocket = a, 1
	s.restorationSent = previous.restorationSent
	s.guardianDropships = previous.guardianDropships
	s.guardianSceneStarted, s.guardianLightsStarted, s.guardianDockStarted = previous.guardianSceneStarted, previous.guardianLightsStarted, previous.guardianDockStarted
	s.guardianShipGoalReady = previous.guardianShipGoalReady
	s.towerBubble.sensorSequence = previous.towerBubble.sensorSequence
	s.towerBubble.sensorClockAt = previous.towerBubble.sensorClockAt
	s.towerBubble.sensorClockFrame = previous.towerBubble.sensorClockFrame
	s.mu.Unlock()
	a.sockets[0] = s
	main.mu.Lock()
	delete(main.activityServiceLeases, previous.id)
	main.mu.Unlock()
	return nil
}
