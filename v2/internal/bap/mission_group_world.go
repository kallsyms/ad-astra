package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"sort"
	"time"
)

// The encounter lifetime belongs to the authenticated launch. Native managers
// remain separate rooms: an old source and a staged target may both be live.
func (s *Session) bindMissionGroupWorld(main *Session, core *selectedAccountCore) bool {
	if core.Role == SelectedAccountPrimaryStream || !hasPublicEncounters(core.Catalog) || core.Story == nil {
		return false
	}
	a := main.missionInstance()
	if a == nil {
		return false
	}
	g := a.missionGroup()
	if g == nil {
		return false
	}
	g.mu.Lock()
	if len(g.participants) < 2 {
		g.mu.Unlock()
		return false
	}
	hostMain := g.mains[g.host]
	g.mu.Unlock()
	// In-progress admission adopts an existing solo world's retained authority.
	// Reconnecting or adding a participant must not reroll cleared ambient AI.
	var retained *publicWorldState
	if hostMain != nil {
		hostMain.mu.Lock()
		for scope, candidate := range hostMain.publicWorlds {
			if scope.Generation == hostMain.resourceActivity.Generation && scope.Catalog == core.Catalog {
				retained = candidate
				break
			}
		}
		hostMain.mu.Unlock()
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.worlds == nil {
		g.worlds = make(map[string]*publicWorldState)
	}
	world := g.worlds[core.Catalog]
	if world == nil {
		world = retained
	}
	if world == nil {
		budget := 16
		if s.server != nil && s.server.WorldPopulationBudget > 0 {
			budget = s.server.WorldPopulationBudget
		}
		seed := g.seed
		if seed == 0 {
			seed = core.MissionSeed
		}
		world = &publicWorldState{Seed: seed, PopulationBudget: budget,
			Scenes: make(map[int32]*publicSceneState), Owners: make(map[int32]publicSceneOwner), Group: g}
	}
	world.mu.Lock()
	world.Group = g
	if world.Claims == nil {
		world.Claims = make(map[int32]map[publicSceneOwner]bool)
		for index, owner := range world.Owners {
			world.Claims[index] = map[publicSceneOwner]bool{owner: true}
		}
	}
	world.mu.Unlock()
	g.worlds[core.Catalog] = world
	core.PublicWorld = world
	return true
}

// Admission copies immutable core identities into the room. The snapshot takes
// no live session locks; each sender rechecks that exact core before publication.
type missionWorldParticipant struct {
	stream   *Session
	core     *selectedAccountCore
	slot     int
	identity uint64
	current  *worldReference
}

func (g *missionGroup) worldParticipants(room *missionReplicationRoom) []missionWorldParticipant {
	g.mu.Lock()
	var participants []missionWorldParticipant
	for stream, slot := range room.streams {
		if stream.closed.Load() || slot < 0 || slot >= len(room.state.Slots) {
			continue
		}
		group := room.state.Slots[slot]
		if len(group.Identity) != 40 {
			continue
		}
		participant := missionWorldParticipant{stream: stream, core: room.cores[stream], slot: slot, identity: binary.BigEndian.Uint64(group.Identity[:8])}
		if group.Authority != nil {
			participant.current = cloneWorldReference(group.Authority.Current)
		}
		participants = append(participants, participant)
	}
	g.mu.Unlock()
	sort.Slice(participants, func(i, j int) bool {
		if participants[i].slot != participants[j].slot {
			return participants[i].slot < participants[j].slot
		}
		return participants[i].stream.id < participants[j].stream.id
	})
	return participants
}

// Existing residents keep simulation authority. Requested alone is preload,
// and does not evict a player still in Current. The global domain stays with
// this native manager's host; it is independent of the launch's leader.
func missionRoomSensorOwners(previous [65]bubbleSensorOwner, host *Session, participants []missionWorldParticipant) [65]bubbleSensorOwner {
	owners := previous
	var residents [65][]missionWorldParticipant
	for _, participant := range participants {
		if participant.core == nil {
			continue
		}
		if participant.stream == host {
			residents[64] = append(residents[64], participant)
		}
		if participant.current == nil || participant.current.Ordinal < 0 {
			continue
		}
		if slot, valid := sensorSlotForBubble(participant.current.Index); valid {
			residents[slot] = append(residents[slot], participant)
		}
	}
	for slot, candidates := range residents {
		if len(candidates) == 0 {
			// Preload may need resident globals before Current. Retain the
			// existing manager's owner until an explicit release or replacement.
			continue
		}
		chosen := candidates[0]
		for _, candidate := range candidates {
			if candidate.identity == owners[slot].owner {
				chosen = candidate
				break
			}
		}
		if owners[slot].owner != chosen.identity || !owners[slot].enabled {
			owners[slot].owner = chosen.identity
			owners[slot].generation++
			owners[slot].enabled = true
		}
	}
	return owners
}

// Whole-write receipts alone establish canonical ownership. Forwarded ledger
// projections carry no new source authority and must not recursively change it.
func (s *Session) observeMissionGroupWorldResponses(rows []SelectedAccountResponse) {
	g, room := s.missionGroupRoom()
	if g == nil || room == nil {
		return
	}
	s.mu.Lock()
	identity := s.towerBubble.sensorOwner
	for _, row := range rows {
		if row.RowKind == SASensorAuthUpdate && !row.missionMembershipForwarded {
			// Legacy producers may reserve their local map before writing. The
			// actual projected bytes replace that provisional state on receipt.
			s.towerBubble.observeSensorMap(row.Body)
		}
	}
	s.mu.Unlock()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.participants) < 2 {
		return
	}
	if room.sensorOwnership == nil {
		room.sensorOwnership = new([65]bubbleSensorOwner)
	}
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate || row.missionMembershipForwarded {
			continue
		}
		r := newBubbleReader(row.Body)
		header := readSensorHeader(r)
		if r.err != nil || header.Ownership == nil || header.StreamStart {
			continue
		}
		for slot, enabled := range header.Ownership.Changed {
			owner := &room.sensorOwnership[slot]
			if owner.owner == 0 && s == room.host && enabled {
				owner.owner, owner.enabled, owner.generation = identity, true, 1
				if header.Ownership.State != nil && header.Ownership.State.Slots[slot].Generation != nil {
					owner.generation = *header.Ownership.State.Slots[slot].Generation
				}
			} else if owner.owner == identity && owner.enabled && !enabled {
				owner.enabled = false
			}
		}
	}
}

