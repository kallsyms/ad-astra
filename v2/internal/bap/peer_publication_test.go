package bap

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

func newPeerPublicationSession(t *testing.T, registry *Registry, directory *worldhost.Directory, name string) *Session {
	t.Helper()
	ctx := context.Background()
	root, err := db.Open(ctx, filepath.Join(t.TempDir(), "peers.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	account, err := root.ResolveRPCNAccount(ctx, name, name, name)
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan", Race: "human", Gender: "masculine"})
	if err != nil {
		t.Fatal(err)
	}
	if directory == nil {
		directory = worldhost.NewDirectory(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	}
	s := &Session{id: name, role: "main", authenticatedAccountID: account.ID, server: &Server{Store: store, Registry: registry, WorldHosts: directory, RequireAuthentication: true}}
	_, _ = s.resourceActivity.selectActivity(venusIshtarActivity)
	registry.register(s)
	t.Cleanup(func() { registry.retirePeerPublication(account.ID) })
	return s
}

func liveTestPeer(id byte) worldwire.PeerRecord {
	return worldwire.PeerRecord{SecurityID: [8]byte{id}, SecurityKey: [16]byte{id}, Address: worldwire.PeerAddress{Private: worldwire.SockAddr{IP: [4]byte{10, 2, 3, id}, PortLE: 4567}}}
}

func TestPeerPublicationsSeparateWorldsAndCancelQueuedAdmissions(t *testing.T) {
	ctx := context.Background()
	registry := NewRegistry()
	directory := worldhost.NewDirectory(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	a := newPeerPublicationSession(t, registry, directory, "a")
	b := newPeerPublicationSession(t, registry, directory, "b")
	var queued []worldhost.PeerAdmission
	for i, s := range []*Session{a, b} {
		s.server.VenusPeerDial = func(ad worldhost.PeerAdmission) bool { queued = append(queued, ad); return true }
		if err := s.publishClientPeer(ctx, liveTestPeer(byte(i+1)).Marshal(), s.id); err != nil {
			t.Fatal(err)
		}
		s.notifyVenusPeerDial()
		s.notifyVenusPeerDial()
	}
	if len(queued) != 2 || queued[0].Host == queued[1].Host || queued[0].Host.Record.SecurityID == queued[1].Host.Record.SecurityID {
		t.Fatal("world owners or admission notifications collapsed")
	}
	old := queued[0]
	a.mu.Lock()
	_, _ = a.resourceActivity.selectActivity(marsExclusionZoneActivity)
	a.mu.Unlock()
	if err := a.publishClientPeer(ctx, liveTestPeer(3).Marshal(), "new"); err != nil {
		t.Fatal(err)
	}
	a.notifyVenusPeerDial()
	if old.Current() || !queued[1].Current() || !queued[2].Current() {
		t.Fatal("generation cancellation crossed worlds or retained obsolete queue entry")
	}
	if directory.Lookup(old.Host.Record.SecurityID) != nil || old.Host.Advertisement().State.AvailablePlayerSlots != 0 {
		t.Fatal("retired owner credentials/capacity remained published")
	}
	if queued[2].Host.Advertisement().State.Unknown08 != marsExclusionZoneActivity.ActivityHash {
		t.Fatal("reservation advertised stale activity")
	}
	// A new endpoint/key is a new admission even in the same selection.
	previous := queued[2]
	peer := liveTestPeer(3)
	peer.Address.Private.PortLE++
	peer.SecurityKey[1] = 7
	if err := a.publishClientPeer(ctx, peer.Marshal(), "reconnected"); err != nil {
		t.Fatal(err)
	}
	a.notifyVenusPeerDial()
	if previous.Current() || len(queued) != 4 || queued[3].PeerRecord != peer {
		t.Fatal("changed credentials retained old attempt")
	}
	registry.noteCharacterSelected(time.Now(), a.registryAccountID())
	if queued[3].Current() || !queued[1].Current() {
		t.Fatal("character selection failed to retire only its own admission")
	}
}

func TestPeerPublicationQueueFailureIsRetryable(t *testing.T) {
	s := newPeerPublicationSession(t, NewRegistry(), nil, "retry")
	if err := s.publishClientPeer(context.Background(), liveTestPeer(5).Marshal(), "current"); err != nil {
		t.Fatal(err)
	}
	accepted, calls := false, 0
	s.server.VenusPeerDial = func(worldhost.PeerAdmission) bool { calls++; return accepted }
	s.notifyVenusPeerDial()
	accepted = true
	s.notifyVenusPeerDial()
	s.notifyVenusPeerDial()
	if calls != 2 {
		t.Fatal("queue failure consumed notification", calls)
	}
}

func TestReservationSurvivesFirstAdmissionButRetiresOldDial(t *testing.T) {
	ctx := context.Background()
	s := newPeerPublicationSession(t, NewRegistry(), nil, "reservation-first")
	host, err := s.ownedPeerWorld(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var claims []worldhost.PeerAdmission
	s.server.VenusPeerDial = func(a worldhost.PeerAdmission) bool { claims = append(claims, a); return true }
	if err := s.publishClientPeer(ctx, liveTestPeer(9).Marshal(), "client"); err != nil {
		t.Fatal(err)
	}
	s.notifyVenusPeerDial()
	s.resourcePublishMu.Lock()
	s.mu.Lock()
	s.resourceActivity.admit(s.resourceActivity.Generation, 777, 888)
	s.mu.Unlock()
	s.refreshPeerAdmission(ctx)
	s.resourcePublishMu.Unlock()
	after, err := s.ownedPeerWorld(ctx)
	if err != nil || after != host {
		t.Fatal("first C03 invalidated already advertised host", err)
	}
	s.notifyVenusPeerDial()
	if len(claims) != 2 || claims[0].Current() || !claims[1].Current() {
		t.Fatal("old unbound claim survived or current claim missing")
	}
	ad := host.Advertisement()
	if ad.State.OccupiedPlayerSlots != 1 || ad.State.AvailablePlayerSlots != 2 {
		t.Fatal("admitted party did not refresh capacity")
	}
	s.resourcePublishMu.Lock()
	s.mu.Lock()
	s.resourceActivity.admit(s.resourceActivity.Generation, 777, 999)
	s.mu.Unlock()
	s.refreshPeerAdmission(ctx)
	s.resourcePublishMu.Unlock()
	s.notifyVenusPeerDial()
	if claims[1].Current() || len(claims) != 2 {
		t.Fatal("reconnect reused old publication")
	}
	if err := s.publishClientPeer(ctx, liveTestPeer(10).Marshal(), "reconnected"); err != nil {
		t.Fatal(err)
	}
	s.notifyVenusPeerDial()
	if len(claims) != 3 || !claims[2].Current() || claims[2].Host != host {
		t.Fatal("fresh reconnect publication failed")
	}
}

func TestAuthorityPeerPublicationUsesDecodedReferences(t *testing.T) {
	registry := NewRegistry()
	directory := worldhost.NewDirectory(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	main := newPeerPublicationSession(t, registry, directory, "authority-peer")
	peer := liveTestPeer(7)
	authority := worldAuthority{Current: &worldReference{Peer: &worldPeer{Record: peer.Marshal()}}, Requested: &worldReference{Peer: &worldPeer{Record: peer.Marshal()}}}
	if err := main.publishAuthorityPeer(context.Background(), authority); err != nil {
		t.Fatal(err)
	}
	got := registry.worldMissionClientPeerRecordSnapshot(main.registryAccountID())
	if string(got) != string(peer.Marshal()) {
		t.Fatal("decoded client peer was not published")
	}
	other := liveTestPeer(8)
	authority.Requested.Peer.Record = other.Marshal()
	if err := main.publishAuthorityPeer(context.Background(), authority); err != nil {
		t.Fatal(err)
	}
	if string(registry.worldMissionClientPeerRecordSnapshot(main.registryAccountID())) != string(got) {
		t.Fatal("mixed world references replaced local peer")
	}
}

func TestAuthorityPublicationAcceptsLiveJoinDescriptor(t *testing.T) {
	registry := NewRegistry()
	directory := worldhost.NewDirectory(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	main := newPeerPublicationSession(t, registry, directory, "descriptor")
	descriptor := worldwire.JoinDescriptor{Peer: liveTestPeer(91), Unknown3C: [18]byte{3, 7, 11}}
	authority := worldAuthority{Requested: &worldReference{Peer: &worldPeer{Record: descriptor.Marshal()}}}
	if err := main.publishAuthorityPeer(context.Background(), authority); err != nil {
		t.Fatal(err)
	}
	if string(registry.worldMissionClientPeerRecordSnapshot(main.registryAccountID())) != string(descriptor.Peer.Marshal()) {
		t.Fatal("descriptor transport identity changed")
	}
	for _, size := range []int{59, 61, 77, 79} {
		authority.Requested.Peer.Record = make([]byte, size)
		if err := main.publishAuthorityPeer(context.Background(), authority); err == nil {
			t.Fatalf("accepted malformed descriptor length %d", size)
		}
	}
}
