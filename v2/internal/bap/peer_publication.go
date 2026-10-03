package bap

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

// The scope includes the authenticated investment stream as well as its
// selection generation. A reconnect never inherits another stream's dial.
type peerPublicationScope struct {
	AccountID, CharacterID, MainSessionID  string
	Generation, ServiceToken, ConnectionID uint64
	Selection                              DirectorSelection
}

type peerPublication struct {
	Scope     peerPublicationScope
	Owner     *worldhost.Owner
	Admission worldhost.PeerAdmission
	cancel    context.CancelFunc
	Notified  bool
}

func (p *peerPublication) retire() {
	if p.cancel != nil {
		p.cancel()
	}
	p.Owner.Retire()
}

func (r *Registry) retirePeerPublication(account string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if p := r.peerPublications[account]; p != nil {
		p.retire()
		delete(r.peerPublications, account)
	}
}

// Caller serializes with main.resourcePublishMu. DB selection supplies the
// character identity; request payloads cannot choose a different account.
func (s *Session) peerScope(ctx context.Context, main *Session) (peerPublicationScope, error) {
	if main == nil || s.server == nil || s.server.Store == nil {
		return peerPublicationScope{}, fmt.Errorf("peer publication requires an owned investment session")
	}
	account, character, err := s.server.selectedAccount(ctx)
	if err != nil {
		return peerPublicationScope{}, err
	}
	if account.ID == "" || character.ID == "" || account.ID != s.registryAccountID() || account.ID != main.registryAccountID() {
		return peerPublicationScope{}, fmt.Errorf("peer publication account ownership mismatch")
	}
	main.mu.Lock()
	state := main.resourceActivity
	main.mu.Unlock()
	if state.Generation == 0 || state.Selection == (DirectorSelection{}) || main.closed.Load() {
		return peerPublicationScope{}, fmt.Errorf("peer publication has no current activity")
	}
	if s != main {
		s.mu.Lock()
		join, generation := s.resourceJoin, s.resourceJoinGeneration
		s.mu.Unlock()
		if join == nil || generation != state.Generation || s.closed.Load() {
			return peerPublicationScope{}, fmt.Errorf("peer publication from retired activity stream")
		}
		if err := s.validateActivityServiceLease(*join); err != nil {
			return peerPublicationScope{}, err
		}
		accountKey, aerr := parseHexUint64(account.ParentKeyHex)
		characterKey, cerr := parseHexUint64(character.RuntimeKeyHex)
		if aerr != nil || cerr != nil || join.Identity.AccountKey != accountKey || join.Identity.CharacterKey != characterKey {
			return peerPublicationScope{}, fmt.Errorf("peer publication join ownership mismatch")
		}
	}
	return peerPublicationScope{AccountID: account.ID, CharacterID: character.ID, MainSessionID: main.id, Generation: state.Generation, ServiceToken: state.AdmissionToken, ConnectionID: state.AdmissionConnection, Selection: state.Selection}, nil
}

// Caller holds Registry.mu. Each publication is a separate world, even when
// worlds share a physical UDP endpoint. Capacity is current server policy.
func (r *Registry) peerPublicationLocked(scope peerPublicationScope, directory *worldhost.Directory) (*peerPublication, error) {
	if directory == nil {
		return nil, fmt.Errorf("peer world listener unavailable")
	}
	if r.peerPublications == nil {
		r.peerPublications = map[string]*peerPublication{}
	}
	if p := r.peerPublications[scope.AccountID]; p != nil {
		if p.Scope == scope {
			return p, nil
		}
		previous := p.Scope
		previous.ServiceToken, previous.ConnectionID = scope.ServiceToken, scope.ConnectionID
		if previous == scope {
			// Director can advertise before primary C03 supplies service credentials.
			// Bind that first admission without changing already advertised host keys.
			old := p.Admission
			if p.cancel != nil {
				p.cancel()
			}
			initialBinding := p.Scope.ServiceToken == 0 && p.Scope.ConnectionID == 0
			p.Scope, p.Notified = scope, false
			p.Admission = worldhost.PeerAdmission{}
			if initialBinding && old.Context != nil {
				admissionContext, cancel := context.WithCancel(p.Owner.Context)
				old.Context = admissionContext
				p.Admission, p.cancel = old, cancel
			}
			if err := p.publishCapacity(); err != nil {
				return nil, err
			}
			return p, nil
		}
		p.retire()
		delete(r.peerPublications, scope.AccountID)
	}
	owner, err := directory.NewOwner()
	if err != nil {
		return nil, err
	}
	p := &peerPublication{Scope: scope, Owner: owner}
	r.peerPublications[scope.AccountID] = p
	if err := p.publishCapacity(); err != nil {
		p.retire()
		delete(r.peerPublications, scope.AccountID)
		return nil, err
	}
	return p, nil
}

