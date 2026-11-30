package bap

import (
	"context"
	"encoding/binary"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

// Primary references choose the world transport; auxiliary references supply
// its current descriptor. Selection generation alone does not distinguish a
// late source-world report from the target being staged in that selection.
// Owned by the investment's resourcePublishMu.
type publicPeerSelection struct {
	Generation         uint64
	Current, Requested *bubbleReference
	References         map[bubbleReference]publicPeerReference
	Sources            map[uint64]publicPeerSource
}
type publicPeerSource struct {
	Current, Requested *bubbleReference
}

// Keep sparse descriptors only while a live stream still names their exact
// reference. Each admitted source owns at most its Current and Requested;
// this preserves target-before-primary staging without retaining travel history.
func (state *publicPeerSelection) retainLiveReferences(live func(uint64) bool) {
	needed := map[bubbleReference]bool{}
	for token, source := range state.Sources {
		if !live(token) {
			delete(state.Sources, token)
			continue
		}
		for _, reference := range []*bubbleReference{source.Current, source.Requested} {
			if reference != nil && reference.Index >= 0 {
				needed[*reference] = true
			}
		}
	}
	for key := range state.References {
		if !needed[key] {
			delete(state.References, key)
		}
	}
}

type publicPeerReference struct {
	Descriptor                  worldwire.JoinDescriptor
	OriginService, OwnerService uint64
}

func (s *Session) publishGeneratedWorldPeer(ctx context.Context, authority worldAuthority) (bool, error) {
	s.mu.Lock()
	core := s.selectedCore
	generated := core != nil && core.Catalog != ""
	s.mu.Unlock()
	if !generated || s.server == nil || s.server.Store == nil || s.server.WorldHosts == nil {
		return false, nil
	}
	main := s.associatedMain()
	if main == nil {
		return true, fmt.Errorf("world peer publication lost investment owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	scope, err := s.peerScope(ctx, main)
	if err != nil {
		return true, err
	}
	s.mu.Lock()
	stillCurrent := s.selectedCore == core
	var role SelectedAccountStreamRole
	var origin uint64
	if stillCurrent {
		role, origin = core.Role, core.Join.ServiceToken
	}
	s.mu.Unlock()
	if !stillCurrent {
		return true, fmt.Errorf("world peer admission replaced")
	}
	if err := s.validatePublicWorldReferences(core, authority); err != nil {
		return true, err
	}
	state := &main.publicPeers
	if state.Generation != scope.Generation {
		*state = publicPeerSelection{Generation: scope.Generation, References: map[bubbleReference]publicPeerReference{}}
	}
	if state.Sources == nil {
		state.Sources = map[uint64]publicPeerSource{}
	}
	live := func(token uint64) bool {
		if s.liveMissionGroupWorldService(token) {
			return true
		}
		main.mu.Lock()
		defer main.mu.Unlock()
		for _, lease := range main.activityServiceLeases {
			if lease.Generation == scope.Generation && binary.BigEndian.Uint64(lease.Token[:]) == token && !lease.Session.closed.Load() {
				return true
			}
		}
		return false
	}
	source := state.Sources[origin]
	if authority.Current != nil {
		current := authority.Current.bubbleReference
		source.Current = &current
	}
	if authority.Requested != nil {
		requested := authority.Requested.bubbleReference
		source.Requested = &requested
	}
	state.Sources[origin] = source
	for _, reference := range []*worldReference{authority.Current, authority.Requested} {
		if reference == nil || reference.Index < 0 || reference.Peer == nil || len(reference.Peer.Record) == 0 {
			continue
		}
		descriptor, err := worldwire.ParseJoinDescriptor(reference.Peer.Record)
		if err != nil {
			return true, err
		}
		key := reference.bubbleReference
		previous, exists := state.References[key]
		// An unowned preparation description cannot replace the descriptor already
		// confirmed for a live auxiliary. A replacement must name its fresh lease.
		if exists && previous.OwnerService != 0 && reference.Peer.Owner == 0 && live(previous.OwnerService) {
			continue
		}
		state.References[key] = publicPeerReference{Descriptor: descriptor, OriginService: origin, OwnerService: reference.Peer.Owner}
	}
	if role == SelectedAccountPrimaryStream {
		if authority.Current != nil {
			reference := authority.Current.bubbleReference
			state.Current = &reference
		}
		if authority.Requested != nil {
			reference := authority.Requested.bubbleReference
			state.Requested = &reference
		}
	}
	state.retainLiveReferences(live)
	preferred := state.Current
	if state.Requested != nil && state.Requested.Index >= 0 {
		preferred = state.Requested
	}
	if preferred == nil || preferred.Index < 0 {
		return true, nil
	}
	reference, exists := state.References[*preferred]
	if !exists {
		return true, nil
	} // Keep the source transport until target is described.
	owner := reference.OwnerService
	if owner == 0 {
		owner = reference.OriginService
	}
	if !live(owner) {
		return true, nil
	}
	return true, s.publishOwnedClientPeer(scope, reference.Descriptor.Peer, s.directorPeerNameSnapshot())
}

// The selected auxiliary can invalidate an outstanding dial without retiring
// the stable reservation owner. Closing an old source leaves a staged target
// admission intact. Caller holds the investment publication lock.
func (s *Session) retirePublicPeerSource(main *Session, generation, token uint64) {
	state := &main.publicPeers
	if state.Generation != generation {
		return
	}
	defer func() {
		delete(state.Sources, token)
		state.retainLiveReferences(func(uint64) bool { return true })
	}()
	preferred := state.Current
	if state.Requested != nil && state.Requested.Index >= 0 {
		preferred = state.Requested
	}
	if preferred == nil {
		return
	}
	reference, exists := state.References[*preferred]
	if !exists {
		return
	}
	owner := reference.OwnerService
	if owner == 0 {
		owner = reference.OriginService
	}
	if owner != token {
		return
	}
	r := s.server.Registry
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.peerPublications[s.registryAccountID()]
	if p == nil || p.Scope.Generation != generation || p.Scope.MainSessionID != main.id {
		return
	}
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.Admission = worldhost.PeerAdmission{}
}
