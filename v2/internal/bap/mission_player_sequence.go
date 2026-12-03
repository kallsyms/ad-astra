package bap

// A scripted load can construct a new native player manager whose F12 sequence
// restarts at one. Neither retained load intent nor a different content ordinal
// establishes that manager: the whole write and the authenticated Current do.
// Session.mu owns this bounded state. Admission validation precedes every call.
type missionPlayerSequenceDomain struct {
	owner      *Session
	generation uint64
	identity   SelectedAccountJoinIdentity
	service    uint64
	selection  DirectorSelection
	catalog    string
	current    int32
	requested  int32
	pending    *missionPlayerSequenceLoad
	active     *missionPlayerSequenceLoad
}

type missionPlayerSequenceLoad struct {
	target    WorldLoadReference
	source    int32
	receipt   *missionPublicationReceipt
	candidate *StorySenseRecord // One actually received target record, never inherited Senses.
}

// The native slice loader can withdraw Current while it constructs the exact
// requested destination. This is still the delivered load, not a new admission.
// A changed goal or incomplete/canceled publication cannot carry its candidate.
func (d *missionPlayerSequenceDomain) pendingLoadMatches(core *selectedAccountCore) bool {
	load := d.pending
	return load != nil && load.source >= 0 && load.source != load.target.Index &&
		load.receipt.core == core && load.receipt.generation == d.generation &&
		load.receipt.written.Load() && !load.receipt.retired.Load() &&
		(core.Load.GoalPhase == 2 || core.Load.GoalPhase == 3) && core.Load.Goal == load.target &&
		core.Globals.ReferenceIndex == load.target.Index && core.Globals.ReferenceHash == load.target.Hash
}

func (d *missionPlayerSequenceDomain) owns(core *selectedAccountCore, s *Session) bool {
	return d != nil && s != nil && s == d.owner && !s.closed.Load() && s.selectedCore == core &&
		s.resourceJoinGeneration == d.generation && core.Role == SelectedAccountPrimaryStream &&
		!core.PeerWithdrawn && core.Join.Identity == d.identity && core.Join.ServiceToken == d.service &&
		core.Selection == d.selection && core.Catalog == d.catalog
}

func (core *selectedAccountCore) prepareMissionPlayerSequenceLoad(s *Session, receipt *missionPublicationReceipt, target WorldLoadReference) {
	if receipt == nil || receipt.core != core || receipt.generation != s.resourceJoinGeneration ||
		core.Load.GoalPhase != 2 || core.Load.Goal != target || core.Globals.ReferenceIndex != target.Index ||
		core.Globals.ReferenceHash != target.Hash || core.Role != SelectedAccountPrimaryStream || s.towerBubble.current == nil ||
		s.towerBubble.current.Index < 0 || s.towerBubble.current.Index == target.Index {
		return // Same-current publications cannot rewind a received highwater.
	}
	d := core.missionPlayerSequence
	if !d.owns(core, s) || d.current < 0 {
		d = &missionPlayerSequenceDomain{owner: s, generation: receipt.generation,
			identity: core.Join.Identity, service: core.Join.ServiceToken,
			selection: core.Selection, catalog: core.Catalog,
			current: s.towerBubble.current.Index, requested: -1}
		core.missionPlayerSequence = d
	}
	// Repeated delivery of this frozen publication retains its candidate and
	// once-applied status. A later load replaces only the bounded pending slot.
	if d.active != nil && d.active.receipt == receipt || d.pending != nil && d.pending.receipt == receipt {
		return
	}
	d.pending = &missionPlayerSequenceLoad{target: target, source: d.current, receipt: receipt}
}

// A scene-load publisher commits its goal only after the entire burst succeeds.
// Use that exact receipt and its original Current to establish the new manager,
// including when the client constructed the destination from an earlier prefix.
// No pre-write target F12 is inherited into the newly qualified sequence domain.
// Session.mu is held by the publication commit.
func (core *selectedAccountCore) commitMissionScenePlayerSequenceLoad(s *Session, receipt *missionPublicationReceipt) {
	if receipt == nil || receipt.sceneLoad == nil || receipt.core != core || !receipt.written.Load() ||
		receipt.retired.Load() || s.selectedCore != core || s.closed.Load() || core.PeerWithdrawn ||
		receipt.generation != s.resourceJoinGeneration || core.Role != SelectedAccountPrimaryStream {
		return
	}
	load := receipt.sceneLoad
	if load.sourceCurrent < 0 || load.sourceCurrent == load.target.Index ||
		(core.Load.GoalPhase != 2 && core.Load.GoalPhase != 3) || core.Load.Goal != load.target ||
		core.Globals.ReferenceIndex != load.target.Index || core.Globals.ReferenceHash != load.target.Hash {
		return // Same-Current loads cannot rewind an existing sequence highwater.
	}
	d := core.missionPlayerSequence
	if d.owns(core, s) && (d.active != nil && d.active.receipt == receipt || d.pending != nil && d.pending.receipt == receipt) {
		return
	}
	if !d.owns(core, s) {
		d = &missionPlayerSequenceDomain{owner: s, generation: receipt.generation,
			identity: core.Join.Identity, service: core.Join.ServiceToken,
			selection: core.Selection, catalog: core.Catalog}
		core.missionPlayerSequence = d
	}
	d.current, d.requested = load.sourceCurrent, -1
	d.active = nil
	d.pending = &missionPlayerSequenceLoad{target: load.target, source: load.sourceCurrent, receipt: receipt}
	wire := s.restorationWire()
	if wire.requested != nil {
		d.requested = wire.requested.Index
	}
	if wire.current == nil {
		d.current = -1
		return
	}
	core.observeMissionPlayerSequenceCurrent(s, wire.current.Index)
	if d.active != nil && d.active.receipt == receipt && d.current == load.target.Index {
		// Current was actually received before this write committed. Its old
		// readiness floor belongs to the prior manager, whose Senses were just
		// retired above. Require a newly received target record after the write.
		observation := core.currentMissionSceneObservation(s, wire)
		core.missionSceneReadiness = &missionScenePlayerReadiness{observation: observation, receivedCurrent: true}
	}
}

