package bap

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"reflect"
	"slices"
	"sync/atomic"
)

// A retired optional request scope must not block the next valid input from
// reaching its owning adapter's cancellation path. This is still pending
// publication, never a successful write or permission to replay its bytes.
var errStoryPublicationScope = fmt.Errorf("%w: publication request scope changed", errStoryStreamPending)

// A receipt belongs to an exact admission. Writer completion never takes the
// activity lock: the projector can be holding it while waiting for this write.
type missionPublicationReceipt struct {
	membershipWireRevision atomic.Uint32 // This source manager's successful ordered control membership.
	core                   *selectedAccountCore
	generation             uint64
	written                atomic.Bool
	retired                atomic.Bool // An explicitly canceled owner cannot commit a late write.
	clock                  gameplayClockState
	cinematicObservations  map[StorySensorKey]uint64
	commitStates           map[StorySensorKey]missionSensorState // Compound load/startup authority commits with its whole burst.
	worldAuthority         *publicMissionAuthorityPublication    // Explicit new world controllers commit only after whole-write success.
	events                 []activityEventPublication
	cityNext               cityContinuation
	destinationLoad        *destinationPlayablePublication
	scene                  *missionScenePublication
	sceneLoad              *missionSceneLoadPublication
	guards                 []storyPublicationGuard
}

type storyPublicationGroupGuard interface {
	storyPublicationGroup() *missionGroup
	validateStoryPublicationGroupLocked(*Session, *selectedAccountCore) error
}

// lockStoryPublicationGroups acquires every missionGroup.mu needed by the
// supplied publication guards before any Session.mu is taken, preserving the
// Tier 2 (missionGroup.mu) -> Tier 3 (Session.mu) lock hierarchy.
func lockStoryPublicationGroups(guardSets ...[]storyPublicationGuard) func() {
	var groups []*missionGroup
	for _, guards := range guardSets {
		for _, guard := range guards {
			gg, ok := guard.(storyPublicationGroupGuard)
			if !ok {
				continue
			}
			g := gg.storyPublicationGroup()
			if g == nil {
				continue
			}
			if !slices.Contains(groups, g) {
				groups = append(groups, g)
			}
		}
	}
	if len(groups) == 0 {
		return func() {}
	}
	if len(groups) == 1 {
		groups[0].mu.Lock()
		return groups[0].mu.Unlock
	}
	// Receipts may enumerate the same live groups in opposite orders. Each
	// group's address identifies it for the entire lifetime of the receipt.
	byKey := make(map[string]*missionGroup, len(groups))
	for _, group := range groups {
		byKey[fmt.Sprintf("%p", group)] = group
	}
	keys := slices.Sorted(maps.Keys(byKey))
	for _, key := range keys {
		byKey[key].mu.LockOrdered(key)
	}
	return func() {
		for _, key := range slices.Backward(keys) {
			byKey[key].mu.Unlock()
		}
	}
}

func validateStoryPublicationGuardWithGroupLocked(guard storyPublicationGuard, s *Session, core *selectedAccountCore) error {
	if gg, ok := guard.(storyPublicationGroupGuard); ok {
		return gg.validateStoryPublicationGroupLocked(s, core)
	}
	return guard.validateStoryPublication(s, core)
}

