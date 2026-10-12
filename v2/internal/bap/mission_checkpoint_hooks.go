package bap

import "context"

// Until shared party wipe semantics are implemented, only an actually solo
// admitted group may start this lifecycle. Tower configuration is unrelated;
// unknown matchmaking is not solo.
// Caller holds a.mu; this does not acquire another activity lock.
func (a *activityInstance) checkpointSolo(s *Session) bool {
	if a == nil || s == nil || s.server == nil || s.server.Registry == nil || a.sockets[0] != s || s.closed.Load() {
		return false
	}
	main := s.associatedMain()
	if main == nil || main.closed.Load() {
		return false
	}
	policy := a.checkpointPolicy()
	if policy == nil {
		return false
	}
	switch policy.Roster {
	case checkpointAdmittedRoster:
		return a.admittedCheckpointSolo(s, main)
	case checkpointMatchmakingRoster:
		participants := s.server.Registry.matchmaker.participants(main)
		return len(participants) == 1 && participants[0] == main
	default:
		return false
	}
}

func (a *activityInstance) armMissionCheckpoint(ctx context.Context, s *Session, deathID string) error {
	policy := a.checkpointPolicy()
	if policy == nil || a.game == nil || s == nil || s.restorationSocket != 1 || !a.checkpointSolo(s) {
		return nil
	}
	state := a.game.Snapshot().State
	scene, _ := state["scene"].(string)
	phase, _ := state["phase"].(string)
	if !policy.supports(scene, phase) {
		return nil
	}
	return a.checkpoint.arm(ctx, a, s, deathID, func() bool { return a.checkpointSolo(s) },
		func(scene string, _ byte) ([]byte, error) {
			return policy.Generate(scene)
		})
}

func (s *Session) cancelMissionCheckpoint() {
	s.closeMissionCheckpoint(nil)
}

func (s *Session) closeMissionCheckpoint(expiry *checkpointAuxiliaryExpiry) {
	a := s.missionInstance()
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if expiry != nil && expiry.sessionID == s.id && a.checkpoint.expiredAuxiliaries[expiry.socket] == expiry &&
		expiry.primaryLive(context.Background(), &a.checkpoint) {
		a.checkpoint.retireCompletedAuxiliaryExpiries(context.Background(), a)
		return
	}
	// An unexpected owned stream loss invalidates a pending reload.
	for _, owned := range a.sockets {
		if owned == s {
			a.checkpoint.cancel()
			return
		}
	}
}

// Activities without matchmaking use admitted primary membership as their
// ownership source; a missing search is not evidence that the launch is solo.
// The client participation report can veto solo recovery, never admit a peer.
func (a *activityInstance) admittedCheckpointSolo(s, main *Session) bool {
	main.mu.Lock()
	bound := main.activity == a
	reported := main.participationRoster
	main.mu.Unlock()
	if !bound {
		return false
	}
	definition, ok := a.activityDefinition()
	if !ok || definition.Catalog == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	core := s.selectedCore
	if core == nil || !core.Published || !core.ClientSceneInitialized || core.Role != SelectedAccountPrimaryStream || core.Catalog != definition.Catalog ||
		core.Join.Identity.AccountKey == 0 || core.Join.Identity.CharacterKey == 0 {
		return false
	}
	membership := core.Membership
	if membership.Counters[0] == nil || *membership.Counters[0] != 1 || membership.Counters[1] == nil || *membership.Counters[1] & ^uint32(1) != 0 {
		return false
	}
	if membership.Counters[2] != nil && *membership.Counters[2] & ^uint32(1) != 0 {
		return false
	}
	member := membership.Slots[0]
	identity, err := ParseSelectedAccountJoinIdentity(member.Identity)
	if err != nil || identity != core.Join.Identity || member.DisconnectReason != nil && *member.DisconnectReason != towerDisconnectNone {
		return false
	}
	if reported.Members != nil {
		for _, member := range reported.Members {
			if member.AccountKey != nil && *member.AccountKey != 0 && *member.AccountKey != identity.AccountKey {
				return false
			}
		}
	}
	return true
}
