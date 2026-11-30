package bap

import (
	"context"
	"log/slog"
	"time"
)

// Solo is a factual admitted-roster property, independently of whether this
// phase restricts respawn or a checkpoint can safely reconstruct it.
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
	if policy == nil || a.game == nil || s == nil || s.restorationSocket != 1 {
		return nil
	}
	state := a.game.Snapshot().State
	scene, _, _, valid := a.checkpointRecoveryScene(state, s)
	phase, _ := state["phase"].(string)
	if !valid || !policy.supports(scene, phase) {
		return nil
	}
	if a.group != nil && a.group.checkpointAttempt != nil {
		return a.armPartyCheckpoints(ctx, a.group.checkpointAttempt)
	}
	// An ordinary personal death can leave this encounter uninterrupted. It
	// does not authorize a solo checkpoint; the party attempt above owns its
	// separate participant barrier and must still be allowed to continue.
	if state["interrupted"] != true {
		return nil
	}
	forced := state["checkpointRequired"] == true
	if !a.checkpointSolo(s) || !forced && !a.effectiveRespawnRestriction(s) {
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
			if a.respawnRestriction != nil && a.respawnRestriction.scope.session == s {
				a.cancelRespawnRestriction()
			}
			party := a.checkpoint.party
			a.checkpoint.cancel()
			if party != nil && party.committed {
				// The remaining exact admissions keep their own pending bursts
				// and fresh readiness. A departed slot cannot trap their barrier.
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				err := party.resume(ctx)
				cancel()
				if err != nil {
					slog.Warn("party checkpoint departure continuation", "instance_id", a.id, "error", err)
				}
			}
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
	core := s.selectedCore
	if core == nil || !core.Published || !core.ClientSceneInitialized || core.Role != SelectedAccountPrimaryStream || core.Catalog != definition.Catalog ||
		core.Join.Identity.AccountKey == 0 || core.Join.Identity.CharacterKey == 0 {
		s.mu.Unlock()
		return false
	}
	membership := core.Membership
	if core.MissionGroupSlot < 0 || core.MissionGroupSlot >= len(membership.Slots) {
		s.mu.Unlock()
		return false
	}
	bit := uint32(1) << core.MissionGroupSlot
	if membership.Counters[0] == nil || *membership.Counters[0] != bit || membership.Counters[1] == nil || *membership.Counters[1] & ^bit != 0 {
		s.mu.Unlock()
		return false
	}
	if membership.Counters[2] != nil && *membership.Counters[2] & ^bit != 0 {
		s.mu.Unlock()
		return false
	}
	member := membership.Slots[core.MissionGroupSlot]
	identity, err := ParseSelectedAccountJoinIdentity(member.Identity)
	if err != nil || identity != core.Join.Identity || member.DisconnectReason != nil && *member.DisconnectReason != towerDisconnectNone {
		s.mu.Unlock()
		return false
	}
	s.mu.Unlock()
	if reported.Members != nil {
		for _, member := range reported.Members {
			if member.AccountKey != nil && *member.AccountKey != 0 && *member.AccountKey != identity.AccountKey {
				if !a.releasedCheckpointParticipant(s, core, *member.AccountKey) {
					return false
				}
			}
		}
	}
	return true
}

// Caller holds the activity event lock (not Session.mu). An old report can
// retain an account after its authenticated primary has departed. Only that
// exact same-room retirement plus released reservation may be ignored; an
// unknown report or any renewed/live/pending slot still vetoes solo recovery.
func (a *activityInstance) releasedCheckpointParticipant(s *Session, core *selectedAccountCore, account uint64) bool {
	g := a.missionGroup()
	if g == nil || core.MissionGroup != g {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	room := g.rooms["primary"]
	if room == nil || room.host != s || room.cores[s] != core || room.state.Counters[0] == nil || room.state.Counters[1] == nil {
		return false
	}
	for slot, departed := range room.departedPrimaries {
		departedSlot, known := g.slots[departed.activity]
		if departed.activity == nil || departed.core == nil || departed.identity.AccountKey != account ||
			departed.generation != room.state.Groups || departed.activity.missionGroup() != g ||
			!known || g.admitted[departed.activity] || departedSlot != slot ||
			departed.core.Join.Identity != departed.identity || departed.core.MissionProjection != departed.activity {
			continue
		}
		bit := uint32(1) << slot
		if *room.state.Counters[0]&bit != 0 || *room.state.Counters[1]&bit != 0 ||
			room.state.Counters[2] != nil && *room.state.Counters[2]&bit != 0 {
			continue
		}
		identity, err := ParseSelectedAccountJoinIdentity(room.state.Slots[slot].Identity)
		if err == nil && identity == (SelectedAccountJoinIdentity{}) {
			return true
		}
	}
	return false
}
