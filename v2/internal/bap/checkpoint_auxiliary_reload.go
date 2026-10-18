package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
)

// Peer membership and service authentication have different lifetimes. Native
// C0e and subsequent C15 use the same selected-account transport (+0xdf0).
// During an owned wipe, retire the peer state while keeping that exact lease.
// An unexpected transport loss still cancels the checkpoint; the separately
// proved orderly expiry retires authentication and requires a fresh admission.
// C15 never authenticates.
// Evidence: will-auxiliary-reload-control.json in the checkpoint-release captures.
type checkpointAuxiliaryReload struct {
	activity          *activityInstance
	main              *Session
	primary           *Session
	primaryCore       *selectedAccountCore
	primaryJoin       SelectedAccountJoinIdentity
	primaryToken      uint64
	core              *selectedAccountCore
	serial            uint64
	generation        uint64
	selection         DirectorSelection
	socket            int
	join              SelectedAccountJoinIdentity
	token             uint64
	current           bubbleReference
	publicScene       *bubbleReference // Separate admission scope when Current is primary-private context.
	scene             string
	sceneEpoch        uint64
	checkpointEpoch   byte
	sourceEpoch       byte // This auxiliary's independent admitted sensor lifetime.
	withdrawal        *selectedAccountPreparedPublication
	expiry            *checkpointAuxiliaryExpiry // Fresh replacement, never an inherited manager.
	requested         *checkpointAuxiliaryRequested
	retainedRequested bool                      // Keeps the exact source-reference fence after intent is superseded by Current.
	claim             *checkpointAuxiliaryClaim // Completion of an old whole-written entity claim, never new authority.
}