// Rewrites only the understood ownership header, preserving ordered sensor
// records and the source's own sequence/epoch. In particular, a cold guest's
// ordinary acquire must never briefly create a second native simulator.
// Called by the writer before framing; the shared ledger is receipt-owned.
func (s *Session) prepareMissionGroupSensorRows(rows []SelectedAccountResponse) error {
	g, room := s.missionGroupRoom()
	if g == nil || room == nil {
		return nil
	}
	s.mu.Lock()
	core := s.selectedCore
	identity := s.towerBubble.sensorOwner
	s.mu.Unlock()
	if core == nil {
		return nil
	}
	g.mu.Lock()
	shared := len(g.participants) > 1
	owners := [65]bubbleSensorOwner{}
	if room.sensorOwnership != nil {
		owners = *room.sensorOwnership
	}
	host := room.host == s
	g.mu.Unlock()
	if !shared {
		return nil
	}
	for i := range rows {
		row := &rows[i]
		if row.RowKind != SASensorAuthUpdate || row.missionMembershipForwarded {
			continue
		}
		r := newBubbleReader(row.Body)
		header := readSensorHeader(r)
		if r.err != nil {
			return fmt.Errorf("invalid mission sensor header: %w", r.err)
		}
		if header.Ownership == nil {
			continue
		}
		records, err := readSensorRecords(r, row.Body)
		if err != nil {
			return err
		}
		original := header.Ownership
		projected := &SensorOwnershipDelta{State: &SensorOwnershipState{}}
		if original.State != nil {
			projected.State.Unknown00 = original.State.Unknown00
		}
		for slot, owner := range owners {
			// The host's first acquisition seeds the room. Later acquisition
			// follows the resident ledger, including source-release fences.
			if owner.owner == 0 && host && original.Changed[slot] {
				owner = bubbleSensorOwner{enabled: true, owner: identity, generation: 1}
				if original.State != nil && original.State.Slots[slot].Generation != nil {
					owner.generation = *original.State.Slots[slot].Generation
				}
			}
			enabled := owner.enabled && owner.owner == identity && !header.StreamStart
			// An explicit release must survive projection until its whole write
			// retires the owner. A sparse status is not a release.
			if original.State != nil && original.State.Slots[slot].Peer != nil &&
				*original.State.Slots[slot].Peer == 0 && !original.Changed[slot] {
				enabled = false
			}
			projected.Changed[slot] = enabled
			projected.State.Slots[slot] = SensorOwner{Peer: resourcePointer(owner.owner), Generation: resourcePointer(owner.generation), Ready: owner.ready}
		}
		header.Ownership = projected
		var w SchemaBitWriter
		header.write(&w)
		for _, record := range records {
			record.write(&w)
		}
		w.WriteBit(false)
		row.Body = w.Bytes()
	}
	return nil
}

