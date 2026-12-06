package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"math/bits"
	"net"
	"slices"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

// towerInstance owns admission and the lifetime of the client's world host.
// Host departure promotes a loaded survivor, or retires an empty/unready room.
type towerInstance struct {
	mu                         tieredMutex[rankTowerMu]     // Tier 2 (rank 210): Tower room membership, streams, and state.
	events                     tieredMutex[rankTowerEvents] // Tier 2 (rank 200): serialize state changes and their wire publication
	host                       *Session
	members                    map[*Session]bool
	retired                    bool
	world                      *Session
	state                      towerMembership
	streams                    map[*Session]int
	admissions                 map[*Session]SelectedAccountJoin
	scoreboard                 *ActivityScoreboard // room-owned; survives host replacement
	admissionChanged           chan struct{}       // Wakes Director-admitted guests when host bootstrap/reservations advance.
	directorMembers            map[*Session]bool   // Server-authorized public discovery, distinct from direct fireteam C0c.
	pendingAdmissions          map[*Session]*towerPendingAdmission
	directorReservations       map[*Session]towerDirectorReservationReceipt
	bootstrapReady             bool             // Original host has published both global/world rows.
	clock                      sensorClockState // same world clock across guests and host promotion
	allocated                  [entityMaskBytes]byte
	entityOwners               entitySlotOwners
	playerSense                [20]*towerPlayerSense
	departed                   uint32 // pending membership removals, published by the activity loop
	reservationRevision        [20]uint32
	deferredReservationRelease [20]*deferredTowerReservationRelease
	heldReservations           uint32 // departed slots awaiting the native C0d release
	managed                    bool   // once peers join, never fall back to solo replay after departure
	authorityQuery             uint32
	recovery                   *towerRecovery
	promoted                   bool
	migratedSensors            *[65]bubbleSensorOwner
	entityEpoch                *byte                  // Serialized room epoch shared by claims, purges and barriers.
	sensorOwnership            *[65]bubbleSensorOwner // Room authority; per-stream enabled bits are projections.
}

func connectionHost(address string) string {
	host, _, _ := net.SplitHostPort(address)
	return host
}

// Bind authenticated streams by account, including clients behind the same NAT.
// Offline harnesses retain their explicit address-based binding.
func (s *Session) associatedMain() *Session {
	if s.server == nil || s.server.Registry == nil {
		return nil
	}
	if s.role == "main" {
		return s
	}
	if s.server.authenticated && s.authenticatedAccountID == "" {
		return nil
	}
	r := s.server.Registry
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result *Session
	for _, main := range r.mainSessions[s.mainBindingKey()] {
		if main.closed.Load() {
			continue
		}
		if result != nil {
			return nil
		}
		result = main
	}
	return result
}

func (s *Session) mainBindingKey() string {
	if s.server != nil && s.server.authenticated {
		return "account:" + s.authenticatedAccountID
	}
	return "host:" + connectionHost(s.remote)
}

// Caller holds Registry.towerMu and room.mu. This is conservative public
// discovery policy, not a decoded native PeerSetup readiness flag. Native
// self-host fallback remains a valid independent-room admission; see
// notes/shared-tower.md and progress_logs/2026-10-26-visual-semantics/
// infrastructure/tower-native-fallback130 evidence.
func (a *towerInstance) publicHostLoadedLocked() bool {
	if a.retired || a.host == nil || a.host.closed.Load() || !a.members[a.host] ||
		a.world == nil || a.world.closed.Load() || a.world.sharedTowerMain != a.host ||
		!a.bootstrapReady || a.scoreboard == nil {
		return false
	}
	slot, admitted := a.streams[a.world]
	if !admitted || slot < 0 || slot >= worldPlayerLimit("tower") {
		return false
	}
	group := a.state.Slots[slot]
	return len(group.Identity) == 40 && group.Authority != nil &&
		group.Authority.Current != nil && group.Authority.Current.Index >= 0
}

