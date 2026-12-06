//go:build d1labtravel

package bap

import "reflect"

type authoredTravelReadmission struct {
	receipt   *missionPublicationReceipt
	source    bubbleReference
	target    WorldLoadReference
	epoch     byte
	requested bool
	withdrew  bool
	purged    bool
}

type authoredTravelObservations struct {
	occurrence   uint64                    // The owned readmission's ordinary Current occurrence.
	senseOffsets map[StorySensorKey]uint64 // Sequence history before each proven same-slice reload.
}

func (observations *authoredTravelObservations) currentOccurrence(scene activityPhaseSceneState) uint64 {
	if scene.current.Index >= 0 && observations.occurrence == scene.occurrence {
		return observations.occurrence
	}
	return 0
}

func (core *selectedAccountCore) prepareAuthoredTravelReadmission(s *Session, receipt *missionPublicationReceipt, source bubbleReference, target WorldLoadReference) {
	if source.Index != target.Index {
		return
	}
	core.authoredTravelReadmission = &authoredTravelReadmission{
		receipt: receipt, source: source, target: target, epoch: s.towerBubble.sensorEpoch,
	}
}

func (load *authoredTravelReadmission) current(s *Session, core *selectedAccountCore) bool {
	return load != nil && load.receipt.core == core && load.receipt.generation == s.resourceJoinGeneration &&
		load.receipt.written.Load() && !load.receipt.retired.Load() && !s.closed.Load() && !core.PeerWithdrawn &&
		core.Load.Goal == load.target && (core.Load.GoalPhase == 2 || core.Load.GoalPhase == 3) &&
		core.Load.Epoch == load.epoch && s.towerBubble.sensorEpoch == load.epoch
}

func (s *Session) noteAuthoredTravelPurge() {
	core, wire := s.selectedCore, s.restorationWire()
	if core == nil || wire.current == nil || wire.current.Index >= 0 || !wire.purgeReceived {
		return
	}
	load := core.authoredTravelReadmission
	if load.current(s, core) && load.withdrew {
		load.purged = true
	}
}

func (load *authoredTravelReadmission) matchesTarget(ref *worldReference) bool {
	return ref.Index == load.target.Index && ref.Ordinal == load.target.Index && ref.Hash == load.target.Hash
}

// Sparse C15 can announce the target separately from withdrawing Current.
// Record only advertisements observed during this written load, at its source.
func (core *selectedAccountCore) observeAuthoredTravelRequested(s *Session, requested *worldReference) {
	load := core.authoredTravelReadmission
	if !load.current(s, core) || load.withdrew || !s.restorationWire().matchesCurrentOrReleased(load.source, core.PhaseScenes.current) {
		return
	}
	load.requested = load.matchesTarget(requested)
}

// Native Wretched Eye sent Current -1 with the exact Requested group, then
// C1A/S18, then Current with that same group. The load epoch stayed unchanged
// even though C06 counters restarted. This ordered, same-admission exchange
// ends the old observations without changing the native epoch or authority.
func (core *selectedAccountCore) observeAuthoredTravelCurrent(s *Session, next bubbleReference, requested *worldReference) {
	load := core.authoredTravelReadmission
	if !load.current(s, core) {
		return
	}
	wire := s.restorationWire()
	if next.Index < 0 {
		targetAdvertised := load.requested
		if requested != nil {
			targetAdvertised = load.matchesTarget(requested)
		}
		if wire.matchesCurrentOrReleased(load.source, core.PhaseScenes.current) && targetAdvertised {
			load.withdrew = true
		}
		return
	}
	if !load.withdrew && next == load.source {
		return // Duplicate source Current while the goal is still in flight.
	}
	core.authoredTravelReadmission = nil
	if !load.withdrew || !load.purged || wire.current == nil || wire.current.Index >= 0 ||
		next.Index != load.target.Index || next.Ordinal != load.target.Index || next.Hash != load.target.Hash {
		return
	}

	scene, err := destinationPackageScene(core.Catalog, next.Index)
	if err != nil {
		return
	}
	for _, definition := range scene.Sensors {
		key, err := definition.sensorKey()
		if err != nil || key == core.scoreboardSensorKey() {
			continue
		}
		switch key.Variant {
		case 4, 28, 63:
			if sequence := core.Senses[key].Sequence; sequence != 0 {
				if core.authoredTravelObservations.senseOffsets == nil {
					core.authoredTravelObservations.senseOffsets = make(map[StorySensorKey]uint64)
				}
				core.authoredTravelObservations.senseOffsets[key] += uint64(sequence)
			}
		}
		delete(core.Senses, key)
		delete(core.actorGenerationProofs, key)
		delete(core.squadGenerationProofs, key)
	}
	delete(core.Senses, core.primaryPlayerSensorKey())
	core.freshObjectSenses = nil
	core.freshActorSenseGenerations = nil
	core.freshSquadSenseGenerations = nil
	core.freshRaidDispenserSenses = nil
	core.missionPlayerSequence = nil
	core.missionSceneReadiness = nil
	core.respawnRestrictionFloor = 0
	core.respawnRestrictionReady = nil
	core.respawnRestrictionArrival = nil
	core.PhaseScenes.observeCurrent(next)
	core.authoredTravelObservations.occurrence = core.PhaseScenes.occurrence
}

// Script inputs have per-stage monotonic observation counters even though the
// client can restart its own per-manager counter. Keep the raw native report
// for admission and attach its cumulative sequence only to the reducer event.
func (core *selectedAccountCore) authoredTravelSenseSequence(record StorySenseRecord) (uint64, bool) {
	if core.currentAuthoredTravelOccurrence() == 0 {
		return 0, true
	}
	switch record.Sensor.Variant {
	case 4, 28, 63:
		current, present := core.Senses[record.Sensor]
		if core.Load.GoalPhase != 0 || core.Publication.loadPending() || !present || !reflect.DeepEqual(current, record) {
			return 0, false
		}
		return core.authoredTravelObservations.senseOffsets[record.Sensor] + uint64(record.Sequence), true
	default:
		return 0, true
	}
}

// A whole-written source abdication may clear its membership ordinal before
// the client's next Current update. The retained native observation and the
// entity release must belong to that same source.
func (b *towerBubbleState) matchesCurrentOrReleased(source, observed bubbleReference) bool {
	if b.current == nil {
		return false
	}
	if *b.current == source {
		return true
	}
	released := source
	released.Ordinal = -1
	if *b.current != released || observed != source {
		return false
	}
	slot, ok := sensorSlotForBubble(source.Index)
	if !ok || !b.sensorReleased[slot] {
		return false
	}
	release := b.entityReleases[byte(slot)]
	return release != nil && release.entered && release.withdrawn && release.membershipWithdrawn &&
		release.claimed != ([entityMaskBytes]byte{})
}
