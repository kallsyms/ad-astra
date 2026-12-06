package bap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"sync"
	"time"
)

// activityMutex permits an unadmitted account projection to adopt its host's
// event serializer. Rebinding waits for every previous holder, including a
// blocked Lock, so a callback can never unlock a different mutex.
type activityMutex struct {
	gate   sync.RWMutex
	local  tieredMutex[rankActivityEvents]
	shared *tieredMutex[rankActivityEvents]
}

func (m *activityMutex) target() *tieredMutex[rankActivityEvents] {
	if m.shared != nil {
		return m.shared
	}
	return &m.local
}

func (m *activityMutex) Lock() {
	m.gate.RLock()
	m.target().Lock()
}

func (m *activityMutex) Unlock() {
	m.target().Unlock()
	m.gate.RUnlock()
}

func (m *activityMutex) TryLock() bool {
	if !m.gate.TryRLock() {
		return false
	}
	if !m.target().TryLock() {
		m.gate.RUnlock()
		return false
	}
	return true
}

func (m *activityMutex) bind(shared *tieredMutex[rankActivityEvents]) {
	m.gate.Lock()
	m.shared = shared
	m.gate.Unlock()
}

// Gameplay belongs to the authenticated launch. Each account keeps its own
// activityInstance facade, four replication roles, investment and receipts.
// mu protects membership; events serializes all facade gameplay operations.
type missionGroup struct {
	mu                   tieredMutex[rankMissionGroupMu]       // Tier 2 (rank 210): membership, replication rooms, slots.
	events               tieredMutex[rankActivityEvents]       // Tier 2 (rank 200): serialized facade gameplay operations.
	crossings            tieredMutex[rankMissionGroupCrossing] // Tier 2 (rank 205): serializes crossings and world-ownership reconciles across their network writes.
	host                 *activityInstance
	seed                 uint64
	started              bool
	participants         []*activityInstance
	mains                map[*activityInstance]*Session
	slots                map[*activityInstance]int
	admitted             map[*activityInstance]bool
	rooms                map[string]*missionReplicationRoom
	pendingMembership    map[*missionReplicationRoom]towerMembership
	publishingMembership bool
	worlds               map[string]*publicWorldState
	checkpointAttempt    *missionCheckpointAttempt // Accessed under events, never the membership publisher.
	publicEvents         *patrolPublicEvents       // One checkpoint/CAS stream under events, across account facades.
	publicEventStore     *publicEventPersistence   // Original scoped owner; does not follow network leader migration.
	publicEventJoinEpoch uint64                    // Under mu; detects a guest joining between event observations.
}

type missionReplicationRoom struct {
	primary               bool
	state                 towerMembership
	host                  *Session
	streams               map[*Session]int
	currentStreams        [20]*Session // Latest bound admission per slot; old transport cleanup can arrive later.
	allocated             [entityMaskBytes]byte
	entityOwners          entitySlotOwners
	reservationRevision   [20]uint32
	membershipSerialFloor uint32 // Reserved wire clock; independent of semantic room-state receipts.
	deferredRelease       [20]*deferredTowerReservationRelease
	departedPrimaries     [20]missionPrimaryDeparture
	world                 *publicWorldState
	sensorOwnership       *[65]bubbleSensorOwner
	entityEpoch           *byte
	admissionToken        uint64 // Current native host's validated service lease, required for direct peer C03.
	cores                 map[*Session]*selectedAccountCore
	epochReady            map[*Session]*selectedAccountCore // Exact cores whose S04 has reached their serial writer.
}

// Retain only an authenticated primary retirement, independently of the
// client's slower participation report. Renewal clears this slot's fact.
type missionPrimaryDeparture struct {
	activity   *activityInstance
	core       *selectedAccountCore
	identity   SelectedAccountJoinIdentity
	generation uint32
}

