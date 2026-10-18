package bap

import "fmt"

// An all-dead party cannot safely reconstruct different native scenes as one
// shared checkpoint. Keep ordinary respawn available for each exact dead life
// instead. This is local control suppression, not a checkpoint retry, a scene
// observation, or evidence that another participant has resurrected.
// The activity event lock protects this state.
type missionCheckpointFallback struct {
	participant   missionCheckpointParticipant
	wipe          StorySensorKey
	deathSequence uint32
	respawned     bool
}

// Shared traversal can change while a player remains in the same native life.
// Every admission, identity, Current and native reset boundary still matters.
func sameCheckpointNativeLife(left, right missionCheckpointParticipant) bool {
	left.sceneEpoch, right.sceneEpoch = 0, 0
	return left == right
}

// Caller holds the shared activity event lock. Only a complete, positively
// admitted all-dead roster can install this fallback; a missing or alive peer
// never provides permission to clear another player's restriction.
func (a *activityInstance) beginSplitCheckpointFallback(members []missionCheckpointParticipant) bool {
	current, valid := a.checkpointPartyRoster()
	if !valid || len(current) != len(members) {
		return false
	}
	split := false
	for _, member := range current {
		matched := false
		for _, supplied := range members {
			matched = matched || sameCheckpointNativeLife(member, supplied)
		}
		if !matched || !member.activity.observeCheckpointLife() {
			return false
		}
		life := &member.activity.checkpointLife
		if !sameCheckpointNativeLife(life.participant, member) || !life.dead || life.deathID == "" {
			return false
		}
		split = split || member.current != current[0].current
	}
	if !split {
		return false
	}
	type localFallback struct {
		activity *activityInstance
		state    *missionCheckpointFallback
	}
	prepared := make([]localFallback, 0, len(current))
	for _, member := range current {
		life := &member.activity.checkpointLife
		if life.fallback != nil && sameCheckpointNativeLife(life.fallback.participant, member) {
			continue // Repeated input cannot move the original death freshness floor.
		}
		s := member.session
		s.mu.Lock()
		core, wire := s.selectedCore, s.restorationWire()
		if core != member.core || s.resourceJoinGeneration != member.generation || core.PhaseScenes.occurrence != member.occurrence ||
			wire.sensorEpoch != member.sensorEpoch || wire.current == nil || *wire.current != member.current {
			s.mu.Unlock()
			return false
		}
		wipe, found := checkpointFallbackWipeKey(core, wire.current.Index)
		if !found {
			s.mu.Unlock()
			return false
		}
		// The latest report may already be a live update queued before its
		// cross-stream respawn incident. Keep the consumed dead-life floor;
		// otherwise that one-shot live witness would need to be repeated.
		floor := life.deathSequence
		s.mu.Unlock()
		prepared = append(prepared, localFallback{member.activity,
			&missionCheckpointFallback{participant: member, wipe: wipe, deathSequence: floor}})
	}
	for _, local := range prepared {
		local.activity.checkpointLife.fallback = local.state
	}
	return true
}

// Use the same source-declared controller as the normal restriction publisher.
// A missing controller cannot be treated as a successful OFF receipt.
// Caller holds this core's Session.mu.
func checkpointFallbackWipeKey(core *selectedAccountCore, index int32) (StorySensorKey, bool) {
	scene, err := destinationPackageScene(core.Catalog, index)
	if err != nil {
		return StorySensorKey{}, false
	}
	layout := core.Admission
	if layout == nil {
		resolved, err := destinationAdmissionLayout(scene)
		if err != nil {
			return StorySensorKey{}, false
		}
		layout = &resolved
	}
	sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", layout.Registry), "hard_wipe_globals", 34)
	if err != nil {
		return StorySensorKey{}, false
	}
	key, err := sensor.sensorKey()
	_, present := core.MissionAuthority[key].(HardWipeState)
	return key, err == nil && present
}

// Caller holds the activity lock and this participant's Session.mu. Do not
// acquire another lock here: desired/effective restriction both use this path.
func (a *activityInstance) checkpointFallbackSuppressed(core *selectedAccountCore, wire *towerBubbleState) bool {
	life := &a.checkpointLife
	fallback := life.fallback
	if fallback == nil {
		return false
	}
	s := fallback.participant.session
	if a.retired || a.sockets[0] != s || s.closed.Load() || s.activity != a || s.restorationSocket != 1 ||
		s.selectedCore != core || core != fallback.participant.core || !s.selectedCoreOwned ||
		s.resourceJoinGeneration != fallback.participant.generation || core.Join.Identity != fallback.participant.identity ||
		core.PhaseScenes.occurrence != fallback.participant.occurrence ||
		core.MissionGroupSlot != fallback.participant.slot || wire.sensorEpoch != fallback.participant.sensorEpoch ||
		wire.current == nil || *wire.current != fallback.participant.current {
		life.fallback = nil
		return false // A new admission/current has its own constructor/readiness fences.
	}
	// MissionAuthority changes only when the existing whole-write publication
	// commits. Keep suppression through a failed control or follow-up snapshot.
	wipe, received := core.MissionAuthority[fallback.wipe].(HardWipeState)
	player := core.Senses[core.primaryPlayerSensorKey()]
	freshAlive := player.PlayerState != nil && player.LoadEpoch == wire.sensorEpoch &&
		player.Sequence > fallback.deathSequence && player.PlayerState.Core.ContentOrdinal == wire.current.Index>>3 &&
		player.PlayerState.Core.Ready() && player.PlayerState.Core.Started() && !player.PlayerState.Core.Unknown0A
	if !received || wipe.RespawnRestricted || core.MissionPublishing || a.respawnRestriction != nil ||
		!fallback.respawned || life.dead || !freshAlive {
		return true
	}
	// The live report may precede the accepted native respawn incident. Adopt
	// that already-received proof; sparse native need not send it a second time.
	life.readyAfter, life.readyWitness = fallback.deathSequence, true
	life.fallback = nil
	return false
}

// Call only after the existing current-life respawn and duplicate checks have
// accepted a real primary/world incident. A C06 alone cannot release fallback.
// Caller holds the activity lock, but not the session lock.
func (a *activityInstance) noteCheckpointFallbackRespawn(s *Session) {
	fallback := a.checkpointLife.fallback
	if fallback == nil || s != a.sockets[0] || s != fallback.participant.session {
		return
	}
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	valid := !s.closed.Load() && s.activity == a && s.restorationSocket == 1 && s.selectedCoreOwned &&
		core == fallback.participant.core && s.resourceJoinGeneration == fallback.participant.generation &&
		core.PhaseScenes.occurrence == fallback.participant.occurrence &&
		core.Join.Identity == fallback.participant.identity && core.MissionGroupSlot == fallback.participant.slot &&
		wire.sensorEpoch == fallback.participant.sensorEpoch && wire.current != nil && *wire.current == fallback.participant.current
	s.mu.Unlock()
	if valid {
		fallback.respawned = true
	}
}