func (p *peerPublication) publishCapacity() error {
	// Solo destination worlds admit the owned client as a party of one. Native
	// advertisement players describe players local to the host, so remain empty
	// on this headless server. The admitted remote party still consumes capacity.
	ad, err := peerprofile.EmptyAdvertisement(p.Scope.Selection.ActivityHash, 3, 3)
	if err != nil {
		return err
	}
	var parties []uint8
	if p.Scope.ServiceToken != 0 {
		parties = []uint8{1}
	}
	capacity, err := peerprofile.UnpartitionedCapacity(3, 3, parties)
	if err != nil {
		return err
	}
	ad.State.PartySizeCounts = capacity.PartySizeCounts
	ad.State.OccupiedPlayerSlots = capacity.OccupiedPlayerSlots
	ad.State.AvailablePlayerSlots = capacity.AvailablePlayerSlots
	ad.State.JoinCapacityByPartySize = capacity.JoinCapacityByPartySize
	return p.Owner.Identity.PublishAdvertisement(ad)
}

func (s *Session) publishClientPeer(ctx context.Context, record []byte, name string) error {
	peer, err := worldwire.ParsePeerRecord(record)
	if err != nil {
		return err
	}
	main := s.associatedMain()
	if main == nil {
		return fmt.Errorf("client peer has no investment owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	scope, err := s.peerScope(ctx, main)
	if err != nil {
		return err
	}
	return s.publishOwnedClientPeer(scope, peer, name)
}

func validateClientPeer(peer worldwire.PeerRecord) error {
	if (peer.Address.Private.IP == ([4]byte{}) || peer.Address.Private.PortLE == 0) && (peer.Address.Public.IP == ([4]byte{}) || peer.Address.Public.PortLE == 0) {
		return fmt.Errorf("client peer has no endpoint")
	}
	if peer.SecurityID == ([8]byte{}) || peer.SecurityKey == ([16]byte{}) {
		return fmt.Errorf("client peer has empty credentials")
	}
	return nil
}

// Caller holds the investment publication lock, including world-reference choice.
func (s *Session) publishOwnedClientPeer(scope peerPublicationScope, peer worldwire.PeerRecord, name string) error {
	if err := validateClientPeer(peer); err != nil {
		return err
	}
	r := s.server.Registry
	r.mu.Lock()
	defer r.mu.Unlock()
	p, err := r.peerPublicationLocked(scope, s.server.WorldHosts)
	if err != nil {
		return err
	}
	if p.Admission.Current() && p.Admission.PeerRecord == peer {
		p.Admission.PeerName = name
		return nil
	}
	if p.cancel != nil {
		p.cancel()
	}
	admissionContext, cancel := context.WithCancel(p.Owner.Context)
	p.Admission = worldhost.PeerAdmission{Context: admissionContext, Host: p.Owner.Identity, PeerRecord: peer, PeerName: name}
	p.cancel, p.Notified = cancel, false
	return nil
}

func (s *Session) notifyVenusPeerDial() {
	if s == nil || s.server == nil || s.server.Registry == nil || s.server.VenusPeerDial == nil {
		return
	}
	main := s.associatedMain()
	if main == nil {
		return
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	scope, err := s.peerScope(context.Background(), main)
	if err != nil {
		return
	}
	r := s.server.Registry
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.peerPublications[scope.AccountID]
	if p == nil || p.Scope != scope || p.Notified || !p.Admission.Current() {
		return
	}
	// The callback only queues; a full queue leaves the same admission retryable.
	p.Notified = s.server.VenusPeerDial(p.Admission)
	if p.Notified {
		slog.Info("published current peer dial", "session_id", s.id, "generation", scope.Generation, "security_id", fmt.Sprintf("%x", p.Admission.PeerRecord.SecurityID))
	}
}

func (s *Session) ownedPeerWorld(ctx context.Context) (*worldhost.Identity, error) {
	main := s.associatedMain()
	if main == nil {
		return nil, fmt.Errorf("peer reservation has no investment owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	scope, err := s.peerScope(ctx, main)
	if err != nil {
		return nil, err
	}
	r := s.server.Registry
	r.mu.Lock()
	defer r.mu.Unlock()
	p, err := r.peerPublicationLocked(scope, s.server.WorldHosts)
	if err != nil {
		return nil, err
	}
	if err := p.publishCapacity(); err != nil {
		return nil, err
	}
	return p.Owner.Identity, nil
}

func (r *Registry) worldMissionClientPeerRecordSnapshot(account ...string) []byte {
	if r == nil || len(account) != 1 {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	p := r.peerPublications[account[0]]
	if p == nil || !p.Admission.Current() {
		return nil
	}
	return p.Admission.PeerRecord.Marshal()
}

// Admission identity may become available after Director reservation. Keep the
// world owner stable while cancelling claims tied to the previous admission.
func (s *Session) refreshPeerAdmission(ctx context.Context) {
	if s.server == nil || s.server.Registry == nil {
		return
	}
	scope, err := s.peerScope(ctx, s)
	if err != nil {
		return
	}
	r := s.server.Registry
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.peerPublications[scope.AccountID] == nil {
		return
	}
	if _, err := r.peerPublicationLocked(scope, s.server.WorldHosts); err != nil {
		slog.Warn("peer admission refresh failed", "err", err)
	}
}

func (s *Session) retireOwnedPeerPublication() {
	s.retireOwnedPeerPublicationIfOwned(nil, 0)
}

func (s *Session) retireOwnedPeerPublicationIfOwned(expected *selectedAccountCore, expectedGeneration uint64) {
	if s == nil || s.server == nil || s.server.Registry == nil {
		return
	}
	main := s.associatedMain()
	if main == nil {
		return
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	s.mu.Lock()
	if expected != nil && (s.selectedCore != expected || s.resourceJoinGeneration != expectedGeneration) {
		s.mu.Unlock()
		return
	}
	role, generation, join := s.resourceJoinRole, s.resourceJoinGeneration, s.resourceJoin
	s.mu.Unlock()
	if s != main && role != SelectedAccountPrimaryStream {
		if join != nil {
			s.retirePublicPeerSource(main, generation, join.ServiceToken)
		}
		return
	}
	main.mu.Lock()
	current := main.resourceActivity.Generation
	main.mu.Unlock()
	if s != main && generation != current {
		return
	}
	r := s.server.Registry
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.peerPublications[s.registryAccountID()]
	if p == nil || p.Scope.MainSessionID != main.id {
		return
	}
	if s != main {
		if join == nil || p.Scope.ServiceToken != join.ServiceToken || p.Scope.ConnectionID != join.Identity.ConnectionIdentity {
			return
		}
	}
	p.retire()
	delete(r.peerPublications, s.registryAccountID())
}

// References are decoded by 80800c56, never found by a byte-pattern scan.
// A single update can repeat the same peer in current/requested references;
// different peers cannot be treated as one local transport admission.
func (s *Session) publishAuthorityPeer(ctx context.Context, authority worldAuthority) error {
	if handled, err := s.publishGeneratedWorldPeer(ctx, authority); handled || err != nil {
		if err == nil {
			s.notifyVenusPeerDial()
		}
		return err
	}
	var record []byte
	for _, ref := range []*worldReference{authority.Current, authority.Requested} {
		if ref == nil || ref.Peer == nil || len(ref.Peer.Record) == 0 {
			continue
		}
		candidate := ref.Peer.Record
		if len(candidate) == 78 {
			descriptor, err := worldwire.ParseJoinDescriptor(candidate)
			if err != nil {
				return err
			}
			candidate = descriptor.Peer.Marshal()
		}
		if record != nil && !bytes.Equal(record, candidate) {
			return nil // A handoff can describe two worlds; neither is uniquely local.
		}
		record = candidate
	}
	if record == nil || s.server == nil || s.server.Store == nil || s.server.WorldHosts == nil {
		return nil
	}
	if err := s.publishClientPeer(ctx, record, s.directorPeerNameSnapshot()); err != nil {
		return err
	}
	s.notifyVenusPeerDial()
	return nil
}
