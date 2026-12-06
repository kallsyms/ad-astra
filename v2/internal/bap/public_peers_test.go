package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestPublicPeerCacheKeepsCurrentSparseState(t *testing.T) {
	s := &Session{role: "main", server: &Server{SharedTower: true}}
	record := func(fields bapwire.SchemaFields) []byte {
		body, err := (bapwire.SchemaRecord{Schema: 0x80801810, Fields: fields}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	put := func(flags byte, sequence uint32, body []byte) {
		payload, err := (ResourceList{Parents: []ResourceParent{{Type: 2, Key: 11, Flags: flags, Sequence: sequence, Children: []ResourceChild{{Token: BAP7BTokenCompactActivity, Key: 12, Body: body}}}}}).MarshalPayload()
		if err != nil {
			t.Fatal(err)
		}
		if err = s.observePublicResources(payload); err != nil {
			t.Fatal(err)
		}
	}
	put(1, 0, record(bapwire.SchemaFields{0: {Scalar: 12}, 1: {Scalar: 0x8000}}))
	for i := range 1000 {
		put(0, uint32(i+1), record(bapwire.SchemaFields{2: {Scalar: uint64(i % 256)}}))
	}
	p := s.publicResources[publicResourceKey{2, 11}]
	if len(p.Children) != 1 || p.Sequence != 1000 {
		t.Fatal("retained update history", p)
	}
	fields, err := schemaFieldSpans(p.Children[0].Body, 0x80801810)
	if err != nil || fields[0].Value != 12 || fields[1].Value != 0x8000 || fields[2].Value != 999%256 {
		t.Fatal("sparse merge lost current fields", fields, err)
	}
	put(0, 1001, nil)
	if len(s.publicResources[publicResourceKey{2, 11}].Children) != 0 {
		t.Fatal("tombstone retained child")
	}
}

// Strike discovery resolves the remote online name, then requests its public
// pages. Returning the caller's account here makes remote character loading fail.
func TestStrikePublicPeerLookupAndResources(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	root, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "peers.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "rpcn", "remote", "Remote")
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
	caller := &Session{id: "caller", role: "main", localOnlineName: "Caller", server: &Server{Store: root, Registry: registry, SharedTower: true, authenticated: true}, outbound: make(chan outboundBatch, 1)}
	peer := &Session{id: "peer", role: "main", localOnlineName: "Remote", server: &Server{Store: view, Registry: registry, SharedTower: true}}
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
