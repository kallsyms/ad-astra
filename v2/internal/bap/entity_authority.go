package bap

import (
	"context"
	"fmt"
)

// EntityAuthorityMask is three 4096-bit class masks. SourceMapSlot belongs to
// the request's ownership namespace; masks from different groups cannot merge.
// The optional C19 three-bit biased enum has no established policy meaning.
type EntityAuthorityMask struct {
	SourceMapSlot uint8
	Entities      [entityMaskBytes]byte
	UnknownKind   *int8
}

func parseEntityAuthorityMask(body []byte, abandonment bool) (EntityAuthorityMask, error) {
	r := newBubbleReader(body)
	value := EntityAuthorityMask{SourceMapSlot: uint8(r.u(8))}
	for i := range value.Entities {
		value.Entities[i] = uint8(r.u(8))
	}
	if abandonment {
		value.UnknownKind = resourcePointer(int8(r.u(3)) - 1)
	}
	if !r.padding() {
		return value, fmt.Errorf("invalid entity authority mask")
	}
	return value, nil
}

// EntityAuthorityClaim is S17. The observed solo authority-kind is 4, encoded
// with bias 1 in three bits; 0xa0 was this enum plus padding, not an opaque tail.
type EntityAuthorityClaim struct {
	Epoch       uint8
	Entities    [entityMaskBytes]byte
	UnknownKind int8
}

func (c EntityAuthorityClaim) marshal() ([]byte, error) {
	if c.UnknownKind < -1 || c.UnknownKind > 6 {
		return nil, fmt.Errorf("entity authority claim enum")
	}
	var w SchemaBitWriter
	w.WriteUint(uint64(c.Epoch), 8)
	for _, v := range c.Entities {
		w.WriteUint(uint64(v), 8)
	}
	w.WriteUint(uint64(c.UnknownKind+1), 3)
	return w.Bytes(), nil
}

type EntityAuthorityPurge struct {
	UnknownKind uint8
	Entities    [entityMaskBytes]byte
}

func parseEntityAuthorityPurge(body []byte) (EntityAuthorityPurge, error) {
	r := newBubbleReader(body)
	p := EntityAuthorityPurge{UnknownKind: uint8(r.u(3))}
	for i := range p.Entities {
		p.Entities[i] = uint8(r.u(8))
	}
	if !r.padding() {
		return p, fmt.Errorf("invalid entity authority purge")
	}
	return p, nil
}
func (p EntityAuthorityPurge) acknowledgement(epoch uint8) []byte {
	var w SchemaBitWriter
	w.WriteUint(uint64(p.UnknownKind), 3)
	w.WriteUint(uint64(epoch), 8)
	for _, v := range p.Entities {
		w.WriteUint(uint64(v), 8)
	}
	return w.Bytes()
}

// A request carries its source map slot but no generation. Retain processed
// masks until an explicit Current enters that map again, or the account's wire
// is replaced. Reacquiring sensor ownership during departure is not a new visit.
// Ordered transport cannot distinguish an application replay from an old visit
// after that boundary; it does reject repeated transport deliveries separately.
type deliveredEntityAuthorityClaim struct {
	claim           EntityAuthorityClaim
	acknowledgement *EntityAuthorityPurge // Received ordinary purge; valid later C0e follows its successful S18 write.
}

// A departed stream can receive a purge after its leave has retired the wire.
// Preserve values from this source's committed claims, not queued publications
// or pointers into the mutable release state. This receipt grants no authority.
type departedEntityAuthorityClaims struct {
	sourceMapSlot uint8
	claims        []EntityAuthorityClaim
}

// Caller holds Session.mu. prepareEntityAuthority writes into a detached copy;
// deliveredClaims reaches this wire only after its whole publication succeeds.
func (b *towerBubbleState) snapshotDepartedEntityClaims() *departedEntityAuthorityClaims {
	if b.current == nil {
		return nil
	}
	slot, valid := sensorSlotForBubble(b.current.Index)
	if !valid || !b.sensorReleased[slot] {
		return nil
	}
	release := b.entityReleases[uint8(slot)]
	if release == nil || !release.withdrawn || len(release.deliveredClaims) == 0 {
		return nil
	}
	snapshot := &departedEntityAuthorityClaims{sourceMapSlot: uint8(slot)}
	for _, delivery := range release.deliveredClaims {
		snapshot.claims = append(snapshot.claims, delivery.claim)
	}
	return snapshot
}

type entityAuthorityRelease struct {
	membershipWithdrawn bool
	entered             bool
	claimed             [entityMaskBytes]byte
	withdrawn           bool
	pendingClaim        *[entityMaskBytes]byte
	pendingClaimEpoch   uint8                           // Emitted first S17, independent of later entity-counter advances.
	pendingClaimKind    int8                            // Typed biased enum used by that same whole-written first claim.
	deliveredClaims     []deliveredEntityAuthorityClaim // Separate S17 contributions, not a larger readiness barrier.
}

