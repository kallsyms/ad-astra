package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"sync/atomic"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

const (
	ResourceParentDetails    uint32 = 6
	BAP7BTokenDetailsLink    uint32 = 0x7c570c6c // 808018dc
	BAP7BTokenPlayerDetails  uint32 = 0xcd35804d // 8080188a
	maxPeerDetailsIdentities        = 256
)

type peerDetailsMember struct {
	activity   *Session
	slot       int
	identity   [32]byte // admitted hardware/opaque Unknown08/account/character; C16 may rotate the last8 nonce
	generation uint64
}

// Public details/profile pages are minimized projections, not another account's
// investment page. The roster and equipment require self or an admitted Tower
// peer. Remote compact subscribers can see the activity and aggregate count.
// JoinPolicy.Privacy governs joining; it is not reused as a disclosure policy.
type peerDetailsScope struct {
	requester, subject                     *Session
	requesterAccount, subjectAccount       string
	requesterCharacter, subjectCharacter   string
	subjectCharacterKey                    uint64
	requesterGeneration, subjectGeneration uint64
	activityCardOnly                       bool
	room                                   *towerInstance
	requesterMember, subjectMember         peerDetailsMember
}

type peerDetailsSubscription struct {
	kind                 uint32
	account              uint64
	characterKey         uint64
	previousCharacterKey uint64
	scope                peerDetailsScope
	active               atomic.Bool
	last                 []byte // current public projection, protected by peerSendMu
}

// Profile and details pages share admission/lifetime fencing, but never share
// their payloads or sequence owners. Callers hold s.mu while accessing these maps.
func (s *Session) peerPageSubscriptionsLocked(kind uint32) map[uint64]*peerDetailsSubscription {
	if kind == ResourceParentProfile {
		if s.peerProfiles == nil {
			s.peerProfiles = make(map[uint64]*peerDetailsSubscription)
		}
		return s.peerProfiles
	}
	if s.peerDetails == nil {
		s.peerDetails = make(map[uint64]*peerDetailsSubscription)
	}
	return s.peerDetails
}

func (s *Session) allPeerPageSubscriptionsLocked() []*peerDetailsSubscription {
	subs := make([]*peerDetailsSubscription, 0, len(s.peerDetails)+len(s.peerProfiles))
	for _, sub := range s.peerDetails {
		subs = append(subs, sub)
	}
	for _, sub := range s.peerProfiles {
		subs = append(subs, sub)
	}
	return subs
}

// Inactive entries retain their sequence history. The cap includes withdrawals
// and unavailable-key queries, so churn cannot grow resourceSequences forever.
type peerDetailsPublication struct {
	subscription      *peerDetailsSubscription
	source            []byte
	withdrawal        bool
	subjectVersion    uint64
	subjectOnlineName string
	subjectRosterHash [32]byte
	hasRosterHash     bool
	written           atomic.Bool
}

func participationRosterHash(roster bapwire.ParticipationRoster) ([32]byte, bool) {
	body, err := detailsRosterBytes(roster)
	if err != nil {
		return [32]byte{}, false
	}
	return sha256.Sum256(body), true
}

func (p *peerDetailsPublication) captureSubjectSnapshot(subject *Session, includeRoster bool) {
	if p == nil || subject == nil {
		return
	}
	p.subjectVersion = subject.peerDetailsVersion.Load()
	subject.mu.Lock()
	p.subjectOnlineName = subject.localOnlineName
	roster := subject.participationRoster
	subject.mu.Unlock()
	if includeRoster {
		p.subjectRosterHash, p.hasRosterHash = participationRosterHash(roster)
	}
}

func (s *Session) detailsAccountAuthorized() bool {
	if s == nil || s.closed.Load() || s.role != "main" || s.server == nil || s.server.Registry == nil || s.server.Store == nil {
		return false
	}
	if s.server.RequireAuthentication {
		return s.authenticatedAccountID != ""
	}
	bound := s.server.LocalAccountBindings[connectionHost(s.remote)]
	return bound != "" && bound == s.registryAccountID()
}

