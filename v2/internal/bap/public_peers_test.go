package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestPublicPeerCacheKeepsSnapshotAndSparseUpdates(t *testing.T) {
	for name, server := range map[string]*Server{"tower": {SharedTower: true}, "strike": {ExperimentalStrikePeers: true}} {
		t.Run(name, func(t *testing.T) {
			s := &Session{role: "main", server: server}
			put := func(parents ...ResourceParent) {
				t.Helper()
				payload, err := (ResourceList{Parents: parents}).MarshalPayload()
				if err != nil {
					t.Fatal(err)
				}
				s.observePublicResources(payload)
			}
			put(ResourceParent{Type: 0, Key: 11, Sequence: 5, Flags: 1, Children: []ResourceChild{{Token: 1, Key: 12, Body: []byte{1, 2}}}},
				ResourceParent{Type: 4, Key: 11, Flags: 1, Children: []ResourceChild{{Token: BAP7BTokenRuntimeItem, Key: 13, Body: []byte{9}}}})
			put(ResourceParent{Type: 0, Key: 11, Sequence: 6, Children: []ResourceChild{{Token: 1, Key: 12, Body: []byte{3}}}})
			p := s.publicResources[publicResourceKey{0, 11}]
			if len(s.publicResources) != 1 || p.Sequence != 6 || p.Flags != 1 || len(p.Children) != 2 || p.Children[0].Body[0] != 1 || p.Children[1].Body[0] != 3 {
				t.Fatal("lost base/delta order or leaked private page", s.publicResources)
			}
			put(ResourceParent{Type: 0, Key: 11, Sequence: 7, Flags: 1, Children: []ResourceChild{{Token: 1, Key: 14, Body: []byte{4}}}})
			p = s.publicResources[publicResourceKey{0, 11}]
			if len(p.Children) != 1 || p.Children[0].Key != 14 {
				t.Fatal("new full snapshot retained obsolete character")
			}

		})
	}
}