// Called outside a writer and without an activity lock. Writers only retain
// receipts and schedule this drain; waiting for one's own writer here deadlocks.
func (g *missionGroup) reconcileMissionGroupWorld(ctx context.Context, room *missionReplicationRoom) error {
	g.crossings.Lock()
	defer g.crossings.Unlock()
	return g.reconcileMissionGroupWorldLocked(ctx, room)
}

// Caller holds g.crossings, which keeps the two-pass revoke-then-grant from
// interleaving with another reconcile and granting one map to two clients.
func (g *missionGroup) reconcileMissionGroupWorldLocked(ctx context.Context, room *missionReplicationRoom) error {
	participants := g.worldParticipants(room)
	g.mu.Lock()
	if len(g.participants) < 2 {
		g.mu.Unlock()
		return nil
	}
	previous := [65]bubbleSensorOwner{}
	if room.sensorOwnership != nil {
		previous = *room.sensorOwnership
	}
	owners := missionRoomSensorOwners(previous, room.host, participants)
	if room.sensorOwnership == nil {
		room.sensorOwnership = new([65]bubbleSensorOwner)
	}
	for _, participant := range participants {
		if participant.core != nil && participant.core.PublicWorld != nil {
			room.world = participant.core.PublicWorld
			break
		}
	}
	g.mu.Unlock()
	// Withdrawal receipts precede every grant. A failed or ambiguous recipient
	// is retired before another client receives authority for its map.
	for _, revoke := range []bool{true, false} {
		for _, participant := range participants {
			peer := participant.stream
			peer.mu.Lock()
			if peer.selectedCore != participant.core || peer.closed.Load() {
				peer.mu.Unlock()
				continue
			}
			b := &peer.towerBubble
			next := b.sensorOwners
			changed := false
			for slot, owner := range owners {
				enabled := owner.enabled && owner.owner == participant.identity && !b.sensorReleased[slot]
				if revoke {
					if next[slot].enabled && !enabled {
						next[slot].enabled = false
						changed = true
					}
				} else {
					owner.enabled = enabled
					if next[slot] != owner {
						next[slot] = owner
						changed = true
					}
				}
			}
			if !changed {
				peer.mu.Unlock()
				continue
			}
			ownership := &SensorOwnershipDelta{State: &SensorOwnershipState{}}
			for slot, owner := range next {
				ownership.Changed[slot] = owner.enabled
				ownership.State.Slots[slot] = SensorOwner{Peer: resourcePointer(owner.owner), Generation: resourcePointer(owner.generation), Ready: owner.ready}
			}
			b.reserveSensorSequence(time.Now())
			body, err := marshalSensorStream(SensorStreamHeader{Epoch: b.sensorEpoch, Ownership: ownership, Sequence: b.sensorSequence}, nil)
			row := b.response(peer.serviceToken, SASensorAuthUpdate, body)
			row.missionMembershipForwarded = true
			peer.mu.Unlock()
			if err != nil {
				return err
			}
			if err := g.publishMissionWorldRows(ctx, room, peer, []SelectedAccountResponse{row}, participant.core); err != nil {
				continue // The ambiguous old manager was retired before any grant.
			}
			if !revoke {
				g.mu.Lock()
				if room.cores[peer] == participant.core {
					for slot, delivered := range next {
						if delivered.enabled && delivered.owner == participant.identity {
							room.sensorOwnership[slot] = delivered
						}
					}
				}
				g.mu.Unlock()
			}
		}
		if revoke {
			g.mu.Lock()
			for slot, desired := range owners {
				if room.sensorOwnership[slot].owner != desired.owner || !desired.enabled {
					// All previous enabled projections have now acknowledged
					// revocation, or their exact managers have been retired.
					room.sensorOwnership[slot].enabled = false
				}
			}
			g.mu.Unlock()
		}
	}
	g.mu.Lock()
	committed := *room.sensorOwnership
	g.mu.Unlock()
	g.reconcileMissionSceneClaims(room, committed, participants)
	return nil
}