func (a *activityInstance) initializeMissionGroup(main *Session) {
	g := &missionGroup{
		host: a, participants: []*activityInstance{a},
		mains:    map[*activityInstance]*Session{a: main},
		slots:    map[*activityInstance]int{a: 0},
		admitted: map[*activityInstance]bool{a: true},
		rooms:    make(map[string]*missionReplicationRoom),
	}
	a.metaMu.Lock()
	a.group = g
	a.metaMu.Unlock()
	if main != nil && main.server != nil && main.server.Store != nil {
		g.publicEventStore = &publicEventPersistence{owner: a.owner, instance: a.id, selection: a.selection, store: main.server.Store}
	}
	a.mu.bind(&g.events)
}

// Caller holds the activity event lock. Membership changes use the same lock
// after initial reservation, so this ordered snapshot remains valid for a drain.
func (a *activityInstance) missionParticipants() []*activityInstance {
	g := a.missionGroup()
	if g == nil {
		return []*activityInstance{a}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	var participants []*activityInstance
	for _, participant := range g.participants {
		main := g.mains[participant]
		if g.admitted[participant] && !participant.isRetired() && (main == nil || !main.closed.Load()) {
			participants = append(participants, participant)
		}
	}
	return participants
}

func (a *activityInstance) investmentSession() *Session {
	if g := a.missionGroup(); g != nil {
		g.mu.Lock()
		main := g.mains[a]
		g.mu.Unlock()
		if main != nil && !main.closed.Load() && main.missionInstance() == a {
			return main
		}
	}
	if primary := a.sockets[0]; primary != nil {
		return primary.associatedMain()
	}
	return nil
}

func (a *activityInstance) leaveMissionGroup() {
	g := a.missionGroup()
	if g == nil {
		return
	}
	g.mu.Lock()
	var streams []publicSceneOwner
	for _, room := range g.rooms {
		for stream, core := range room.cores {
			if core.MissionProjection != a {
				continue
			}
			streams = append(streams, publicSceneOwner{stream, core})
		}
	}
	g.mu.Unlock()
	for _, owner := range streams {
		owner.session.retireMissionGroupStreamLocked(owner.core)
	}
}

// A reservation is evidence from the launch's live native host, not a roster
// assertion from the guest. Match stable identity to an authenticated selected
// character before opening any shared runtime or private investment context.
func (s *Session) handleMissionPeerReservation(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	if req.Kind != SARequestPeerReservation && req.Kind != SAReleasePeerReservation {
		return false, nil
	}
	a := s.missionInstance()
	if a == nil {
		if main := s.associatedMain(); main != nil {
			a = main.missionInstance()
		}
	}
	if a == nil {
		return false, nil
	}
	g := a.missionGroup()
	if g == nil {
		return false, nil
	}
	if a.playerLimit() < 2 {
		return true, fmt.Errorf("activity does not support cooperative mission admission")
	}
	if req.Kind == SAReleasePeerReservation {
		return true, s.releaseMissionPeerReservation(ctx, a, req)
	}
	generation, ids, valid := decodeTowerReservations(req.Body)
	if !valid {
		return true, fmt.Errorf("invalid mission peer reservation")
	}
	if s.server == nil || s.server.Registry == nil {
		return true, fmt.Errorf("mission reservation registry unavailable")
	}
	r := s.server.Registry
	room, delta, err := s.reserveMissionPeersLocked(ctx, r, a, g, generation, ids)
	if err != nil {
		return true, err
	}
	// All locks (a.mu, lockedMains[].resourcePublishMu, and r.missionMu) are
	// released before blocking network I/O to peers.
	return true, g.publishMissionMembership(ctx, room, delta, nil)
}

func (s *Session) reserveMissionPeersLocked(ctx context.Context, r *Registry, a *activityInstance, g *missionGroup, generation uint32, ids [][]byte) (*missionReplicationRoom, towerMembership, error) {
	r.missionMu.Lock()
	defer r.missionMu.Unlock()
	key := s.missionRoomKey()
	g.mu.Lock()
	room := g.rooms[key]
	if a.isRetired() || room == nil || room.host != s || room.primary && g.host != a || generation != room.state.Groups {
		g.mu.Unlock()
		return nil, towerMembership{}, fmt.Errorf("mission reservation is not from current world host")
	}
	hostSlot := g.slots[a]
	delta, err := reserveWorldPeers(room.state, hostSlot, ids, a.playerLimit())
	g.mu.Unlock()
	if err != nil {
		return nil, towerMembership{}, err
	}
	type admission struct {
		main     *Session
		view     *activityInstance
		slot     int
		identity SelectedAccountJoinIdentity
	}
	var admissions []admission
	for _, id := range ids {
		identity, err := ParseSelectedAccountJoinIdentity(id)
		if err != nil {
			return nil, towerMembership{}, err
		}
		if identity.AccountKey == 0 || identity.CharacterKey == 0 {
			return nil, towerMembership{}, fmt.Errorf("mission peer reservation has no account or character")
		}
		var match *Session
		for _, main := range r.candidateMainsForAccountKey(identity.AccountKey) {
			if main.closed.Load() || main.server == nil || main.server.Store == nil {
				continue
			}
			account, character, err := main.accountProjectionState(ctx)
			if err != nil {
				continue
			}
			accountKey, err := parseHexUint64(account.ParentKeyHex)
			if err != nil || accountKey != identity.AccountKey {
				continue
			}
			characterKey, err := parseHexUint64(character.RuntimeKeyHex)
			if err != nil || characterKey != identity.CharacterKey || main.registryAccountID() != account.ID {
				continue
			}
			if match != nil {
				return nil, towerMembership{}, fmt.Errorf("mission peer account has ambiguous investment ownership")
			}
			match = main
		}
		if match == nil {
			return nil, towerMembership{}, fmt.Errorf("mission peer reservation has no authenticated selected character")
		}
		view := match.missionInstance()
		if view == nil || view.selection != a.selection || view.isRetired() {
			return nil, towerMembership{}, fmt.Errorf("mission peer selection does not match host")
		}
		if !room.primary {
			g.mu.Lock()
			admittedParticipant := view.missionGroup() == g && g.admitted[view]
			g.mu.Unlock()
			if !admittedParticipant {
				return nil, towerMembership{}, fmt.Errorf("auxiliary mission reservation requires an admitted launch participant")
			}
		}
		slot := -1
		for i, peer := range delta.Slots {
			if len(peer.Identity) == 40 && bytes.Equal(peer.Identity[:32], id[:32]) {
				slot = i
				break
			}
		}
		if slot < 0 {
			return nil, towerMembership{}, fmt.Errorf("mission reservation lost its allocated slot")
		}
		admissions = append(admissions, admission{match, view, slot, identity})
	}
	// Lock all investment generations before changing any facade. A multi-peer
	// reservation is all-or-nothing even if its final guest already has a world.
	mains := make(map[*Session]bool)
	if hostMain := s.associatedMain(); hostMain != nil {
		mains[hostMain] = true
	} else {
		return nil, towerMembership{}, fmt.Errorf("mission host lost its investment owner")
	}
	for _, admission := range admissions {
		mains[admission.main] = true
	}
	var lockedMains []*Session
	for main := range mains {
		lockedMains = append(lockedMains, main)
	}
	sort.Slice(lockedMains, func(i, j int) bool {
		return sessionLockOrderKey(lockedMains[i]) < sessionLockOrderKey(lockedMains[j])
	})
	for _, main := range lockedMains {
		main.resourcePublishMu.LockOrdered(sessionLockOrderKey(main))
	}
	defer func() {
		for index := len(lockedMains) - 1; index >= 0; index-- {
			lockedMains[index].resourcePublishMu.Unlock()
		}
	}()
	for _, main := range lockedMains {
		if main.activityBuild() != s.activityBuild() || !main.activityPermission(a.selection) {
			return nil, towerMembership{}, fmt.Errorf("mission reservation requires a compatible and authorized participant")
		}
	}
	for _, admission := range admissions {
		main, view := admission.main, admission.view
		if main.missionInstance() != view {
			return nil, towerMembership{}, fmt.Errorf("mission peer selection changed during reservation")
		}
		account, character, err := main.accountProjectionState(ctx)
		if err != nil {
			return nil, towerMembership{}, err
		}
		accountKey, accountErr := parseHexUint64(account.ParentKeyHex)
		characterKey, characterErr := parseHexUint64(character.RuntimeKeyHex)
		if accountErr != nil || characterErr != nil || accountKey != admission.identity.AccountKey || characterKey != admission.identity.CharacterKey || view.owner != account.ID+"/"+character.ID {
			return nil, towerMembership{}, fmt.Errorf("mission peer selected character changed during reservation")
		}
		if view.missionGroup() == g {
			g.mu.Lock()
			existingSlot := g.slots[view]
			g.mu.Unlock()
			if existingSlot != admission.slot {
				return nil, towerMembership{}, fmt.Errorf("mission participant cannot occupy another reserved slot")
			}
		}
		if view.missionGroup() != g {
			view.mu.Lock()
			pristine := !view.isRetired() && view.sockets == [4]*Session{} && view.missionTimer == nil && view.resultsDeadline.IsZero() && len(view.storyApplied) == 0 && len(view.storyPending) == 0
			if view.game != nil {
				snapshot := view.game.Snapshot()
				pristine = pristine && snapshot.Revision == 1 && snapshot.Seen["created"]
			}
			view.mu.Unlock()
			if !pristine {
				return nil, towerMembership{}, fmt.Errorf("mission peer already owns an admitted activity")
			}
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	g.mu.Lock()
	stillCurrent := !a.isRetired() && room.host == s && (!room.primary || g.host == a) && generation == room.state.Groups
	if !stillCurrent {
		g.mu.Unlock()
		return nil, towerMembership{}, fmt.Errorf("mission host changed during peer reservation")
	}
	floor := max(room.state.Revision, room.membershipSerialFloor)
	if floor == math.MaxUint32 {
		g.mu.Unlock()
		return nil, towerMembership{}, fmt.Errorf("mission membership revision exhausted")
	}
	// Reserve this admission's source-order boundary before rebinding facades.
	// A concurrent serial writer may raise the floor, but cannot make this
	// already allocated reservation wrap or precede an older prepared reply.
	reservationRevision := floor + 1
	room.membershipSerialFloor = reservationRevision
	g.mu.Unlock()
	for _, admission := range admissions {
		main, view := admission.main, admission.view
		if view.missionGroup() != g {
			view.mu.bind(&g.events)
			view.game, view.startedAt = a.game, a.startedAt
			view.metaMu.Lock()
			view.id, view.group = a.id, g
			view.metaMu.Unlock()
			g.mu.Lock()
			g.participants = append(g.participants, view)
			g.mains[view], g.slots[view] = main, admission.slot
			g.mu.Unlock()
		}
	}
	g.mu.Lock()
	delta.Revision = max(room.state.Revision, reservationRevision)
	for slot, peer := range delta.Slots {
		if len(peer.Identity) == 40 {
			room.reservationRevision[slot] = reservationRevision
			room.deferredRelease[slot] = nil
			room.departedPrimaries[slot] = missionPrimaryDeparture{}
		}
	}
	mergeTowerMembership(&room.state, delta)
	g.mu.Unlock()
	slog.Info("mission fireteam peers reserved", "instance_id", a.id, "session", s.id, "participants", len(admissions))
	return room, delta, nil
}

func (s *Session) missionRoomKey() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selectedCore == nil {
		return ""
	}
	return s.selectedCore.MissionRoomKey
}

func (g *missionGroup) publishMissionMembership(ctx context.Context, room *missionReplicationRoom, delta towerMembership, exclude *Session) error {
	g.mu.Lock()
	peers := make(map[*Session]*selectedAccountCore)
	for peer := range room.streams {
		if peer != exclude && !peer.closed.Load() {
			peers[peer] = room.cores[peer]
		}
	}
	g.mu.Unlock()
	for peer, core := range peers {
		row := g.prepareMissionMembershipPeer(peer, core, delta)
		if row == nil {
			continue
		}
		sendCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		// The serial writer refreshes and commits this exact admission's peer
		// snapshot. Observing it before writing could revive a retired manager
		// or reconcile old membership against a replacement admission.
		err := peer.enqueueBatchAndWait(sendCtx, selectedAccountResponseBatch([]SelectedAccountResponse{*row}))
		cancel()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, errStoryStreamPending) {
				continue
			}
			slog.Warn("mission peer membership write failed", "session", peer.id, "error", err)
			if peer.conn != nil {
				_ = peer.conn.Close()
			}
		}
	}
	return nil
}

