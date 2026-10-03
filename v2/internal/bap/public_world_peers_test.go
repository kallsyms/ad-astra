package bap

import (
	"context"
	"encoding/binary"
	"testing"

	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

func TestPublicPeerStagingRetainsTargetAgainstLateSource(t *testing.T) {
	for _, preloadFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "target-before-preload", true: "preload-before-target"}[preloadFirst], func(t *testing.T) {
			ctx := context.Background()
			registry := NewRegistry()
			directory := worldhost.NewDirectory(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
			main := newPeerPublicationSession(t, registry, directory, "world-peer-order")
			_, _ = main.resourceActivity.selectActivity(cosmodromePatrolActivity)
			primary, _ := admitGeneratedMissionForTest(t, main, "primary", cosmodromePatrolActivity)
			source, _ := admitGeneratedMissionForTest(t, main, "source", cosmodromePatrolActivity)
			reserved, err := main.ownedPeerWorld(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var queued []worldhost.PeerAdmission
			makeRef := func(index int32, session *Session, seed byte) *worldReference {
				descriptor := worldwire.JoinDescriptor{Peer: liveTestPeer(seed), Unknown3C: [18]byte{seed, 13, 37}}
				return &worldReference{bubbleReference: bubbleReference{Index: index, Ordinal: index, Kind: 1}, Peer: &worldPeer{Owner: binary.BigEndian.Uint64(session.serviceToken[:]), Record: descriptor.Marshal()}}
			}
			current := makeRef(56, source, 51)
			publish := func(session *Session, authority worldAuthority) {
				t.Helper()
				if err := session.publishAuthorityPeer(ctx, authority); err != nil {
					t.Fatal(err)
				}
				admission := registry.peerPublications[main.registryAccountID()].Admission
				if admission.Current() && (len(queued) == 0 || queued[len(queued)-1].Context != admission.Context) {
					queued = append(queued, admission)
				}
			}
			publish(primary, worldAuthority{Current: current})
			if len(queued) != 1 || queued[0].Host != reserved {
				t.Fatal("initial admission replaced reservation")
			}
			requested := &worldReference{bubbleReference: bubbleReference{Index: 48, Ordinal: 48, Kind: 1}}
			if preloadFirst {
				publish(primary, worldAuthority{Requested: requested})
			}
			target, _ := admitGeneratedMissionForTest(t, main, "target", cosmodromePatrolActivity, 0)
			targetRef := makeRef(48, target, 71)
			publish(target, worldAuthority{Requested: targetRef})
			if !preloadFirst {
				if len(queued) != 1 || !queued[0].Current() {
					t.Fatal("unselected target replaced current source")
				}
				publish(primary, worldAuthority{Requested: requested})
			}
			if len(queued) != 2 || queued[0].Current() || !queued[1].Current() || queued[1].Host != reserved {
				t.Fatal("target staging did not supersede only transport admission")
			}
			publish(primary, worldAuthority{Current: current, Requested: targetRef})
			publish(source, worldAuthority{Current: current})
			if len(queued) != 2 || !queued[1].Current() || queued[1].PeerRecord != liveTestPeer(71) {
				t.Fatal("late source replaced target")
			}
			source.closed.Store(true)
			source.retireOwnedPeerPublication()
			if !queued[1].Current() {
				t.Fatal("source close cancelled target")
			}
			target.closed.Store(true)
			target.retireOwnedPeerPublication()
			if queued[1].Current() {
				t.Fatal("closed target retained admission")
			}
			replacement, _ := admitGeneratedMissionForTest(t, main, "target-replacement", cosmodromePatrolActivity)
			publish(replacement, worldAuthority{Requested: makeRef(48, replacement, 91)})
			if len(queued) != 3 || !queued[2].Current() || queued[2].Host != reserved || queued[2].PeerRecord != liveTestPeer(91) {
				t.Fatal("replacement lost stable reservation or fresh descriptor")
			}
			_, _ = main.resourceActivity.selectActivity(venusIshtarActivity)
			if err := replacement.publishAuthorityPeer(ctx, worldAuthority{Current: makeRef(48, replacement, 91)}); err == nil {
				t.Fatal("stale selection republished")
			}
		})
	}
}