func (g *missionGroup) reconcileMissionSceneClaims(room *missionReplicationRoom, owners [65]bubbleSensorOwner, participants []missionWorldParticipant) {
	for _, participant := range participants {
		world := participant.core
		if world == nil || world.PublicWorld == nil {
			continue
		}
		state := world.PublicWorld
		state.mu.Lock()
		for index, claims := range state.Claims {
			slot, valid := sensorSlotForBubble(index)
			if !valid {
				continue
			}
			for _, candidate := range participants {
				if candidate.identity != owners[slot].owner || !owners[slot].enabled || candidate.stream.closed.Load() {
					continue
				}
				claim := publicSceneOwner{candidate.stream, candidate.core}
				if claims[claim] {
					state.Owners[index] = claim
					break
				}
			}
		}
		state.mu.Unlock()
	}
}

// Completion of a room transition is independent of the initiating reader's
// cancellation. Delivery failures retire that exact manager, never a new core.
func (g *missionGroup) publishMissionWorldRows(ctx context.Context, room *missionReplicationRoom, peer *Session, rows []SelectedAccountResponse, expected ...*selectedAccountCore) error {
	if len(rows) == 0 {
		return nil
	}
	g.mu.Lock()
	admitted := room.cores[peer]
	g.mu.Unlock()
	if len(expected) != 0 {
		admitted = expected[0]
	}
	peer.mu.Lock()
	core, generation := peer.selectedCore, peer.resourceJoinGeneration
	peer.mu.Unlock()
	if core == nil || core != admitted || peer.closed.Load() {
		return fmt.Errorf("mission world publication outlived admission")
	}
	guard := &missionPublicationReceipt{core: core, generation: generation}
	for index := range rows {
		if rows[index].missionPublication == nil {
			rows[index].missionPublication = guard
		}
	}
	delivery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := peer.enqueueSelectedAccountResponsesAndWait(delivery, rows, false); err != nil {
		if !peer.retireSelectedAccountCoreIfOwned(core, generation) {
			peer.retireMissionGroupStreamLocked(core)
		}
		g.mu.Lock()
		if room.cores[peer] == core {
			delete(room.streams, peer)
			delete(room.cores, peer)
			if room.epochReady[peer] == core {
				delete(room.epochReady, peer)
			}
		}
		g.mu.Unlock()
		if peer.conn != nil {
			_ = peer.conn.Close()
		}
		return err
	}
	peer.mu.Lock()
	current := peer.selectedCore == core && peer.resourceJoinGeneration == generation
	peer.mu.Unlock()
	if !current {
		return fmt.Errorf("mission world receipt outlived admission")
	}
	for index := range rows {
		row := &rows[index]
		if row.RowKind != SAReplicateMembership || row.missionMembershipOrigin != missionMembershipOwnedControl || row.missionPublication == nil {
			continue
		}
		if revision := row.missionPublication.membershipWireRevision.Load(); revision != 0 {
			delta, ok := decodeTowerMembership(row.Body)
			if !ok {
				return fmt.Errorf("invalid written mission control membership")
			}
			delta.Revision = revision
			row.Body = delta.marshal()
		}
	}
	peer.observeSelectedAccountResponses(rows)
	return nil
}

