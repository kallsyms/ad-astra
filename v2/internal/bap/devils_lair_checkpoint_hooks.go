package bap

import (
	"context"
	"fmt"
)

// Until shared strike wipe semantics are implemented, only the isolated solo
// admission mode may start this lifecycle. Unknown matchmaking is not solo.
// Caller holds a.mu; this does not acquire another activity lock.
func (a *activityInstance) devilsCheckpointSolo(s *Session) bool {
	if s == nil || s.server == nil || s.server.Registry == nil || s.server.ExperimentalStrikePeers || s.server.SharedTower || s.strikeGuest || a.sockets[0] != s || s.closed.Load() {
		return false
	}
	main := s.towerMain()
	if main == nil || main.closed.Load() {
		return false
	}
	participants := s.server.Registry.matchmaker.participants(main)
	if len(participants) != 1 || participants[0] != main {
		return false
	}
	for _, world := range a.strikeAdmission {
		if len(world.guests) != 0 {
			return false
		}
		for _, reservation := range world.reserved {
			if len(reservation) != 0 {
				return false
			}
		}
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
			switch scene {
			case "blast":
				return devilsBlastScene()
			case "refinery":
				return devilsRefineryCheckpointScene()
			case "lair":
				return devilsLairCheckpointScene()
			default:
				return nil, fmt.Errorf("unsupported checkpoint scene %q", scene)
			}
		})
}

func (s *Session) cancelDevilsCheckpoint() {
	a := s.missionInstance()
	if a == nil || a.kind != "devils-lair" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	// Losing any owned stream invalidates a pending reload. A guest is not
	// entitled to cancel the host's lifecycle.
	for _, owned := range a.sockets {
		if owned == s {
			a.devilsCheckpoint.cancel()
			return
		}
	}
}
