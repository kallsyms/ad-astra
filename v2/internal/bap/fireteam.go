package bap

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

const (
	ResourceParentJoinTarget uint32 = 7
	BAP7BTokenJoinTargetLink uint32 = 0x3ae14227 // 8080192c
	BAP7BTokenJoinTarget     uint32 = 0xa7952170 // 80801899
	SchemaPublicJoinState    uint32 = 0x808018db
)

// The peer connection descriptor is minted by the running client. Never
// persist it or substitute a captured peer's credentials. C02be carries the
// same 808018fe schema consumed by resource7/class1 in the native join manager.
type fireteamTarget struct {
	Descriptor *worldwire.JoinDescriptor
	Stamp      uint64
}

func decodeFireteamTarget(body []byte, previous fireteamTarget) (fireteamTarget, error) {
	if _, err := schemaFieldSpans(body, SchemaActivityParticipation); err != nil {
		return previous, err
	}
	r := newBubbleReader(body)
	handle := SchemaActivityParticipation
	for _, index := range []int{1, 2} {
		spans, err := scanSelectedSchema(r, handle, -1, 0)
		if err != nil {
			return previous, err
		}
		if !spans[index].Present {
			return previous, nil
		}
		r.Position = spans[index].Start
		r.bit()
		handle = selectedSchemas[handle].Fields[index].Nested
	}
	out := previous
	if r.bit() {
		n := int(r.u(8))
		if n != 0 && n != 78 {
			return previous, fmt.Errorf("invalid join descriptor length %d", n)
		}
		out.Descriptor = nil
		if n != 0 {
			body := make([]byte, n)
			for i := range body {
				body[i] = byte(r.u(8))
			}
			if r.err != nil {
				return previous, r.err
			}
			descriptor, err := worldwire.ParseJoinDescriptor(body)
			if err != nil {
				return previous, err
			}
			out.Descriptor = &descriptor
		}
	}
	if r.bit() {
		out.Stamp = r.u(64)
	}
	return out, r.err
}

func (t fireteamTarget) resource(account uint64) ResourceParent {
	p := ResourceParent{Type: ResourceParentJoinTarget, Key: account, Flags: 1}
	// Rows are scoped to the account page. Both classes use that account as their
	// key; the class0 link explicitly selects the class1 row.
	var link SchemaBitWriter
	link.WriteBit(true)
	link.WriteUint(account, 64)
	target := uint64(0)
	if t.Descriptor != nil {
		target = account
	}
	link.WriteUint(target, 64)
	p.Children = append(p.Children, ResourceChild{Token: BAP7BTokenJoinTargetLink, Key: account, Body: link.Bytes()})
	if target != 0 {
		var row SchemaBitWriter
		row.WriteBit(true)
		row.WriteUint(target, 64)
		row.WriteBit(true)
		(bapwire.ParticipationTarget{Descriptor: t.Descriptor, Stamp: &t.Stamp}).WriteTo(&row)
		p.Children = append(p.Children, ResourceChild{Token: BAP7BTokenJoinTarget, Key: target, Body: row.Bytes()})
	}
	return p
}

func (s *Session) observeFireteamTarget(ctx context.Context, body []byte) error {
	if s.role != "main" || s.server == nil || s.server.Store == nil || s.server.Registry == nil {
		return nil
	}
	s.fireteamEvents.Lock()
	defer s.fireteamEvents.Unlock()
	s.mu.Lock()
	previousPublic := s.publicJoinState
	target, err := decodeFireteamTarget(body, s.fireteamTarget)
	public := s.publicJoinState
	roster := s.participationRoster
	if err == nil {
		public, err = decodePublicJoinState(body, public)
	}
	if err == nil {
		roster, err = decodeParticipationRoster(body, roster)
	}
	if err == nil {
		s.fireteamTarget = target
		s.publicJoinState = public
		s.participationRoster = roster
		s.notePeerDetailsChanged()
	}
	publicChanged := !bytes.Equal(previousPublic, s.publicJoinState)
	publicState := append([]byte(nil), s.publicJoinState...)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	account, character, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return err
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return err
	}
	var publicChild ResourceChild
	if publicChanged {
		characterKey, err := parseHexUint64(character.RuntimeKeyHex)
		if err != nil {
			return err
		}
		publicChild, err = publicJoinStateChild(characterKey, publicState)
		if err != nil {
			return err
		}
	}
	for _, subscriber := range s.server.Registry.sessionsForRole("main") {
		subCtx, subCancel := context.WithTimeout(ctx, 2*time.Second)
		if err := subscriber.refreshPeerDetails(subCtx, s); err != nil {
			slog.Warn("public details update failed", "session_id", subscriber.id, "err", err)
		}
		if publicChanged && subscriber != s {
			if err := subscriber.sendPublicJoinState(subCtx, key, publicChild); err != nil {
				slog.Warn("public joinability update failed", "session_id", subscriber.id, "err", err)
			}
		}
		subscriber.mu.Lock()
		subscribed := subscriber.fireteamSubscriptions[key]
		subscriber.mu.Unlock()
		if subscribed {
			if err := subscriber.sendFireteamTarget(subCtx, key, target); err != nil {
				slog.Warn("fireteam target update failed", "session_id", subscriber.id, "err", err)
			}
		}
		subCancel()
	}
	return nil
}

