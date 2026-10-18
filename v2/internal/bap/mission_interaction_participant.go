package bap

// A mission interaction can identify its reporting character separately from
// its initiating character. This checks only authenticated participant/current
// life membership; each caller must bind its own target and simulator proof.
// Ordinary command publication may remain pending: valid evidence is committed
// to the existing durable game outbox before delivery resumes. Constructor,
// native load/reset epoch, replacement and departure fences still apply.
func (a *activityInstance) missionInteractionParticipantCurrent(member missionCheckpointParticipant) bool {
	if a == nil || a.group == nil || member.activity == nil || member.session == nil || member.core == nil || member.slot < 0 || member.slot >= 20 || member.activity.retired || member.activity.group != a.group {
		return false
	}
	g := a.group
	g.mu.Lock()
	room := g.rooms["primary"]
	main := g.mains[member.activity]
	valid := g.admitted[member.activity] && room != nil && room.cores[member.session] == member.core &&
		room.streams[member.session] == member.slot && room.state.Counters[0] != nil &&
		*room.state.Counters[0]&(1<<member.slot) != 0 && room.state.Counters[1] != nil &&
		*room.state.Counters[1]&(1<<member.slot) != 0
	if valid {
		identity, err := ParseSelectedAccountJoinIdentity(room.state.Slots[member.slot].Identity)
		valid = err == nil && identity == member.identity
	}
	g.mu.Unlock()
	if !valid || main == nil || main.closed.Load() || main.missionInstance() != member.activity {
		return false
	}
	s := member.session
	s.mu.Lock()
	defer s.mu.Unlock()
	core, wire := s.selectedCore, s.restorationWire()
	if s.closed.Load() || core != member.core || core.MissionGroup != g || s.resourceJoinGeneration != member.generation ||
		wire.sensorEpoch != member.sensorEpoch || wire.current == nil || *wire.current != member.current || !s.selectedCoreOwned {
		return false
	}
	return missionInteractionPlayerReady(core, wire)
}

// Pure inspection: an interaction cannot consume the early Started evidence
// needed by a later constructor, nor create the restriction-readiness latch.
// The existing exact latch is accepted, but none of its looser scene-observation
// load allowances replace these active-life gates.
func missionInteractionPlayerReady(core *selectedAccountCore, wire *towerBubbleState) bool {
	return missionAdmittedPlayerReady(core, wire) && !core.Senses[core.primaryPlayerSensorKey()].PlayerState.Core.Unknown0A
}

// Keep the interaction admission/freshness inspection separate from its living
// player check. Presentation has its own scene-admission predicate.
func missionAdmittedPlayerReady(core *selectedAccountCore, wire *towerBubbleState) bool {
	if core == nil || wire == nil || core.Role != SelectedAccountPrimaryStream || !core.Published ||
		!core.ClientSceneInitialized || core.PeerWithdrawn || core.Story == nil || !core.Story.Started ||
		core.PendingMissionSceneLoad != nil || core.Load.GoalPhase != 0 || core.Publication.loadPending() ||
		wire.current == nil || wire.current.Ordinal < 0 || !wire.active || wire.pendingScene != nil ||
		wire.handoff && !wire.purgeReceived {
		return false
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	latch := core.respawnRestrictionReady
	fresh := player.Sequence > core.respawnRestrictionFloor ||
		latch != nil && latch.current == *wire.current && latch.epoch == wire.sensorEpoch
	return player.Sequence != 0 && player.PlayerState != nil && player.LoadEpoch == wire.sensorEpoch &&
		player.PlayerState.Core.ContentOrdinal == wire.current.Index>>3 && player.PlayerState.Core.Ready() &&
		player.PlayerState.Core.Started() &&
		fresh
}