func (s *Session) towerDirector(req DirectorActivityRequest) []byte {
	if !s.server.SharedTower || s.role != "main" {
		return nil
	}
	r := s.server.Registry
	r.towerMu.Lock()
	defer r.towerMu.Unlock()
	if req.Subtype == DirectorActivitySubtypeDirectorSelection {
		s.sharedTowerSelected = directorSelectionMatches(req.SelectionRaw, towerActivity)
		if !s.sharedTowerSelected && s.sharedTower != nil {
			s.sharedTower.mu.Lock()
			for peer, pending := range s.sharedTower.pendingAdmissions {
				if peer.sharedTowerMain == s {
					pending.cancel()
				}
			}
			s.sharedTower.mu.Unlock()
		}
		return nil
	}
	if !s.sharedTowerSelected {
		return nil
	}
	if req.Subtype == DirectorActivitySubtypePeerSetup && len(req.PeerRecord) == 60 {
		s.sharedTowerPeer = bytes.Clone(req.PeerRecord)
		s.sharedTowerDescriptor = nil
		if req.PeerJoinDescriptor != nil {
			descriptor := *req.PeerJoinDescriptor
			s.sharedTowerDescriptor = &descriptor
		}
		s.sharedTowerName = req.PeerName
		if s.server.authenticated {
			s.sharedTowerName = s.localOnlineName
		}
	}
	if req.Subtype != DirectorActivitySubtypePeerReservation || s.closed.Load() {
		return nil
	}
	if len(req.SelectionRaw) != 0 && !directorSelectionMatches(req.SelectionRaw, towerActivity) {
		return nil
	}
	// Discovery polls are idempotent even after this player's room fills up.
	// A stream's generation binding must not change while it is loading/playing.
	if a := s.sharedTower; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		if !a.retired && a.members[s] && a.host != s {
			return a.host.towerReservation(req, s.activityBuild())
		}
		return nil
	}
	limit := worldPlayerLimit("tower")
	for _, a := range r.towers {
		a.mu.Lock()
		reserved := 0
		if mask := a.state.Counters[1]; mask != nil {
			reserved = bits.OnesCount32(*mask)
			a.heldReservations &= *mask
		}
		// Director admissions include players still negotiating P2P. Native
		// reservations may also outlive a disconnect until the host sends C0d;
		// do not advertise those occupied wire slots as available prematurely.
		if !a.publicHostLoadedLocked() || len(a.members)+bits.OnesCount32(a.heldReservations) >= limit || reserved >= limit {
			a.mu.Unlock()
			continue
		}
		response := a.host.towerReservation(req, s.activityBuild())
		if len(response) == 0 {
			a.mu.Unlock()
			continue
		}
		a.members[s] = true
		if a.directorMembers == nil {
			a.directorMembers = make(map[*Session]bool)
		}
		a.directorMembers[s] = true
		s.sharedTower, s.sharedTowerMain = a, s
		slog.Info("shared Tower peer advertised", "host", a.host.id, "joiner", s.id, "players", len(a.members), "capacity", limit)
		a.mu.Unlock()
		return response
	}
	a := &towerInstance{host: s, members: map[*Session]bool{s: true}}
	r.towers = append(r.towers, a)
	s.sharedTower = a
	s.sharedTowerMain = s
	s.server.Metrics.WorldEvent("tower", "created")
	slog.Info("shared Tower created", "host", s.id, "capacity", limit)
	return nil
}

// Called under Registry.towerMu. Only admit a guest after encoding the host's
// complete peer advertisement in the requesting client's wire format.
func (s *Session) towerReservation(req DirectorActivityRequest, build bapwire.ClientBuild) []byte {
	if s.activityBuild() != build || len(s.sharedTowerPeer) != 60 || s.sharedTowerName == "" {
		return nil
	}
	return buildPeerDirectorStatusForBuild(req, s.sharedTowerPeer, s.sharedTowerDescriptor, s.sharedTowerName, 400, build)
}

// The Director delivers the complete bdSecurityID/address/key record unchanged
// to the joining client. UDP negotiation is between clients, not our STUN service.
func BuildPeerDirectorStatus(req DirectorActivityRequest, record []byte, name string) []byte {
	return buildPeerDirectorStatus(req, record, name, 400)
}

func buildPeerDirectorStatus(req DirectorActivityRequest, record []byte, name string, field2 uint64) []byte {
	if len(record) != 60 || name == "" {
		return BuildNoPeerDirectorStatus(req)
	}
	peer, err := worldwire.ParsePeerRecord(record)
	if err != nil {
		return BuildNoPeerDirectorStatus(req)
	}
	return buildDirectorReservationStatus(req, bapwire.DirectorReservation{Peers: []bapwire.DirectorPeer{{Record: peer, Name: name, UnknownField3: 1, UnknownField5: 1}}, UnknownField2: uint32(field2)})
}

func (s *Session) bindTowerStream() {
	if s == nil || s.server == nil || !s.server.SharedTower || s.server.Registry == nil {
		return
	}
	r := s.server.Registry
	r.towerMu.Lock()
	defer r.towerMu.Unlock()
	if s.sharedTowerMain != nil {
		return
	}
	main := s.associatedMain()
	if main != nil && main.sharedTower != nil {
		s.sharedTowerMain = main
		s.sharedTower = main.sharedTower
	}
}

