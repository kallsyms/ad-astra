package bap

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"time"
)

func (a *activityInstance) playerLimit() int {
	definition, ok := a.activityDefinition()
	if !ok || !definition.StoryProtocol || definition.isSharedSocialDestination() {
		return 1
	}
	if capacity := int(definition.MissionGroupCapacity); capacity != 0 {
		if capacity <= maxWorldPlayers {
			return capacity
		}
		return 1
	}
	switch a.selection.ActivityType {
	case directorActivityTypeStory, directorActivityTypePatrol:
		return 3
	}
	return 1
}

// Called after this stream's own authenticated lease and selected character
// have been validated, with its investment publication lock held. A native
// host reservation alone never earns participation or access to private rows.
func (s *Session) prepareMissionGroupAdmission(ctx context.Context, main *Session, core *selectedAccountCore, grant []byte) ([]byte, error) {
	a := main.missionInstance()
	if a == nil || core.Story == nil {
		return grant, nil
	}
	g := a.missionGroup()
	if g == nil {
		return grant, nil
	}
	main.mu.Lock()
	lease := main.activityServiceLeases[s.id]
	main.mu.Unlock()
	registration := core
	s.mu.Lock()
	core.MissionAdmissionEpoch = s.towerBubble.epoch
	if s.selectedCore != nil {
		registration = s.selectedCore
	}
	s.mu.Unlock()
	g.mu.Lock()
	slot, reserved := g.slots[a]
	if !reserved || a.isRetired() {
		g.mu.Unlock()
		return nil, fmt.Errorf("mission admission has no live participant reservation")
	}
	if lease.MissionRoomKey != "" {
		room := g.rooms[lease.MissionRoomKey]
		if !reservedMissionManagerMatches(room, slot, lease.MissionRoomGeneration, core.Join) {
			g.mu.Unlock()
			return nil, fmt.Errorf("mission admission lost its exact reserved manager")
		}
	}
	primaryRoom := g.rooms["primary"]
	isHost := a == g.host
	if !isHost {
		if primaryRoom == nil || len(primaryRoom.state.Slots[slot].Identity) != 40 ||
			!bytes.Equal(primaryRoom.state.Slots[slot].Identity[:32], core.Join.Identity.Marshal()[:32]) {
			g.mu.Unlock()
			return nil, fmt.Errorf("mission admission identity does not match host reservation")
		}
	}
	g.mu.Unlock()
	if core.Role == SelectedAccountPrimaryStream && !isHost {
		ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
		if !ownerKnown || s.server == nil || s.server.Store == nil {
			return nil, fmt.Errorf("mission admission investment owner unavailable")
		}
		if err := s.server.Store.AdmitGameParticipant(ctx, a.instanceID(), ownerAccount, ownerCharacter); err != nil {
			return nil, err
		}
		core.MissionParticipantRecorded = true
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if lease.MissionRoomKey != "" && !reservedMissionManagerMatches(g.rooms[lease.MissionRoomKey], slot, lease.MissionRoomGeneration, core.Join) {
		return nil, fmt.Errorf("mission admission lost its exact reserved manager")
	}
	key := "primary"
	if core.Role != SelectedAccountPrimaryStream {
		key = "world/" + s.id
		if lease.MissionRoomKey != "" {
			key = lease.MissionRoomKey
		} else {
			// Only a live manager can offer an implicit reservation. Departed
			// rooms retain history for their original admission lifetime.
			for candidateKey, candidate := range g.rooms {
				if candidate.primary || candidate.host == nil || candidate.host.closed.Load() || candidate.state.Counters[1] == nil || *candidate.state.Counters[1]&(1<<slot) == 0 ||
					len(candidate.state.Slots[slot].Identity) != 40 || !bytes.Equal(candidate.state.Slots[slot].Identity[:32], core.Join.Identity.Marshal()[:32]) {
					continue
				}
				occupied := false
				for peer, peerSlot := range candidate.streams {
					if peerSlot == slot && peer != s && !peer.closed.Load() {
						occupied = true
					}
				}
				if occupied {
					continue
				}
				if key != "world/"+s.id {
					return nil, fmt.Errorf("mission world admission matches multiple reserved managers")
				}
				key = candidateKey
			}
		}
	}
	room := g.rooms[key]
	if room == nil {
		state := initialSelectedAccountMembership(core.Join)
		state.Slots[0] = newSelectedAccountGroup(SelectedAccountJoin{})
		state.Slots[slot] = newSelectedAccountGroup(core.Join)
		mask := uint32(1) << slot
		state.Counters = [3]*uint32{resourcePointer(mask), resourcePointer(mask), resourcePointer(uint32(0))}
		room = &missionReplicationRoom{primary: core.Role == SelectedAccountPrimaryStream, state: state, host: s, streams: make(map[*Session]int)}
		g.rooms[key] = room
	}
	for peer, peerSlot := range room.streams {
		if peerSlot == slot && peer != s && !peer.closed.Load() {
			return nil, fmt.Errorf("mission participant slot is occupied")
		}
	}
	newAdmission := true
	if _, exists := room.streams[s]; exists {
		newAdmission = false
	}
	if newAdmission {
		var err error
		grant, err = allocateWorldEntities(&room.allocated, [3]int{initialPlayerEntityGrant, 0, 0})
		if err != nil {
			return nil, err
		}
		room.entityOwners.retain(s, grant)
		room.streams[s] = slot
		joined := newSelectedAccountGroup(core.Join)
		connectedGuest := room.host != nil && room.host != s && !room.host.closed.Load()
		if connectedGuest {
			joined = newConnectedSelectedAccountGroup(core.Join, room.state.Owner)
		}
		if core.ResumedMission {
			joined.Authority = resourcePointer(worldAuthorityProfile(core.Join.Profile))
			if connectedGuest {
				joined.Authority = resourcePointer(connectedWorldAuthorityProfile(core.Join.Profile, room.state.Owner))
			}
			local := towerMembership{}
			local.Slots[slot] = joined
			mergeTowerMembership(&room.state, local)
		} else {
			room.state.Slots[slot] = joined
		}
		if room.host == nil || room.host.closed.Load() && g.slots[a] == slot {
			room.host = s
		}
		// Counter values are shared with published deltas; replace them
		// rather than mutating in place, as departure and retirement do.
		for i := range 2 {
			var mask uint32
			if room.state.Counters[i] != nil {
				mask = *room.state.Counters[i]
			}
			room.state.Counters[i] = resourcePointer(mask | 1<<slot)
		}
		if len(room.streams) > 1 {
			room.state.Revision++
		}
	}
	if room.cores == nil {
		room.cores = make(map[*Session]*selectedAccountCore)
	}
	room.cores[s] = registration
	room.currentStreams[slot] = s
	if room.host == s {
		room.admissionToken = core.Join.ServiceToken
	}
	if core.Role == SelectedAccountPrimaryStream {
		if !g.admitted[a] {
			for participant, admitted := range g.admitted {
				if admitted && !participant.isRetired() && participant.owner != a.owner {
					g.publicEventJoinEpoch++
					break
				}
			}
		}
		g.admitted[a] = true
	}
	core.MissionGroupSlot = slot
	core.MissionRoomKey = key
	core.MissionGroup = g
	core.MissionProjection = a
	if room.entityEpoch != nil {
		core.MissionAdmissionEpoch = *room.entityEpoch
	}
	core.Membership = cloneMembershipDelta(room.state)
	core.Membership.Load = core.Load.Marshal()
	core.Allocated = room.allocated
	if g.seed == 0 && a == g.host && core.Role == SelectedAccountPrimaryStream {
		g.seed = core.MissionSeed
	}
	if g.seed != 0 {
		core.MissionSeed = g.seed
	}
	return grant, nil
}

// Caller holds group.mu. An already-qualified bare lease cannot drift to an
// old source reservation or a new host generation before core installation.
func reservedMissionManagerMatches(room *missionReplicationRoom, slot int, generation uint32, join SelectedAccountJoin) bool {
	return room != nil && room.host != nil && !room.host.closed.Load() && room.state.Groups == generation &&
		room.admissionToken == join.ServiceToken && room.state.Counters[1] != nil && *room.state.Counters[1]&(1<<slot) != 0 &&
		bytes.Equal(room.state.Slots[slot].Identity, join.Identity.Marshal())
}

func (s *Session) missionGroupRoom() (*missionGroup, *missionReplicationRoom) {
	main := s.associatedMain()
	if main == nil {
		return nil, nil
	}
	a := main.missionInstance()
	if a == nil {
		return nil, nil
	}
	g := a.missionGroup()
	if g == nil {
		return nil, nil
	}
	key := s.missionRoomKey()
	g.mu.Lock()
	room := g.rooms[key]
	g.mu.Unlock()
	return g, room
}

// Called after the sender releases Session.mu. A shared membership changes
// identity/authority only at the source's admitted slot. Load remains local to
// the recipient; staggered scene changes retain every other player's Current.
func (s *Session) observeMissionGroupResponses(ctx context.Context, rows []SelectedAccountResponse) error {
	g, room := s.missionGroupRoom()
	if g == nil || room == nil {
		return nil
	}
	for _, row := range rows {
		if row.RowKind != SAReplicateMembership || row.missionMembershipForwarded {
			continue
		}
		delta, ok := decodeTowerMembership(row.Body)
		if !ok {
			return fmt.Errorf("invalid generated mission membership")
		}
		g.mu.Lock()
		slot, admitted := room.streams[s]
		if !admitted {
			g.mu.Unlock()
			continue
		}
		// Each core can include its cached snapshot. Only the source slot
		// belongs to this stream; omitted/foreign slots cannot rewind peers.
		local := towerMembership{Groups: room.state.Groups, Revision: max(room.state.Revision+1, delta.Revision)}
		local.Slots[slot] = delta.Slots[slot]
		if delta.Members != nil {
			merged := towerBubbleState{localGroup: slot, members: append([]bubbleMember(nil), room.state.Members...)}
			authority := room.state.Slots[slot].Authority
			if authority == nil {
				authority = &worldAuthority{}
			} else {
				copy := *authority
				authority = &copy
			}
			if delta.Slots[slot].Authority != nil {
				mergeWorldAuthority(authority, *delta.Slots[slot].Authority)
			}
			if authority.Current != nil {
				merged.current = &authority.Current.bubbleReference
			}
			if authority.Requested != nil {
				merged.requested = &authority.Requested.bubbleReference
			}
			if authority.Flags != nil {
				merged.memberVersion = *authority.Flags
			}
			merged.reconcileMembers(authority.State)
			// Preserve a validated live scene descriptor published by its
			// own host; do not copy source-local count masks from another core.
			for i := range merged.members {
				member := &merged.members[i]
				for _, observed := range delta.Members {
					if member.Index >= 0 && member.Index == observed.Index && observed.Tail != 0 {
						member.Tail, member.Name, member.Kind = observed.Tail, bytes.Clone(observed.Name), observed.Kind
					}
				}
			}
			local.Members, local.Load = merged.members, room.state.Load
		}
		mergeTowerMembership(&room.state, local)
		if room.state.enableRequestedRecipients() {
			local.Counters[2] = room.state.Counters[2]
		}
		shared := len(g.participants) > 1
		if shared {
			if g.pendingMembership == nil {
				g.pendingMembership = make(map[*missionReplicationRoom]towerMembership)
			}
			g.pendingMembership[room] = cloneMembershipDelta(room.state)
		}
		g.mu.Unlock()
	}
	g.startMembershipPublisher(ctx)
	return nil
}

// Writer callbacks retain successful rows synchronously, then queue their
// ordered/coalesced full snapshot. A writer never waits for its own next batch.
func (g *missionGroup) startMembershipPublisher(ctx context.Context) {
	g.mu.Lock()
	if g.publishingMembership || len(g.pendingMembership) == 0 {
		g.mu.Unlock()
		return
	}
	g.publishingMembership = true
	g.mu.Unlock()
	go func() {
		for {
			g.mu.Lock()
			if len(g.pendingMembership) == 0 {
				g.publishingMembership = false
				g.mu.Unlock()
				return
			}
			pending := g.pendingMembership
			g.pendingMembership = nil
			g.mu.Unlock()
			for room, delta := range pending {
				publishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
				err := g.publishMissionMembership(publishCtx, room, delta, nil)
				if err == nil {
					err = g.reconcileMissionGroupWorld(publishCtx, room)
				}
				cancel()
				if err != nil {
					slog.Warn("mission shared membership publication failed", "error", err)
				}
			}
		}
	}()
}

func (core *selectedAccountCore) missionPlayerCharacters() [20]uint64 {
	characters := core.activeAmbientCharacters()
	if characters[core.MissionGroupSlot] == 0 {
		characters[core.MissionGroupSlot] = core.PlayerCharacterKey
		if characters[core.MissionGroupSlot] == 0 {
			characters[core.MissionGroupSlot] = core.Join.Identity.CharacterKey
		}
	}
	return characters
}