// A whole-written source abdication may clear its membership ordinal before
// the client's next Current update. The retained native observation and the
// entity release must belong to that same source.
func (b *towerBubbleState) matchesCurrentOrReleased(source, observed bubbleReference) bool {
	if b.current == nil {
		return false
	}
	if *b.current == source {
		return true
	}
	released := source
	released.Ordinal = -1
	if *b.current != released || observed != source {
		return false
	}
	slot, ok := sensorSlotForBubble(source.Index)
	if !ok || !b.sensorReleased[slot] {
		return false
	}
	release := b.entityReleases[byte(slot)]
	return release != nil && release.entered && release.withdrawn && release.membershipWithdrawn &&
		release.claimed != ([entityMaskBytes]byte{})
}

func (b *towerBubbleState) setCurrent(next *bubbleReference) {
	oldSlot, oldValid := -1, false
	if b.current != nil {
		oldSlot, oldValid = sensorSlotForBubble(b.current.Index)
	}
	nextSlot, nextValid := sensorSlotForBubble(next.Index)
	if nextValid != oldValid || nextValid && nextSlot != oldSlot {
		b.claimEpochStarted = false
		if nextValid && b.entityReleases != nil {
			if release := b.entityReleases[byte(nextSlot)]; release != nil && !release.entered {
				// A source-indexed initial abdication can precede its first
				// Current. Keep that operation through first scene entry.
				release.entered = true
			} else {
				delete(b.entityReleases, byte(nextSlot))
			}
		}
	}
	b.current = next
}

// entityAuthorityResponses requires the session and bubble locks. Native
// 008e674c applies only received set bits and accepts the current epoch as well
// as current+1. Each request can therefore finish without an aggregation timer.
// 0091f914 independently produces abdication and optional per-map abandonment;
// abandonment is neither a terminator nor permission to withdraw Current.
func (b *towerBubbleState) entityAuthorityResponses(token [8]byte, value EntityAuthorityMask, abdicate bool) []SelectedAccountResponse {
	if b.entityReleases == nil {
		b.entityReleases = make(map[byte]*entityAuthorityRelease)
	}
	release := b.entityReleases[value.SourceMapSlot]
	if release == nil {
		release = &entityAuthorityRelease{}
		if b.current != nil {
			if slot, valid := sensorSlotForBubble(b.current.Index); valid && byte(slot) == value.SourceMapSlot {
				release.entered = true
			}
		}
		b.entityReleases[value.SourceMapSlot] = release
	}
	firstClaim := release.claimed == ([entityMaskBytes]byte{})
	var delta [entityMaskBytes]byte
	for i, value := range value.Entities {
		delta[i] = value &^ release.claimed[i]
		release.claimed[i] |= value
	}
	var responses []SelectedAccountResponse
	// Source-map authority is independent of membership Current. Initial
	// Moon abdication can precede Current; its explicit, locally owned map
	// still withdraws (June 16 17:22, request 360 / map update 365).
	slot := int(value.SourceMapSlot)
	if abdicate && !release.withdrawn && slot < 64 && b.sensorOwner != 0 &&
		b.sensorOwners[slot].enabled && b.sensorOwners[slot].owner == b.sensorOwner {
		release.withdrawn = true
		b.handoff = true
		b.crossed = true
		b.setPendingScene(nil)
		responses = append(responses, b.sensorMapResponse(token, slot, false))
		b.sensorReleased[slot] = true
	}
	// Map withdrawal and membership withdrawal are independent. An empty
	// abdication can be followed by an entity-bearing fragment in the same
	// source lifetime, after its map owner has already been withdrawn.
	if release.withdrawn && !release.membershipWithdrawn && release.claimed != ([entityMaskBytes]byte{}) && b.current != nil && b.current.Ordinal >= 0 {
		if currentSlot, valid := sensorSlotForBubble(b.current.Index); valid && currentSlot == slot {
			release.membershipWithdrawn = true
			ref := *b.current
			ref.Ordinal = -1
			b.current = &ref
			responses = append(responses, b.response(token, SAReplicateMembership, b.membership(bubbleDelta{Current: &ref}, false)))
		}
	}

	if delta != ([entityMaskBytes]byte{}) {
		if firstClaim && !b.claimEpochStarted {
			b.epoch++
			b.claimEpochStarted = true
		}
		// A purge may have advanced the epoch since an earlier contribution.
		// Never replay the old epoch stored at the beginning of a crossing.
		claim := EntityAuthorityClaim{Epoch: b.epoch, Entities: delta, UnknownKind: 4}
		body, _ := claim.marshal()
		responses = append(responses, b.response(token, 0x17, body))
		release.deliveredClaims = append(release.deliveredClaims, deliveredEntityAuthorityClaim{claim: claim})
		if firstClaim {
			first := delta
			release.pendingClaim = &first
			release.pendingClaimEpoch = b.epoch
			release.pendingClaimKind = 4
		}
	}
	b.refreshEntityPurgeReadiness()

	return responses
}

func cloneEntityReleases(source map[byte]*entityAuthorityRelease) map[byte]*entityAuthorityRelease {
	result := make(map[byte]*entityAuthorityRelease, len(source))
	for slot, release := range source {
		copy := *release
		copy.deliveredClaims = append([]deliveredEntityAuthorityClaim(nil), release.deliveredClaims...)
		result[slot] = &copy
	}
	return result
}

