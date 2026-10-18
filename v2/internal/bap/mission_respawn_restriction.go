package bap

import (
	"context"
	"fmt"
)

// missionRespawnRestrictionContext separates shared encounter progress from the
// receiving participant's actual admitted Current. A peer's scene observation
// can change State["scene"] while this participant remains in another map.
// Policies inspect State without modifying it and select exact scene indices.
type missionRespawnRestrictionContext struct {
	State      map[string]any
	SceneIndex int32
}

// missionRespawnRestrictionPolicy describes an activity's intended restriction
// boundary independently of its checkpoint/reconstruction capability. The
// callback returns the authored scene index and whether ordinary respawn is
// restricted in the current phase. Return (-1, false) for a managed unrestricted
// interval. A nil policy leaves activities outside this rollout unmanaged.
//
// Director-specific factories can capture their installed difficulty/revive
// rules. The policy does not expose native authority fields or imply that a
// checkpoint is safe merely because respawn is restricted.
type missionRespawnRestrictionPolicy struct {
	Evaluate func(missionRespawnRestrictionContext) (sceneIndex int32, restricted bool)
}

func unrestrictedRespawnPolicy() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(missionRespawnRestrictionContext) (int32, bool) { return -1, false }}
}

func (core *selectedAccountCore) managedRespawnRestriction() bool {
	definition, ok := activityDefinitions[core.Selection]
	return ok && definition.Catalog == core.Catalog && definition.RespawnRestriction != nil
}

// A new constructor/readmission must explicitly clear Boolean0. LifetimeInitial
// is not an off switch in native00391574. Preserve every other authority field.
// Caller holds the admission lock. A new-map C06 may precede its actual Current;
// that exact admitted arrival retains the preceding native sequence as its floor.
func (core *selectedAccountCore) initializeRespawnRestriction(records map[StorySensorKey]initialSensorRecord, initialize bool) error {
	if !initialize || core.Role != SelectedAccountPrimaryStream || !core.managedRespawnRestriction() {
		return nil
	}
	core.respawnRestrictionFloor = core.Senses[core.primaryPlayerSensorKey()].Sequence
	player := core.Senses[core.primaryPlayerSensorKey()]
	if arrival := core.respawnRestrictionArrival; arrival != nil && arrival.current != nil && !arrival.used &&
		arrival.epoch == core.Load.Epoch && player.LoadEpoch == arrival.epoch &&
		player.Sequence >= arrival.sequence && player.PlayerState != nil &&
		player.PlayerState.Core.ContentOrdinal == arrival.current.Index>>3 {
		core.respawnRestrictionFloor = arrival.floor
	}
	core.respawnRestrictionReady = nil
	for key, record := range records {
		if key.Variant != 34 {
			continue
		}
		state, err := readHardWipeRecord(record)
		if err != nil {
			// Constructor-only authority has no fields to preserve. Install the
			// same qualified idle initializer with only Boolean0 cleared.
			if record.Bits != 2 || bitAt(record.Data, 1) != 0 {
				return err
			}
			state = idleHardWipeState(false)
		}
		state = state.withRespawnRestriction(false)
		records[key], err = state.record(bitAt(record.Data, 0) != 0)
		if err != nil {
			return err
		}
		core.retainMissionSensorState(key, state)
	}
	return nil
}

type missionRespawnRestrictionScope struct {
	session    *Session
	core       *selectedAccountCore
	generation uint64
	occurrence uint64
	epoch      byte
	current    bubbleReference
	restricted bool
}

func (scope missionRespawnRestrictionScope) validateStoryPublication(s *Session, core *selectedAccountCore) error {
	wire := s.restorationWire()
	if s != scope.session || core != scope.core || s.resourceJoinGeneration != scope.generation ||
		s.closed.Load() || core.PhaseScenes.occurrence != scope.occurrence || wire.sensorEpoch != scope.epoch || wire.current == nil || *wire.current != scope.current {
		return errStoryPublicationScope
	}
	if scope.restricted && !respawnRestrictionPlayerReady(core, wire) {
		return errStoryPublicationScope
	}
	if scope.restricted {
		lifetime, ok := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
		if !ok || lifetime.Phase != ActivityLifetimePlaying || lifetime.MapBubble != wire.current.Index>>3 {
			return errStoryPublicationScope
		}
	}
	return nil
}