func (s *Session) prepareCheckpointAuxiliaryReload(ctx context.Context, core *selectedAccountCore) *checkpointAuxiliaryReload {
	a, main := s.checkpointAuxiliaryActivity(), s.associatedMain()
	if a == nil || main == nil || core == nil {
		return nil
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	c, primary := &a.checkpoint, a.sockets[0]
	if primary == nil || c.state == nil || c.timer != nil || c.state.step < 1 || !c.alive(ctx, a, primary) {
		return nil
	}
	if proof := s.retainedCheckpointAuxiliarySourceRelease(ctx, c, core); proof != nil {
		return proof
	}
	if c.state.step >= 3 {
		return nil
	}
	primary.mu.Lock()
	primaryCore := primary.selectedCore
	var primaryJoin SelectedAccountJoinIdentity
	var primaryToken uint64
	if primaryCore != nil {
		primaryJoin, primaryToken = primaryCore.Join.Identity, primaryCore.Join.ServiceToken
	}
	primary.mu.Unlock()
	s.mu.Lock()
	socket := s.restorationSocket
	bound := socket >= 2 && socket <= len(a.sockets) && a.sockets[socket-1] == s && s.activity == a
	unbound := s.unboundCheckpointAuxiliary(core, a, primaryCore)
	if s.closed.Load() || s.selectedCore != core || !core.Published || core.PeerWithdrawn || core.Role != SelectedAccountCurrentWorldStream ||
		!s.resourceServiceOwned || s.resourceJoin == nil || s.resourceJoinRole != SelectedAccountCurrentWorldStream ||
		(!bound && !unbound) ||
		core.Selection != a.selection || core.AuxiliaryScene == nil ||
		s.resourceJoin.Identity != core.Join.Identity || s.resourceJoin.ServiceToken != core.Join.ServiceToken {
		s.mu.Unlock()
		return nil
	}
	current := core.AuxiliaryScene.bubbleReference
	var publicScene *bubbleReference
	if current != c.state.current.bubbleReference {
		publicScene = core.checkpointPublicScene(c.state.current.bubbleReference, primaryToken)
		if publicScene == nil {
			s.mu.Unlock()
			return nil
		}
		current = c.state.current.bubbleReference
	}
	proof := &checkpointAuxiliaryReload{activity: a, main: main, primary: primary, core: core, serial: c.serial,
		generation: s.resourceJoinGeneration, selection: core.Selection, socket: socket, join: core.Join.Identity, token: core.Join.ServiceToken,
		current: current, publicScene: publicScene, scene: c.state.scene, sceneEpoch: c.state.sceneEpoch, checkpointEpoch: c.state.oldEpoch,
		primaryCore: primaryCore, primaryJoin: primaryJoin, primaryToken: primaryToken}
	proof.sourceEpoch = s.restorationWire().sensorEpoch
	s.mu.Unlock()
	if !proof.live(ctx, c, s) {
		return nil
	}
	return proof
}

// The caller has drained every old publication. A different core pointer gives
// old queued receipts an explicit lifetime boundary without changing the lease.
func (s *Session) withdrawCheckpointAuxiliaryPeer(ctx context.Context, proof *checkpointAuxiliaryReload) error {
	s.retireOwnedPeerPublicationIfOwned(proof.core, proof.generation)
	proof.main.resourcePublishMu.Lock()
	defer proof.main.resourcePublishMu.Unlock()
	a := proof.activity
	a.mu.Lock()
	defer a.mu.Unlock()
	c := &a.checkpoint
	if !proof.live(ctx, c, s) {
		return fmt.Errorf("checkpoint peer withdrawal lost its owner")
	}
	s.mu.Lock()
	old := proof.core
	wire := *s.restorationWire()
	proof.claim = retainCheckpointAuxiliaryClaim(wire, proof.peerScene())
	// Ordinary S18 may already have completed the first source barrier before
	// C0e. Preserve that earned fact only for this retained delivered lineage;
	// pending/nil history still requires its ordinary purge completion.
	completedClaimBarrier := proof.claim != nil && !proof.claim.firstPending && wire.purgeReceived
	slot, valid := sensorSlotForBubble(proof.peerScene().Index)
	if !valid || wire.sensorOwners[slot].generation == math.MaxUint16 {
		s.mu.Unlock()
		return fmt.Errorf("checkpoint auxiliary source unavailable")
	}
	group, admitted := old.localMembershipGroup()
	if !admitted || old.Membership.Slots[group].Authority == nil {
		s.mu.Unlock()
		return fmt.Errorf("checkpoint auxiliary lost its admitted membership")
	}
	old.Publication.stop()
	s.stopSensorIdle()
	s.releasePublicSceneClaims(old)
	fresh := &selectedAccountCore{
		PeerWithdrawn: true, Published: true, Join: old.Join, Role: old.Role, Selection: old.Selection,
		Catalog: old.Catalog, PlayerCharacterKey: old.PlayerCharacterKey, Definition: old.Definition,
		Admission: old.Admission, Globals: old.Globals, World: old.World,
		// C13 reservations belong to this unchanged manager/lease, not the peer.
		Allocated:   old.Allocated,
		MissionSeed: old.Join.ServiceToken, MissionClock: wire.sensorSequence,
		// These are authenticated manager bindings. In particular, the third
		// membership mask enables its replication view, not scene simulation.
		// Native 0091ffa4's false branch destroys an already-enabled view.
		Membership:    cloneMembershipDelta(old.Membership),
		Load:          MembershipLoadState{Goal: WorldLoadReference{Index: -1, Hash: EmptyDefinitionHash}},
		VisitedScenes: map[int32]bool{}, VisitedSensors: map[StorySensorKey]bool{},
		// This belongs to the activity, not the departed peer's observations.
		PublicWorld: old.PublicWorld,
	}
	if old.Story != nil {
		fresh.Story = &storyMissionState{Kind: old.Story.Kind}
	}
	if proof.socket == 0 {
		fresh.combatAdmissionIdentity = old.combatAdmissionIdentity
	}
	if old.AuxiliaryTarget != nil {
		// This scope belongs to the unchanged authenticated public admission,
		// not the retiring peer's observations or scene command authority.
		fresh.AuxiliaryTarget = resourcePointer(*old.AuxiliaryTarget)
	}
	if proof.publicScene != nil {
		fresh.AuxiliaryScene = &worldReference{bubbleReference: *proof.publicScene}
	}
	fresh.Membership.Revision = old.Membership.Revision + 1
	cleared := &worldReference{bubbleReference: bubbleReference{Ordinal: -1, Index: -1, Hash: EmptyDefinitionHash}}
	peer := fresh.Membership.Slots[group].Authority
	peer.Current, peer.Requested = cloneWorldReference(cleared), cloneWorldReference(cleared)
	fresh.Membership.Members = make([]bubbleMember, 40)
	for index := range fresh.Membership.Members {
		fresh.Membership.Members[index] = bubbleMember{Index: -1, Group: -1}
	}
	fresh.Membership.Load = fresh.Load.Marshal()
	wire.setCurrent(resourcePointer(cleared.bubbleReference))
	wire.requested = resourcePointer(cleared.bubbleReference)
	wire.members = append([]bubbleMember(nil), fresh.Membership.Members...)
	wire.revision = fresh.Membership.Revision
	wire.active, wire.snapshotSent = false, false
	wire.setPendingScene(nil)
	wire.entityReleases = nil
	wire.handoff, wire.purgeReceived = true, completedClaimBarrier
	wire.sensorReleased[slot] = true
	rows := []SelectedAccountResponse{wire.sensorMapResponse(s.serviceToken, slot, false), wire.generatedResponse(s.serviceToken, SAReplicateMembership, fresh.Membership.marshal())}
	s.selectedCore = fresh
	*s.restorationWire() = wire
	proof.core = fresh
	if proof.claim != nil {
		proof.claim.sourceOccurrence = fresh.PhaseScenes.occurrence
	}
	if c.auxiliaryReloads == nil {
		c.auxiliaryReloads = make(map[*Session]checkpointAuxiliaryReload)
	}
	prepared := &selectedAccountPreparedPublication{rows: rows}
	fresh.Publication.leaving = true
	fresh.Publication.prepared = prepared
	proof.withdrawal = prepared
	c.auxiliaryReloads[s] = *proof
	s.mu.Unlock()
	return s.awaitSelectedAccountPublication(ctx, fresh, prepared)
}

// Called with a.mu held. Scalar lease snapshots are checked under main.mu;
// release it before alive's roster/runtime checks or any session lock.
func (p checkpointAuxiliaryReload) live(ctx context.Context, c *checkpointSession, s *Session) bool {
	a := p.activity
	if ctx.Err() != nil || a == nil || c != &a.checkpoint || c.state == nil || c.serial != p.serial ||
		c.state.step < 1 || c.state.scene != p.scene || c.state.sceneEpoch != p.sceneEpoch || c.state.oldEpoch != p.checkpointEpoch ||
		c.state.current.bubbleReference != p.current || !p.ownsSocket(a, s) ||
		a.selection != p.selection || s.associatedMain() != p.main || p.main.closed.Load() {
		return false
	}
	if p.socket == 0 && (p.primaryCore != c.admissionCore || p.generation != c.admissionGeneration) {
		return false
	}
	if p.expiry != nil && c.expiredAuxiliaries[p.socket] != p.expiry {
		return false
	}
	p.main.mu.Lock()
	activity := p.main.resourceActivity
	auxLease, auxExists := p.main.activityServiceLeases[s.id]
	primaryLease, primaryExists := p.main.activityServiceLeases[p.primary.id]
	auxValid := auxExists && auxLease.Session == s && auxLease.Generation == p.generation && auxLease.Role == SelectedAccountCurrentWorldStream && binary.BigEndian.Uint64(auxLease.Token[:]) == p.token

	bound := p.main.activity == a && activity.Selection == p.selection && activity.Generation == p.generation && auxValid &&
		primaryExists && primaryLease.Session == p.primary && primaryLease.Generation == p.generation && primaryLease.Role == SelectedAccountPrimaryStream && binary.BigEndian.Uint64(primaryLease.Token[:]) == p.primaryToken
	p.main.mu.Unlock()
	if !bound || !c.alive(ctx, a, p.primary) {
		return false
	}
	p.primary.mu.Lock()
	primaryValid := p.primary.selectedCore == p.primaryCore && p.primaryCore != nil && p.primaryCore.Role == SelectedAccountPrimaryStream &&
		p.primaryCore.Selection == p.selection && p.primaryCore.Join.Identity == p.primaryJoin && p.primaryCore.Join.ServiceToken == p.primaryToken &&
		p.primary.resourceJoinGeneration == p.generation
	p.primary.mu.Unlock()
	if !primaryValid {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sourceBound := s.activity == a && s.restorationSocket == p.socket
	if p.socket == 0 {
		sourceBound = s.activity == nil && s.restorationSocket == 0 && s.selectedCoreOwned &&
			s.restorationWire().sensorEpoch == p.sourceEpoch && p.core.Role == SelectedAccountCurrentWorldStream && p.core.Selection == p.selection &&
			p.core.Catalog == p.primaryCoreWorldCatalog() && p.core.Join.Identity.AccountKey == p.primaryJoin.AccountKey &&
			p.core.Join.Identity.CharacterKey == p.primaryJoin.CharacterKey
	}
	if !sourceBound || s.resourceJoinGeneration != p.generation ||
		!s.resourceServiceOwned || s.resourceJoinRole != SelectedAccountCurrentWorldStream || binary.BigEndian.Uint64(s.serviceToken[:]) != p.token {
		return false
	}
	return s.selectedCore == p.core && s.resourceJoin != nil && s.resourceJoin.Identity == p.join && s.resourceJoin.ServiceToken == p.token
}

func (p checkpointAuxiliaryReload) peerScene() bubbleReference {
	if p.publicScene != nil {
		return *p.publicScene
	}
	return p.current
}

// Only source-scoped control may cross the withdrawn peer boundary. Requested
// is preload intent; it cannot restore sensor/incident/gameplay admission.
func (s *Session) handleCheckpointAuxiliaryReload(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	// Membership acknowledgements, telemetry, identity updates and manager
	// reservations keep their ordinary authenticated handlers. Only peer/world
	// lifetime controls need this checkpoint operation's additional proof.
	switch req.Kind {
	case SAPeerLeaveRequest, SAClientAuthoritativeDataUpdate, 0x19, 0x1a, 0x20:
	default:
		return false, nil
	}
	a := s.checkpointAuxiliaryActivity()
	if a == nil {
		return false, nil
	}
	pending := lockCheckpointAuxiliaryRequested(a, s)
	if pending != nil {
		defer pending.mu.Unlock()
	}
	defer a.mu.Unlock()
	c := &a.checkpoint
	proof, exists := c.auxiliaryReloads[s]
	if !exists {
		s.mu.Lock()
		withdrawn := s.selectedCore != nil && s.selectedCore.PeerWithdrawn
		s.mu.Unlock()
		if withdrawn {
			return true, fmt.Errorf("withdrawn checkpoint peer has no live reload operation")
		}
		return false, nil
	}
	if !proof.live(ctx, c, s) || binary.BigEndian.Uint64(req.ServiceToken[:]) != proof.token {
		return true, fmt.Errorf("checkpoint auxiliary reload lost its authenticated owner")
	}
	if proof.withdrawal != nil && req.Kind != SAClientAuthoritativeDataUpdate && req.Kind != 0x1a {
		if err := s.awaitSelectedAccountPublication(ctx, proof.core, proof.withdrawal); err != nil {
			return true, err
		}
	}
	switch req.Kind {
	case SAPeerLeaveRequest:
		_, err := ParseSelectedAccountPeerLeaveBody(req.Body)
		return true, err
	case 0x20:
		mask, err := parseEntityAuthorityMask(req.Body, false)
		if err != nil {
			return true, err
		}
		if mask.SourceMapSlot != byte(proof.current.Index>>3) || mask.Entities != ([entityMaskBytes]byte{}) {
			return true, fmt.Errorf("withdrawn checkpoint peer has a foreign or nonempty release")
		}
		s.mu.Lock()
		s.restorationWire().purgeReceived = true
		s.mu.Unlock()
		return true, nil
	case 0x1a:
		return true, s.acknowledgeCheckpointAuxiliaryClaim(ctx, &proof, req)
	case SAClientAuthoritativeDataUpdate:
		authority, ok := decodeWorldAuthority(req.Body)
		if !ok {
			return true, fmt.Errorf("malformed checkpoint auxiliary reload control")
		}
		for _, ref := range []*worldReference{authority.Current, authority.Requested} {
			if ref == nil || ref.Index < 0 {
				continue
			}
			context := proof.publicScene != nil && ref.bubbleReference == proof.current
			owner := proof.token
			if context {
				owner = proof.primaryToken
			}
			allowed := ref.Index == proof.current.Index
			if proof.socket == 0 || proof.retainedRequested || proof.expiry != nil || proof.publicScene != nil {
				allowed = ref.bubbleReference == proof.peerScene() || context
			}
			if !allowed || ref.Peer != nil && ref.Peer.Owner != 0 && ref.Peer.Owner != owner {
				return true, fmt.Errorf("checkpoint auxiliary reload references another source or peer")
			}
		}
		// Retain exact preload intent before any fallible withdrawal retry.
		// Independent transports need not wait for primary whole acquisition.
		s.mu.Lock()
		oldClaimPending := proof.claim != nil && !proof.claim.retired.Load() &&
			!proof.claim.firstAcknowledged()
		s.mu.Unlock()
		coalescedContext := authority.Current != nil && authority.Requested != nil &&
			authority.Current.bubbleReference == proof.peerScene() && authority.Requested.bubbleReference == proof.peerScene() &&
			(!proof.primaryAcquired(c) || oldClaimPending)
		if (authority.Current == nil || coalescedContext) && authority.Requested != nil && authority.Requested.bubbleReference == proof.peerScene() {
			// Queen omits State; bound Will frame 1358 carries descriptive State2.
			// Neither request establishes Current or load completion.
			stateAllowed := authority.State == nil || !coalescedContext && proof.socket > 0 && *authority.State == 2
			if !stateAllowed || authority.OtherFlags != nil || len(authority.ResetState) != 0 || len(authority.SliceTransitionState) != 0 {
				return true, fmt.Errorf("checkpoint auxiliary retained intent contains lifecycle controls")
			}
			intent := req
			if coalescedContext {
				// Native Queen12 frame1387 reports old Current and independent
				// Requested together before primary acquisition and its old claim
				// acknowledgement. Either receipt may still be outstanding across
				// transports. Preserve only descriptive demand; replaying Current
				// would manufacture admission.
				authority.Current = nil
				var projected SchemaBitWriter
				projected.WriteBit(true)
				writeWorldDelta(&projected, authority)
				intent.Body = projected.Bytes()
			}
			if pending != nil && !bytes.Equal(pending.request.Body, intent.Body) {
				return true, fmt.Errorf("checkpoint auxiliary already retained another preload control")
			}
			proof.retainRequested(intent)
			c.auxiliaryReloads[s] = proof
			proof.scheduleRequestedContinuation(ctx, s)
			return true, nil
		}
		if proof.withdrawal != nil {
			if err := s.awaitSelectedAccountPublication(ctx, proof.core, proof.withdrawal); err != nil {
				return true, err
			}
		}
		// Publication must have completed the primary purge and reacquisition,
		// not merely prepared an action or received an auxiliary Requested.
		if !proof.primaryAcquired(c) {
			return true, errStoryStreamPending
		}
		if proof.claim != nil && authority.Current != nil && authority.Current.bubbleReference == proof.peerScene() {
			proof.claim.retired.Store(true)
			s.mu.Lock()
			for _, contribution := range proof.claim.contributions {
				if contribution.prepared != nil && proof.core.Publication.prepared == contribution.prepared {
					proof.core.Publication.stop()
					proof.core.Publication.ctx, proof.core.Publication.cancel = nil, nil
				}
			}
			s.mu.Unlock()
		}
		if pending != nil && authority.Current != nil && authority.Current.bubbleReference == proof.peerScene() {
			// A genuinely received Current supersedes old descriptive intent.
			// Its normal handler must never be followed by replay of that intent.
			pending.retired.Store(true)
			proof.requested = nil
			c.auxiliaryReloads[s] = proof
			s.mu.Lock()
			if wake := proof.core.Publication.continuation; wake != nil && wake.pending == pending {
				proof.core.Publication.continuation = nil
			}
			if pending.prepared != nil && proof.core.Publication.prepared == pending.prepared {
				proof.core.Publication.stop()
				proof.core.Publication.ctx, proof.core.Publication.cancel = nil, nil
			}
			s.mu.Unlock()
		}
		s.mu.Lock()
		proof.core.Publication.leaving = false
		s.mu.Unlock()
		// The ordinary C15 handler builds new authority and source-generation
		// publication. It does not import the retired core's sensed state.
		return false, nil
	default:
		// C19/C1a can purge or acquire entity authority in the generic handler.
		// A withdrawn peer has no authority to apply those masks to a scene.
		return true, fmt.Errorf("withdrawn checkpoint peer cannot change entity authority")
	}
}

func (s *Session) finishCheckpointAuxiliaryReload(ctx context.Context) (bool, error) {
	a := s.checkpointAuxiliaryActivity()
	if a == nil {
		return false, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	c := &a.checkpoint
	proof, exists := c.auxiliaryReloads[s]
	if !exists {
		s.mu.Lock()
		withdrawn := s.selectedCore != nil && s.selectedCore.PeerWithdrawn
		s.mu.Unlock()
		// Authentication can survive checkpoint cancellation; peer gameplay
		// cannot. Normal control handling must not fall through to a.input.
		return withdrawn, nil
	}
	if !proof.live(ctx, c, s) {
		return true, fmt.Errorf("checkpoint auxiliary reload outlived its owner")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	core := s.selectedCore
	wire := s.restorationWire()
	scene := proof.peerScene()
	slot := int(scene.Index >> 3)
	if !core.ClientSceneInitialized || wire.current == nil || wire.current.Index != scene.Index ||
		!wire.sensorOwners[slot].enabled || core.Publication.prepared != nil {
		return true, nil
	}
	if (proof.socket == 0 || proof.retainedRequested || proof.expiry != nil || proof.publicScene != nil) && *wire.current != scene {
		return true, fmt.Errorf("checkpoint replacement committed another world reference")
	}
	core.PeerWithdrawn = false
	delete(c.auxiliaryReloads, s)
	if proof.expiry != nil {
		delete(c.expiredAuxiliaries, proof.socket)
	}
	return false, nil
}
