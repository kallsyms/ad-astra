package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

const devilsLairHash uint32 = 4227723344

func (s *Session) registerGeneratedStrikeHost() error {
	a := s.missionInstance()
	if a == nil || a.kind != "devils-lair" {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s.syncGeneratedStrikeHost()
	return nil
}

// Caller holds the mission lock. Membership revisions and allocations are
// current owned state; reservations survive host publication and scene changes.
func (s *Session) syncGeneratedStrikeHost() {
	w := s.strikeAdmission()
	if w == nil || s.strikeGuest {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	core := s.selectedCore
	if core == nil {
		return
	}
	w.host = s
	current := core.Membership
	for peer, slot := range w.guests {
		if peer.closed.Load() {
			continue
		}
		current.Slots[slot] = w.membership.Slots[slot]
		if w.membership.Slots[slot].Authority != nil {
			strikeMemberUse(&current, slot, w.membership.Slots[slot].Authority)
		}
	}
	for slot, identity := range w.reserved {
		if identity == nil {
			continue
		}
		current.Slots[slot].Identity = append([]byte(nil), identity...)
	}
	for i := range current.Counters {
		value := uint32(0)
		if current.Counters[i] != nil {
			value = *current.Counters[i]
		}
		if w.membership.Counters[i] != nil {
			value |= *w.membership.Counters[i]
		}
		current.Counters[i] = resourcePointer(value)
	}
	if current.Revision < w.membership.Revision {
		current.Revision = w.membership.Revision
	}
	w.membership = current
	core.Membership = current
	s.towerBubble.revision = current.Revision
	s.towerBubble.members = append([]bubbleMember(nil), current.Members...)
	for i, value := range core.Allocated {
		w.allocated[i] |= value
	}
}

// Core handlers run outside the mission lock. Commands already holding that
// lock publish their shared rows explicitly through publishStrikeRows.
func (s *Session) sendGeneratedAccountResponses(ctx context.Context, rows []SelectedAccountResponse) error {
	a := s.missionInstance()
	if a == nil || a.kind != "devils-lair" || s.strikeGuest {
		return s.sendSelectedAccountResponsesAndWait(ctx, rows)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s.syncGeneratedStrikeHost()
	w := s.strikeAdmission()
	if w != nil {
		for i := range rows {
			if rows[i].RowKind == SAReplicateMembership {
				rows[i].Body = w.membership.marshal()
			}
		}
		rows = s.projectStrikeWorldRows(rows)
	}
	if err := s.sendSelectedAccountResponsesAndWait(ctx, rows); err != nil {
		return err
	}
	return s.publishStrikeRows(ctx, rows, false)
}

func (s *Session) handleGeneratedStrikeControl(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	a := s.missionInstance()
	if a == nil || a.kind != "devils-lair" {
		return false, nil
	}
	entityRelease := req.Kind == 0x20 || req.Kind == 0x19 || req.Kind == 0x1a
	if entityRelease {
		// Admission already orders bubbleMu before investment/activity locks.
		s.bubbleMu.Lock()
		defer s.bubbleMu.Unlock()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired {
		return true, fmt.Errorf("strike admission retired")
	}
	if handled, err := a.devilsCheckpoint.handle(ctx, a, s, req); handled || err != nil {
		return handled, err
	}
	// Keep release prepare/queue/commit in the same activity lifecycle as
	// checkpoint reconstruction. A reset must not overtake an old-scene claim.
	if entityRelease {
		return s.handlePrivateBubbleLocked(ctx, req, req.Body, func(bubbleReference) ([]byte, error) { return nil, nil })
	}
	handled, err := s.handleStrikeAdmission(ctx, req, 0, 0)
	if handled && err == nil {
		if w := s.strikeAdmission(); w != nil && w.host != nil {
			w.host.mu.Lock()
			if core := w.host.selectedCore; core != nil {
				core.Membership = w.membership
				w.host.towerBubble.revision = w.membership.Revision
				w.host.towerBubble.members = append([]bubbleMember(nil), w.membership.Members...)
			}
			w.host.mu.Unlock()
		}
	}
	return handled, err
}

func (s *Session) admitGeneratedStrikeGuest(ctx context.Context, req SelectedAccountRequest) error {
	a := s.missionInstance()
	if a == nil || a.kind != "devils-lair" {
		return fmt.Errorf("strike guest lost reserved world")
	}
	// Construct and validate the joining account's own service and resources.
	// The provisional grant is replaced before any response is published.
	rows, err := s.admitSelectedAccountCore(ctx, req, devilsLairActivity)
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	w := s.strikeAdmission()
	if a.retired || w == nil || w.host == nil || w.host.closed.Load() {
		return fmt.Errorf("strike host unavailable")
	}
	slot, ok := w.guests[s]
	if !ok || slot <= 0 {
		return fmt.Errorf("strike guest lacks reserved slot")
	}
	s.mu.Lock()
	core := s.selectedCore
	join := core.Join
	s.mu.Unlock()
	if w.membership.Counters[0] != nil && *w.membership.Counters[0]&(1<<slot) != 0 {
		s.mu.Lock()
		core.Membership = w.membership
		for i := range rows {
			if rows[i].RowKind == SAReplicateMembership {
				rows[i].Body = w.membership.marshal()
			}
		}
		s.mu.Unlock()
		return s.sendSelectedAccountResponsesAndWait(ctx, rows)
	}
	local := newSelectedAccountGroup(join)
	w.reserved[slot] = join.Identity.Marshal()
	connected := uint32(1 << slot)
	if w.membership.Counters[0] != nil {
		connected |= *w.membership.Counters[0]
	}
	delta := towerMembership{}
	delta.Slots[slot] = local
	delta.Counters[0] = &connected
	delta = w.delta(delta)
	grant, err := allocateWorldEntities(&w.allocated, [3]int{initialPlayerEntityGrant, 0, 0})
	if err != nil {
		return err
	}
	host := w.host
	host.mu.Lock()
	hostCore := host.selectedCore
	if hostCore == nil {
		host.mu.Unlock()
		return fmt.Errorf("strike host lacks generated state")
	}
	globals, world, public := hostCore.Globals, hostCore.World, hostCore.PublicWorld
	var clockReference *ActivityClockReference
	if board, ok := hostCore.MissionAuthority[StorySensorKey{0x4786c0e0, 15, 0}].(ActivityScoreboard); ok && board.ClockReference != nil {
		reference := *board.ClockReference
		clockReference = &reference
	}
	host.towerBubble.advanceSensorClock(time.Now())
	clock := host.towerBubble.sensorClock()
	epoch := host.towerBubble.epoch
	sensorEpoch := host.towerBubble.sensorEpoch
	hostCore.Membership = w.membership
	host.towerBubble.revision = w.membership.Revision
	host.mu.Unlock()
	result, err := s.selectedAccountHostState(epoch, clock.Sequence).JoinResult(join)
	if err != nil {
		return err
	}
	body, err := result.Marshal()
	if err != nil {
		return err
	}
	global, err := globals.Marshal()
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.restorationWire().restoreSensorClock(clock)
	s.mu.Unlock()
	sensorMap := s.strikeGuestSensorMap()
	s.mu.Lock()
	core.Membership = w.membership
	core.Globals, core.World, core.PublicWorld = globals, world, public
	// The provisional solo admission was never published. Its clock identity
	// cannot survive joining an existing host, even when that host omits it.
	key := StorySensorKey{0x4786c0e0, 15, 0}
	if board, ok := core.MissionAuthority[key].(ActivityScoreboard); ok {
		board.ClockReference = clockReference
		core.MissionAuthority[key] = board
	}
	core.Published = true
	copy(core.Allocated[:], grant)
	b := s.restorationWire()
	b.epoch = epoch
	b.sensorEpoch = sensorEpoch
	b.global, b.world = global, world.Marshal()
	b.members = append([]bubbleMember(nil), w.membership.Members...)
	b.revision = w.membership.Revision
	rows = []SelectedAccountResponse{
		b.generatedResponse(req.ServiceToken, 4, body),
		b.generatedResponse(req.ServiceToken, 5, sensorMap),
		b.generatedResponse(req.ServiceToken, 0, grant),
		b.generatedResponse(req.ServiceToken, SAReplicateMembership, w.membership.marshal()),
		b.generatedResponse(req.ServiceToken, 1, global),
		b.generatedResponse(req.ServiceToken, 2, b.world),
	}
	s.mu.Unlock()
	if err := s.sendSelectedAccountResponsesAndWait(ctx, rows); err != nil {
		return err
	}
	return s.publishStrikeRows(ctx, []SelectedAccountResponse{{RowKind: SAReplicateMembership, Body: delta.marshal()}}, false)
}

// Shared guests may name the host's auxiliary service or another admitted
// auxiliary in their cohort. An unrelated account's token is never an owner.
// The mission mutex protects the admitted participant set.
func (s *Session) validateStrikeGuestReferences(authority worldAuthority) error {
	s.mu.Lock()
	core := s.selectedCore
	s.mu.Unlock()
	if core == nil {
		return fmt.Errorf("strike guest world update before admission")
	}
	mission := s.missionInstance()
	if mission == nil {
		return fmt.Errorf("strike guest lost admitted mission")
	}
	var public *publicWorldState
	// The admitted public host anchors this cohort. A private primary has no
	// ambient controller of its own; unrelated same-destination services do not
	// become candidates merely because their role or character matches.
	if host := mission.strikeAdmission[1].host; host != nil && host == mission.sockets[1] && !host.closed.Load() {
		host.mu.Lock()
		owned, joined := host.selectedCore, host.resourceJoin
		valid := host.activity == mission && owned != nil && owned.Role != SelectedAccountPrimaryStream
		if valid {
			public = owned.PublicWorld
		}
		host.mu.Unlock()
		if !valid || joined == nil || host.validateActivityServiceLease(*joined) != nil {
			public = nil
		}
	}
	if core.PublicWorld != nil && core.PublicWorld != public {
		return fmt.Errorf("strike guest does not share admitted host world")
	}
	for _, reference := range []*worldReference{authority.Current, authority.Requested} {
		if reference == nil || reference.Index < 0 {
			continue
		}
		if _, err := destinationPackageScene(core.Catalog, reference.Index); err != nil {
			return err
		}
		peer := reference.Peer
		if peer == nil {
			continue
		}
		if len(peer.Record) > 0 {
			descriptor, err := worldwire.ParseJoinDescriptor(peer.Record)
			if err != nil {
				return err
			}
			if err := validateClientPeer(descriptor.Peer); err != nil {
				return err
			}
		}
		if peer.Owner == 0 {
			continue
		}
		participants := append([]*Session(nil), mission.sockets[:]...)
		for guest := range mission.strikeAdmission[1].guests {
			participants = append(participants, guest)
		}
		valid := false
		for _, owner := range participants {
			if owner == nil || owner.closed.Load() {
				continue
			}
			owner.mu.Lock()
			owned := owner.selectedCore
			joined := owner.resourceJoin
			matches := owner.activity == mission && owned != nil && owned.Role != SelectedAccountPrimaryStream && owned.Join.ServiceToken == peer.Owner && public != nil && owned.PublicWorld == public
			owner.mu.Unlock()
			if matches && joined != nil && owner.validateActivityServiceLease(*joined) == nil {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("strike world reference has no admitted auxiliary owner")
		}
	}
	return nil
}
