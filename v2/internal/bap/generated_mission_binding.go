package bap

import "fmt"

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
	if core.Role != SelectedAccountPrimaryStream || (core.Guardian == nil && core.City == nil && core.Story == nil) {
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
	core.MissionClock, core.MissionSeed = old.MissionClock, old.MissionSeed
	core.VisitedScenes = old.VisitedScenes
	core.ResumedMission = true
	core.ResumedScene = old.Globals.InsertionPoint
	if previous.towerBubble.current != nil && previous.towerBubble.current.Index >= 0 && core.ResumedScene >= 0 {
		core.ResumedScene = previous.towerBubble.current.Index
	}
	if old.Guardian != nil {
		state := *old.Guardian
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
		state.Started = [2]bool{}
		state.LastIncident = [2]*uint32{}
		core.City = &state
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