// A desired callback alone does not authorize a wipe. The client must have
// received the native restriction in this current admission/map. Unmanaged
// activities keep their pre-rollout checkpoint qualification.
func (a *activityInstance) effectiveRespawnRestriction(s *Session) bool {
	definition, _ := a.activityDefinition()
	if definition.RespawnRestriction == nil {
		return true
	}
	if s == nil || s != a.sockets[0] || a.game == nil {
		return false
	}
	state := a.game.Snapshot().State
	s.mu.Lock()
	defer s.mu.Unlock()
	core, wire := s.selectedCore, s.restorationWire()
	if core == nil || core.MissionPublishing || !a.respawnRestrictionDesired(state, core, wire) {
		return false
	}
	for key, authority := range core.MissionAuthority {
		if key.Variant == 34 && key.Key == core.lifetimeSensorKey().Key {
			if wipe, ok := authority.(HardWipeState); ok && wipe.RespawnRestricted {
				return true
			}
		}
	}
	return false
}

type missionRespawnRestrictionPublication struct {
	scope missionRespawnRestrictionScope
	owner *storyDeliveryOwner
	batch *storyDeliveryBatch
}

type missionRespawnRestrictionReady struct {
	current bubbleReference
	epoch   byte
}

// This is one actually received new-map report, tied to the already admitted
// source life. It grants no readiness before the matching native Current and
// complete constructor publication. It is never inherited by another core.
type missionRespawnRestrictionArrival struct {
	owner      *Session
	generation uint64
	epoch      byte
	source     bubbleReference
	ordinal    int32
	sequence   uint32
	floor      uint32
	current    *bubbleReference
	load       *missionPlayerSequenceLoad
	used       bool
}

func (arrival *missionRespawnRestrictionArrival) owns(s *Session, core *selectedAccountCore) bool {
	owned := arrival != nil && arrival.owner == s && s.selectedCore == core && !s.closed.Load() &&
		arrival.generation == s.resourceJoinGeneration && arrival.epoch == s.restorationWire().sensorEpoch &&
		!core.PeerWithdrawn
	return owned && (arrival.load == nil || arrival.load.receipt.core == core &&
		arrival.load.receipt.generation == arrival.generation && arrival.load.receipt.written.Load() &&
		!arrival.load.receipt.retired.Load())
}

// The existing scripted-load owner alone can establish a restarted sequence
// domain. Its candidate was received after the complete target load write;
// observeMissionPlayerSequenceCurrent calls this only at that actual target.
func (core *selectedAccountCore) noteRespawnRestrictionLoadArrival(s *Session, load *missionPlayerSequenceLoad, record StorySenseRecord) {
	if !core.managedRespawnRestriction() || core.Role != SelectedAccountPrimaryStream ||
		load == nil || load.receipt == nil || !load.receipt.written.Load() || load.receipt.retired.Load() ||
		load.receipt.core != core || load.receipt.generation != s.resourceJoinGeneration ||
		s.restorationWire().current == nil || record.LoadEpoch != s.restorationWire().sensorEpoch ||
		record.Sequence == 0 || record.PlayerState == nil ||
		record.PlayerState.Core.ContentOrdinal != load.target.Index>>3 ||
		!record.PlayerState.Core.Ready() || !record.PlayerState.Core.Started() {
		return
	}
	core.respawnRestrictionArrival = &missionRespawnRestrictionArrival{owner: s,
		generation: s.resourceJoinGeneration, epoch: record.LoadEpoch, source: *s.restorationWire().current,
		ordinal: record.PlayerState.Core.ContentOrdinal, sequence: record.Sequence, load: load}
}

