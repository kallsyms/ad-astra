package bap

import (
	"encoding/binary"
	"errors"
)

// The reset recipient and the native simulator are independent identities.
// A room has one receipt-owned simulator, but every admitted view has its own
// reset/load/player handshake. The activity event lock owns these preparations.
type missionCheckpointOwnership struct {
	activity         *activityInstance
	session          *Session
	core             *selectedAccountCore
	generation       uint64
	occurrence       uint64
	epoch            byte
	current          bubbleReference
	recipient        uint64
	simulator        bubbleSensorOwner
	room             *missionReplicationRoom
	source           missionWorldParticipant
	sourceActivity   *activityInstance
	sourceGeneration uint64
	sourceOccurrence uint64
	sourceEpoch      byte
}

// A precommit owner change cannot retag a queued countdown. Retire its exact
// unwritten receipt so ordinary traffic can reprepare, or a revive can clear
// the remaining recipients without first publishing obsolete timer bytes.
func (c *checkpointSession) retireStaleCountdown(s *Session) bool {
	pending := c.pending
	if pending == nil || pending.wipe != checkpointWipeCountdown || pending.batch == nil ||
		pending.batch.receipt.written.Load() || c.party != nil && c.party.committed ||
		!errors.Is(s.validateMissionPublication(pending.batch.receipt), errStoryPublicationScope) {
		return false
	}
	c.cancel()
	return true
}

type checkpointArmPreparation struct {
	definition checkpointDefinition
	next       sceneCheckpoint
	target     *missionCheckpointTarget
	ownership  *missionCheckpointOwnership
	core       *selectedAccountCore
	generation uint64
	generate   checkpointSceneBuilder
	objects    *checkpointObjectLifetime
	verify     func() bool
}

type missionCheckpointAcquisition struct {
	serial     uint64
	core       *selectedAccountCore
	generation uint64
	epoch      byte
}

func prepareMissionCheckpointOwnership(a *activityInstance, s *Session, core *selectedAccountCore, generation uint64, current bubbleReference, local bubbleSensorOwner, recipient uint64) (*missionCheckpointOwnership, bool) {
	proof := &missionCheckpointOwnership{activity: a, session: s, core: core, generation: generation,
		current: current, recipient: recipient, simulator: local}
	s.mu.Lock()
	proof.occurrence, proof.epoch = core.PhaseScenes.occurrence, s.restorationWire().sensorEpoch
	s.mu.Unlock()
	if a.group == nil {
		return proof, recipient != 0 && local.enabled && local.owner != 0
	}
	g := a.group
	g.mu.Lock()
	room := g.rooms[core.MissionRoomKey]
	shared := len(g.participants) > 1
	valid := room != nil && room.cores[s] == core && room.streams[s] == core.MissionGroupSlot && core.MissionGroup == g
	slot, slotValid := sensorSlotForBubble(current.Index)
	if valid && slotValid && room.sensorOwnership != nil {
		proof.room, proof.simulator = room, room.sensorOwnership[slot]
	}
	g.mu.Unlock()
	if !shared {
		proof.room = nil
		return proof, recipient != 0 && local.enabled && local.owner != 0
	}
	if !valid || !slotValid || proof.room == nil || !proof.simulator.enabled || proof.simulator.owner == 0 ||
		recipient == 0 || recipient != binary.BigEndian.Uint64(core.Join.Identity.HardwareID[:]) ||
		local.owner != proof.simulator.owner || local.generation != proof.simulator.generation ||
		local.enabled != (proof.simulator.owner == recipient) {
		return nil, false
	}
	matches := 0
	for _, participant := range g.worldParticipants(room) {
		if participant.core != nil && participant.identity == proof.simulator.owner && participant.current != nil &&
			participant.current.Ordinal >= 0 && participant.current.bubbleReference == current {
			proof.source = participant
			matches++
		}
	}
	if matches == 1 {
		source := proof.source.stream
		source.mu.Lock()
		proof.sourceGeneration = source.resourceJoinGeneration
		proof.sourceActivity = source.activity
		proof.sourceOccurrence, proof.sourceEpoch = proof.source.core.PhaseScenes.occurrence, source.restorationWire().sensorEpoch
		source.mu.Unlock()
	}
	return proof, matches == 1 && proof.validBeforeReset()
}

