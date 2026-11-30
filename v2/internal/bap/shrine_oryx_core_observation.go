package bap

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var shrineOryxCoreKey = StorySensorKey{shrineOryxReactor, 4, 44}

// This cache retains received presence, not a terminal or persisted checkpoint.
// It belongs to one admitted core. Inherited Senses are only a sequence baseline
// and cannot create pending evidence for a replacement or resumed observation.
type shrineOryxCoreObservationCache struct {
	scope       shrineOryxCoreObservationScope
	sourceScene string
	sourceEpoch uint32
	targetEpoch uint32
	sequence    uint32
	pending     *StorySenseRecord
}

type shrineOryxCoreObservationScope struct {
	core            *selectedAccountCore
	session         *Session
	instance, owner string
	join            uint64
	identity        SelectedAccountJoinIdentity
	admission       [32]byte
	current         bubbleReference
	generation      int32
	observation     uint32
}

// Ordinary input and scene reconciliation still own Ready/Started and all
// effects. Only the exact core's earlier live report is reconsidered afterward.
func shrineOryxCoreObservationAdapter(adapter *activityAdapter) *activityAdapter {
	resolve := sync.OnceValues(shrineOryxSpec().resolve)
	input, reconcile := adapter.Input, adapter.ReconcileScene
	adapter.Input = func(ctx context.Context, a *activityInstance, s *Session, req SelectedAccountRequest) error {
		scenes, err := resolve()
		if err != nil {
			return err
		}
		a.retainShrineOryxCoreObservation(s, req, scenes[72])
		if err := input(ctx, a, s, req); err != nil {
			return err
		}
		return a.reconcileShrineOryxCoreObservation(ctx, s, scenes[72])
	}
	adapter.ReconcileScene = func(ctx context.Context, a *activityInstance, s *Session) error {
		scenes, err := resolve()
		if err != nil {
			return err
		}
		// Ready publication may settle after Input. This initializes only the
		// sequence baseline; received core evidence still requires later Input.
		a.retainShrineOryxCoreObservation(s, SelectedAccountRequest{}, scenes[72])
		if err := reconcile(ctx, a, s); err != nil {
			return err
		}
		return a.reconcileShrineOryxCoreObservation(ctx, s, scenes[72])
	}
	return adapter
}

// Caller holds Session.mu. Admission and committed authority are required even
// while the player is Ready-only; Started is checked separately at consumption.
func (a *activityInstance) shrineOryxCoreObservationScope(s *Session, scene resolvedStrikeScene, snapshot game.Snapshot) (shrineOryxCoreObservationScope, bool) {
	core, wire := s.selectedCore, s.restorationWire()
	if core == nil || a.retired || s.closed.Load() || a.selection != shrineOryxSelection ||
		core.Catalog != "shrine-oryx" || !core.ClientSceneInitialized ||
		!wire.active || wire.current == nil || wire.current.Ordinal < 0 || wire.current.Index != 72 ||
		wire.pendingScene != nil || wire.handoff && !wire.purgeReceived ||
		snapshot.State["completed"] == true || snapshot.State["interrupted"] == true {
		return shrineOryxCoreObservationScope{}, false
	}
	owned := a.authoredStrikeActorCohortAdmission(s, core, scene, false,
		snapshot.ID == a.id && snapshot.Owner == a.owner, snapshot.State)
	player := core.Senses[core.primaryPlayerSensorKey()]
	demand, object := core.MissionAuthority[shrineOryxCoreKey].(ObjectInitialState)
	lifetime, playing := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	if !owned.admitted || !playing ||
		(lifetime.Phase != ActivityLifetimeInitial && lifetime.Phase != ActivityLifetimeReady && lifetime.Phase != ActivityLifetimePlaying) || !object ||
		!demand.Enabled || demand.Generation <= 0 || player.Sequence == 0 || player.PlayerState == nil ||
		player.PlayerState.Core.ContentOrdinal != 9 || !player.PlayerState.Core.Ready() {
		return shrineOryxCoreObservationScope{}, false
	}
	observation, valid := authoredStrikeCohortUint(snapshot.State["observationEpoch"], false)
	if !valid {
		return shrineOryxCoreObservationScope{}, false
	}
	return shrineOryxCoreObservationScope{core: core, session: s, instance: a.id, owner: a.owner,
		join: s.resourceJoinGeneration, identity: core.Join.Identity, admission: core.combatAdmissionIdentity,
		current: *wire.current, generation: demand.Generation, observation: observation}, true
}

func shrineOryxCorePublicationSettled(a *activityInstance, core *selectedAccountCore) bool {
	return !core.MissionPublishing && core.PendingMissionSceneLoad == nil &&
		core.Load.GoalPhase == 0 && !core.Publication.loadPending() && len(a.storyPending) == 0
}

func shrineOryxCoreObservationLive(record StorySenseRecord, demand ObjectInitialState) bool {
	object, valid := record.ObjectState()
	_, getter := authoredStrikeAttachmentParent(record, demand)
	return valid && getter && object.HasLiveEntity && record.Sequence > 0
}

func (cache *shrineOryxCoreObservationCache) epochMatches(state map[string]any) bool {
	epoch, valid := authoredStrikeCohortUint(state["sceneEpoch"], false)
	return valid && (epoch == cache.sourceEpoch && state["scene"] == cache.sourceScene ||
		epoch == cache.targetEpoch && state["scene"] == "shrine")
}