func sameEntityAuthorityRelease(left, right *entityAuthorityRelease) bool {
	if left.membershipWithdrawn != right.membershipWithdrawn || left.entered != right.entered ||
		left.claimed != right.claimed || left.withdrawn != right.withdrawn || left.pendingClaim != right.pendingClaim ||
		left.pendingClaimEpoch != right.pendingClaimEpoch || left.pendingClaimKind != right.pendingClaimKind ||
		len(left.deliveredClaims) != len(right.deliveredClaims) {
		return false
	}
	for index, delivery := range left.deliveredClaims {
		if delivery != right.deliveredClaims[index] {
			return false
		}
	}
	return true
}

// prepareEntityAuthority reserves counters while Session.mu is held. The
// lifetime and once-only publication state remain detached until write success.
func (b *towerBubbleState) prepareEntityAuthority(token [8]byte, value EntityAuthorityMask, abdicate bool) (towerBubbleState, []SelectedAccountResponse) {
	next := *b
	next.entityReleases = cloneEntityReleases(b.entityReleases)
	responses := next.entityAuthorityResponses(token, value, abdicate)
	b.responseContext = next.responseContext
	b.sensorSequence = next.sensorSequence
	b.revision = next.revision
	return next, responses
}

// publishEntityAuthority runs with bubbleMu held, serializing Current, purge,
// and release requests. Other publishers may advance wire counters while the
// writer runs, so commit only release fields, never a stale whole-wire copy.
// A partial transport write returns an error to the session loop, which closes
// that connection. Its uncertain prefix is never retried on the same stream.
func (s *Session) publishEntityAuthority(ctx context.Context, b *towerBubbleState, core *selectedAccountCore, next towerBubbleState, responses []SelectedAccountResponse) error {
	s.mu.Lock()
	staleScene := b.sensorEpoch != next.sensorEpoch
	s.mu.Unlock()
	if staleScene {
		return nil
	}
	if err := s.enqueueSelectedAccountResponsesAndWait(ctx, responses, false); err != nil {
		return err
	}
	s.mu.Lock()
	if s.closed.Load() || s.selectedCore != core || s.restorationWire() != b {
		s.mu.Unlock()
		return fmt.Errorf("entity authority publication outlived its account")
	}
	if b.sensorEpoch != next.sensorEpoch {
		// A newer reset already supersedes this delivered state. Lair holds
		// activity.mu through publication, preventing reset/claim queue races.
		s.mu.Unlock()
		return nil
	}
	b.commitEntityAuthority(next)
	s.mu.Unlock()
	s.observeSelectedAccountResponses(responses)
	return nil
}

// The caller owns Session.mu and has validated the source lifetime.
func (b *towerBubbleState) commitEntityAuthority(next towerBubbleState) {
	b.entityReleases = next.entityReleases
	b.claimEpochStarted = next.claimEpochStarted
	b.epoch = next.epoch
	b.handoff, b.crossed = next.handoff, next.crossed
	b.purgeReceived = next.purgeReceived
	b.pendingScene = next.pendingScene
	b.pendingDestinationScene = next.pendingDestinationScene
	b.current = next.current
	b.sensorReleased = next.sensorReleased
	b.sensorOwners = next.sensorOwners
}

// The purge identifies entities, not a source map. A first claim can contain
// locally handled entities as well as entities requiring purge, so require an
// intersection with its pending evidence, not completion of the entire mask.
// Later contributions do not enlarge or reopen this scene-readiness barrier.
func (b *towerBubbleState) acknowledgeEntityPurge(purge EntityAuthorityPurge) {
	for _, release := range b.entityReleases {
		for index := range release.deliveredClaims {
			delivery := &release.deliveredClaims[index]
			if delivery.acknowledgement == nil && entityPurgeMatchesClaim(purge, delivery.claim) {
				value := purge
				delivery.acknowledgement = &value
			}
		}
		if release.pendingClaim == nil {
			continue
		}
		for i, value := range purge.Entities {
			if value&release.pendingClaim[i] != 0 {
				release.pendingClaim = nil
				break
			}
		}
	}
	b.refreshEntityPurgeReadiness()
}

// A received purge can acknowledge a locally selected subset, but it cannot
// combine unrelated contributions into new retained checkpoint authority.
func entityPurgeMatchesClaim(purge EntityAuthorityPurge, claim EntityAuthorityClaim) bool {
	if purge.UnknownKind != uint8(claim.UnknownKind+1) {
		return false
	}
	intersects := false
	for index, bits := range purge.Entities {
		if bits & ^claim.Entities[index] != 0 {
			return false
		}
		intersects = intersects || bits&claim.Entities[index] != 0
	}
	return intersects
}

func (b *towerBubbleState) refreshEntityPurgeReadiness() {
	b.purgeReceived = true
	for slot, released := range b.sensorReleased {
		if !released {
			continue
		}
		if release := b.entityReleases[byte(slot)]; release != nil && release.pendingClaim != nil {
			b.purgeReceived = false
			return
		}
	}
}
