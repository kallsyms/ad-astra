package bap

import "context"

// Until shared strike wipe semantics are implemented, only an actually solo
// admitted group may start this lifecycle. Tower configuration is unrelated;
// unknown matchmaking is not solo.
// Caller holds a.mu; this does not acquire another activity lock.
func (a *activityInstance) devilsCheckpointSolo(s *Session) bool {
	if s == nil || s.server == nil || s.server.Registry == nil || a.sockets[0] != s || s.closed.Load() {
		return false
	}
	main := s.associatedMain()
	if main == nil || main.closed.Load() {
		return false
	}
	participants := s.server.Registry.matchmaker.participants(main)
	if len(participants) != 1 || participants[0] != main {
		return false
	}

	return true
}

func (a *activityInstance) armDevilsCheckpoint(ctx context.Context, s *Session, deathID string) error {
	if a.kind != "devils-lair" || s.restorationSocket != 1 || !a.devilsCheckpointSolo(s) {
		return nil
	}
	state := a.game.Snapshot().State
	scene, _ := state["scene"].(string)
	phase, _ := state["phase"].(string)
	if !devilsCheckpointPhase(scene, phase) {
		return nil
	}
	return a.devilsCheckpoint.arm(ctx, a, s, deathID, func() bool { return a.devilsCheckpointSolo(s) },
		func(scene string, _ byte) ([]byte, error) {
			return devilsCheckpointCompleteScene(scene)
		})
}

func (s *Session) cancelDevilsCheckpoint() {
	a := s.missionInstance()
	if a == nil || a.kind != "devils-lair" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	// Losing any owned stream invalidates a pending reload.
	for _, owned := range a.sockets {
		if owned == s {
			a.devilsCheckpoint.cancel()
			return
		}
	}
}
