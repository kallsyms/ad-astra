package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
)

// The local harness binds transport addresses to accounts. Its first single
// name lookup is the client's own online identity; subsequent lookups can be
// batches of peers (retail Sept11 frame589 has two 36-byte entries).
func (s *Session) handleLocalIdentityLookup(ctx context.Context, plain Plaintext) (bool, error) {
	if s.server == nil || (!s.server.SharedTower && !s.server.ExperimentalStrikePeers) || (len(s.server.LocalAccountBindings) == 0 && !s.server.RequireAuthentication) {
		return false, nil
	}
	p := plain.Payload
	if len(p) < 4 {
		return true, fmt.Errorf("short identity lookup")
	}
	n := int(binary.BigEndian.Uint16(p[:2]))
	if n < 1 || n > 7 || len(p) != 4+36*n {
		return true, fmt.Errorf("invalid identity lookup count")
	}
	names := make([]string, n)
	for i := range names {
		names[i] = string(bytes.TrimRight(p[4+36*i:20+36*i], "\x00"))
	}
	s.mu.Lock()
	if s.localOnlineName == "" && n == 1 {
		s.localOnlineName = names[0]
	}
	s.mu.Unlock()
	keys := make([]uint64, n)
	for i, name := range names {
		for _, peer := range s.server.Registry.sessionsForRole("main") {
			peer.mu.Lock()
			match := peer.localOnlineName == name
			peer.mu.Unlock()
			if !match {
				continue
			}
			account, _, err := peer.server.Store.SelectedAccount(ctx)
			if err != nil {
				return true, err
			}
			keys[i], err = parseHexUint64(account.ParentKeyHex)
			if err != nil {
				return true, err
			}
			break
		}
	}
	return true, s.sendEncrypted(ctx, MsgIdentityLookupStatus, plain.Context, NewIdentityLookupStatus(p, keys...).Marshal())
}

type publicResourceKey struct {
	Type    uint32
	Account uint64
}

// These pages are the public account/character views requested by C0c types
// 0 and 2. Keep a full snapshot followed by its sparse child updates, in wire
// order; replacing a sparse body would erase fields absent from that delta.
// Private inventory page4 and roster page3 must never enter this cache.
func (s *Session) observePublicResources(payload []byte) {
	if s.server == nil || (!s.server.SharedTower && !s.server.ExperimentalStrikePeers) || s.role != "main" {
		return
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.publicResources == nil {
		s.publicResources = map[publicResourceKey]ResourceParent{}
	}
	for _, p := range list.Parents {
		if p.Type != ResourceParentWorld && p.Type != ResourceParentCompactActivity {
			continue
		}
		key := publicResourceKey{p.Type, p.Key}
		old, ok := s.publicResources[key]
		if p.Flags&1 != 0 {
			s.publicResources[key] = p
			continue
		}
		if !ok || old.Key != p.Key {
			continue
		}
		old.Sequence = p.Sequence
		old.Children = append(old.Children, p.Children...)
		s.publicResources[key] = old
	}
}

func (s *Session) sendPublicPeerResources(ctx context.Context, plain Plaintext) (bool, error) {
	if s.server == nil || (!s.server.SharedTower && !s.server.ExperimentalStrikePeers) || s.role != "main" || len(plain.Payload) != 9 {
		return false, nil
	}
	typ, key := uint32(plain.Payload[0]), binary.BigEndian.Uint64(plain.Payload[1:])
	if typ != 0 && typ != 2 {
		return false, nil
	}
	for _, peer := range s.server.Registry.sessionsForRole("main") {
		if peer == s {
			continue
		}
		// Bootstrap fixtures can also contain public pages for captured peers.
		// Serve only this authenticated session's own account, and key the cache
		// by account as well as page type so those rows cannot evict its data.
		if peer.server.Store == nil {
			continue
		}
		account, _, err := peer.server.Store.SelectedAccount(ctx)
		if err != nil {
			return true, err
		}
		peerKey, err := parseHexUint64(account.ParentKeyHex)
		if err != nil {
			return true, err
		}
		if peerKey != key {
			continue
		}
		peer.mu.Lock()
		p, ok := peer.publicResources[publicResourceKey{typ, key}]
		var payload []byte
		if ok && p.Key == key {
			payload, err = (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
		}
		peer.mu.Unlock()
		if err != nil {
			return true, err
		}
		if len(payload) == 0 {
			continue
		}
		return true, s.enqueueBatchAndWait(ctx, []outboundMessage{{frameKind: FrameKindEncrypted, msgID: MsgResourceList, context: s.nextAppSeq(ctx), payload: payload, publicPeerResource: true}})
	}
	return false, nil
}
