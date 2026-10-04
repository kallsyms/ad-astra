package bap

import (
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func TestPublicPeerDescriptorsRetainLiveReferencesWithoutHistory(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "peer-lifetime")
	_, _ = main.resourceActivity.selectActivity(cosmodromePatrolActivity)
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", cosmodromePatrolActivity)
	source, _ := admitGeneratedMissionForTest(t, main, "source", cosmodromePatrolActivity)
	startupDeliveryWriter(t, primary)
	t.Cleanup(func() { primary.mu.Lock(); primary.selectedCore.Publication.stop(); primary.mu.Unlock() })
	for hash := uint32(0); hash < 128; hash++ {
		ref := &worldReference{bubbleReference: bubbleReference{Index: 56, Ordinal: 56, Hash: hash, Kind: 1}, Peer: &worldPeer{
			Owner: binary.BigEndian.Uint64(source.serviceToken[:]), Record: (worldwire.JoinDescriptor{Peer: liveTestPeer(7)}).Marshal(),
		}}
		var w SchemaBitWriter
		w.WriteBit(true)
		writeWorldDelta(&w, worldAuthority{Current: ref})
		if handled, err := primary.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(primary.serviceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0)); !handled || err != nil {
			t.Fatal("admitted reference rejected", handled, err)
		}
		if len(main.publicPeers.References) != 1 || main.publicPeers.Current.Hash != hash {
			t.Fatal("descriptor history retained or newest reference lost", len(main.publicPeers.References))
		}
	}
	// Clearing the last reference retires its descriptor within this selection.
	if err := primary.publishAuthorityPeer(ctx, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: -1}}}); err != nil {
		t.Fatal(err)
	}
	if len(main.publicPeers.References) != 0 {
		t.Fatal("withdrawn descriptor survived without any live reference")
	}
}