// Caller holds group.mu while reserving the room epoch. A manager whose first
// S04 has not entered its serial writer will instead sample this reserved epoch
// as its admission baseline, so it must not receive the same next-only barrier.
func (g *missionGroup) missionEpochParticipantsLocked(room *missionReplicationRoom, exclude *Session) []missionWorldParticipant {
	var participants []missionWorldParticipant
	for stream, slot := range room.streams {
		core := room.cores[stream]
		if stream == exclude || stream.closed.Load() || core == nil || room.epochReady[stream] != core {
			continue
		}
		participants = append(participants, missionWorldParticipant{stream: stream, core: core, slot: slot})
	}
	sort.Slice(participants, func(i, j int) bool {
		if participants[i].slot != participants[j].slot {
			return participants[i].slot < participants[j].slot
		}
		return participants[i].stream.id < participants[j].stream.id
	})
	return participants
}

func (g *missionGroup) publishMissionEpochParticipants(ctx context.Context, room *missionReplicationRoom, kind SelectedAccountKind, body []byte, participants []missionWorldParticipant) {
	for _, participant := range participants {
		peer := participant.stream
		peer.mu.Lock()
		row := peer.towerBubble.response(peer.serviceToken, kind, append([]byte(nil), body...))
		row.missionMembershipForwarded = true
		peer.mu.Unlock()
		_ = g.publishMissionWorldRows(ctx, room, peer, []SelectedAccountResponse{row}, participant.core)
	}
}