func (s *Session) detailsAccount(ctx context.Context) (string, string, uint64, uint64, bool) {
	if !s.detailsAccountAuthorized() {
		return "", "", 0, 0, false
	}
	account, character, err := s.accountProjectionState(ctx)
	if err != nil || character.ID == "" || s.registryAccountID() == "" || s.registryAccountID() != account.ID {
		return "", "", 0, 0, false
	}
	key, err := parseHexUint64(account.ParentKeyHex)
	if err != nil || key == 0 {
		return "", "", 0, 0, false
	}
	s.mu.Lock()
	generation, deselected := s.resourceActivity.Generation, s.resourceActivity.CharacterDeselected
	s.mu.Unlock()
	return account.ID, character.ID, key, generation, !deselected
}

func detailsRoomMember(a *towerInstance, main *Session) (peerDetailsMember, bool) {
	var result peerDetailsMember
	found := false
	for activity, slot := range a.streams {
		if activity.closed.Load() || activity.sharedTowerMain != main || slot < 0 || slot >= len(a.state.Slots) {
			continue
		}
		group := a.state.Slots[slot]
		if len(group.Identity) != 40 || group.Authority == nil || group.Authority.Current == nil || group.Authority.Current.Index != 24 {
			continue
		}
		member := peerDetailsMember{activity: activity, slot: slot}
		copy(member.identity[:], group.Identity)
		if !found || slot < result.slot || slot == result.slot && activity.id < result.activity.id {
			result, found = member, true
		}
	}
	return result, found
}

// Retirement uses the old room bindings even after Current was cleared or the
// activity closed. Positive disclosure still uses detailsRoomMember above.
func retiringDetailsRoomMembers(a *towerInstance, main *Session) []peerDetailsMember {
	var members []peerDetailsMember
	for activity, slot := range a.streams {
		if activity.sharedTowerMain != main || slot < 0 || slot >= len(a.state.Slots) || len(a.state.Slots[slot].Identity) != 40 {
			continue
		}
		member := peerDetailsMember{activity: activity, slot: slot}
		copy(member.identity[:], a.state.Slots[slot].Identity)
		members = append(members, member)
	}
	return members
}