func (a *activityInstance) retainShrineOryxCoreObservation(s *Session, req SelectedAccountRequest, scene resolvedStrikeScene) {
	if a.game == nil || s == nil {
		return
	}
	var record StorySenseRecord
	count := 0
	if req.Kind == SAKind06 {
		update, err := DecodeStorySense(req.Body)
		if err != nil {
			return
		}
		for _, candidate := range update.Records {
			if candidate.Sensor == shrineOryxCoreKey {
				record, count = candidate, count+1
			}
		}
	}
	snapshot := a.game.Snapshot()
	s.mu.Lock()
	defer s.mu.Unlock()
	core := s.selectedCore
	if core == nil {
		return
	}
	scope, admitted := a.shrineOryxCoreObservationScope(s, scene, snapshot)
	cache := getActivityExtension[shrineOryxCoreObservationCache](&core.extensions)
	if !admitted || cache != nil && (cache.scope != scope || !cache.epochMatches(snapshot.State)) {
		clearActivityExtension[shrineOryxCoreObservationCache](&core.extensions)
		cache = nil
	}
	if !admitted {
		return
	}
	if cache != nil && cache.pending != nil && !reflect.DeepEqual(*cache.pending, core.Senses[shrineOryxCoreKey]) {
		cache.pending = nil
	}
	if !shrineOryxCorePublicationSettled(a, core) {
		return // An unchanged failed write holds evidence; it does not admit it.
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	if player.PlayerState == nil || player.PlayerState.Core.Started() {
		return // The ordinary admitted object path already handles new input.
	}
	if cache == nil {
		// Initialize only from a different received controller. A duplicate old
		// core packet cannot turn inherited Senses into a fresh presence proof.
		if count != 0 {
			return
		}
		epoch, valid := authoredStrikeCohortUint(snapshot.State["sceneEpoch"], false)
		if !valid || epoch == 0xffffffff {
			return
		}
		sourceScene, _ := snapshot.State["scene"].(string)
		targetEpoch := epoch
		if sourceScene != "shrine" && !(snapshot.State["needsRestore"] == true && snapshot.State["sceneToRestore"] == "shrine") {
			targetEpoch++
		}
		setActivityExtension(&core.extensions, &shrineOryxCoreObservationCache{scope: scope,
			sourceScene: sourceScene, sourceEpoch: epoch, targetEpoch: targetEpoch,
			sequence: core.Senses[shrineOryxCoreKey].Sequence})
		return
	}
	if count == 0 {
		return
	}
	current := core.Senses[shrineOryxCoreKey]
	if count != 1 || record.Sequence <= cache.sequence || !reflect.DeepEqual(record, current) {
		if count != 1 || current.Sequence > cache.sequence {
			cache.pending = nil
		}
		return
	}
	cache.sequence = record.Sequence
	demand, ok := core.MissionAuthority[shrineOryxCoreKey].(ObjectInitialState)
	cache.pending = nil
	if ok && shrineOryxCoreObservationLive(record, demand) {
		cache.pending = &record
	}
}

func (a *activityInstance) reconcileShrineOryxCoreObservation(ctx context.Context, s *Session, scene resolvedStrikeScene) error {
	if a.game == nil || s == nil {
		return nil
	}
	snapshot := a.game.Snapshot()
	s.mu.Lock()
	core := s.selectedCore
	var cache *shrineOryxCoreObservationCache
	if core != nil {
		cache = getActivityExtension[shrineOryxCoreObservationCache](&core.extensions)
	}
	if core == nil || cache == nil {
		s.mu.Unlock()
		return nil
	}
	scope, admitted := a.shrineOryxCoreObservationScope(s, scene, snapshot)
	if !admitted || cache.scope != scope || !cache.epochMatches(snapshot.State) ||
		cache.pending != nil && !reflect.DeepEqual(*cache.pending, core.Senses[shrineOryxCoreKey]) {
		clearActivityExtension[shrineOryxCoreObservationCache](&core.extensions)
		s.mu.Unlock()
		return nil
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	lifetime, hasLifetime := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	epoch, validEpoch := authoredStrikeCohortUint(snapshot.State["sceneEpoch"], true)
	ready := cache.pending != nil && validEpoch && epoch == cache.targetEpoch && snapshot.State["scene"] == "shrine" &&
		snapshot.State["needsRestore"] != true && core.Story != nil && core.Story.Started &&
		player.PlayerState != nil && player.PlayerState.Core.Started() && hasLifetime && lifetime.Phase == ActivityLifetimePlaying && shrineOryxCorePublicationSettled(a, core)
	if !ready {
		s.mu.Unlock()
		return nil
	}
	demand, hasDemand := core.MissionAuthority[shrineOryxCoreKey].(ObjectInitialState)
	if !hasDemand {
		clearActivityExtension[shrineOryxCoreObservationCache](&core.extensions)
		s.mu.Unlock()
		return nil
	}
	_, data, accepted := authoredStrikeSenseData(*cache.pending, demand)
	if !accepted || !shrineOryxCoreObservationLive(*cache.pending, demand) {
		clearActivityExtension[shrineOryxCoreObservationCache](&core.extensions)
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()
	data["name"], data["scene"], data["epoch"] = "core", "shrine", epoch
	data["observationEpoch"], data["atUnixMilli"] = scope.observation, time.Now().UnixMilli()
	// The original pre-Started object event was received but policy-ineligible.
	// Reconciliation has its own stable identity for persistence/write retries.
	id := fmt.Sprintf("shrine/core-ready/%s/%d/%d/%d/%d/%d", a.id, scope.join,
		scope.observation, epoch, scope.generation, cache.pending.Sequence)
	if err := a.game.Dispatch(ctx, game.Event{ID: id, Type: "strike.object", Data: data}); err != nil {
		return err
	}
	s.mu.Lock()
	if s.selectedCore == core && getActivityExtension[shrineOryxCoreObservationCache](&core.extensions) == cache {
		cache.pending = nil
	}
	s.mu.Unlock()
	return nil
}