// Claims remain private to the releasing native manager; all other room
// streams receive epoch-only barriers. Membership and scene payloads continue
// through the generated destination builder, never through Tower templates.
//
// Crossing preparation and state commits run under short lock scopes; all
// blocking network writes (epoch barriers, source rows, membership fan-out,
// world reconciliation, and pending scene delivery) run with s.bubbleMu and
// g.events released. g.crossings is held throughout: the room epoch reserved
// in phase 1 is committed to the bubble only in phase 3, so no other crossing
// may reserve a later epoch or reconcile ownership in between.
func (s *Session) handleMissionGroupCrossing(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	if req.Kind != 0x19 && req.Kind != 0x20 && req.Kind != 0x1a {
		return false, nil
	}
	g, room := s.missionGroupRoom()
	if g == nil || room == nil {
		return false, nil
	}
	g.mu.Lock()
	shared := len(g.participants) > 1
	g.mu.Unlock()
	if !shared {
		return false, nil
	}

	g.crossings.Lock()
	defer g.crossings.Unlock()

	// Phase 1: Prepare crossing rows and reserve the room entity epoch under locks.
	s.bubbleMu.Lock()
	g.events.Lock()
	s.mu.Lock()
	core, b := s.selectedCore, &s.towerBubble
	if core == nil {
		s.mu.Unlock()
		g.events.Unlock()
		s.bubbleMu.Unlock()
		return true, fmt.Errorf("mission crossing lost admission")
	}
	initialEpoch := b.epoch
	s.mu.Unlock()

	g.mu.Lock()
	if room.entityEpoch == nil {
		room.entityEpoch = resourcePointer(initialEpoch)
	}
	epoch := *room.entityEpoch
	g.mu.Unlock()

	s.mu.Lock()
	if s.selectedCore != core {
		s.mu.Unlock()
		g.events.Unlock()
		s.bubbleMu.Unlock()
		return true, fmt.Errorf("mission crossing lost admission")
	}
	next := *b
	next.entityReleases = cloneEntityReleases(b.entityReleases)
	next.epoch = epoch
	var rows []SelectedAccountResponse
	if req.Kind == 0x1a {
		purge, err := parseEntityAuthorityPurge(req.Body)
		if err != nil {
			s.mu.Unlock()
			g.events.Unlock()
			s.bubbleMu.Unlock()
			return true, err
		}
		next.epoch++
		rows = append(rows, next.response(req.ServiceToken, 0x18, purge.acknowledgement(next.epoch)))
		next.acknowledgeEntityPurge(purge)
	} else {
		mask, err := parseEntityAuthorityMask(req.Body, req.Kind == 0x19)
		if err != nil {
			s.mu.Unlock()
			g.events.Unlock()
			s.bubbleMu.Unlock()
			return true, err
		}
		rows = next.entityAuthorityResponses(req.ServiceToken, mask, req.Kind == 0x20)
	}
	b.responseContext, b.sensorSequence = next.responseContext, next.sensorSequence
	s.mu.Unlock()

	g.mu.Lock()
	slot, admitted := room.streams[s]
	if !admitted {
		g.mu.Unlock()
		g.events.Unlock()
		s.bubbleMu.Unlock()
		return true, fmt.Errorf("mission crossing outlived manager")
	}
	var membership *towerMembership
	var epochParticipants []missionWorldParticipant
	for i := range rows {
		rows[i].missionMembershipForwarded = true
		if rows[i].RowKind == SAReplicateMembership {
			rows[i].missionMembershipOrigin = missionMembershipOwnedControl
			delta := towerMembership{Revision: room.state.Revision + 1, Groups: room.state.Groups}
			delta.Slots[slot].Authority = &worldAuthority{Current: &worldReference{bubbleReference: *next.current}}
			rows[i].Body = delta.marshal()
			membership = &delta
		}
	}
	if next.epoch != epoch {
		*room.entityEpoch = next.epoch
		epochParticipants = g.missionEpochParticipantsLocked(room, s)
	}
	g.mu.Unlock()
	g.events.Unlock()
	s.bubbleMu.Unlock()

	// Phase 2: Deliver epoch barriers and source crossing rows without holding locks.
	if next.epoch != epoch {
		if req.Kind == 0x1a {
			g.publishMissionEpochParticipants(ctx, room, 0x18, rows[0].Body, epochParticipants)
		} else {
			g.publishMissionEpochParticipants(ctx, room, 0x2a, (EntityReplicationEpoch{Epoch: next.epoch}).marshal(), epochParticipants)
		}
	}
	if err := g.publishMissionWorldRows(ctx, room, s, rows, core); err != nil {
		return true, err
	}
	if membership != nil {
		for _, row := range rows {
			if row.RowKind == SAReplicateMembership && row.missionMembershipOrigin == missionMembershipOwnedControl {
				written, ok := decodeTowerMembership(row.Body)
				if !ok {
					return true, fmt.Errorf("invalid mission source withdrawal receipt")
				}
				membership = &written
			}
		}
	}

	// Phase 3: Commit entity authority and room state under short locks.
	s.bubbleMu.Lock()
	s.mu.Lock()
	if s.selectedCore != core {
		s.mu.Unlock()
		s.bubbleMu.Unlock()
		return true, fmt.Errorf("mission crossing admission replaced")
	}
	b.commitEntityAuthority(next)
	var sceneRows []SelectedAccountResponse
	var pendingScene []byte
	var pendingIdentity *pendingDestinationScene
	if next.purgeReceived && next.pendingScene != nil {
		// The generated scene retains its own publication receipts. Ownership
		// reacquisition is reconciled below before scene records are sent.
		pendingScene, pendingIdentity = next.pendingScene, next.pendingDestinationScene
		sceneRows = append(sceneRows, b.sensorResponse(req.ServiceToken, pendingScene))
		for index := range b.sensorReleased {
			b.sensorReleased[index] = false
		}
	}
	s.mu.Unlock()
	s.bubbleMu.Unlock()

	g.mu.Lock()
	if room.sensorOwnership != nil {
		for index, released := range next.sensorReleased {
			if released && room.sensorOwnership[index].owner == next.sensorOwner {
				room.sensorOwnership[index].enabled = false
			}
		}
	}
	if membership != nil {
		membership.Revision = max(room.state.Revision+1, membership.Revision)
		mergeTowerMembership(&room.state, *membership)
	}
	g.mu.Unlock()

	// Phase 4: Publish membership fan-out, reconcile world ownership, and deliver scene unlocked.
	if membership != nil {
		if err := g.publishMissionMembership(ctx, room, *membership, s); err != nil {
			return true, err
		}
	}
	if err := g.reconcileMissionGroupWorldLocked(ctx, room); err != nil {
		return true, err
	}
	if len(sceneRows) != 0 {
		if err := g.publishMissionWorldRows(ctx, room, s, sceneRows, core); err != nil {
			return true, err
		}
		s.bubbleMu.Lock()
		s.mu.Lock()
		if s.selectedCore == core && b.pendingDestinationScene == pendingIdentity && bytes.Equal(b.pendingScene, pendingScene) {
			b.setPendingScene(nil)
		}
		s.mu.Unlock()
		s.bubbleMu.Unlock()
	}
	return true, nil
}