func capturePeerDetailsScope(ctx context.Context, requester, subject *Session, key uint64, kind uint32) (peerDetailsScope, bool) {
	var scope peerDetailsScope
	ra, rc, _, rg, ok := requester.detailsAccount(ctx)
	if !ok {
		return scope, false
	}
	sa, sc, sk, sg, ok := subject.detailsAccount(ctx)
	if !ok || sk != key || requester.server.Registry != subject.server.Registry {
		return scope, false
	}
	character, err := subject.server.Store.Character(ctx, sc)
	if err != nil || character.AccountID != sa {
		return scope, false
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil || characterKey == 0 {
		return scope, false
	}
	r := requester.server.Registry
	r.mu.RLock()
	registered := r.sessions[requester.id] == requester && r.sessions[subject.id] == subject
	for _, other := range r.sessions {
		if other.role == "main" && !other.closed.Load() &&
			(other != requester && other.registryAccountID() == ra || other != subject && other.registryAccountID() == sa) {
			registered = false
		}
	}
	r.mu.RUnlock()
	if !registered {
		return scope, false
	}
	scope = peerDetailsScope{requester: requester, subject: subject, requesterAccount: ra, subjectAccount: sa,
		requesterCharacter: rc, subjectCharacter: sc, subjectCharacterKey: characterKey,
		requesterGeneration: rg, subjectGeneration: sg}
	if requester == subject {
		return scope, true
	}
	// The compact card already publishes this character key. A remote
	// details subscriber can resolve that link and count without member access.
	requester.mu.Lock()
	compact := requester.publicPeerSubscriptions[publicResourceKey{ResourceParentCompactActivity, key}]
	requester.mu.Unlock()
	r.towerMu.Lock()
	a := requester.sharedTower
	if a == nil || subject.sharedTower != a || requester.sharedTowerLeaving || subject.sharedTowerLeaving || requester.sharedTowerDeparted || subject.sharedTowerDeparted {
		r.towerMu.Unlock()
		scope.activityCardOnly = kind == ResourceParentDetails && compact.characterKey == characterKey
		return scope, scope.activityCardOnly
	}
	a.mu.Lock()
	if a.retired || !a.members[requester] || !a.members[subject] {
		a.mu.Unlock()
		r.towerMu.Unlock()
		return peerDetailsScope{}, false
	}
	requesterMember, requesterOK := detailsRoomMember(a, requester)
	subjectMember, subjectOK := detailsRoomMember(a, subject)
	a.mu.Unlock()
	r.towerMu.Unlock()
	if !requesterOK || !subjectOK {
		return peerDetailsScope{}, false
	}
	// Match the existing Tower ownership snapshot order: no live Session.mu is
	// acquired under room.mu. Recheck room-owned bindings after reading epochs.
	requesterMember.activity.mu.Lock()
	requesterMember.generation = requesterMember.activity.resourceJoinGeneration
	requesterMember.activity.mu.Unlock()
	subjectMember.activity.mu.Lock()
	subjectMember.generation = subjectMember.activity.resourceJoinGeneration
	subjectMember.activity.mu.Unlock()
	r.towerMu.Lock()
	a.mu.Lock()
	rm, rok := detailsRoomMember(a, requester)
	sm, sok := detailsRoomMember(a, subject)
	stable := !a.retired && a.members[requester] && a.members[subject] &&
		requester.sharedTower == a && subject.sharedTower == a &&
		!requester.sharedTowerLeaving && !subject.sharedTowerLeaving &&
		!requester.sharedTowerDeparted && !subject.sharedTowerDeparted &&
		rok && sok && rm.activity == requesterMember.activity && rm.slot == requesterMember.slot && rm.identity == requesterMember.identity &&
		sm.activity == subjectMember.activity && sm.slot == subjectMember.slot && sm.identity == subjectMember.identity
	a.mu.Unlock()
	r.towerMu.Unlock()
	if !stable {
		return peerDetailsScope{}, false
	}
	scope.room, scope.requesterMember, scope.subjectMember = a, requesterMember, subjectMember
	return scope, true
}

func (s *Session) detailsSubject(ctx context.Context, key uint64) *Session {
	var subject *Session
	for _, peer := range s.server.Registry.candidateMainsForAccountKey(key) {
		_, _, peerKey, _, ok := peer.detailsAccount(ctx)
		if !ok || peerKey != key {
			continue
		}
		if subject != nil {
			return nil // ambiguous/superseded account streams are not a new owner
		}
		subject = peer
	}
	return subject
}

func (sub *peerDetailsSubscription) publicDetailsRoster(ctx context.Context) (bapwire.ParticipationRoster, error) {
	subject := sub.scope.subject
	subject.mu.Lock()
	report := subject.participationRoster
	subject.mu.Unlock()
	// The details model at 007a6918 takes the larger of its visible member
	// count and this reported count. Only the aggregate is public off-site.
	var count int8
	if n := report.Unknown3D9; n != nil && *n >= 0 && int(*n) <= len(report.Members) {
		count = *n
	}
	projection := bapwire.ParticipationRoster{Unknown3D9: &count}
	if sub.scope.activityCardOnly {
		return projection, nil
	}
	account := sub.account
	owned, err := subject.ownedParticipationRoster(ctx)
	if err != nil {
		return bapwire.ParticipationRoster{}, err
	}
	// The current owned producer has one authoritative self row. Do not forward
	// client-proposed members, flags or ancillary roster fields.
	members := new([20]bapwire.ParticipationMember)
	if owned.Members != nil {
		for _, member := range owned.Members {
			if member.AccountKey == nil || *member.AccountKey != account || member.DisplayName == nil {
				continue
			}
			name := *member.DisplayName
			members[0] = bapwire.ParticipationMember{AccountKey: resourcePointer(account), DisplayName: &name}
			if member.Emblem != nil {
				members[0].Emblem = resourcePointer(*member.Emblem)
			}
			break
		}
	}
	projection.Members = members
	return projection, nil
}

func detailsRosterBytes(roster bapwire.ParticipationRoster) ([]byte, error) {
	var w SchemaBitWriter
	if err := roster.WriteTo(&w); err != nil {
		return nil, err
	}
	return w.Bytes(), nil
}

// validPeerDetailsScopeMemory verifies ownership, character/generation stability,
// registry uniqueness, and Tower room admission purely in memory without blocking
// Session.writer() on database queries.
func (s *Session) validPeerDetailsScopeMemory(sub *peerDetailsSubscription) bool {
	scope := sub.scope
	subject := scope.subject
	if s == nil || subject == nil || !s.detailsAccountAuthorized() || !subject.detailsAccountAuthorized() {
		return false
	}
	if s.server.Registry != subject.server.Registry {
		return false
	}
	if s.registryAccountID() != scope.requesterAccount || subject.registryAccountID() != scope.subjectAccount {
		return false
	}
	s.mu.Lock()
	reqGen, reqDeselected := s.resourceActivity.Generation, s.resourceActivity.CharacterDeselected
	compact := s.publicPeerSubscriptions[publicResourceKey{ResourceParentCompactActivity, sub.account}]
	reqCache := s.identityCache
	s.mu.Unlock()
	if reqDeselected || !scope.activityCardOnly && reqGen != scope.requesterGeneration {
		return false
	}
	if reqCache.populated && (reqCache.accountID != scope.requesterAccount || reqCache.characterID != scope.requesterCharacter) {
		return false
	}
	subject.mu.Lock()
	subGen, subDeselected := subject.resourceActivity.Generation, subject.resourceActivity.CharacterDeselected
	subCache := subject.identityCache
	subject.mu.Unlock()
	if subDeselected || !scope.activityCardOnly && subGen != scope.subjectGeneration {
		return false
	}
	if subCache.populated && (subCache.accountID != scope.subjectAccount || subCache.accountKey != sub.account ||
		subCache.characterID != scope.subjectCharacter || subCache.characterKey != scope.subjectCharacterKey) {
		return false
	}
	r := s.server.Registry
	r.mu.RLock()
	registered := r.sessions[s.id] == s && r.sessions[subject.id] == subject
	for _, other := range r.sessions {
		if other.role == "main" && !other.closed.Load() &&
			(other != s && other.registryAccountID() == scope.requesterAccount ||
				other != subject && other.registryAccountID() == scope.subjectAccount) {
			registered = false
			break
		}
	}
	r.mu.RUnlock()
	if !registered {
		return false
	}
	if scope.activityCardOnly {
		return sub.kind == ResourceParentDetails && compact.characterKey == sub.characterKey
	}
	if s == subject {
		return scope.room == nil
	}
	a := scope.room
	if a == nil || scope.requesterMember.activity == nil || scope.subjectMember.activity == nil {
		return false
	}
	r.towerMu.Lock()
	if s.sharedTower != a || subject.sharedTower != a || s.sharedTowerLeaving || subject.sharedTowerLeaving || s.sharedTowerDeparted || subject.sharedTowerDeparted {
		r.towerMu.Unlock()
		return false
	}
	a.mu.Lock()
	rm, rok := detailsRoomMember(a, s)
	sm, sok := detailsRoomMember(a, subject)
	stable := !a.retired && a.members[s] && a.members[subject] &&
		rok && sok &&
		rm.activity == scope.requesterMember.activity && rm.slot == scope.requesterMember.slot && rm.identity == scope.requesterMember.identity &&
		sm.activity == scope.subjectMember.activity && sm.slot == scope.subjectMember.slot && sm.identity == scope.subjectMember.identity
	a.mu.Unlock()
	r.towerMu.Unlock()
	if !stable {
		return false
	}
	scope.requesterMember.activity.mu.Lock()
	reqActGen := scope.requesterMember.activity.resourceJoinGeneration
	scope.requesterMember.activity.mu.Unlock()
	if reqActGen != scope.requesterMember.generation {
		return false
	}
	scope.subjectMember.activity.mu.Lock()
	subActGen := scope.subjectMember.activity.resourceJoinGeneration
	scope.subjectMember.activity.mu.Unlock()
	return subActGen == scope.subjectMember.generation
}

func (s *Session) validPeerDetailsPublication(_ context.Context, receipt *peerDetailsPublication) bool {
	if receipt == nil {
		return true
	}
	sub := receipt.subscription
	s.mu.Lock()
	current := s.peerPageSubscriptionsLocked(sub.kind)[sub.account] == sub
	guardHook := s.peerDetailsGuardHook
	s.mu.Unlock()
	if !current || s.closed.Load() {
		return false
	}
	if receipt.withdrawal {
		return !sub.active.Load()
	}
	if !sub.active.Load() {
		return false
	}
	if !s.validPeerDetailsScopeMemory(sub) {
		return false
	}
	subject := sub.scope.subject
	if subject.peerDetailsVersion.Load() != receipt.subjectVersion {
		return false
	}
	subject.mu.Lock()
	onlineName := subject.localOnlineName
	roster := subject.participationRoster
	subject.mu.Unlock()
	if onlineName != receipt.subjectOnlineName {
		return false
	}
	if receipt.hasRosterHash {
		hash, ok := participationRosterHash(roster)
		if !ok || hash != receipt.subjectRosterHash {
			return false
		}
	}
	if guardHook != nil {
		guardHook()
	}
	if subject.peerDetailsVersion.Load() != receipt.subjectVersion {
		return false
	}
	s.mu.Lock()
	current = s.peerPageSubscriptionsLocked(sub.kind)[sub.account] == sub && sub.active.Load()
	s.mu.Unlock()
	return current && !s.closed.Load()
}

func (s *Session) sendPeerDetails(ctx context.Context, sub *peerDetailsSubscription, roster *bapwire.ParticipationRoster) (bool, error) {
	return s.sendPeerDetailsWithSnapshot(ctx, sub, roster, nil)
}

func (s *Session) sendPeerDetailsWithSnapshot(ctx context.Context, sub *peerDetailsSubscription, roster *bapwire.ParticipationRoster, preCaptured *peerDetailsPublication) (bool, error) {
	account := sub.account
	target := uint64(0)
	receipt := &peerDetailsPublication{subscription: sub, withdrawal: roster == nil}
	if roster != nil {
		if preCaptured != nil {
			receipt.subjectVersion = preCaptured.subjectVersion
			receipt.subjectOnlineName = preCaptured.subjectOnlineName
			receipt.subjectRosterHash = preCaptured.subjectRosterHash
			receipt.hasRosterHash = preCaptured.hasRosterHash
		} else {
			receipt.captureSubjectSnapshot(sub.scope.subject, true)
		}
	}
	children := []ResourceChild{{Token: BAP7BTokenPlayerDetails, Key: sub.characterKey}}
	if roster != nil {
		target = sub.characterKey
		var err error
		receipt.source, err = detailsRosterBytes(*roster)
		if err != nil {
			return false, err
		}
		body, err := (bapwire.ResourcePlayerDetails{Unknown00: &target, Roster: roster}).Marshal()
		if err != nil {
			return false, err
		}
		children[0].Body = body
		if sub.previousCharacterKey != 0 && sub.previousCharacterKey != target {
			children = append([]ResourceChild{{Token: BAP7BTokenPlayerDetails, Key: sub.previousCharacterKey}}, children...)
		}
	}
	link := (bapwire.ResourceDetailsLink{Unknown00: &account, TargetKey: target}).Marshal()
	children = append([]ResourceChild{{Token: BAP7BTokenDetailsLink, Key: account, Body: link}}, children...)
	// The parent/link remain account-keyed. Native 007a69d4 reuses TargetKey to
	// look up compact resource2/slot1, whose row key is the selected character.
	// Details use that same key; the leading Unknown00 values remain policy.
	list := ResourceList{Parents: []ResourceParent{{Type: ResourceParentDetails, Key: account, Flags: 1, Children: children}}}
	messages, err := s.ownedResourceMessages(ctx, list)
	if err != nil {
		return false, err
	}
	for i := range messages {
		messages[i].publicPeerResource = true
		messages[i].peerDetailsPublication = receipt
	}
	if err := s.enqueueBatchAndWait(ctx, messages); err != nil {
		return false, err
	}
	if receipt.written.Load() && roster != nil {
		sub.last = append(sub.last[:0], receipt.source...)
	}
	return receipt.written.Load(), nil
}

func (s *Session) subscribePeerDetails(ctx context.Context, payload []byte) (bool, error) {
	return s.subscribePeerPage(ctx, payload, ResourceParentDetails)
}

func (s *Session) subscribePeerPage(ctx context.Context, payload []byte, kind uint32) (bool, error) {
	request, err := ParseResourceSubscriptionRequest(payload)
	if err != nil || uint32(request.ParentKind) != kind || s.server == nil || !s.server.SharedTower || s.server.Registry == nil {
		return false, nil
	}
	if request.ParentKey == 0 {
		return true, nil
	}
	if _, _, _, _, ok := s.detailsAccount(ctx); !ok {
		return true, nil
	}
	s.peerSendMu.Lock()
	defer s.peerSendMu.Unlock()
	s.mu.Lock()
	subscriptions := s.peerPageSubscriptionsLocked(kind)
	previous := subscriptions[request.ParentKey]
	full := previous == nil && len(subscriptions) >= maxPeerDetailsIdentities
	s.mu.Unlock()
	if full {
		return true, nil // status was already sent; allocate no sequence/state
	}
	replacingActive := previous != nil && previous.active.Swap(false)
	sub := &peerDetailsSubscription{kind: kind, account: request.ParentKey}
	if previous != nil {
		sub.characterKey = previous.characterKey
		sub.previousCharacterKey = previous.characterKey
	}
	if subject := s.detailsSubject(ctx, request.ParentKey); subject != nil {
		if scope, ok := capturePeerDetailsScope(ctx, s, subject, request.ParentKey, kind); ok {
			sub.scope = scope
			sub.characterKey = scope.subjectCharacterKey
			sub.active.Store(true)
		}
	}
	// A sparse count row must not retain an earlier same-character member list.
	if replacingActive && !previous.scope.activityCardOnly && sub.scope.activityCardOnly && previous.characterKey == sub.characterKey {
		if _, err := s.sendPeerPageWithdrawal(ctx, previous); err != nil {
			return true, err
		}
	}
	s.mu.Lock()
	subscriptions[request.ParentKey] = sub
	s.mu.Unlock()
	// Install before sampling. A prior source change is in this snapshot; a
	// later source change sees this subscription and refreshes after this send.
	if kind == ResourceParentProfile {
		_, err = s.sendPeerProfile(ctx, sub)
		return true, err
	}
	var roster *bapwire.ParticipationRoster
	var preCaptured *peerDetailsPublication
	if sub.active.Load() && sub.scope.subject != s {
		if err := s.sendPublicCompactUpdateLocked(ctx, sub.scope.subject, sub.account, sub.characterKey, nil); err != nil {
			return true, err
		}
	}
	if sub.active.Load() {
		preCaptured = &peerDetailsPublication{}
		preCaptured.captureSubjectSnapshot(sub.scope.subject, true)
		projection, err := sub.publicDetailsRoster(ctx)
		if err != nil {
			sub.active.Store(false)
			return true, err
		}
		roster = &projection
	}
	_, err = s.sendPeerDetailsWithSnapshot(ctx, sub, roster, preCaptured)
	return true, err
}

func (s *Session) unsubscribePeerDetails(ctx context.Context, payload []byte) error {
	request, err := ParseResourceSubscriptionRequest(payload)
	if err != nil || uint32(request.ParentKind) != ResourceParentDetails && uint32(request.ParentKind) != ResourceParentProfile {
		return nil
	}
	s.mu.Lock()
	sub := s.peerPageSubscriptionsLocked(uint32(request.ParentKind))[request.ParentKey]
	if sub != nil {
		sub.active.Store(false) // revoke before waiting for a queued writer
	}
	s.mu.Unlock()
	if sub == nil {
		return nil
	}
	s.peerSendMu.Lock()
	defer s.peerSendMu.Unlock()
	_, err = s.sendPeerPageWithdrawal(ctx, sub)
	return err
}

func (s *Session) refreshPeerDetails(ctx context.Context, subject *Session) error {
	s.peerSendMu.Lock()
	defer s.peerSendMu.Unlock()
	s.mu.Lock()
	var subscriptions []*peerDetailsSubscription
	for _, sub := range s.allPeerPageSubscriptionsLocked() {
		if sub.active.Load() && sub.scope.subject == subject {
			subscriptions = append(subscriptions, sub)
		}
	}
	s.mu.Unlock()
	for _, sub := range subscriptions {
		valid := false
		if sub.scope.activityCardOnly {
			valid = s.validPeerDetailsScopeMemory(sub)
		} else {
			scope, ok := capturePeerDetailsScope(ctx, s, subject, sub.account, sub.kind)
			valid = ok && scope == sub.scope
		}
		if !valid {
			sub.active.Store(false)
			if _, err := s.sendPeerPageWithdrawal(ctx, sub); err != nil {
				return err
			}
			continue
		}
		if sub.kind == ResourceParentProfile {
			if _, err := s.sendPeerProfile(ctx, sub); err != nil {
				return err
			}
			continue
		}
		preCaptured := &peerDetailsPublication{}
		preCaptured.captureSubjectSnapshot(subject, true)
		roster, err := sub.publicDetailsRoster(ctx)
		if err != nil {
			return err
		}
		body, err := detailsRosterBytes(roster)
		if err != nil {
			return err
		}
		if !bytes.Equal(body, sub.last) {
			if _, err := s.sendPeerDetailsWithSnapshot(ctx, sub, &roster, preCaptured); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Session) revokePeerDetails(ctx context.Context, owner *Session) error {
	return s.revokeMatchingPeerDetails(ctx, func(sub *peerDetailsSubscription) bool {
		return s == owner || sub.scope.subject == owner
	})
}

func (s *Session) revokeMatchingPeerDetails(ctx context.Context, matches func(*peerDetailsSubscription) bool) error {
	s.mu.Lock()
	var subscriptions []*peerDetailsSubscription
	for _, sub := range s.allPeerPageSubscriptionsLocked() {
		if sub.active.Load() && matches(sub) {
			sub.active.Store(false)
			subscriptions = append(subscriptions, sub)
		}
	}
	s.mu.Unlock()
	if len(subscriptions) == 0 || s.closed.Load() {
		return nil
	}
	s.peerSendMu.Lock()
	defer s.peerSendMu.Unlock()
	for _, sub := range subscriptions {
		if _, err := s.sendPeerPageWithdrawal(ctx, sub); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) revokeOwnedPeerDetails(ctx context.Context) {
	if s == nil || s.server == nil || s.server.Registry == nil {
		return
	}
	for _, peer := range s.server.Registry.sessionsForRole("main") {
		_ = peer.revokePeerDetails(ctx, s)
	}
}

type peerDetailsCharacterLifetime struct {
	character  string
	generation uint64
}

func (s *Session) detailsCharacterLifetime(ctx context.Context) peerDetailsCharacterLifetime {
	_, character, err := s.accountProjectionState(ctx)
	if err != nil {
		return peerDetailsCharacterLifetime{}
	}
	s.mu.Lock()
	generation := s.resourceActivity.Generation
	s.mu.Unlock()
	return peerDetailsCharacterLifetime{character: character.ID, generation: generation}
}

// Capture this lifetime before changing the selection. A delayed old selection
// callback must not withdraw a subscription already created for its successor.
func (s *Session) revokeCharacterPeerDetails(ctx context.Context, old peerDetailsCharacterLifetime) {
	if old.character == "" || s == nil || s.server == nil || s.server.Registry == nil {
		return
	}
	for _, peer := range s.server.Registry.sessionsForRole("main") {
		_ = peer.revokeMatchingPeerDetails(ctx, func(sub *peerDetailsSubscription) bool {
			scope := sub.scope
			return scope.requester == s && scope.requesterCharacter == old.character && (scope.requesterGeneration == old.generation || scope.activityCardOnly && scope.requesterGeneration < old.generation) ||
				scope.subject == s && scope.subjectCharacter == old.character && (scope.subjectGeneration == old.generation || scope.activityCardOnly && scope.subjectGeneration < old.generation)
		})
	}
}

// Capture the old room binding under room.mu and its activity generation outside
// room.mu before departure. A later admission on the same main cannot match it.
func (s *Session) revokeTowerPeerDetails(ctx context.Context, room *towerInstance, old []peerDetailsMember) {
	if len(old) == 0 || s == nil || s.server == nil || s.server.Registry == nil {
		return
	}
	matches := func(member peerDetailsMember) bool {
		for _, previous := range old {
			if member == previous {
				return true
			}
		}
		return false
	}
	for _, peer := range s.server.Registry.sessionsForRole("main") {
		_ = peer.revokeMatchingPeerDetails(ctx, func(sub *peerDetailsSubscription) bool {
			scope := sub.scope
			return scope.room == room && (scope.requester == s && matches(scope.requesterMember) || scope.subject == s && matches(scope.subjectMember))
		})
	}
}

func (s *Session) revokeRoomPeerDetails(ctx context.Context, room *towerInstance) {
	if s == nil || s.server == nil || s.server.Registry == nil {
		return
	}
	for _, peer := range s.server.Registry.sessionsForRole("main") {
		_ = peer.revokeMatchingPeerDetails(ctx, func(sub *peerDetailsSubscription) bool {
			return sub.scope.room == room
		})
	}
}
