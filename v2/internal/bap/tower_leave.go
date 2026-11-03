package bap

import "fmt"

// Drain first, then serialize the room transition while the departing core
// still exists. Core/publication retirement runs after releasing events; it
// can call other lifecycle workers with their own lock order.
func (s *Session) leaveSharedTowerAfterPublication(core *selectedAccountCore, generation uint64) error {
	a := s.towerRoom()
	if a == nil {
		return nil
	}
	a.events.Lock()
	defer a.events.Unlock()
	s.mu.Lock()
	current := s.selectedCore == core && s.resourceJoinGeneration == generation && !s.closed.Load()
	s.mu.Unlock()
	if !current {
		return fmt.Errorf("tower leave lost its drained selected-account owner")
	}
	s.leaveSharedTower()
	return nil
}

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