// C02be network field0 and compact activity field4 share 808018db. Its leaf
// contains the live capacity/privacy/join-blocking flags. Replaying the launch
// tuple leaves an already loaded friend's menu stuck at "Fireteam is Matchmaking".
// Keep a merged public view; do not echo these client reports into self loading.
func decodePublicJoinState(body, previous []byte) ([]byte, error) {
	r := newBubbleReader(body)
	handle := SchemaActivityParticipation
	for _, index := range []int{1, 0} {
		spans, err := scanSelectedSchema(r, handle, -1, 0)
		if err != nil {
			return previous, err
		}
		span := spans[index]
		if !span.Present {
			return previous, nil
		}
		r.Position = span.Start + 1
		handle = selectedSchemas[handle].Fields[index].Nested
		if handle == SchemaPublicJoinState {
			var w SchemaBitWriter
			copySchemaBits(&w, body, r.Position, span.End)
			if len(previous) == 0 {
				previous = []byte{0}
			}
			return mergeSparseSchema(previous, w.Bytes(), handle)
		}
	}
	return previous, nil
}

func publicJoinStateChild(character uint64, state []byte) (ResourceChild, error) {
	var w SchemaBitWriter
	w.WriteUint(0, 4) // compact activity fields0..3 absent
	w.WriteBit(true)
	spans, err := schemaFieldSpans(state, SchemaPublicJoinState)
	if err != nil {
		return ResourceChild{}, err
	}
	copySchemaBits(&w, state, 0, spans[len(spans)-1].End)
	return BuildCompactActivityState(character, w.Bytes()), nil
}

func (s *Session) sendFireteamTarget(ctx context.Context, key uint64, target fireteamTarget) error {
	s.peerSendMu.Lock()
	defer s.peerSendMu.Unlock()
	p := target.resource(key)
	// These keys belong to the requested peer, not the calling account projection.
	s.mu.Lock()
	if !s.fireteamSubscriptions[key] {
		s.mu.Unlock()
		return nil
	}
	if s.resourceSequences == nil {
		s.resourceSequences = map[publicResourceKey]uint32{}
	}
	rk := publicResourceKey{ResourceParentJoinTarget, key}
	p.Sequence = max(1, s.resourceSequences[rk])
	s.resourceSequences[rk] = p.Sequence + 1
	s.mu.Unlock()
	payload, err := (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
	if err != nil {
		return err
	}
	return s.enqueue(ctx, outboundMessage{frameKind: FrameKindEncrypted, msgID: MsgResourceList, context: s.nextAppSeq(ctx), payload: payload, publicPeerResource: true})
}

func (s *Session) subscribeFireteamTarget(ctx context.Context, p []byte) (bool, error) {
	request, err := ParseResourceSubscriptionRequest(p)
	if err != nil || s.role != "main" || s.server == nil || s.server.Store == nil || s.server.Registry == nil || uint32(request.ParentKind) != ResourceParentJoinTarget {
		return false, nil
	}
	key := request.ParentKey
	s.mu.Lock()
	if s.fireteamSubscriptions == nil {
		s.fireteamSubscriptions = map[uint64]bool{}
	}
	if !s.fireteamSubscriptions[key] && len(s.fireteamSubscriptions) >= 256 {
		s.mu.Unlock()
		return true, fmt.Errorf("too many join target subscriptions")
	}
	s.fireteamSubscriptions[key] = true
	s.mu.Unlock()
	for _, peer := range s.server.Registry.candidateMainsForAccountKey(key) {
		if peer.server == nil || peer.server.Store == nil {
			continue
		}
		account, _, err := peer.accountProjectionState(ctx)
		if err != nil {
			continue
		}
		peerKey, err := parseHexUint64(account.ParentKeyHex)
		if err != nil || peerKey != key || peer.closed.Load() {
			continue
		}
		peer.fireteamEvents.Lock()
		defer peer.fireteamEvents.Unlock()
		peer.mu.Lock()
		target := peer.fireteamTarget
		peer.mu.Unlock()
		return true, s.sendFireteamTarget(ctx, key, target)
	}
	return true, s.sendFireteamTarget(ctx, key, fireteamTarget{})
}

func (s *Session) unsubscribeFireteamTarget(p []byte) {
	request, err := ParseResourceSubscriptionRequest(p)
	if err == nil && uint32(request.ParentKind) == ResourceParentJoinTarget {
		s.peerSendMu.Lock()
		defer s.peerSendMu.Unlock()
		s.mu.Lock()
		delete(s.fireteamSubscriptions, request.ParentKey)
		delete(s.resourceSequences, publicResourceKey{ResourceParentJoinTarget, request.ParentKey})
		s.mu.Unlock()
	}
}

// Closing the authenticated main stream revokes the live join target. Activity
// streams have independent lifetimes and must not revoke an orbit fireteam.
func (s *Session) closeFireteamTarget() {
	if s.role != "main" || s.server == nil || s.server.Store == nil || s.server.Registry == nil {
		return
	}
	s.fireteamEvents.Lock()
	defer s.fireteamEvents.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	account, _, err := s.server.Store.SelectedAccount(ctx)
	if err != nil {
		return
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		return
	}
	s.mu.Lock()
	s.fireteamTarget = fireteamTarget{}
	s.mu.Unlock()
	for _, peer := range s.server.Registry.sessionsForRole("main") {
		if peer == s {
			continue
		}
		peer.mu.Lock()
		subscribed := peer.fireteamSubscriptions[key]
		peer.mu.Unlock()
		if subscribed {
			_ = peer.sendFireteamTarget(ctx, key, fireteamTarget{})
		}
	}
}