// The room's peer list can outlive an admission while another account finishes
// leave or rejoins on the same transport. Recheck its exact core before even
// reserving a response context; the receipt protects the later queued write.
func (g *missionGroup) prepareMissionMembershipPeer(peer *Session, expected *selectedAccountCore, delta towerMembership) *SelectedAccountResponse {
	peer.mu.Lock()
	defer peer.mu.Unlock()
	core := peer.selectedCore
	if expected == nil || core != expected || core.MissionGroup != g || peer.closed.Load() {
		return nil
	}
	local := cloneMembershipDelta(delta)
	// A peer's own Current and load follow its separately ordered publication.
	slot := core.MissionGroupSlot
	local.Slots[slot] = towerGroup{}
	if local.Members != nil {
		members := towerBubbleState{localGroup: slot, current: peer.towerBubble.current, requested: peer.towerBubble.requested, memberVersion: peer.towerBubble.memberVersion, members: local.Members}
		members.reconcileMembers(nil)
		local.Members = members.members
		local.Load = core.Load.Marshal()
	}
	row := peer.towerBubble.generatedResponse(peer.serviceToken, SAReplicateMembership, local.marshal())
	row.missionMembershipForwarded = true
	row.missionMembershipOrigin = missionMembershipPeerSnapshot
	row.missionPublication = &missionPublicationReceipt{core: core, generation: peer.resourceJoinGeneration}
	return &row
}

