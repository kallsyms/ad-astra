package bap

import (
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Identity belongs to the authenticated or explicitly bound account, never to
// the lookup request: the client may query a friend before querying itself.
// Requests may also batch peers (retail Sept11 frame589 has two 36-byte entries).
func (s *Session) handleLocalIdentityLookup(ctx context.Context, plain Plaintext) (bool, error) {
	if s.server == nil || !s.server.SharedTower || (len(s.server.LocalAccountBindings) == 0 && !s.server.RequireAuthentication) {
		return false, nil
	}
	p := plain.Payload
	names, err := ParseIdentityLookupNames(p)
	if err != nil {
		return true, err
	}
	keys := make([]uint64, len(names))
	for i, name := range names {
		for _, peer := range s.server.Registry.sessionsForRole("main") {
			peer.mu.Lock()
			match := peer.localOnlineName == name
			cachedKey := peer.identityCache.accountKey
			cachedPopulated := peer.identityCache.populated
			peer.mu.Unlock()
			if !match || peer.server == nil || peer.server.Store == nil {
				continue
			}
			if cachedPopulated && cachedKey != 0 {
				keys[i] = cachedKey
				break
			}
			account, err := peer.server.Store.CurrentAccount(ctx)
			if err != nil {
				continue
			}
			keys[i], err = parseHexUint64(account.ParentKeyHex)
			if err != nil {
				continue
			}
			if peer.server.Registry != nil && keys[i] != 0 {
				peer.server.Registry.indexMainAccountKey(peer, keys[i])
			}
			break
		}
	}
	return true, s.sendEncrypted(ctx, MsgIdentityLookupStatus, plain.Context, NewIdentityLookupStatus(p, keys...).Marshal())
}

type compactSubscriptions map[publicResourceKey]compactSubscription

type compactSubscription struct {
	characterKey  uint64
	activityIndex int16
}

type publicResourceKey struct {
	Type    uint32
	Account uint64
}

const schemaPublicCompactActivity uint32 = 0x80801810

// Public pages retain current schema state, never the historical delta stream.
// Private pages and resources forwarded from another account do not enter it.
func (s *Session) observePublicResources(payload []byte) error {
	if s.server == nil || !s.server.SharedTower || s.role != "main" {
		return nil
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return err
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
		old, exists := s.publicResources[key]
		if p.Flags&1 != 0 {
			s.publicResources[key] = p
			continue
		}
		if !exists {
			continue
		}
		// Work on a copy so malformed updates cannot partially modify the cache.
		children := append([]ResourceChild(nil), old.Children...)
		for _, child := range p.Children {
			index := -1
			for i, prior := range children {
				if prior.Token == child.Token && prior.Key == child.Key {
					index = i
					break
				}
			}
			if len(child.Body) == 0 {
				if index >= 0 {
					children = append(children[:index], children[index+1:]...)
				}
				continue
			}
			if index < 0 {
				children = append(children, child)
				continue
			}
			var schema uint32
			switch child.Token {
			case worldCharacterChecksum(s.server.clientBuild):
				schema = SchemaWorldCharacter
			case compactActivityChecksum(s.server.clientBuild):
				schema = schemaPublicCompactActivity
			case BAP7BTokenType0Link:
				schema = 0x80801921
			case BAP7BTokenType2Link:
				schema = 0x808018b7
			default:
				return fmt.Errorf("unknown public resource token %08x", child.Token)
			}
			merged, err := mergeSparseSchemaForBuild(children[index].Body, child.Body, schema, s.server.clientBuild)
			if err != nil {
				return fmt.Errorf("merge public resource: %w", err)
			}
			child.Body = merged
			children[index] = child
		}
		old.Children, old.Sequence = children, p.Sequence
		s.publicResources[key] = old
	}
	return nil
}

func (s *Session) sendPublicPeerResources(ctx context.Context, plain Plaintext) (bool, error) {
	request, err := ParseResourceSubscriptionRequest(plain.Payload)
	if err != nil || s.server == nil || !s.server.SharedTower || s.role != "main" {
		return false, nil
	}
	typ, key := uint32(request.ParentKind), request.ParentKey
	if typ != 0 && typ != 2 {
		return false, nil
	}
	for _, peer := range s.server.Registry.candidateMainsForAccountKey(key) {
		// Include self: leaving a fireteam invalidates the caller's public pages,
		// then C0c resubscribes them. A status-only reply leaves its card at 0/0.
		// Serve only this authenticated session's own account, and key the cache
		// by account as well as page type so another peer cannot evict its data.
		if peer.server == nil || peer.server.Store == nil || peer.server.clientBuild != s.server.clientBuild {
			continue
		}
		account, character, err := peer.accountProjectionState(ctx)
		if err != nil || character.ID == "" {
			continue
		}
		peerKey, err := parseHexUint64(account.ParentKeyHex)
		if err != nil {
			slog.Warn("skipping peer with invalid parent key", "peer_session_id", peer.id, "err", err)
			continue
		}
		if peerKey != key {
			continue
		}
		if sent, err := s.sendPublicPeerResource(ctx, peer, typ, key, character.RuntimeKeyHex); sent || err != nil {
			return true, err
		}
	}
	return false, nil
}

// The director selection survives a return to orbit. Only the primary service
// that actually joined this character's current generation supplies presence.
func (s *Session) publicActivityIndex() int16 {
	s.mu.Lock()
	state := s.resourceActivity
	var primary *Session
	for _, lease := range s.activityServiceLeases {
		if lease.Role == SelectedAccountPrimaryStream && lease.Generation == state.Generation &&
			state.AdmissionToken != 0 && binary.BigEndian.Uint64(lease.Token[:]) == state.AdmissionToken {
			primary = lease.Session
			break
		}
	}
	s.mu.Unlock()
	if primary != nil {
		primary.mu.Lock()
		joined := !primary.closed.Load() && primary.resourceJoinGeneration == state.Generation && primary.resourceJoin != nil && primary.resourceJoin.ServiceToken == state.AdmissionToken
		primary.mu.Unlock()
		if joined {
			return state.Activity.ActivityIndex
		}
	}
	return -1
}

// sendPublicPeerResource serves one matching peer's cached public page. The
// live-compact locks are held until the page is enqueued, so they must be
// scoped to a single peer: a cache miss falls through to the next peer.
func (s *Session) sendPublicPeerResource(ctx context.Context, peer *Session, typ uint32, key uint64, characterKeyHex string) (bool, error) {
	liveCompact := peer != s && typ == ResourceParentCompactActivity
	var subscription compactSubscription
	if liveCompact {
		// Serialize the initial snapshot against participation changes so a
		// privacy change cannot fall between snapshot and subscription.
		peer.fireteamEvents.Lock()
		defer peer.fireteamEvents.Unlock()
		s.peerSendMu.Lock()
		defer s.peerSendMu.Unlock()
		subscription.activityIndex = peer.publicActivityIndex()
	}
	peer.mu.Lock()
	p, ok := peer.publicResources[publicResourceKey{typ, key}]
	var payload []byte
	var err error
	if ok && p.Key == key {
		if liveCompact {
			characterKey, keyErr := parseHexUint64(characterKeyHex)
			if keyErr != nil {
				peer.mu.Unlock()
				return false, keyErr
			}
			subscription.characterKey = characterKey
			var child ResourceChild
			child, err = publicCompactChild(s.server.clientBuild, characterKey, &subscription.activityIndex, peer.publicJoinState)
			if err != nil {
				peer.mu.Unlock()
				return false, err
			}
			p.Children = append(append([]ResourceChild(nil), p.Children...), child)
		}
		payload, err = (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
	}
	peer.mu.Unlock()
	if err != nil {
		return false, err
	}
	if len(payload) == 0 {
		return false, nil
	}
	if liveCompact {
		s.mu.Lock()
		if s.publicPeerSubscriptions == nil {
			s.publicPeerSubscriptions = compactSubscriptions{}
		}
		rk := publicResourceKey{typ, key}
		if _, exists := s.publicPeerSubscriptions[rk]; !exists && len(s.publicPeerSubscriptions) >= 256 {
			s.mu.Unlock()
			return false, fmt.Errorf("too many public peer subscriptions")
		}
		s.publicPeerSubscriptions[rk] = subscription
		if s.resourceSequences == nil {
			s.resourceSequences = map[publicResourceKey]uint32{}
		}
		p.Sequence = max(p.Sequence, s.resourceSequences[rk])
		s.resourceSequences[rk] = p.Sequence + 1
		s.mu.Unlock()
		payload, err = (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
		if err != nil {
			return false, err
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

func (s *Session) sendPublicCompactUpdate(ctx context.Context, subject *Session, account, character uint64, join []byte) error {
	s.peerSendMu.Lock()
	defer s.peerSendMu.Unlock()
	return s.sendPublicCompactUpdateLocked(ctx, subject, account, character, join)
}

func publicCompactChild(build bapwire.ClientBuild, character uint64, index *int16, state []byte) (ResourceChild, error) {
	compact := bapwire.CompactCharacterActivity{ActivityIndex: index}
	if len(state) > 0 {
		join, err := bapwire.ParsePublicJoinState(state)
		if err != nil {
			return ResourceChild{}, err
		}
		compact.Join = &join
	}
	body, err := compact.MarshalForBuild(build)
	return ResourceChild{Token: compactActivityChecksum(build), Key: character, Body: body}, err
}

func (s *Session) sendPublicCompactUpdateLocked(ctx context.Context, subject *Session, account, character uint64, join []byte) error {
	if subject.server.clientBuild != s.server.clientBuild {
		return nil
	}
	rk := publicResourceKey{ResourceParentCompactActivity, account}
	s.mu.Lock()
	previous, subscribed := s.publicPeerSubscriptions[rk]
	s.mu.Unlock()
	if !subscribed || previous.characterKey != character {
		return nil
	}
	activity := subject.publicActivityIndex()
	var changedIndex *int16
	if previous.activityIndex != activity {
		changedIndex = &activity
	} else if len(join) == 0 {
		return nil
	}
	child, err := publicCompactChild(s.server.clientBuild, character, changedIndex, join)
	if err != nil {
		return err
	}
	s.mu.Lock()
	sequence := s.resourceSequences[rk]
	s.mu.Unlock()
	p := ResourceParent{Type: rk.Type, Key: rk.Account, Sequence: sequence, Children: []ResourceChild{child}}
	payload, err := (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
	if err != nil {
		return err
	}
	if err := s.enqueue(ctx, outboundMessage{frameKind: FrameKindEncrypted, msgID: MsgResourceList, context: s.nextAppSeq(ctx), payload: payload, publicPeerResource: true}); err != nil {
		return err
	}
	s.mu.Lock()
	previous.activityIndex = activity
	s.publicPeerSubscriptions[rk] = previous
	s.resourceSequences[rk] = sequence + 1
	s.mu.Unlock()
	return nil
}

func (s *Session) unsubscribePublicPeer(p []byte) {
	if len(p) != 9 || uint32(p[0]) != ResourceParentCompactActivity {
		return
	}
	s.peerSendMu.Lock()
	defer s.peerSendMu.Unlock()
	s.mu.Lock()
	key := publicResourceKey{uint32(p[0]), binary.BigEndian.Uint64(p[1:])}
	delete(s.publicPeerSubscriptions, key)
	delete(s.resourceSequences, key)
	s.mu.Unlock()
}