func (receipt *missionPublicationReceipt) validateGuardsLocked(s *Session, core *selectedAccountCore) error {
	for _, guard := range receipt.guards {
		if err := validateStoryPublicationGuardWithGroupLocked(guard, s, core); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) validateMissionPublication(receipt *missionPublicationReceipt) error {
	if receipt == nil {
		return nil
	}
	unlockGroups := lockStoryPublicationGroups(receipt.guards)
	defer unlockGroups()
	s.mu.Lock()
	defer s.mu.Unlock()
	if receipt.retired.Load() || s.closed.Load() || s.selectedCore != receipt.core || s.resourceJoinGeneration != receipt.generation {
		return fmt.Errorf("%w: mission publication admission changed", errStoryStreamPending)
	}
	if err := receipt.core.validateGameplayClock(receipt.clock); err != nil {
		return err
	}
	if err := receipt.validateGuardsLocked(s, receipt.core); err != nil {
		return err
	}
	return s.validatePublicMissionAuthority(receipt.core, receipt.worldAuthority)
}

func (s *Session) commitMissionPublication(receipt *missionPublicationReceipt) {
	if receipt == nil {
		return
	}
	unlockGroups := lockStoryPublicationGroups(receipt.guards)
	defer unlockGroups()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !receipt.written.Load() && !receipt.retired.Load() && !s.closed.Load() && s.selectedCore == receipt.core && s.resourceJoinGeneration == receipt.generation {
		if receipt.core.validateGameplayClock(receipt.clock) != nil {
			return
		}
		if receipt.validateGuardsLocked(s, receipt.core) != nil {
			return
		}
		if !s.commitPublicMissionAuthority(receipt.core, receipt.worldAuthority) {
			return
		}
		receipt.core.retainMissionSensorStates(receipt.commitStates)
		receipt.core.commitGameplayClock(receipt.clock)
		receipt.core.acknowledgeGuardianObservations(receipt.cinematicObservations)
		receipt.core.acknowledgeCityObservations(receipt.cinematicObservations)
		receipt.core.acknowledgeDestinationObservations(receipt.cinematicObservations, receipt.destinationLoad)
		receipt.core.ActivityEvents.acknowledge(receipt.events)
		receipt.core.acknowledgeActivityEntryEvents(receipt.events)
		receipt.core.acknowledgeCityContinuation(receipt.cityNext)
		if receipt.scene != nil {
			receipt.core.commitOwnedPhaseScene(s.restorationWire(), receipt.scene)
		}
		if receipt.sceneLoad != nil {
			receipt.core.commitMissionSceneLoad(receipt.sceneLoad)
		}
		receipt.written.Store(true)
		if receipt.sceneLoad != nil {
			receipt.core.commitMissionScenePlayerSequenceLoad(s, receipt)
		}
	}
}

type storyRecoveryBaseline struct {
	receipt   *missionPublicationReceipt
	authority map[StorySensorKey]missionSensorState
	initial   map[StorySensorKey]SensorInitialState
	resident  map[StorySensorKey]SensorInitialDefinition
	rows      []SelectedAccountResponse
	scene     int32
	complete  bool
	batch     *storyDeliveryBatch
}

type storyDeliveryOwner struct {
	target     *Session
	core       *selectedAccountCore
	generation uint64
	// Nil values represent authority absent before the effect. They must
	// remove the effect's committed value when restoring a new manager.
	baseline       map[StorySensorKey]missionSensorState
	guards         []storyPublicationGuard
	initial        map[StorySensorKey]SensorInitialState
	recovery       *storyRecoveryBaseline
	snapshot       *storyDeliveryBatch
	snapshotDemand *missionSnapshotDemand
}

type storyDeliveryBatch struct {
	role     int
	stages   []missionPublicationStage
	rows     []SelectedAccountResponse
	after    map[StorySensorKey]missionSensorState
	receipt  *missionPublicationReceipt
	pending  chan error
	prepared bool
}

// A successful snapshot is part of the published baseline even if its waiter
// was canceled before the drain observed the receipt. Call under the owning
// session lock, including before transferring that owner to a new admission.
func (owner *storyDeliveryOwner) advanceWrittenSnapshot() {
	if owner.snapshot == nil || !owner.snapshot.receipt.written.Load() {
		return
	}
	if owner.baseline == nil {
		owner.baseline = make(map[StorySensorKey]missionSensorState)
	}
	maps.Copy(owner.baseline, owner.snapshot.after)
	owner.snapshot, owner.snapshotDemand = nil, nil
}

// Ordinary admitted traffic resumes one-shot effects too: their incident need
// not be repeated after a replacement socket. An active publisher already owns
// delivery, so this hook never waits for that publisher's activity lock.
func (s *Session) resumePendingMissionPublications(ctx context.Context) error {
	if err := s.resumeCheckpointAuxiliaryRequested(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	a, core, generation := s.activity, s.selectedCore, s.resourceJoinGeneration
	s.mu.Unlock()
	if a == nil || core == nil || !a.mu.TryLock() {
		return nil
	}
	defer a.mu.Unlock()
	if a.retired {
		return nil
	}
	for id, plan := range a.storyPending {
		for _, owner := range plan.owners {
			if owner.target == s && owner.core == core && owner.generation == generation {
				if err := a.deliverStoryPlan(ctx, id, plan); err != nil {
					if errors.Is(err, errStoryPublicationScope) {
						// Leave cancellation to the adapter that owns this scope.
						// No further stale batch may write or acquire a receipt.
						continue
					}
					return err
				}
				break
			}
		}
	}
	if adapter := a.activityAdapter(); adapter != nil && adapter.PostDelivery != nil {
		return adapter.PostDelivery(ctx, a)
	}
	return nil
}

// The activity lock protects the plan. Each batch is the existing contiguous
// role-group transport burst. A failed all-or-error write cannot prove which frames arrived;
// its complete frozen burst remains due.
type storyDeliveryPlan struct {
	owners  map[int]*storyDeliveryOwner
	batches []*storyDeliveryBatch
	next    int
	finish  func(context.Context, *storyDeliveryPlan) error
}

func (a *activityInstance) deliverStoryPlan(ctx context.Context, id string, plan *storyDeliveryPlan) error {
	// Optional request scopes apply to recovery and deferred snapshots too.
	// A replacement retains the original guard rather than borrowing its request.
	for _, batch := range plan.batches {
		owner := plan.owners[batch.role]
		unlockGroups := lockStoryPublicationGroups(batch.receipt.guards)
		owner.target.mu.Lock()
		err := batch.receipt.validateGuardsLocked(owner.target, owner.core)
		owner.target.mu.Unlock()
		unlockGroups()
		if err != nil {
			return err
		}
	}
	// Continuations can remain after every sensor batch succeeded. Their new
	// owner still needs the replacement baseline before any continuation.
	for _, owner := range plan.owners {
		if owner.recovery != nil && !owner.recovery.receipt.written.Load() {
			if err := owner.target.sendStoryBaseline(ctx, owner.recovery); err != nil {
				return err
			}
		}
	}
	for plan.next < len(plan.batches) {
		batch := plan.batches[plan.next]
		owner := plan.owners[batch.role]
		if a.sockets[batch.role-1] != owner.target {
			return fmt.Errorf("%w: mission role owner changed", errStoryStreamPending)
		}
		if err := owner.target.validateMissionPublication(&missionPublicationReceipt{core: owner.core, generation: owner.generation}); err != nil {
			return err
		}
		if owner.recovery != nil {
			if !owner.recovery.receipt.written.Load() {
				if err := owner.target.sendStoryBaseline(ctx, owner.recovery); err != nil {
					return err
				}
			}
			if !batch.receipt.written.Load() && batch.receipt.core != owner.core {
				if err := a.rebaseStoryBatch(owner, batch); err != nil {
					return err
				}
			}
		}
		if !batch.receipt.written.Load() {
			if err := owner.target.sendFrozenStoryBatch(ctx, batch); err != nil {
				return err
			}
		}

		maps.Copy(owner.baseline, batch.after)
		if owner.recovery != nil {
			owner.target.mu.Lock()
			if owner.target.selectedCore == owner.core && owner.target.resourceJoinGeneration == owner.generation {
				owner.core.retainMissionSensorStates(batch.after)
			}
			owner.target.mu.Unlock()
		}
		plan.next++
	}
	if plan.finish != nil {
		if err := plan.finish(ctx, plan); err != nil {
			return err
		}
	}
	for _, owner := range plan.owners {
		if err := a.flushStorySnapshots(ctx, owner); err != nil {
			return err
		}
		owner.target.mu.Lock()
		waiting := owner.target.selectedCore == owner.core && owner.core.MissionPublishing
		owner.target.mu.Unlock()
		if waiting {
			return nil
		}
	}
	if a.storyApplied == nil {
		a.storyApplied = make(map[string]bool)
	}
	a.storyApplied[id] = true
	delete(a.storyPending, id)
	if adapter := a.activityAdapter(); adapter != nil && adapter.PostDelivery != nil {
		return adapter.PostDelivery(ctx, a)
	}
	return nil
}

func (s *Session) sendFrozenStoryBatch(ctx context.Context, batch *storyDeliveryBatch) error {
	if len(batch.rows) == 0 {
		return fmt.Errorf("mission delivery batch has no outbound rows")
	}
	if batch.pending == nil {
		s.projectionMu.Lock()
		unlockGroups := lockStoryPublicationGroups(batch.receipt.guards)
		s.mu.Lock()
		if s.closed.Load() || s.selectedCore != batch.receipt.core || s.resourceJoinGeneration != batch.receipt.generation {
			s.mu.Unlock()
			unlockGroups()
			s.projectionMu.Unlock()
			return fmt.Errorf("%w: frozen mission batch owner changed", errStoryStreamPending)
		}
		if err := batch.receipt.validateGuardsLocked(s, s.selectedCore); err != nil {
			s.mu.Unlock()
			unlockGroups()
			s.projectionMu.Unlock()
			return err
		}
		unlockGroups()
		// Prepare wire state once. A frozen retry must not replace a newer
		// received Current or Requested with its preceding membership rows.
		if !batch.prepared {
			s.reconcileImmediateSelectedAccountResponsesLocked(batch.rows)
			if err := s.prepareImmediateActivityEntryReceiptsLocked(ctx, batch.rows); err != nil {
				s.mu.Unlock()
				s.projectionMu.Unlock()
				return err
			}
			for _, row := range batch.rows {
				s.restorationWire().observe(row)
			}
			batch.prepared = true
		}
		s.mu.Unlock()
		done := make(chan error, 1)
		err := s.enqueueBatchLocked(ctx, selectedAccountResponseBatch(batch.rows), done)
		s.projectionMu.Unlock()
		if err != nil {
			return err
		}
		batch.pending = done
	}
	select {
	case <-ctx.Done():
		// The writer still owns this batch. A retry waits for its existing
		// result instead of enqueueing another copy behind it.
		return ctx.Err()
	case <-s.connectionDone():
		// A shared deadline can outlive this recipient's connection. Release
		// the activity lock even if its writer stopped before acknowledging
		// the queued batch; replacement admission retains/rebases the plan.
		return net.ErrClosed
	case err := <-batch.pending:
		batch.pending = nil
		if err != nil {
			return err
		}
		// The normal writer already commits the receipt. Other owned writer
		// implementations can provide the same successful acknowledgement.
		s.commitMissionPublication(batch.receipt)
		if !batch.receipt.written.Load() {
			if err := s.validateMissionPublication(batch.receipt); err != nil {
				return err
			}
			return fmt.Errorf("%w: mission owner changed during write", errStoryStreamPending)
		}
		return nil
	}
}

// Called only by validated same-mission admission while the activity and old
// session locks are held. Connection credentials may change; the retained
// mission lifetime, authored object tokens and character binding may not.
func (a *activityInstance) resumeStoryDelivery(previous, replacement *Session, core *selectedAccountCore, role int, scene int32) error {
	for _, plan := range a.storyPending {
		owner := plan.owners[role]
		if owner == nil || owner.target != previous {
			continue
		}
		old := owner.core
		if old != previous.selectedCore || owner.generation != replacement.resourceJoinGeneration || old.MissionSeed != core.MissionSeed || old.Catalog != core.Catalog || old.Join.Identity.AccountKey != core.Join.Identity.AccountKey || old.Join.Identity.CharacterKey != core.Join.Identity.CharacterKey {
			return fmt.Errorf("replacement changed frozen mission identity")
		}
		if core.StoryRecovery != nil {
			return fmt.Errorf("multiple undelivered effects cannot share a replacement baseline")
		}
		// A late successful writer receipt still counts even when its caller
		// returned on context cancellation before advancing the plan.
		for _, batch := range plan.batches[plan.next:] {
			if batch.role == role && batch.receipt.written.Load() {
				maps.Copy(owner.baseline, batch.after)
			}
		}
		owner.advanceWrittenSnapshot()
		core.MissionAuthority = maps.Clone(core.MissionAuthority)
		if core.MissionAuthority == nil {
			core.MissionAuthority = make(map[StorySensorKey]missionSensorState)
		}
		for key, state := range owner.baseline {
			if state == nil {
				delete(core.MissionAuthority, key)
			} else {
				state = core.preservePassengerSenseLifetime(key, state)
				core.MissionAuthority[key] = core.preserveGameplayClock(key, state)
			}
		}
		resident, err := old.registeredStoryGlobals(owner.baseline)
		if err != nil {
			return err
		}
		recovery := &storyRecoveryBaseline{receipt: &missionPublicationReceipt{core: core, generation: replacement.resourceJoinGeneration}, authority: maps.Clone(owner.baseline), initial: owner.initial, resident: resident, scene: scene}
		core.StoryRecovery = recovery
		core.MissionPublishing = true
		owner.snapshot = nil
		if old.DeferredMissionSnapshot != nil {
			core.DeferredMissionSnapshot = old.DeferredMissionSnapshot.clone()
			core.DeferredMissionSnapshot.retainEarlier(owner.snapshotDemand)
		} else if owner.snapshotDemand != nil {
			core.DeferredMissionSnapshot = owner.snapshotDemand.clone()
		}
		owner.target, owner.core, owner.generation, owner.recovery = replacement, core, replacement.resourceJoinGeneration, recovery
	}
	return nil
}

// Rebase framing, not commands. The validated resume preserves the mission's
// world/character lifetime, so authored controller references remain valid.
// Player rows additionally pass through the existing shared-room projection.
func (a *activityInstance) rebaseStoryBatch(owner *storyDeliveryOwner, batch *storyDeliveryBatch) error {
	s := owner.target
	unlockGroups := lockStoryPublicationGroups(batch.receipt.guards)
	s.mu.Lock()
	if s.selectedCore != owner.core || s.resourceJoinGeneration != owner.generation || s.closed.Load() {
		s.mu.Unlock()
		unlockGroups()
		return fmt.Errorf("%w: replacement changed before frozen publication", errStoryStreamPending)
	}
	if err := batch.receipt.validateGuardsLocked(s, owner.core); err != nil {
		s.mu.Unlock()
		unlockGroups()
		return err
	}
	unlockGroups()
	if batch.receipt.sceneLoad != nil {
		rows, load, err := s.prepareMissionSceneLoad(batch.receipt.sceneLoad.target)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		receipt := &missionPublicationReceipt{core: owner.core, generation: owner.generation, sceneLoad: load, guards: append([]storyPublicationGuard(nil), batch.receipt.guards...)}
		for i := range rows {
			rows[i].missionPublication = receipt
		}
		s.mu.Unlock()
		batch.rows, batch.receipt, batch.pending, batch.prepared = clonePublicationRows(rows), receipt, nil, false
		return nil
	}
	if len(batch.receipt.events) != 0 && len(batch.stages) == 0 {
		err := a.rebaseNativeActivityResult(owner, batch)
		s.mu.Unlock()
		return err
	}
	wire := *s.restorationWire()
	clock, worldID := owner.core.publicationGameplayClock()
	worldState := maps.Clone(owner.baseline)
	after := maps.Clone(batch.after)
	rows := make([]SelectedAccountResponse, 0, len(batch.stages))
	for _, stage := range batch.stages {
		parsed, err := parseSensorInitializationRecords(stage.body)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		for _, record := range parsed.Records {
			if record.Key.Variant != 12 {
				continue
			}
			player, err := parsePlayerSensorRecord(record.initialSensorRecord)
			valid := err == nil && player.Authority != nil && player.Authority.CharacterKey == owner.core.Join.Identity.CharacterKey
			if err == nil && player.Authority != nil && player.Authority.CharacterKey == 0 {
				// The startup handshake includes the admitted empty roster
				// slots. Their exact pre-effect typed baseline authorizes them;
				// absence from the map is not an empty-player declaration.
				prior, declared := owner.baseline[record.Key].(missionPlayerState)
				valid = declared && prior.CharacterKey == 0
			}
			if !valid {
				s.mu.Unlock()
				return fmt.Errorf("frozen player authority does not match resumed character")
			}
		}
		row, nextClock, bound, err := stage.responseWithWorldState(&wire, s.serviceToken, clock, worldID, worldState)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		clock = nextClock
		for key, state := range bound {
			worldState[key] = state
			after[key] = state
		}
		rows = append(rows, row)
	}
	var retained *publicMissionAuthorityPublication
	if batch.receipt.worldAuthority != nil {
		states := make(map[StorySensorKey]missionSensorState)
		for key := range batch.receipt.worldAuthority.states {
			states[key] = after[key]
		}
		var err error
		retained, err = s.preparePublicMissionAuthority(owner.core, states)
		if err != nil {
			s.mu.Unlock()
			return err
		}
	}
	receipt := &missionPublicationReceipt{core: owner.core, generation: owner.generation, clock: clock, worldAuthority: retained, guards: append([]storyPublicationGuard(nil), batch.receipt.guards...)}
	for i := range rows {
		rows[i].missionPublication = receipt
	}
	s.restorationWire().sensorSequence, s.restorationWire().responseContext = wire.sensorSequence, wire.responseContext
	s.mu.Unlock()
	batch.rows, batch.receipt, batch.pending = clonePublicationRows(rows), receipt, nil
	batch.after = after
	batch.prepared = false
	return nil
}

// Registration history is evidence about this world lifetime, not permission
// to load arbitrary former locals. A replacement may itself fail before its
// baseline writes, so carry the preceding validated global definitions too.
func (core *selectedAccountCore) registeredStoryGlobals(affected map[StorySensorKey]missionSensorState) (map[StorySensorKey]SensorInitialDefinition, error) {
	resident := make(map[StorySensorKey]SensorInitialDefinition)
	if core.Role == SelectedAccountPrimaryStream && storyPrivateGlobalCatalog(core.Catalog) {
		globals, err := loadStoryPrivateGlobalsFor(core.Catalog)
		if err != nil {
			return nil, err
		}
		for key, definition := range globals {
			if _, needed := affected[key]; needed && core.VisitedSensors[key] {
				resident[key] = definition
			}
		}
	}
	if core.StoryRecovery != nil {
		for key, definition := range core.StoryRecovery.resident {
			if _, needed := affected[key]; needed {
				resident[key] = definition
			}
		}
	}
	for index, visited := range core.VisitedScenes {
		if !visited {
			continue
		}
		scene, err := destinationPackageScene(core.Catalog, index)
		if err != nil {
			return nil, err
		}
		for _, definition := range scene.Sensors {
			key, err := definition.sensorKey()
			if err != nil {
				return nil, err
			}
			if _, needed := affected[key]; !needed || !core.VisitedSensors[key] || !definition.Global || !core.ownsSensorResource(definition) {
				continue
			}
			if earlier, exists := resident[key]; exists && !reflect.DeepEqual(earlier, definition) {
				return nil, fmt.Errorf("resident mission sensor %+v has conflicting authored definitions", key)
			}
			resident[key] = definition
		}
	}
	return resident, nil
}

// The normal initializer supplies constructor state for absent-before-effect
// keys. Retained baselines replace only records actually registered in this
// snapshot; a successful reset must cover every affected key before replay.
func (core *selectedAccountCore) restoreStoryBaselineRecords(records map[StorySensorKey]initialSensorRecord) error {
	if core.StoryRecovery == nil || core.StoryRecovery.receipt.written.Load() {
		return nil
	}
	scene, err := destinationPackageScene(core.Catalog, core.StoryRecovery.scene)
	if err != nil {
		return err
	}
	definitions := make(map[StorySensorKey]SensorInitialDefinition)
	for _, definition := range scene.Sensors {
		key, err := definition.sensorKey()
		if err != nil {
			return err
		}
		definitions[key] = definition
	}
	for key, definition := range core.StoryRecovery.resident {
		definitions[key] = definition
	}
	core.StoryRecovery.complete = true
	for key, state := range core.StoryRecovery.authority {
		if _, exists := records[key]; !exists {
			if definition, resident := core.StoryRecovery.resident[key]; resident {
				// A resident global registered in an earlier scene outlives that
				// scene's local slice. Restore only the frozen affected baseline;
				// a command naming an unregistered key is not registration proof.
				definitions[key] = definition
			} else {
				// A legitimate preload may not register local placements yet.
				// Its publication must proceed, but cannot receipt the baseline.
				core.StoryRecovery.complete = false
				continue
			}
		}
		if state != nil {
			state = core.preservePassengerSenseLifetime(key, state)
			state = core.preserveGameplayClock(key, state)
			record, err := state.record(true)
			if err != nil {
				return err
			}
			records[key] = record
			core.MissionAuthority[key] = state
		} else {
			definition, found := definitions[key]
			if !found {
				return fmt.Errorf("mission baseline sensor %+v has no authored constructor", key)
			}
			data, bits, err := encodeSensorState(definition, core.StoryRecovery.initial[key], true)
			if err != nil {
				return err
			}
			records[key] = initialSensorRecord{Data: data, Bits: bits}
			delete(core.MissionAuthority, key)
		}
		if bitAt(records[key].Data, 0) == 0 {
			return fmt.Errorf("mission recovery baseline sensor %+v lacks authority reset", key)
		}
	}
	return nil
}

// A replacement auxiliary can bind its role after its first publication. In
// that case publish the recovered baseline as a full scene reset before any
// pending stage. Failed writes retain the same immutable reset batch.
func (s *Session) sendStoryBaseline(ctx context.Context, recovery *storyRecoveryBaseline) error {
	s.mu.Lock()
	if s.selectedCore != recovery.receipt.core || s.resourceJoinGeneration != recovery.receipt.generation || s.closed.Load() {
		s.mu.Unlock()
		return fmt.Errorf("%w: replacement baseline owner changed", errStoryStreamPending)
	}
	if len(recovery.rows) == 0 {
		core := s.selectedCore
		if !core.Published {
			s.mu.Unlock()
			return fmt.Errorf("%w: replacement initial publication is pending", errStoryStreamPending)
		}
		body, err := core.buildDestinationSensorSnapshot(recovery.scene, true, true)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		if !recovery.complete {
			s.mu.Unlock()
			return fmt.Errorf("%w: replacement baseline awaits registered local placements", errStoryStreamPending)
		}
		row := s.restorationWire().sensorResponse(s.serviceToken, body)
		row.missionPublication = recovery.receipt
		recovery.rows = []SelectedAccountResponse{row}
	}
	if recovery.batch == nil {
		recovery.batch = &storyDeliveryBatch{rows: clonePublicationRows(recovery.rows), receipt: recovery.receipt}
	}
	batch := recovery.batch
	s.mu.Unlock()
	return s.sendFrozenStoryBatch(ctx, batch)
}

func (core *selectedAccountCore) storyBaselineAuthorities() (map[StorySensorKey]missionSensorState, error) {
	states := maps.Clone(core.MissionAuthority)
	if states == nil {
		states = make(map[StorySensorKey]missionSensorState)
	}
	if core.Role != SelectedAccountPrimaryStream {
		characters, err := core.ambientPlayerCharacters(16)
		if err != nil {
			return nil, err
		}
		for slot := range 16 {
			key := StorySensorKey{0xeaaf16e2, 12, slot}
			player := core.ambientPlayerRecord(key, characters[slot], false, false)
			states[key] = missionPlayerState{*player.Authority}
		}
		return states, nil
	}
	// These are activity-wide declarations, identical across local scene
	// placements. Resolve their authored layout without assuming that the
	// currently active local slice equals the admission's initial slice.
	catalog, err := loadPackageSceneCatalog(core.Catalog)
	if err != nil {
		return nil, err
	}
	if len(catalog) == 0 {
		return nil, fmt.Errorf("mission baseline has no authored catalog %q", core.Catalog)
	}
	layout, err := destinationAdmissionLayout(catalog[0])
	if err != nil {
		return nil, err
	}
	layout.HasGameplayStatistics = core.Definition.HasGameplayStatistics
	characters := core.missionPlayerCharacters()
	for key, state := range activityAdmissionAuthorities(characters, layout) {
		if _, exists := states[key]; !exists {
			states[key] = state
		}
	}
	key := core.primaryPlayerSensorKey()
	states[key] = missionPlayerState{core.currentMissionPlayer(key)}
	return states, nil
}