// Snapshot room metadata first, then inspect sessions; never take Session.mu
// while holding group.mu. Writers can update the ledger outside the event lock.
func (proof *missionCheckpointOwnership) validBeforeReset() bool {
	if proof == nil || proof.session == nil || proof.session.closed.Load() {
		return false
	}
	s := proof.session
	s.mu.Lock()
	wire := s.restorationWire()
	slot, validSlot := sensorSlotForBubble(proof.current.Index)
	valid := validSlot && s.selectedCore == proof.core && s.resourceJoinGeneration == proof.generation &&
		proof.core.PhaseScenes.occurrence == proof.occurrence && wire.sensorEpoch == proof.epoch &&
		wire.current != nil && *wire.current == proof.current && wire.sensorOwner == proof.recipient
	local := bubbleSensorOwner{}
	if validSlot {
		local = wire.sensorOwners[slot]
	}
	s.mu.Unlock()
	if !valid {
		return false
	}
	if proof.room == nil {
		return local.enabled && local.owner == proof.simulator.owner
	}
	g := proof.activity.group
	g.mu.Lock()
	valid = g.rooms[proof.core.MissionRoomKey] == proof.room && proof.room.cores[s] == proof.core &&
		proof.room.sensorOwnership != nil && proof.room.sensorOwnership[slot] == proof.simulator &&
		proof.sourceActivity != nil && !proof.sourceActivity.retired && g.admitted[proof.sourceActivity] &&
		proof.room.cores[proof.source.stream] == proof.source.core && proof.room.streams[proof.source.stream] == proof.source.slot
	g.mu.Unlock()
	if !valid || local.owner != proof.simulator.owner || local.generation != proof.simulator.generation ||
		local.enabled != (proof.simulator.owner == proof.recipient) {
		return false
	}
	source := proof.source.stream
	if source == nil || source.closed.Load() {
		return false
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	return source.selectedCore == proof.source.core && source.selectedCoreOwned && !proof.source.core.PeerWithdrawn &&
		source.resourceJoinGeneration == proof.sourceGeneration && proof.source.core.PhaseScenes.occurrence == proof.sourceOccurrence &&
		source.restorationWire().sensorEpoch == proof.sourceEpoch &&
		binary.BigEndian.Uint64(proof.source.core.Join.Identity.HardwareID[:]) == proof.simulator.owner &&
		source.restorationWire().current != nil && *source.restorationWire().current == proof.current
}

// This is committed view acquisition, not a request to simulate shared actors.
// Auxiliary continuations may use it before actual Current/player-ready, which
// remain independent requirements for completing the primary checkpoint.
// Caller holds the activity event lock; this method owns its session locks.
func (c *checkpointSession) primarySceneAcquired(s *Session) bool {
	if c.state == nil || c.state.step < 3 || c.pending != nil || !c.releaseReady() || s == nil {
		return false
	}
	s.mu.Lock()
	wire := s.restorationWire()
	slot, validSlot := sensorSlotForBubble(c.state.current.Index)
	valid := validSlot && wire.sensorEpoch == c.state.epoch
	if c.ownership == nil {
		valid = valid && wire.sensorOwners[slot].enabled && wire.sensorOwners[slot].owner == c.sourceOwner
		s.mu.Unlock()
		return valid
	}
	acquired := c.acquired
	valid = valid && acquired != nil && acquired.serial == c.serial && acquired.core == s.selectedCore &&
		acquired.generation == s.resourceJoinGeneration && acquired.epoch == c.state.epoch &&
		s.selectedCore == c.admissionCore && s.resourceJoinGeneration == c.admissionGeneration &&
		wire.sensorOwner == c.recipientOwner && !s.closed.Load()
	local := bubbleSensorOwner{}
	if validSlot {
		local = wire.sensorOwners[slot]
	}
	s.mu.Unlock()
	if !valid {
		return false
	}
	proof := c.ownership
	if proof.room == nil {
		return local.enabled && local.owner == c.sourceOwner
	}
	g := proof.activity.group
	g.mu.Lock()
	canonical := bubbleSensorOwner{}
	valid = g.rooms[proof.core.MissionRoomKey] == proof.room && proof.room.cores[s] == proof.core && proof.room.sensorOwnership != nil
	if valid {
		canonical = proof.room.sensorOwnership[slot]
	}
	g.mu.Unlock()
	if !valid || canonical.owner == 0 || local.owner != canonical.owner || local.generation != canonical.generation ||
		local.enabled != (canonical.enabled && canonical.owner == c.recipientOwner) {
		return false
	}
	// The canonical owner may migrate through the normal revoke/grant receipts.
	// Only an exact still-admitted source from this reset cohort can qualify.
	if c.party == nil {
		// Retired facades remain in the group, but an authenticated remaining
		// simulator can later perform an ordinary solo reset in this room.
		return canonical.owner == c.recipientOwner && c.sourceOwner == c.recipientOwner &&
			proof.source.stream == s && proof.source.core == proof.core
	}
	for _, member := range c.party.currentMembers() {
		if binary.BigEndian.Uint64(member.identity.HardwareID[:]) != canonical.owner {
			continue
		}
		g.mu.Lock()
		exact := proof.room.cores[member.session] == member.core && proof.room.streams[member.session] == member.slot
		g.mu.Unlock()
		if exact {
			return true
		}
	}
	return false
}

// Refetching before reset permits a receipt-proved owner promotion after a
// departure. Once the cohort commits, normal revoke/grant owns migration.
func (c *checkpointSession) prepareCurrentOwnership(a *activityInstance, s *Session) (*missionCheckpointOwnership, bool) {
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	if core == nil || core != c.admissionCore || s.resourceJoinGeneration != c.admissionGeneration || wire.current == nil {
		s.mu.Unlock()
		return nil, false
	}
	current, recipient := *wire.current, wire.sensorOwner
	slot, valid := sensorSlotForBubble(current.Index)
	local := bubbleSensorOwner{}
	if valid {
		local = wire.sensorOwners[slot]
	}
	generation := s.resourceJoinGeneration
	s.mu.Unlock()
	if !valid || current != c.state.current.bubbleReference {
		return nil, false
	}
	return prepareMissionCheckpointOwnership(a, s, core, generation, current, local, recipient)
}

// Writer guards never acquire the activity lock or another session lock.
// Admission/occurrence fences protect queued control after a return visit;
// the precommit countdown additionally pins the captured canonical ledger.
type checkpointPublicationScope struct {
	session    *Session
	core       *selectedAccountCore
	generation uint64
	occurrence uint64
	epoch      byte
	current    bubbleReference
	room       *missionReplicationRoom
	group      *missionGroup
	slot       int
	precommit  *missionCheckpointOwnership
}

func (scope checkpointPublicationScope) storyPublicationGroup() *missionGroup {
	if scope.room == nil {
		return nil
	}
	return scope.group
}

func (scope checkpointPublicationScope) validateStoryPublication(s *Session, core *selectedAccountCore) error {
	if scope.room != nil {
		scope.group.mu.Lock()
		defer scope.group.mu.Unlock()
	}
	return scope.validateStoryPublicationGroupLocked(s, core)
}

func (scope checkpointPublicationScope) validateStoryPublicationGroupLocked(s *Session, core *selectedAccountCore) error {
	wire := s.restorationWire()
	if s != scope.session || core != scope.core || s.resourceJoinGeneration != scope.generation || s.closed.Load() ||
		core.PhaseScenes.occurrence != scope.occurrence || wire.sensorEpoch != scope.epoch ||
		wire.current == nil || *wire.current != scope.current {
		return errStoryPublicationScope
	}
	if scope.room == nil {
		return nil
	}
	g := scope.group
	if g.rooms[core.MissionRoomKey] != scope.room || scope.room.cores[s] != core || scope.room.streams[s] != scope.slot {
		return errStoryPublicationScope
	}
	if proof := scope.precommit; proof != nil {
		slot, valid := sensorSlotForBubble(proof.current.Index)
		if !valid || scope.room.sensorOwnership == nil || scope.room.sensorOwnership[slot] != proof.simulator ||
			!g.admitted[proof.sourceActivity] ||
			scope.room.cores[proof.source.stream] != proof.source.core || scope.room.streams[proof.source.stream] != proof.source.slot {
			return errStoryPublicationScope
		}
	}
	return nil
}

// Caller holds the recipient Session.mu while freezing the exact next wire.
func (c *checkpointSession) publicationScope(s *Session, wire *towerBubbleState, precommit bool) checkpointPublicationScope {
	core := s.selectedCore
	scope := checkpointPublicationScope{session: s, core: core, generation: s.resourceJoinGeneration,
		occurrence: core.PhaseScenes.occurrence, epoch: wire.sensorEpoch, current: *wire.current, slot: core.MissionGroupSlot}
	if c.ownership != nil {
		scope.room, scope.group = c.ownership.room, c.ownership.activity.group
		if precommit {
			scope.precommit = c.ownership
		}
	}
	return scope
}

// The canonical ownership captured immediately before reset fixes which view
// owes C20. Ordinary revoke/grant can migrate simulation during withdrawal; it
// must not invent a new abdication obligation for a previously view-only peer.
// Synthetic historical controllers without this ownership proof stay strict.
func (c *checkpointSession) authoredAbdicationRequired() bool {
	return c.ownership == nil || c.ownership.simulator.owner == c.recipientOwner
}

func (c *checkpointSession) releaseReady() bool {
	return c.release.ready(c.authoredAbdicationRequired())
}