// Called only after whole-batch ownership, load-epoch and sequence admission,
// before replacing the prior committed F12. A genuine seamless preload keeps
// the native sequence domain, including on a later return to a visited map.
func (core *selectedAccountCore) noteRespawnRestrictionPlayer(s *Session, record StorySenseRecord) {
	if record.Sensor != core.primaryPlayerSensorKey() || core.Role != SelectedAccountPrimaryStream ||
		!core.managedRespawnRestriction() || record.PlayerState == nil {
		return
	}
	wire := s.restorationWire()
	if arrival := core.respawnRestrictionArrival; arrival.owns(s, core) &&
		record.LoadEpoch == arrival.epoch && record.PlayerState.Core.ContentOrdinal == arrival.ordinal &&
		record.Sequence > arrival.sequence {
		// Keep the source floor while this arrival is awaiting its constructor.
		// Current Ready/Started values still decide whether it can rearm.
		arrival.sequence = record.Sequence
		return
	}
	core.respawnRestrictionArrival = nil
	previous := core.Senses[record.Sensor]
	if wire.current == nil || wire.current.Index < 0 || record.LoadEpoch != wire.sensorEpoch ||
		previous.PlayerState == nil || previous.LoadEpoch != wire.sensorEpoch ||
		previous.PlayerState.Core.ContentOrdinal != wire.current.Index>>3 ||
		record.PlayerState.Core.ContentOrdinal < 0 || record.PlayerState.Core.ContentOrdinal == wire.current.Index>>3 ||
		record.Sequence <= previous.Sequence || !record.PlayerState.Core.Ready() || !record.PlayerState.Core.Started() ||
		!respawnRestrictionPlayerReady(core, wire) {
		return
	}
	core.respawnRestrictionArrival = &missionRespawnRestrictionArrival{owner: s,
		generation: s.resourceJoinGeneration, epoch: wire.sensorEpoch, source: *wire.current,
		ordinal: record.PlayerState.Core.ContentOrdinal, sequence: record.Sequence, floor: previous.Sequence}
}

