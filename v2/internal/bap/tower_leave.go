package bap

// A native activity leave preserves the authenticated main connection.
func (s *Session) leaveSharedTower() {
	r := s.server.Registry
	r.towerMu.Lock()
	if s.sharedTowerLeaving || s.sharedTowerDeparted {
		r.towerMu.Unlock()
		return
	}
	s.sharedTowerLeaving = true
	r.towerMu.Unlock()
	s.departTowerGeneration(true)
}
