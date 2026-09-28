package bap

import (
	"encoding/binary"
	"testing"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func TestPublicMembershipRequiresLiveServiceAndPreservesDescriptor(t *testing.T) {
	main, world := admittedPublicWorldForTest(t, cosmodromePatrolActivity)
	descriptor := worldwire.JoinDescriptor{Peer: liveTestPeer(41), Unknown3C: [18]byte{19, 23, 29}}
	reference := &worldReference{bubbleReference: bubbleReference{Index: 48, Kind: 1}, Peer: &worldPeer{Owner: binary.BigEndian.Uint64(world.serviceToken[:]), Record: descriptor.Marshal()}}
	authority := worldAuthority{Requested: reference}
	if err := world.validatePublicWorldReferences(world.selectedCore, authority); err != nil {
		t.Fatal(err)
	}
	world.selectedCore.Membership.Members = []bubbleMember{{Index: 48}}
	world.selectedCore.Membership.Slots[0].Authority = &authority
	var delta towerMembership
	if err := world.projectPublicMemberPeers(world.selectedCore, &delta); err != nil {
		t.Fatal(err)
	}
	if len(delta.Members) != 1 || string(delta.Members[0].Name) != string(descriptor.Marshal()) || delta.Members[0].Tail != reference.Peer.Owner || delta.Members[0].Kind != 1 {
		t.Fatal("live descriptor or owner lost")
	}
	token := reference.Peer.Owner
	reference.Peer.Owner ^= uint64(1) << 48
	if err := world.validatePublicWorldReferences(world.selectedCore, authority); err == nil {
		t.Fatal("foreign service owner accepted")
	}
	reference.Peer.Owner = token
	reference.Peer.Record = descriptor.Marshal()[:77]
	if err := world.validatePublicWorldReferences(world.selectedCore, authority); err == nil {
		t.Fatal("malformed descriptor accepted")
	}
	reference.Peer.Record = descriptor.Marshal()
	world.closed.Store(true)
	if err := world.validatePublicWorldReferences(world.selectedCore, authority); err == nil {
		t.Fatal("closed owner accepted")
	}
	world.closed.Store(false)
	main.resourceActivity.Generation++
	// A stale service cannot reach membership projection through the serving path.
	req := NewSelectedAccountRequest(world.serviceToken, SAClientAuthoritativeDataUpdate, nil, 0)
	if unlock, err := world.lockDestinationAdmission(req); err == nil {
		unlock()
		t.Fatal("stale selection accepted")
	}
}