func (s *Session) closeTowerGeneration() {
	s.departTowerGeneration(false)
}

// A native activity leave (including joining a nearby fireteam) keeps the main
// account stream alive. Transport failure still closes the parallel streams.
func (s *Session) departTowerGeneration(keepMain bool) {
	if s == nil || s.server == nil || !s.server.SharedTower || s.server.Registry == nil {
		return
	}
	r := s.server.Registry
	r.towerMu.Lock()
	keepMain = keepMain || s.sharedTowerLeaving
	a, main := s.sharedTower, s.sharedTowerMain
	if a == nil || main == nil || s.sharedTowerDeparted {
		r.towerMu.Unlock()
		return
	}
	// Registry ownership keeps the world binding stable while its session
	// snapshot is read without holding the room mutex.
	a.mu.Lock()
	world := a.world
	oldDetailsMembers := retiringDetailsRoomMembers(a, main)
	a.mu.Unlock()
	for i := range oldDetailsMembers {
		activity := oldDetailsMembers[i].activity
		activity.mu.Lock()
		oldDetailsMembers[i].generation = activity.resourceJoinGeneration
		activity.mu.Unlock()
	}
	var owners [65]bubbleSensorOwner
	var clock sensorClockState
	if world != nil {
		world.mu.Lock()
		owners = world.towerBubble.sensorOwners
		clock = world.towerBubble.sensorClock()
		world.mu.Unlock()
	}
	a.mu.Lock()
	if a.retired || !a.members[main] {
		a.mu.Unlock()
		r.towerMu.Unlock()
		return
	}
	hostGone := main == a.host
	// Keep slot identities stable. A loaded survivor can take over the same
	// world without rejoining; incomplete admissions cannot host it safely.
	var successor *Session
	if hostGone {
		bestSlot := 20
		for peer, slot := range a.streams {
			g := a.state.Slots[slot]
			if peer.sharedTowerMain != main && !peer.closed.Load() && a.members[peer.sharedTowerMain] && len(g.Identity) == 40 && g.Authority != nil && g.Authority.Current != nil && g.Authority.Current.Index >= 0 && slot < bestSlot {
				successor, bestSlot = peer, slot
			}
		}
	}
	if hostGone && successor == nil {
		s.server.Metrics.WorldEvent("tower", "retired")
		a.retired = true
		r.towers = slices.DeleteFunc(r.towers, func(room *towerInstance) bool { return room == a })
	} else {
		if successor != nil {
			if a.sensorOwnership != nil {
				owners = *a.sensorOwnership
			}
			var oldOwner, newOwner uint64
			if a.world != nil {
				if oldSlot, ok := a.streams[a.world]; ok && oldSlot >= 0 && oldSlot < len(a.state.Slots) && len(a.state.Slots[oldSlot].Identity) >= 8 {
					oldOwner = binary.BigEndian.Uint64(a.state.Slots[oldSlot].Identity[:8])
				}
			}
			if newSlot, ok := a.streams[successor]; ok && newSlot >= 0 && newSlot < len(a.state.Slots) && len(a.state.Slots[newSlot].Identity) >= 8 {
				newOwner = binary.BigEndian.Uint64(a.state.Slots[newSlot].Identity[:8])
			}
			a.clock.retain(clock)
			clock = a.clock
			if oldOwner != 0 && newOwner != 0 {
				for i := range owners {
					if owners[i].owner == oldOwner {
						owners[i].owner = newOwner
						owners[i].generation++
					}
				}
			}
			a.migratedSensors = &owners
			canonical := owners
			a.sensorOwnership = &canonical

			a.host, a.world = successor.sharedTowerMain, successor
			a.promoted, a.managed = true, true
			s.server.Metrics.WorldEvent("tower", "host_promoted")
		}
		delete(a.members, main)
		delete(a.directorMembers, main)
		delete(a.directorReservations, main)
		a.state.Members = append([]bubbleMember(nil), a.state.Members...)
		for stream, slot := range a.streams {
			if stream.sharedTowerMain == main {
				delete(a.streams, stream)
				delete(a.admissions, stream)
				bit := uint32(1) << slot
				a.departed |= bit
				a.heldReservations |= bit
				for i, mask := range a.state.Counters {
					if mask != nil && i != 1 {
						value := *mask &^ bit
						a.state.Counters[i] = &value
					}
				}
				a.playerSense[slot] = nil
				for i := range a.state.Members {
					a.state.Members[i].Unknown20 &^= bit
					a.state.Members[i].GroupStates[slot] = 0
				}
			}
		}
	}
	a.notifyTowerAdmissionLocked()
	// A native group exit can withdraw every Current before the first C0e.
	// Retiring that room must not turn a healthy peer's investment connection
	// into a transport failure. Its already-withdrawing activity also gets the
	// same opportunity as the caller to finish its own C0e/EOF.
	nativeRetirement := keepMain && a.retired
	withdrawing := make(map[*Session]bool)
	if nativeRetirement {
		for peer, slot := range a.streams {
			authority := a.state.Slots[slot].Authority
			withdrawing[peer] = authority != nil && authority.Current != nil && authority.Current.Index < 0
		}
	}
	retired := a.retired
	a.mu.Unlock()
	var closing []*Session
	r.mu.RLock()
	for _, peer := range r.sessions {
		if peer.sharedTower != a || (!retired && peer.sharedTowerMain != main) {
			continue
		}
		if keepMain && (nativeRetirement || peer.sharedTowerMain == main) {
			if peer.role == "main" || peer == peer.sharedTowerMain {
				peer.sharedTower, peer.sharedTowerMain = nil, nil
				continue
			}
			peer.sharedTowerDeparted = true
			if nativeRetirement && peer.sharedTowerMain != main && withdrawing[peer] {
				peer.sharedTowerLeaving = true
				continue
			}
		}
		if peer != s {
			closing = append(closing, peer)
		}
	}
	r.mu.RUnlock()
	if keepMain {
		s.sharedTowerDeparted = true
		main.sharedTower, main.sharedTowerMain = nil, nil
	}
	if successor != nil {
		successor.mu.Lock()
		clock.retain(successor.towerBubble.sensorClock())
		successor.towerBubble.restoreSensorClock(clock)
		successor.mu.Unlock()
	}
	r.towerMu.Unlock()
	// Snapshot immutable generation bindings before releasing the lock. A late
	// close from this generation cannot retire a newly admitted world host.
	main.revokeTowerPeerDetails(context.Background(), a, oldDetailsMembers)
	if retired {
		main.revokeRoomPeerDetails(context.Background(), a)
	}
	for _, peer := range closing {
		if peer.conn != nil {
			_ = peer.conn.Close()
		}
	}
	slog.Info("shared Tower client departed", "client", main.id, "host_departed", hostGone, "closed_streams", len(closing))
}