func (s *Session) releaseMissionPeerReservation(ctx context.Context, a *activityInstance, req SelectedAccountRequest) error {
	release, err := parseTowerReservationRelease(req.Body)
	if err != nil {
		return err
	}
	g := a.missionGroup()
	if g == nil {
		return nil
	}
	s.mu.Lock()
	core := s.selectedCore
	var wireRevision uint32
	if core != nil {
		wireRevision = core.MembershipWireRevision
	}
	s.mu.Unlock()
	if core == nil || core.MissionGroup != g || s.closed.Load() {
		return nil
	}
	g.mu.Lock()
	room := g.rooms[core.MissionRoomKey]
	if room == nil || room.cores[s] != core || room.host != s || release.Generation != room.state.Groups ||
		wireRevision == 0 || release.Revision > wireRevision {
		g.mu.Unlock()
		return nil
	}
	floor := max(room.state.Revision, room.membershipSerialFloor)
	if floor == math.MaxUint32 {
		g.mu.Unlock()
		return fmt.Errorf("mission membership revision exhausted")
	}
	delta := towerMembership{Revision: floor + 1, Groups: room.state.Groups}
	mask := uint32(0)
	if room.state.Counters[1] != nil {
		mask = *room.state.Counters[1]
	}
	found := false
	for slot, peer := range room.state.Slots {
		if len(peer.Identity) != 40 || !bytes.Equal(peer.Identity[:8], release.HardwareID[:]) || release.Revision < room.reservationRevision[slot] {
			continue
		}
		if room.state.Counters[0] != nil && *room.state.Counters[0]&(1<<slot) != 0 {
			pending := &deferredTowerReservationRelease{Host: s, Generation: room.state.Groups, ReservationRevision: room.reservationRevision[slot]}
			copy(pending.Identity[:], peer.Identity)
			room.deferredRelease[slot] = pending
			continue // Connected participants own their slot until departure.
		}
		mask &^= 1 << slot
		delta.Slots[slot] = reusableTowerGroup()
		room.deferredRelease[slot] = nil
		found = true
	}
	if !found {
		g.mu.Unlock()
		return nil
	}
	delta.Counters[1] = &mask
	room.membershipSerialFloor = delta.Revision
	mergeTowerMembership(&room.state, delta)
	g.mu.Unlock()
	return g.publishMissionMembership(ctx, room, delta, nil)
}
