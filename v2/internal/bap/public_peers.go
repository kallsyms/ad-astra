package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
)

// Identity belongs to the authenticated or explicitly bound account, never to
// the lookup request: the client may query a friend before querying itself.
// Requests may also batch peers (retail Sept11 frame589 has two 36-byte entries).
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
		// Include self: leaving a fireteam invalidates the caller's public pages,
		// then C0c resubscribes them. A status-only reply leaves its card at 0/0.
		// Bootstrap fixtures can also contain public pages for captured peers.
		// Serve only this authenticated session's own account, and key the cache
		// by account as well as page type so those rows cannot evict its data.
		if peer.server.Store == nil {
			continue
		}
		account, character, err := peer.server.Store.SelectedAccount(ctx)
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
		liveCompact := peer != s && typ == ResourceParentCompactActivity
		if liveCompact {
			// Serialize the initial snapshot against participation changes so a
			// privacy change cannot fall between snapshot and subscription.
			peer.fireteamEvents.Lock()
			defer peer.fireteamEvents.Unlock()
			s.publicPeerSendMu.Lock()
			defer s.publicPeerSendMu.Unlock()
		}
		peer.mu.Lock()
		p, ok := peer.publicResources[publicResourceKey{typ, key}]
		var payload []byte
		if ok && p.Key == key {
			if peer != s && typ == ResourceParentCompactActivity && len(peer.publicJoinState) != 0 {
				characterKey, keyErr := parseHexUint64(character.RuntimeKeyHex)
				if keyErr != nil {
					peer.mu.Unlock()
					return true, keyErr
				}
				var child ResourceChild
				child, err = publicJoinStateChild(characterKey, peer.publicJoinState)
				if err != nil {
					peer.mu.Unlock()
					return true, err
				}
				p.Children = append(append([]ResourceChild(nil), p.Children...), child)
			}
			payload, err = (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
		}
		peer.mu.Unlock()
		if err != nil {
			return true, err
		}
		if len(payload) == 0 {
			continue
		}
		if liveCompact {
			s.mu.Lock()
			if s.publicPeerSubscriptions == nil {
				s.publicPeerSubscriptions = map[publicResourceKey]bool{}
			}
			rk := publicResourceKey{typ, key}
			if !s.publicPeerSubscriptions[rk] && len(s.publicPeerSubscriptions) >= 256 {
				s.mu.Unlock()
				return true, fmt.Errorf("too many public peer subscriptions")
			}
			s.publicPeerSubscriptions[rk] = true
			if s.resourceSequences == nil {
				s.resourceSequences = map[publicResourceKey]uint32{}
			}
			p.Sequence = max(p.Sequence, s.resourceSequences[rk])
			s.resourceSequences[rk] = p.Sequence + 1
			s.mu.Unlock()
			payload, err = (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
			if err != nil {
				return true, err
			}
		}
		err = s.enqueueBatchAndWait(ctx, []outboundMessage{{frameKind: FrameKindEncrypted, msgID: MsgResourceList, context: s.nextAppSeq(ctx), payload: payload, publicPeerResource: true}})
		if err == nil && peer == s {
			// Self subscriptions still participate in initial character loading.
			// Serving a cache hit must not bypass that existing acknowledgement.
			err = s.noteGeneratedAckGate(ctx)
		}
		return true, err
	}
	return false, nil
}

func (s *Session) sendPublicJoinState(ctx context.Context, account uint64, child ResourceChild) error {
	s.publicPeerSendMu.Lock()
	defer s.publicPeerSendMu.Unlock()
	rk := publicResourceKey{ResourceParentCompactActivity, account}
	s.mu.Lock()
	if !s.publicPeerSubscriptions[rk] {
		s.mu.Unlock()
		return nil
	}
	sequence := s.resourceSequences[rk]
	s.resourceSequences[rk] = sequence + 1
	s.mu.Unlock()
	p := ResourceParent{Type: rk.Type, Key: rk.Account, Sequence: sequence, Children: []ResourceChild{child}}
	payload, err := (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
	if err != nil {
		return err
	}
	return s.enqueue(ctx, outboundMessage{frameKind: FrameKindEncrypted, msgID: MsgResourceList, context: s.nextAppSeq(ctx), payload: payload, publicPeerResource: true})
}

func (s *Session) unsubscribePublicPeer(p []byte) {
	if len(p) != 9 || uint32(p[0]) != ResourceParentCompactActivity {
		return
	}
	s.publicPeerSendMu.Lock()
	defer s.publicPeerSendMu.Unlock()
	s.mu.Lock()
	delete(s.publicPeerSubscriptions, publicResourceKey{uint32(p[0]), binary.BigEndian.Uint64(p[1:])})
	s.mu.Unlock()
}