// Duplicate Current keeps this same occurrence. Withdrawal, another actual
// scene, reset epoch, or replacement admission cannot carry the early report.
func (core *selectedAccountCore) observeRespawnRestrictionCurrent(s *Session, current bubbleReference) {
	arrival := core.respawnRestrictionArrival
	if !arrival.owns(s, core) {
		core.respawnRestrictionArrival = nil
		return
	}
	if arrival.current != nil {
		if *arrival.current != current {
			core.respawnRestrictionArrival = nil
		}
		return
	}
	previous := s.restorationWire().current
	if previous != nil && *previous == current {
		return
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	if previous == nil || *previous != arrival.source || current.Index < 0 ||
		arrival.load != nil && arrival.load.target.Index != current.Index ||
		current.Index>>3 != arrival.ordinal || player.Sequence != arrival.sequence ||
		player.LoadEpoch != arrival.epoch || player.PlayerState == nil ||
		player.PlayerState.Core.ContentOrdinal != arrival.ordinal {
		core.respawnRestrictionArrival = nil
		return
	}
	arrival.current = resourcePointer(current)
}

func (a *activityInstance) cancelRespawnRestriction() {
	pending := a.respawnRestriction
	if pending == nil {
		return
	}
	pending.batch.receipt.retired.Store(true)
	if pending.owner.snapshot != nil && !pending.owner.snapshot.receipt.written.Load() {
		pending.owner.snapshot.receipt.retired.Store(true)
	}
	s := pending.scope.session
	s.mu.Lock()
	if s.selectedCore == pending.scope.core && s.resourceJoinGeneration == pending.scope.generation {
		pending.scope.core.MissionPublishing = false
	}
	s.mu.Unlock()
	a.respawnRestriction = nil
}

// Session.mu is held. Readiness belongs to this admission and scene constructor;
// an old Ready/Started value, C11 ordinal, or a prepared load cannot rearm it.
func respawnRestrictionPlayerReady(core *selectedAccountCore, wire *towerBubbleState) bool {
	if core == nil || core.Role != SelectedAccountPrimaryStream || !core.Published || !core.ClientSceneInitialized ||
		core.PeerWithdrawn || core.Story == nil || !core.Story.Started || core.PendingMissionSceneLoad != nil ||
		core.Load.GoalPhase != 0 || core.Publication.loadPending() || wire.current == nil || wire.current.Ordinal < 0 ||
		!wire.active || wire.pendingScene != nil || wire.handoff && !wire.purgeReceived {
		return false
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	if ready := core.respawnRestrictionReady; ready != nil && ready.current == *wire.current && ready.epoch == wire.sensorEpoch {
		return true
	}
	fresh := player.Sequence > core.respawnRestrictionFloor && player.PlayerState != nil &&
		player.LoadEpoch == wire.sensorEpoch &&
		player.PlayerState.Core.ContentOrdinal == wire.current.Index>>3 &&
		player.PlayerState.Core.Ready() && player.PlayerState.Core.Started()
	if fresh {
		// Readiness proves this admitted life once. Dead-player reports may
		// clear Ready/Started; they cannot undo that admission or disable B0.
		core.respawnRestrictionReady = &missionRespawnRestrictionReady{*wire.current, wire.sensorEpoch}
		if arrival := core.respawnRestrictionArrival; arrival != nil && arrival.current != nil &&
			*arrival.current == *wire.current && arrival.epoch == wire.sensorEpoch {
			arrival.used = true // A later constructor/readmission needs a new native report.
		}
	}
	return fresh
}

func (a *activityInstance) respawnRestrictionDesired(state map[string]any, core *selectedAccountCore, wire *towerBubbleState) bool {
	definition, _ := a.activityDefinition()
	if definition.RespawnRestriction == nil || definition.RespawnRestriction.Evaluate == nil ||
		a.retired || state["completed"] == true || !respawnRestrictionPlayerReady(core, wire) {
		return false
	}
	if a.checkpointFallbackSuppressed(core, wire) {
		return false
	}
	index, restricted := definition.RespawnRestriction.Evaluate(missionRespawnRestrictionContext{State: state, SceneIndex: wire.current.Index})
	if !restricted || wire.current.Index != index {
		return false
	}
	if a.checkpoint.state != nil && a.checkpoint.state.step > 0 && a.checkpoint.state.step < 7 ||
		a.checkpoint.pending != nil && a.checkpoint.pending.plan.Next.step > 0 {
		return false
	}
	lifetime, ok := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	return ok && lifetime.Phase == ActivityLifetimePlaying && lifetime.MapBubble == wire.current.Index>>3
}

// Caller holds the activity event lock. Reuse the existing whole-write receipt
// and frozen batch path. Unlike ordinary prepared effect state, Boolean0 is
// committed only after the complete control publication has reached the writer.
func (a *activityInstance) reconcileRespawnRestriction(ctx context.Context, state map[string]any, allowOn bool) error {
	definition, _ := a.activityDefinition()
	if definition.RespawnRestriction == nil {
		return nil
	}
	s := a.sockets[0]
	if s == nil || s.closed.Load() {
		return nil
	}
	s.mu.Lock()
	core, wire := s.selectedCore, s.restorationWire()
	admitted := core != nil && core.Role == SelectedAccountPrimaryStream && core.Published && core.ClientSceneInitialized &&
		wire.current != nil && wire.current.Index >= 0 && core.managedRespawnRestriction()
	desired := admitted && a.respawnRestrictionDesired(state, core, wire)
	if pending := a.respawnRestriction; pending != nil &&
		(!admitted || pending.scope.restricted != desired || pending.scope.validateStoryPublication(s, core) != nil) {
		pending.batch.receipt.retired.Store(true)
		if pending.owner.snapshot != nil && !pending.owner.snapshot.receipt.written.Load() {
			pending.owner.snapshot.receipt.retired.Store(true)
		}
		if pending.scope.core == core && pending.scope.generation == s.resourceJoinGeneration {
			if wire.current != nil && pending.scope.current == *wire.current && pending.scope.epoch == wire.sensorEpoch && pending.scope.occurrence == core.PhaseScenes.occurrence {
				// The control changed within the same admission/current. Keep
				// the failed refresh obligation, while newer demand wins.
				if core.DeferredMissionSnapshot != nil {
					core.DeferredMissionSnapshot.retainEarlier(pending.owner.snapshotDemand)
				} else if pending.owner.snapshotDemand != nil {
					core.DeferredMissionSnapshot = pending.owner.snapshotDemand.clone()
				}
			}
			core.MissionPublishing = false
		}
		a.respawnRestriction = nil
	}
	if !admitted {
		snapshotDue := core != nil && core.Published && core.Role == SelectedAccountPrimaryStream &&
			!core.MissionPublishing && core.DeferredMissionSnapshot != nil
		generation := s.resourceJoinGeneration
		s.mu.Unlock()
		if snapshotDue {
			return a.publishPendingMissionSnapshot(ctx, s, core, generation)
		}
		return nil
	}
	if a.respawnRestriction != nil {
		s.mu.Unlock()
		return a.flushRespawnRestriction(ctx)
	}
	if desired && !allowOn || core.MissionPublishing {
		s.mu.Unlock()
		return nil
	}
	layout := core.Admission
	if layout == nil {
		scene, err := destinationPackageScene(core.Catalog, wire.current.Index)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		resolved, err := destinationAdmissionLayout(scene)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		layout = &resolved
	}
	scene, err := destinationPackageScene(core.Catalog, wire.current.Index)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", layout.Registry), "hard_wipe_globals", 34)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	key, err := sensor.sensorKey()
	if err != nil {
		s.mu.Unlock()
		return err
	}
	wipe, present := core.MissionAuthority[key].(HardWipeState)
	if !present {
		wipe = idleHardWipeState(false).withRespawnRestriction(false)
	}
	if wipe.RespawnRestricted == desired {
		snapshotDue := core.DeferredMissionSnapshot != nil
		generation := s.resourceJoinGeneration
		s.mu.Unlock()
		if snapshotDue {
			return a.publishPendingMissionSnapshot(ctx, s, core, generation)
		}
		return nil
	}
	wipe = wipe.withRespawnRestriction(desired)
	record, err := wipe.record(false)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	stage := missionPublicationStage{commands: 1, records: []orderedInitialSensorRecord{{Key: key, initialSensorRecord: record}}}
	committed := map[StorySensorKey]missionSensorState{key: wipe}
	if lifetime, ok := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState); ok {
		// Reassert the already-owned lifetime and B0 in one native apply pass.
		// Do not rewrite target phase, map, spawn weighting, or named spawn.
		lifeRecord, err := lifetime.record(false)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		stage.records = append([]orderedInitialSensorRecord{{Key: core.lifetimeSensorKey(), initialSensorRecord: lifeRecord}}, stage.records...)
		committed[core.lifetimeSensorKey()] = lifetime
	}
	stage.body, err = marshalOrderedSensorRecords(stage.records, false)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	clock, worldID := core.publicationGameplayClock()
	prepared := *wire
	row, clock, _, err := stage.responseWithWorldState(&prepared, s.serviceToken, clock, worldID, core.MissionAuthority)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	scope := missionRespawnRestrictionScope{session: s, core: core, generation: s.resourceJoinGeneration,
		occurrence: core.PhaseScenes.occurrence, epoch: wire.sensorEpoch, current: *wire.current, restricted: desired}
	receipt := &missionPublicationReceipt{core: core, generation: scope.generation, clock: clock,
		commitStates: committed, guards: []storyPublicationGuard{scope}}
	row.missionPublication = receipt
	owner := &storyDeliveryOwner{target: s, core: core, generation: scope.generation, guards: []storyPublicationGuard{scope}}
	a.respawnRestriction = &missionRespawnRestrictionPublication{scope: scope, owner: owner,
		batch: &storyDeliveryBatch{rows: []SelectedAccountResponse{row}, receipt: receipt}}
	core.MissionPublishing = true
	*wire = prepared
	s.mu.Unlock()
	return a.flushRespawnRestriction(ctx)
}

func (a *activityInstance) flushRespawnRestriction(ctx context.Context) error {
	pending := a.respawnRestriction
	if pending == nil {
		return nil
	}
	s := pending.scope.session
	if err := s.sendFrozenStoryBatch(ctx, pending.batch); err != nil {
		return err
	}
	s.mu.Lock()
	if s.selectedCore != pending.scope.core || s.resourceJoinGeneration != pending.scope.generation {
		s.mu.Unlock()
		return errStoryStreamPending
	}
	s.selectedCore.MissionPublishing = false
	s.mu.Unlock()
	if err := a.flushStorySnapshots(ctx, pending.owner); err != nil {
		return err
	}
	// The same owner also holds refreshes deferred behind this control. Keep
	// it reachable until every frozen follow-up publication has completed.
	s.mu.Lock()
	waiting := s.selectedCore == pending.scope.core && pending.scope.core.MissionPublishing
	s.mu.Unlock()
	if pending.owner.snapshot == nil && !waiting {
		a.respawnRestriction = nil
	}
	return nil
}
