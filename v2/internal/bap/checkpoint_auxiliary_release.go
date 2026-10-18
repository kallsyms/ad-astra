package bap

import "context"

// Native Queen10 source3 sends C20 -> C19 -> C0e. The committed entity
// release retires Current's ordinal before C0e asks to retain the same lease.
// Keep the strictly admitted pre-release scope, not permission inferred from
// an already inactive or negative Current. This contains no queued request.
type checkpointAuxiliarySourceRelease struct {
	proof         checkpointAuxiliaryReload
	source        byte
	occurrence    uint64
	beforeOwner   bubbleSensorOwner
	releasedOwner bubbleSensorOwner
}

// Only unbound managers use this hook. Bound checkpoint control can already
// hold activity.mu when it enters handlePrivateBubbleLocked; never acquire
// main/activity locks through that path.
func (s *Session) prepareCheckpointAuxiliarySourceRelease(ctx context.Context, req SelectedAccountRequest, schema []byte) *checkpointAuxiliarySourceRelease {
	if req.Kind != 0x20 {
		return nil
	}
	mask, err := parseEntityAuthorityMask(schema, false)
	if err != nil {
		return nil // The ordinary handler reports malformed controls.
	}
	s.mu.Lock()
	core := s.selectedCore
	unbound := s.activity == nil && s.restorationSocket == 0
	var occurrence uint64
	if core != nil {
		occurrence = core.PhaseScenes.occurrence
	}
	s.mu.Unlock()
	if !unbound || core == nil {
		return nil
	}
	proof := s.prepareCheckpointAuxiliaryReload(ctx, core)
	if proof == nil || proof.socket != 0 || mask.SourceMapSlot != byte(proof.current.Index>>3) {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	wire := s.restorationWire()
	owner := wire.sensorOwners[mask.SourceMapSlot]
	if s.selectedCore != core || core.PhaseScenes.occurrence != occurrence ||
		wire.sensorEpoch != proof.sourceEpoch || wire.current == nil || *wire.current != proof.current ||
		!owner.enabled || owner.owner == 0 || owner.owner != wire.sensorOwner {
		return nil
	}
	return &checkpointAuxiliarySourceRelease{proof: *proof, source: mask.SourceMapSlot,
		occurrence: occurrence, beforeOwner: owner}
}

// The ordinary release handler has completed its whole write and committed
// the detached entity state before this hook runs. A failed/partial release
// cannot pin proof. No purge acknowledgement is manufactured here.
func (s *Session) commitCheckpointAuxiliarySourceRelease(ctx context.Context, release *checkpointAuxiliarySourceRelease) {
	p := release.proof
	a := p.activity
	a.mu.Lock()
	defer a.mu.Unlock()
	if !p.live(ctx, &a.checkpoint, s) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	wire := s.restorationWire()
	owner := wire.sensorOwners[release.source]
	if owner.enabled || owner.owner != 0 || owner.generation != release.beforeOwner.generation {
		return
	}
	release.releasedOwner = owner
	if release.validLocked(s) {
		p.core.checkpointAuxiliaryRelease = release
	}
}

// Caller holds Session.mu. The source's own committed entity-release lineage
// must still describe the exact pre-release tuple and publication generation.
// pendingClaim/purgeReceived remain independent and may truthfully be pending.
func (release *checkpointAuxiliarySourceRelease) validLocked(s *Session) bool {
	p := release.proof
	core, wire := s.selectedCore, s.restorationWire()
	if s.closed.Load() || core != p.core || s.activity != nil || s.restorationSocket != 0 ||
		!core.Published || core.PeerWithdrawn || !core.ClientSceneInitialized || core.PendingMissionSceneLoad != nil ||
		core.Load.GoalPhase != 0 || core.Publication.loadPending() ||
		!core.PhaseScenes.observed || core.PhaseScenes.occurrence != release.occurrence || core.PhaseScenes.current != p.current ||
		core.AuxiliaryScene == nil || core.AuxiliaryScene.bubbleReference != p.current ||
		wire.sensorEpoch != p.sourceEpoch || wire.sensorOwners[release.source] != release.releasedOwner || !wire.sensorReleased[release.source] {
		return false
	}
	lineage := wire.entityReleases[release.source]
	if lineage == nil || !lineage.entered || !lineage.withdrawn {
		return false
	}
	expected := p.current
	if lineage.membershipWithdrawn {
		expected.Ordinal = -1
	}
	reference, committed := core.auxiliarySceneReference(nil)
	return committed && reference != nil && reference.bubbleReference == expected && wire.current != nil && *wire.current == expected
}

// Caller holds the main publication and activity locks. A proof earned before
// release can outlive primary whole acquisition; fresh preparation still has
// its original step<3 boundary. Cancellation and supersession cannot reuse it.
func (s *Session) retainedCheckpointAuxiliarySourceRelease(ctx context.Context, c *checkpointSession, core *selectedAccountCore) *checkpointAuxiliaryReload {
	s.mu.Lock()
	release := core.checkpointAuxiliaryRelease
	s.mu.Unlock()
	if release == nil || !release.proof.live(ctx, c, s) {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if core.checkpointAuxiliaryRelease != release || !release.validLocked(s) {
		return nil
	}
	proof := release.proof
	return &proof
}