// Caller holds the reporting session's admission lock. All immutable admitted
// identities are copied into the room, so foreign-owner validation never takes
// another activity Session.mu in the opposite direction of an authority report.
func (s *Session) validateMissionGroupWorldOwner(core *selectedAccountCore, reference *worldReference) (bool, error) {
	if core.MissionGroup == nil {
		return false, nil
	}
	g := core.MissionGroup
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.participants) < 2 {
		return false, nil
	}
	if reference == nil || reference.Peer == nil || reference.Peer.Owner == 0 {
		return true, nil
	}
	for _, room := range g.rooms {
		if room.primary {
			continue
		}
		for stream, admitted := range room.cores {
			slot, active := room.streams[stream]
			if !active || stream.closed.Load() || admitted == nil || admitted.Join.ServiceToken != reference.Peer.Owner {
				continue
			}
			if admitted.Role == SelectedAccountPrimaryStream || admitted.Selection != core.Selection || slot < 0 || slot >= len(room.state.Slots) {
				return true, fmt.Errorf("mission world owner has incompatible admission")
			}
			identity, err := ParseSelectedAccountJoinIdentity(room.state.Slots[slot].Identity)
			if err != nil || identity.CharacterKey != admitted.Join.Identity.CharacterKey || identity.AccountKey != admitted.Join.Identity.AccountKey {
				return true, fmt.Errorf("mission world owner lost reserved identity")
			}
			if _, err := destinationPackageScene(admitted.Catalog, reference.Index); err != nil {
				return true, err
			}
			return true, nil
		}
	}
	return true, fmt.Errorf("mission world peer owner has no live admitted auxiliary")
}

func (s *Session) liveMissionGroupWorldService(token uint64) bool {
	main := s.associatedMain()
	if main == nil {
		return false
	}
	a := main.missionInstance()
	if a == nil {
		return false
	}
	g := a.missionGroup()
	if g == nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.participants) < 2 {
		return false
	}
	for _, room := range g.rooms {
		for stream, core := range room.cores {
			if _, admitted := room.streams[stream]; admitted && !stream.closed.Load() && core != nil && core.Join.ServiceToken == token {
				return true
			}
		}
	}
	return false
}

type missionGroupSensorOwnership struct {
	shared    bool
	roomFound bool
	hasOwners bool
	isHost    bool
	owners    [65]bubbleSensorOwner
}

// Capture room sensor ownership before acquiring Session.mu so callers never
// invert missionGroup.mu (Tier 2) under Session.mu (Tier 3).
func (s *Session) missionGroupSensorOwnershipSnapshot(core *selectedAccountCore) missionGroupSensorOwnership {
	if core == nil || core.MissionGroup == nil {
		return missionGroupSensorOwnership{}
	}
	g := core.MissionGroup
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.participants) < 2 {
		return missionGroupSensorOwnership{}
	}
	room := g.rooms[core.MissionRoomKey]
	if room == nil {
		return missionGroupSensorOwnership{shared: true}
	}
	snap := missionGroupSensorOwnership{
		shared:    true,
		roomFound: true,
		isHost:    room.host == s,
	}
	if room.sensorOwnership != nil {
		snap.hasOwners = true
		snap.owners = *room.sensorOwnership
	}
	return snap
}

// Player buffers remain private to their admitted character. Nonplayer reports
// require the one native simulator for their authored global/map domain.
func (s *Session) ownsMissionGroupSensorFeedbackSnapshot(core *selectedAccountCore, snap missionGroupSensorOwnership, index int32, definition SensorInitialDefinition) bool {
	if definition.Variant == 12 {
		return true
	}
	if !snap.shared {
		return true
	}
	if !snap.roomFound {
		return false
	}
	if !snap.hasOwners {
		return snap.isHost
	}
	slot := 64
	if !definition.Global {
		var valid bool
		slot, valid = sensorSlotForBubble(index)
		if !valid {
			return false
		}
	}
	owner := snap.owners[slot]
	return owner.enabled && !s.towerBubble.sensorReleased[slot] && owner.owner == binary.BigEndian.Uint64(core.Join.Identity.HardwareID[:])
}