// A fireteam follower joins the leader's world directly over P2P and does not
// perform public Director discovery. The host's C0c reservation is the admission
// evidence; C03 completes its nonce. Bind only an authenticated account's own
// selected character, and only a free slot reserved by a live world host.
func (s *Session) bindTowerFireteamGuest(ctx context.Context, req SelectedAccountRequest) error {
	if s.role != "activity" || s.server == nil || !s.server.SharedTower || s.server.Store == nil || s.server.Registry == nil || req.Kind != SAJoinRequest {
		return nil
	}
	_, data, ok := selectedAccountSchemaBody(req)
	if !ok || len(data) < 52 {
		return nil
	}
	_, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return err
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		return err
	}
	if binary.BigEndian.Uint64(data[36:44]) != characterKey {
		return nil
	}
	r := s.server.Registry
	r.towerMu.Lock()
	defer r.towerMu.Unlock()
	if s.sharedTower != nil {
		return nil
	}
	main := s.associatedMain()
	if main == nil || main.closed.Load() {
		return nil
	}
	for _, a := range r.towers {
		a.mu.Lock()
		if a.retired || a.world == nil || a.world.closed.Load() || a.host.closed.Load() || a.host.activityBuild() != main.activityBuild() || a.state.Counters[1] == nil {
			a.mu.Unlock()
			continue
		}
		for slot, g := range a.state.Slots {
			if slot >= worldPlayerLimit("tower") || *a.state.Counters[1]&(1<<slot) == 0 || len(g.Identity) != 40 || !bytes.Equal(g.Identity[:32], data[12:44]) {
				continue
			}
			occupied := false
			for peer, n := range a.streams {
				if n == slot && !peer.closed.Load() {
					occupied = true
				}
			}
			if occupied {
				continue
			}
			if main.sharedTower != nil && main.sharedTower != a {
				a.mu.Unlock()
				return fmt.Errorf("fireteam follower already belongs to another Tower")
			}
			if !a.members[main] && len(a.members) >= worldPlayerLimit("tower") {
				a.mu.Unlock()
				return fmt.Errorf("tower fireteam admission capacity exceeded")
			}
			a.members[main] = true
			main.sharedTower, main.sharedTowerMain = a, main
			s.sharedTower, s.sharedTowerMain = a, main
			a.mu.Unlock()
			slog.Info("Tower fireteam guest bound to reservation", "session", s.id, "host", a.world.id, "slot", slot)
			return nil
		}
		a.mu.Unlock()
	}
	return nil
}