func (core *selectedAccountCore) observeMissionPlayerSequenceCurrent(s *Session, index int32) {
	d := core.missionPlayerSequence
	if d == nil {
		return
	}
	if !d.owns(core, s) {
		// Withdrawal/reentry cannot borrow a queued record or the old receipt.
		d.pending, d.active = nil, nil
		d.current, d.requested = -1, -1
		return
	}
	if index < 0 {
		if d.pendingLoadMatches(core) && d.requested == d.pending.target.Index {
			// Goal2 -> Current-1 -> target/Goal3 -> Goal0 is an ordinary
			// scripted load. Retain only this same written request, while
			// disabling current-manager observations until the target arrives.
			d.current, d.active = -1, nil
			return
		}
		d.pending, d.active = nil, nil
		d.current, d.requested = -1, -1
		return
	}
	if index == d.current {
		return // Duplicate Current is not a new manager acknowledgement.
	}
	d.current, d.requested = index, -1
	load := d.pending
	if load != nil && load.target.Index != index {
		load.candidate = nil // An intervening actual scene cannot carry queued readiness.
	}
	if load == nil || load.target.Index != index || !d.pendingLoadMatches(core) {
		if load != nil && load.receipt.written.Load() && !d.pendingLoadMatches(core) {
			d.pending = nil // A completed but canceled/changed request cannot regain eligibility.
		}
		return
	}
	delete(core.Senses, core.primaryPlayerSensorKey())
	if load.candidate != nil {
		// This record was received after the complete target publication. Only
		// now, under its actual Current, can normal readiness consume it.
		if core.Senses == nil {
			core.Senses = make(map[StorySensorKey]StorySenseRecord)
		}
		core.Senses[load.candidate.Sensor] = *load.candidate
		core.noteRespawnRestrictionLoadArrival(s, load, *load.candidate)
		load.candidate = nil
	}
	d.active, d.pending = load, nil
}

func (core *selectedAccountCore) observeMissionPlayerSequenceRequested(s *Session, index int32) {
	d := core.missionPlayerSequence
	if d != nil && d.owns(core, s) && d.current >= 0 {
		// A genuine public preload may report Ready before Current. It retains
		// the existing sequence domain; only a scripted receipt can reset it.
		d.requested = index
	}
}

func (core *selectedAccountCore) admitMissionPlayerSequence(record StorySenseRecord) bool {
	d := core.missionPlayerSequence
	if !d.owns(core, d.owner) || record.PlayerState == nil || record.Sequence == 0 {
		return false
	}
	if d.active != nil && (d.active.receipt.core != core || d.active.receipt.generation != d.generation ||
		d.active.receipt.retired.Load() || !d.active.receipt.written.Load()) {
		return false
	}
	ordinal := record.PlayerState.Core.ContentOrdinal
	if load := d.pending; load != nil && ordinal == load.target.Index>>3 {
		// Do not let even a higher target sequence overwrite source readiness
		// before Current. An unwritten/retired plan supplies no candidate scope.
		if d.pendingLoadMatches(core) && (d.current >= 0 || d.requested == load.target.Index) &&
			d.current != load.target.Index && load.source>>3 != ordinal && (load.candidate == nil || record.Sequence > load.candidate.Sequence) {
			copy := record
			load.candidate = &copy
		}
		return false
	}
	if d.current < 0 {
		return false
	}
	if ordinal != d.current>>3 && (d.requested < 0 || ordinal != d.requested>>3) {
		return false // Old/future ordinals must not poison the current highwater.
	}
	previous, exists := core.Senses[record.Sensor]
	return !exists || record.Sequence > previous.Sequence
}