// Strike discovery resolves the remote online name, then requests its public
// pages. Returning the caller's account here makes remote character loading fail.
func TestStrikePublicPeerLookupAndResources(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	root, err := db.Open(ctx, filepath.Join(t.TempDir(), "peers.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveRPCNAccount(ctx, "rpcn", "remote", "Remote")
	if err != nil {
		t.Fatal(err)
	}
	view, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := view.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan"}); err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewRegistry()
	caller := &Session{id: "caller", role: "main", localOnlineName: "Caller", server: &Server{Store: root, Registry: registry, ExperimentalStrikePeers: true, RequireAuthentication: true}, outbound: make(chan outboundBatch, 1)}
	peer := &Session{id: "peer", role: "main", localOnlineName: "Remote", server: &Server{Store: view, Registry: registry, ExperimentalStrikePeers: true}}
	registry.register(caller)
	registry.register(peer)
	request := make([]byte, 40)
	binary.BigEndian.PutUint16(request, 1)
	copy(request[4:], "Remote")
	handled, err := caller.handleLocalIdentityLookup(ctx, Plaintext{Payload: request})
	if err != nil || !handled {
		t.Fatalf("lookup handled=%v err=%v", handled, err)
	}
	response := (<-caller.outbound).messages[0]
	if response.msgID != MsgIdentityLookupStatus || binary.BigEndian.Uint64(response.payload[len(response.payload)-8:]) != key {
		t.Fatal("remote identity resolved to another account")
	}
	// A friend lookup must not claim the caller's identity, even if a harness
	// omitted its configured name. Destiny sends this lookup before self at login.
	caller.localOnlineName = ""
	handled, err = caller.handleLocalIdentityLookup(ctx, Plaintext{Payload: request})
	if err != nil || !handled {
		t.Fatalf("initial friend lookup handled=%v err=%v", handled, err)
	}
	response = (<-caller.outbound).messages[0]
	if caller.localOnlineName != "" || binary.BigEndian.Uint64(response.payload[len(response.payload)-8:]) != key {
		t.Fatal("friend lookup claimed caller identity")
	}
	public := ResourceParent{Type: 0, Key: key, Flags: 1, Sequence: 7, Children: []ResourceChild{{Token: 1, Key: 33, Body: []byte{1, 2}}}}
	payload, err := (ResourceList{Parents: []ResourceParent{public}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	peer.observePublicResources(payload)
	other, err := (ResourceList{Parents: []ResourceParent{{Type: 0, Key: 0x400000000547910e, Flags: 1, Sequence: 12, Children: []ResourceChild{{Token: 1, Key: 44, Body: []byte{9}}}}}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	peer.observePublicResources(other)
	gate := make([]byte, 9)
	binary.BigEndian.PutUint64(gate[1:], key)
	peer.outbound = make(chan outboundBatch, 1)
	peer.ackGateResourcePending = true
	// Both a friend's initial subscription and our own re-subscription after
	// leaving a fireteam require the full public snapshot.
	for _, recipient := range []*Session{caller, peer} {
		done := make(chan error, 1)
		go func() {
			handled, err := recipient.sendPublicPeerResources(ctx, Plaintext{Payload: gate})
			if !handled && err == nil {
				err = fmt.Errorf("peer request unhandled")
			}
			done <- err
		}()
		select {
		case batch := <-recipient.outbound:
			batch.done <- nil
			message := batch.messages[0]
			if !message.publicPeerResource || !bytes.Equal(message.payload, payload) {
				t.Fatal("peer public snapshot was reprojected to caller")
			}
		case <-ctx.Done():
			t.Fatal("missing peer public data")
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if peer.ackGateSeen != 1 {
		t.Fatal("self cache hit bypassed initial loading acknowledgement")
	}
	peer.ackGateResourcePending = false
	peer.publicJoinState = []byte{0} // valid sparse 808018db
	public.Type = ResourceParentCompactActivity
	payload, err = (ResourceList{Parents: []ResourceParent{public}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	peer.observePublicResources(payload)
	gate[0] = byte(ResourceParentCompactActivity)
	for _, recipient := range []*Session{caller, peer} {
		done := make(chan error, 1)
		go func() {
			_, err := recipient.sendPublicPeerResources(ctx, Plaintext{Payload: gate})
			done <- err
		}()
		select {
		case batch := <-recipient.outbound:
			batch.done <- nil
			list, err := ParseResourceListPayload(batch.messages[0].payload)
			if err != nil {
				t.Fatal(err)
			}
			children := list.Parents[0].Children
			if recipient == caller {
				_, character, err := view.SelectedAccount(ctx)
				if err != nil {
					t.Fatal(err)
				}
				characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
				if len(children) != 2 || children[1].Token != BAP7BTokenCompactActivity || children[1].Key != characterKey {
					t.Fatal("remote page omitted or misattributed live joinability")
				}
			} else if !bytes.Equal(batch.messages[0].payload, payload) {
				t.Fatal("public joinability changed self loading state")
			}
		case <-ctx.Done():
			t.Fatal("missing compact page")
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	// A nearby client subscribes before the leader changes privacy. The next
	// participation report must update that existing page without reopening UI.
	reportPrivacy := func(privacy uint64) []byte {
		var w SchemaBitWriter
		w.WriteBit(false)
		w.WriteBit(true)
		w.WriteBit(true)
		w.WriteBit(true)
		w.WriteUint(133, 8)
		w.WriteUint(133, 8)
		w.WriteUint(privacy, 3)
		w.WriteUint(0, 5)
		w.WriteUint(0, 6)
		return w.Bytes()
	}
	for i, privacy := range []uint64{1, 2, 1} {
		if err := peer.observeFireteamTarget(ctx, reportPrivacy(privacy)); err != nil {
			t.Fatal(err)
		}
		select {
		case batch := <-caller.outbound:
			list, err := ParseResourceListPayload(batch.messages[0].payload)
			if err != nil {
				t.Fatal(err)
			}
			p := list.Parents[0]
			if p.Type != ResourceParentCompactActivity || p.Key != key || p.Sequence != uint32(8+i) || p.Flags != 0 || len(p.Children) != 1 || !batch.messages[0].publicPeerResource {
				t.Fatal("live privacy lost account, sequence, or sparse page semantics", p)
			}
			r := newBubbleReader(p.Children[0].Body)
			if r.u(4) != 0 || !r.bit() || !r.bit() || r.u(8) != 133 || r.u(8) != 133 || r.u(3) != privacy {
				t.Fatal("wrong live privacy")
			}
		case <-ctx.Done():
			t.Fatal("privacy update did not reach existing subscriber")
		}
	}
	if err := peer.observeFireteamTarget(ctx, reportPrivacy(1)); err != nil {
		t.Fatal(err)
	}
	if len(caller.outbound) != 0 || len(peer.outbound) != 0 {
		t.Fatal("unchanged report or self public state was pushed")
	}
	caller.unsubscribePublicPeer(gate)
	if err := peer.observeFireteamTarget(ctx, reportPrivacy(2)); err != nil {
		t.Fatal(err)
	}
	if len(caller.outbound) != 0 {
		t.Fatal("unsubscribed peer received privacy state")
	}
	gate[0] = 4
	if handled, err := caller.sendPublicPeerResources(ctx, Plaintext{Payload: gate}); handled || err != nil {
		t.Fatal("private inventory entered public peer path")
	}
}
