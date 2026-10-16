package bap

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"
)

// activityMutex permits an unadmitted account projection to adopt its host's
// event serializer. Rebinding waits for every previous holder, including a
// blocked Lock, so a callback can never unlock a different mutex.
type activityMutex struct {
	gate   sync.RWMutex
	local  sync.Mutex
	shared *sync.Mutex
}

func (m *activityMutex) target() *sync.Mutex {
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

func (m *activityMutex) bind(shared *sync.Mutex) {
	m.gate.Lock()
	m.shared = shared
	m.gate.Unlock()
}

// Gameplay belongs to the authenticated launch. Each account keeps its own
// activityInstance facade, four replication roles, investment and receipts.
// mu protects membership; events serializes all facade gameplay operations.
type missionGroup struct {
	mu                   sync.Mutex
	events               sync.Mutex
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
}

type missionReplicationRoom struct {
	primary             bool
	state               towerMembership
	host                *Session
	streams             map[*Session]int
	allocated           [entityMaskBytes]byte
	entityOwners        entitySlotOwners
	reservationRevision [20]uint32
	deferredRelease     [20]*deferredTowerReservationRelease
	world               *publicWorldState
	sensorOwnership     *[65]bubbleSensorOwner
	entityEpoch         *byte
	admissionToken      uint64 // Current native host's validated service lease, required for direct peer C03.
	cores               map[*Session]*selectedAccountCore
	epochReady          map[*Session]*selectedAccountCore // Exact cores whose S04 has reached their serial writer.
}

func (a *activityInstance) initializeMissionGroup(main *Session) {
	g := &missionGroup{
		host: a, participants: []*activityInstance{a},
		mains:    map[*activityInstance]*Session{a: main},
		slots:    map[*activityInstance]int{a: 0},
		admitted: map[*activityInstance]bool{a: true},
		rooms:    make(map[string]*missionReplicationRoom),
	}
	a.group = g
	a.mu.bind(&g.events)
}

// Caller holds the activity event lock. Membership changes use the same lock
// after initial reservation, so this ordered snapshot remains valid for a drain.
func (a *activityInstance) missionParticipants() []*activityInstance {
	if a.group == nil {
		return []*activityInstance{a}
	}
	a.group.mu.Lock()
	defer a.group.mu.Unlock()
	var participants []*activityInstance
	for _, participant := range a.group.participants {
		main := a.group.mains[participant]
		if a.group.admitted[participant] && !participant.retired && (main == nil || !main.closed.Load()) {
			participants = append(participants, participant)
		}
	}
	return participants
}

func (a *activityInstance) investmentSession() *Session {
	if a.group != nil {
		a.group.mu.Lock()
		main := a.group.mains[a]
		a.group.mu.Unlock()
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
	if a.group == nil {
		return
	}
	g := a.group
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
		owner.session.mu.Lock()
		owner.session.retireMissionGroupStreamLocked(owner.core)
		owner.session.mu.Unlock()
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
	if a == nil || a.group == nil {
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
	r.missionMu.Lock()
	defer r.missionMu.Unlock()
	g := a.group
	key := s.missionRoomKey()
	g.mu.Lock()
	room := g.rooms[key]
	if a.retired || room == nil || room.host != s || room.primary && g.host != a || generation != room.state.Groups {
		g.mu.Unlock()
		return true, fmt.Errorf("mission reservation is not from current world host")
	}
	hostSlot := g.slots[a]
	delta, err := reserveWorldPeers(room.state, hostSlot, ids, a.playerLimit())
	g.mu.Unlock()
	if err != nil {
		return true, err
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
			return true, err
		}
		if identity.AccountKey == 0 || identity.CharacterKey == 0 {
			return true, fmt.Errorf("mission peer reservation has no account or character")
		}
		var match *Session
		for _, main := range r.sessionsForRole("main") {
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
				return true, fmt.Errorf("mission peer account has ambiguous investment ownership")
			}
			match = main
		}
		if match == nil {
			return true, fmt.Errorf("mission peer reservation has no authenticated selected character")
		}
		view := match.missionInstance()
		if view == nil || view.selection != a.selection || view.retired {
			return true, fmt.Errorf("mission peer selection does not match host")
		}
		if !room.primary {
			g.mu.Lock()
			admittedParticipant := view.group == g && g.admitted[view]
			g.mu.Unlock()
			if !admittedParticipant {
				return true, fmt.Errorf("auxiliary mission reservation requires an admitted launch participant")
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
			return true, fmt.Errorf("mission reservation lost its allocated slot")
		}
		admissions = append(admissions, admission{match, view, slot, identity})
	}
	// Lock all investment generations before changing any facade. A multi-peer
	// reservation is all-or-nothing even if its final guest already has a world.
	mains := make(map[*Session]bool)
	if hostMain := s.associatedMain(); hostMain != nil {
		mains[hostMain] = true
	} else {
		return true, fmt.Errorf("mission host lost its investment owner")
	}
	for _, admission := range admissions {
		mains[admission.main] = true
	}
	var lockedMains []*Session
	for main := range mains {
		lockedMains = append(lockedMains, main)
	}
	sort.Slice(lockedMains, func(i, j int) bool { return lockedMains[i].id < lockedMains[j].id })
	for _, main := range lockedMains {
		main.resourcePublishMu.Lock()
	}
	defer func() {
		for index := len(lockedMains) - 1; index >= 0; index-- {
			lockedMains[index].resourcePublishMu.Unlock()
		}
	}()
	for _, admission := range admissions {
		main, view := admission.main, admission.view
		if main.missionInstance() != view {
			return true, fmt.Errorf("mission peer selection changed during reservation")
		}
		account, character, err := main.accountProjectionState(ctx)
		if err != nil {
			return true, err
		}
		accountKey, accountErr := parseHexUint64(account.ParentKeyHex)
		characterKey, characterErr := parseHexUint64(character.RuntimeKeyHex)
		if accountErr != nil || characterErr != nil || accountKey != admission.identity.AccountKey || characterKey != admission.identity.CharacterKey || view.owner != account.ID+"/"+character.ID {
			return true, fmt.Errorf("mission peer selected character changed during reservation")
		}
		if view.group == g {
			g.mu.Lock()
			existingSlot := g.slots[view]
			g.mu.Unlock()
			if existingSlot != admission.slot {
				return true, fmt.Errorf("mission participant cannot occupy another reserved slot")
			}
		}
		if view.group != g {
			view.mu.Lock()
			pristine := !view.retired && view.sockets == [4]*Session{} && view.missionTimer == nil && view.resultsDeadline.IsZero() && len(view.storyApplied) == 0 && len(view.storyPending) == 0
			if view.game != nil {
				snapshot := view.game.Snapshot()
				pristine = pristine && snapshot.Revision == 1 && snapshot.Seen["created"]
			}
			view.mu.Unlock()
			if !pristine {
				return true, fmt.Errorf("mission peer already owns an admitted activity")
			}
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	g.mu.Lock()
	stillCurrent := !a.retired && room.host == s && (!room.primary || g.host == a) && generation == room.state.Groups
	g.mu.Unlock()
	if !stillCurrent {
		return true, fmt.Errorf("mission host changed during peer reservation")
	}
	for _, admission := range admissions {
		main, view := admission.main, admission.view
		if view.group != g {
			view.mu.bind(&g.events)
			view.id, view.game, view.startedAt, view.group = a.id, a.game, a.startedAt, g
			g.mu.Lock()
			g.participants = append(g.participants, view)
			g.mains[view], g.slots[view] = main, admission.slot
			g.mu.Unlock()
		}
	}
	g.mu.Lock()
	delta.Revision = room.state.Revision + 1
	for slot, peer := range delta.Slots {
		if len(peer.Identity) == 40 {
			room.reservationRevision[slot] = delta.Revision
			room.deferredRelease[slot] = nil
		}
	}
	mergeTowerMembership(&room.state, delta)
	g.mu.Unlock()
	slog.Info("mission fireteam peers reserved", "instance_id", a.id, "session", s.id, "participants", len(admissions))
	return true, g.publishMissionMembership(ctx, room, delta, nil)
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
	var peers []*Session
	for peer := range room.streams {
		if peer != exclude && !peer.closed.Load() {
			peers = append(peers, peer)
		}
	}
	g.mu.Unlock()
	for _, peer := range peers {
		peer.mu.Lock()
		local := cloneMembershipDelta(delta)
		// A peer may be preparing its own newer Current concurrently. Its
		// local authority is acknowledged by its own ordered publication,
		// never rewound by this other participant's cached full snapshot.
		if core := peer.selectedCore; core != nil {
			slot := core.MissionGroupSlot
			local.Slots[slot] = towerGroup{}
			if local.Members != nil {
				members := towerBubbleState{localGroup: slot, current: peer.towerBubble.current, requested: peer.towerBubble.requested, memberVersion: peer.towerBubble.memberVersion, members: local.Members}
				members.reconcileMembers(nil)
				local.Members = members.members
			}
		}
		if local.Members != nil && peer.selectedCore != nil {
			local.Load = peer.selectedCore.Load.Marshal()
		}
		row := peer.towerBubble.generatedResponse(peer.serviceToken, SAReplicateMembership, local.marshal())
		row.missionMembershipForwarded = true
		row.missionMembershipOrigin = missionMembershipPeerSnapshot
		peer.mu.Unlock()
		sendCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := peer.sendSelectedAccountResponsesAndWait(sendCtx, []SelectedAccountResponse{row})
		cancel()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			slog.Warn("mission peer membership write failed", "session", peer.id, "error", err)
			if peer.conn != nil {
				_ = peer.conn.Close()
			}
		}
	}
	return nil
}

func (s *Session) releaseMissionPeerReservation(ctx context.Context, a *activityInstance, req SelectedAccountRequest) error {
	release, err := parseTowerReservationRelease(req.Body)
	if err != nil {
		return err
	}
	g := a.group
	key := s.missionRoomKey()
	g.mu.Lock()
	room := g.rooms[key]
	if room == nil || room.host != s || release.Generation != room.state.Groups || release.Revision > room.state.Revision {
		g.mu.Unlock()
		return nil
	}
	delta := towerMembership{Revision: room.state.Revision + 1, Groups: room.state.Groups}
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
	mergeTowerMembership(&room.state, delta)
	g.mu.Unlock()
	return g.publishMissionMembership(ctx, room, delta, nil)
}
