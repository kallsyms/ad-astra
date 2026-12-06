package bap

import (
	"context"
	"encoding/binary"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const roiRaidNestEntranceHash = uint32(0x7892b07e)

// The native pipe requests Map24 while Foundry's lower exit trigger remains
// unreported. This is permission for that adjacent load, not a phase exit or a
// Nest travel/combat witness. Each request belongs to its original admission.
type roiRaidFoundryRequest struct {
	core      *selectedAccountCore
	source    missionSceneObservation
	admission [32]byte
	current   bubbleReference
	target    WorldLoadReference
	epoch     float64
	loadID    string
	canceled  bool
}

// Cancellation ends a semantic request even if Current remains unchanged.
// Its next received intent must not reuse a previously applied load receipt.
type roiRaidFoundryRequestCounter struct{ next uint64 }

func roiRaidFoundryRetreatEarned(state map[string]any) (float64, bool) {
	epoch, ok := state["sceneEpoch"].(float64)
	if !ok || epoch < 1 || epoch > 0x7fffffff || epoch != float64(int32(epoch)) ||
		state["started"] != true || state["interrupted"] == true || state["completed"] == true ||
		state["phase"] != "foundry" || state["phaseCleared"] != true {
		return 0, false
	}
	foundry, _ := state["foundry"].(map[string]any)
	stations, _ := foundry["stations"].([]any)
	if foundry["stage"] != "retreat" || len(stations) != 3 {
		return 0, false
	}
	for _, quarter := range stations {
		if quarter != float64(4) {
			return 0, false
		}
	}
	return epoch, true
}

func roiRaidFoundryNestReference(reference *worldReference) bool {
	return roiRaidFoundryNestLoadReference(reference) && reference.Extra == nil
}

// The native loader adds Extra=1, then Extra=0 to its same-target Requested
// while Current is withdrawn. This scalar's meaning remains unknown. Retain
// those continuations without granting a new request or changing their data.
func roiRaidFoundryNestLoadReference(reference *worldReference) bool {
	return reference != nil && reference.Index == 24<<3 && reference.Ordinal == 24<<3 &&
		reference.Hash == roiRaidNestEntranceHash && reference.Kind == 0 && reference.Mode == 0 &&
		reference.Peer == nil && (reference.Extra == nil || *reference.Extra <= 1)
}

// Input runs under the ordinary activity event lock, after authenticated C15
// decoding has retained its sparse authority. Do not reconstruct requests from
// Membership alone: a newly received Requested is the necessary intent witness.
func (activity *activityInstance) roiRaidFoundryRequestInput(ctx context.Context, session *Session, request SelectedAccountRequest) error {
	if activity.game == nil || session == nil || session.closed.Load() || activity.retired ||
		activity.sockets[0] != session || session.activity != activity {
		return nil
	}
	state := activity.game.Snapshot().State
	epoch, earned := roiRaidFoundryRetreatEarned(state)
	if request.Kind == SAClientAuthoritativeDataUpdate {
		authority, decoded := decodeWorldAuthority(request.Body)
		if decoded && authority.Requested != nil {
			session.mu.Lock()
			core, wire := session.selectedCore, session.restorationWire()
			if core != nil && !roiRaidFoundryNestLoadReference(authority.Requested) {
				// Clearing Requested after the target arrives is ordinary idle
				// feedback. A different positive request supersedes this intent.
				if authority.Requested.Index >= 0 || wire.current == nil || wire.current.Index != 24<<3 {
					if proof := getActivityExtension[roiRaidFoundryRequest](&core.extensions); proof != nil {
						proof.canceled = true
					}
				}
			}
			valid := earned && roiRaidFoundryNestReference(authority.Requested) &&
				session.restorationSocket == 1 && session.selectedCoreOwned && core != nil &&
				core.Selection == roiRaidNormalSelection && core.Catalog == roiRaidCatalog &&
				core.Join.Identity.AccountKey != 0 && core.Join.Identity.CharacterKey != 0 &&
				core.combatAdmissionIdentity != ([32]byte{}) && session.resourceJoinGeneration != 0 &&
				binary.BigEndian.Uint64(request.ServiceToken[:]) == core.Join.ServiceToken &&
				request.ServiceToken == session.serviceToken && core.Load.Epoch == wire.sensorEpoch &&
				!activity.checkpointLife.dead && missionInteractionPlayerReady(core, wire) &&
				wire.current != nil && wire.current.Index == 21<<3 && wire.current.Ordinal == 21<<3
			if valid {
				observation := core.currentMissionSceneObservation(session, wire)
				ready := core.missionSceneReadiness
				if ready == nil || !ready.receivedCurrent || ready.observation != observation ||
					!core.missionScenePlayerFresh(observation, core.Senses[core.primaryPlayerSensorKey()]) {
					session.mu.Unlock()
					return activity.reconcileROIRaidFoundryRequest(ctx, session)
				}
				previous := getActivityExtension[roiRaidFoundryRequest](&core.extensions)
				if previous == nil || previous.canceled || previous.source != observation || previous.epoch != epoch ||
					previous.admission != core.combatAdmissionIdentity {
					counter := getActivityExtension[roiRaidFoundryRequestCounter](&core.extensions)
					if counter == nil {
						counter = &roiRaidFoundryRequestCounter{}
						setActivityExtension(&core.extensions, counter)
					}
					counter.next++
					proof := &roiRaidFoundryRequest{core: core, source: observation, admission: core.combatAdmissionIdentity,
						current: *wire.current, epoch: epoch,
						target: WorldLoadReference{Unknown00: 1, Index: authority.Requested.Index, Hash: authority.Requested.Hash}}
					proof.loadID = fmt.Sprintf("roi/foundry-request/%.0f/%x/%016x/%d/%d", epoch,
						proof.admission, observation.generation, observation.occurrence, counter.next)
					setActivityExtension(&core.extensions, proof)
				}
			}
			session.mu.Unlock()
		}
	}
	return activity.reconcileROIRaidFoundryRequest(ctx, session)
}

func (proof *roiRaidFoundryRequest) sourceCurrentMatches(core *selectedAccountCore, wire *towerBubbleState) bool {
	return wire.matchesCurrentOrReleased(proof.current, core.PhaseScenes.current)
}

// Session.mu is held. The optional load receipt guard is also checked by the
// shared writer before retry and commit. A Current excursion cannot loan its
// pending load or completion proof to a later return to either map.
func (proof *roiRaidFoundryRequest) validateStoryPublication(session *Session, core *selectedAccountCore) error {
	if proof.canceled || core == nil || core != proof.core || session != proof.source.session || session.closed.Load() ||
		session.resourceJoinGeneration != proof.source.generation || !session.selectedCoreOwned || session.restorationSocket != 1 ||
		core.Role != SelectedAccountPrimaryStream || binary.BigEndian.Uint64(session.serviceToken[:]) != proof.source.service ||
		core.Join.Identity != proof.source.identity || core.Join.ServiceToken != proof.source.service ||
		core.Selection != proof.source.selection || core.Catalog != proof.source.catalog || core.PeerWithdrawn ||
		core.combatAdmissionIdentity != proof.admission ||
		getActivityExtension[roiRaidFoundryRequest](&core.extensions) != proof {
		return errStoryPublicationScope
	}
	wire := session.restorationWire()
	if wire.current == nil || core.Load.Epoch != wire.sensorEpoch {
		return errStoryPublicationScope
	}
	if core.PhaseScenes.occurrence == proof.source.occurrence {
		if wire.current.Index < 0 && wire.sensorEpoch == proof.source.sensorEpoch {
			return nil // Ordinary withdrawal before the adjacent Current arrives.
		}
		if proof.sourceCurrentMatches(core, wire) && wire.sensorEpoch == proof.source.sensorEpoch &&
			wire.requested != nil && wire.requested.Index == proof.target.Index && wire.requested.Hash == proof.target.Hash {
			return nil
		}
	}
	if core.PhaseScenes.occurrence == proof.source.occurrence+1 &&
		wire.current.Index == proof.target.Index && wire.current.Ordinal == proof.target.Index &&
		wire.current.Hash == proof.target.Hash {
		return nil
	}
	return errStoryPublicationScope
}

func (activity *activityInstance) reconcileROIRaidFoundryRequest(ctx context.Context, session *Session) error {
	if activity.game == nil || session == nil || session.closed.Load() || activity.retired ||
		activity.sockets[0] != session || session.activity != activity {
		return nil
	}
	state := activity.game.Snapshot().State
	epoch, earned := roiRaidFoundryRetreatEarned(state)
	// A replacement core deliberately has no request extension. Retire only
	// our old guarded load plan instead of rebasing its intent onto that core.
	for id, plan := range activity.storyPending {
		for _, batch := range plan.batches {
			for _, guard := range batch.receipt.guards {
				proof, owned := guard.(*roiRaidFoundryRequest)
				if !owned {
					continue
				}
				session.mu.Lock()
				invalid := !earned || epoch != proof.epoch || proof.validateStoryPublication(session, session.selectedCore) != nil
				session.mu.Unlock()
				if invalid {
					activity.retireROIRaidFoundryRequest(id, proof)
				}
			}
		}
	}
	session.mu.Lock()
	core := session.selectedCore
	if core == nil {
		session.mu.Unlock()
		return nil
	}
	proof := getActivityExtension[roiRaidFoundryRequest](&core.extensions)
	if proof == nil {
		session.mu.Unlock()
		return nil
	}
	if !earned || epoch != proof.epoch || proof.validateStoryPublication(session, core) != nil {
		clearActivityExtension[roiRaidFoundryRequest](&core.extensions)
		session.mu.Unlock()
		activity.retireROIRaidFoundryRequest(proof.loadID, proof)
		return nil
	}
	session.mu.Unlock()
	if !activity.storyApplied[proof.loadID] {
		// The existing load publisher owns membership/globals, its frozen
		// bytes and whole-write receipt. Requested alone changes no gameplay.
		return activity.projectMissionSceneLoad(ctx, proof.loadID, proof.target, proof)
	}
	// Goal acknowledgements commit through the ordinary membership writer.
	// Settle that existing pending receipt before inspecting idle so a one-shot
	// destination Started need not be resent after the final goal report.
	for {
		session.mu.Lock()
		valid := session.selectedCore == core && proof.validateStoryPublication(session, core) == nil
		loadPending := valid && core.Publication.loadPending()
		session.mu.Unlock()
		if !valid || !loadPending {
			break
		}
		queued, err := session.queueSelectedAccountPublication(ctx, core, nil)
		if err != nil {
			return err
		}
		var prepared *selectedAccountPreparedPublication
		if queued != nil {
			prepared = queued.prepared
		} else {
			session.mu.Lock()
			if session.selectedCore == core && core.Publication.prepared != nil && core.Publication.prepared.enqueued {
				prepared = core.Publication.prepared
			}
			session.mu.Unlock()
		}
		if prepared == nil {
			session.mu.Lock()
			stillPending := session.selectedCore == core && core.Publication.loadPending()
			session.mu.Unlock()
			if !stillPending {
				continue // The earlier writer committed while queue was checked.
			}
			return nil // Another scene publisher still owns preparation.
		}
		// A timer may already own this exact write. Its broadcast receipt
		// remains usable without consuming that caller's queued.done channel.
		// The public flush would also resume startup under activity.mu, which
		// this adapter already holds. Await only the ordinary whole write here.
		if err := session.awaitSelectedAccountPublication(ctx, core, prepared); err != nil {
			return err
		}
	}
	session.mu.Lock()
	wire := session.restorationWire()
	valid := session.selectedCore == core && proof.validateStoryPublication(session, core) == nil &&
		wire.current.Index == proof.target.Index && core.PhaseScenes.occurrence == proof.source.occurrence+1 &&
		core.Load.Goal == proof.target && core.Load.GoalPhase == 0 &&
		!core.MissionPublishing && core.PendingMissionSceneLoad == nil && !core.Publication.loadPending() &&
		core.Published && core.ClientSceneInitialized && core.Story != nil && core.Story.Started &&
		wire.active && wire.pendingScene == nil && (!wire.handoff || wire.purgeReceived)
	var observation missionSceneObservation
	var sequence uint32
	if valid {
		observation = core.currentMissionSceneObservation(session, wire)
		player := core.Senses[core.primaryPlayerSensorKey()]
		ready := core.missionSceneReadiness
		valid = ready != nil && ready.receivedCurrent && ready.observation == observation &&
			player.Sequence > 0 && player.PlayerState != nil && player.LoadEpoch == wire.sensorEpoch &&
			player.PlayerState.Core.ContentOrdinal == proof.target.Index>>3 &&
			player.PlayerState.Core.Ready() && player.PlayerState.Core.Started() &&
			core.missionScenePlayerFresh(observation, player)
		sequence = player.Sequence
	}
	session.mu.Unlock()
	if !valid {
		return nil
	}
	event := game.Event{ID: proof.loadID + "/completed", Type: "roi.phase.exited", Data: map[string]any{
		"epoch": epoch, "phase": "foundry", "source": "foundry-native-adjacent-load",
		"generation": epoch, "sequence": sequence, "atUnixMilli": time.Now().UnixMilli(),
	}}
	if err := activity.game.Dispatch(ctx, event); err != nil {
		return err // Failed durable dispatch retains the exact unconsumed proof.
	}
	session.commitMissionSceneObservation(core, observation)
	session.mu.Lock()
	if session.selectedCore == core && getActivityExtension[roiRaidFoundryRequest](&core.extensions) == proof {
		clearActivityExtension[roiRaidFoundryRequest](&core.extensions)
	}
	session.mu.Unlock()
	return activity.drain(ctx)
}

func (activity *activityInstance) retireROIRaidFoundryRequest(id string, proof *roiRaidFoundryRequest) {
	activity.retireMissionPublication(id, func(StorySensorKey) bool { return false })
	session := proof.source.session
	session.mu.Lock()
	defer session.mu.Unlock()
	core := session.selectedCore
	if core == nil || core != proof.core || session.resourceJoinGeneration != proof.source.generation ||
		core.combatAdmissionIdentity != proof.admission {
		return
	}
	if getActivityExtension[roiRaidFoundryRequest](&core.extensions) == proof {
		clearActivityExtension[roiRaidFoundryRequest](&core.extensions)
	}
	if !activity.storyApplied[id] && core.PendingMissionSceneLoad != nil && *core.PendingMissionSceneLoad == proof.target {
		core.PendingMissionSceneLoad = nil
	}
}
