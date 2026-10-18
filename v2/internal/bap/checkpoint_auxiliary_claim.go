package bap

import (
	"context"
	"fmt"
	"sync/atomic"
)

// Each contribution is an exact S17 already wholly published by the retiring
// source. The first contribution alone supplies the existing scene-readiness
// barrier; later contributions can owe acknowledgements without enlarging it.
type checkpointAuxiliaryClaimContribution struct {
	claim                     EntityAuthorityClaim
	acknowledgement           *EntityAuthorityPurge
	prepared                  *selectedAccountPreparedPublication
	ackEpoch                  byte
	completedBeforeWithdrawal bool
}

// Entity claim/ack counters, source sensor epoch and primary reset epoch are
// separate domains. None of these old masks grants authority in the fresh peer.
type checkpointAuxiliaryClaim struct {
	retired          atomic.Bool
	contributions    []*checkpointAuxiliaryClaimContribution
	entityEpoch      byte
	otherPending     bool
	firstPending     bool
	sourceOccurrence uint64
}

func retainCheckpointAuxiliaryClaim(wire towerBubbleState, scene bubbleReference) *checkpointAuxiliaryClaim {
	slot, valid := sensorSlotForBubble(scene.Index)
	if !valid {
		return nil
	}
	release := wire.entityReleases[byte(slot)]
	if release == nil || !release.entered || !release.withdrawn || len(release.deliveredClaims) == 0 {
		return nil
	}
	claim := &checkpointAuxiliaryClaim{entityEpoch: wire.epoch, firstPending: release.pendingClaim != nil}
	for _, delivered := range release.deliveredClaims {
		claim.contributions = append(claim.contributions, &checkpointAuxiliaryClaimContribution{
			claim: delivered.claim, acknowledgement: delivered.acknowledgement,
			completedBeforeWithdrawal: delivered.acknowledgement != nil,
		})
	}
	for other, lineage := range wire.entityReleases {
		if int(other) != slot && lineage.pendingClaim != nil {
			claim.otherPending = true
		}
	}
	return claim
}

// Caller owns source.mu. Only the first whole-written acknowledgement is an
// admission barrier, matching ordinary pendingClaim semantics. A later native
// Current can supersede the remaining old receipts through the normal path.
func (claim *checkpointAuxiliaryClaim) firstAcknowledged() bool {
	first := claim.contributions[0]
	return !claim.firstPending || first.prepared != nil && first.prepared.written
}

// Caller owns the activity lock. Retained facts are independent of preparation:
// a one-shot acknowledgement can arrive behind a failed withdrawal or preload.
func (claim *checkpointAuxiliaryClaim) hasAcknowledgement() bool {
	for _, contribution := range claim.contributions {
		if contribution.acknowledgement != nil && !contribution.completedBeforeWithdrawal {
			return true
		}
	}
	return false
}

// Caller holds the operation lock and, when present, the existing Requested
// continuation mutex. Match a nonempty subset of one delivered contribution;
// a union of unrelated masks cannot borrow this old source's authority.
func (s *Session) acknowledgeCheckpointAuxiliaryClaim(ctx context.Context, proof *checkpointAuxiliaryReload, req SelectedAccountRequest) error {
	claim := proof.claim
	purge, err := parseEntityAuthorityPurge(req.Body)
	if err != nil {
		return err
	}
	if claim == nil || claim.retired.Load() {
		return fmt.Errorf("checkpoint purge has no matching delivered claim")
	}
	for _, contribution := range claim.contributions {
		if !entityPurgeMatchesClaim(purge, contribution.claim) {
			continue
		}
		if contribution.acknowledgement != nil {
			if *contribution.acknowledgement != purge {
				return fmt.Errorf("checkpoint purge changed its frozen contribution acknowledgement")
			}
		} else {
			// Retain before every fallible wait. Each contribution keeps its
			// own immutable fact and frozen receipt, including completed ones.
			contribution.acknowledgement = &purge
		}
		return s.flushCheckpointAuxiliaryClaim(ctx, proof)
	}
	return fmt.Errorf("checkpoint purge has no matching delivered contribution")
}

func (s *Session) flushCheckpointAuxiliaryClaim(ctx context.Context, proof *checkpointAuxiliaryReload) error {
	claim := proof.claim
	if claim == nil || claim.retired.Load() || !claim.hasAcknowledgement() {
		return nil
	}
	if proof.withdrawal != nil {
		if err := s.awaitSelectedAccountPublication(ctx, proof.core, proof.withdrawal); err != nil {
			return err
		}
	}
	for _, contribution := range claim.contributions {
		if contribution.acknowledgement == nil || contribution.completedBeforeWithdrawal {
			continue
		}
		if contribution.prepared != nil {
			if err := s.awaitSelectedAccountPublication(ctx, proof.core, contribution.prepared); err != nil {
				return err
			}
			continue
		}
		if err := s.publishCheckpointAuxiliaryClaim(ctx, proof, contribution); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) publishCheckpointAuxiliaryClaim(ctx context.Context, proof *checkpointAuxiliaryReload, contribution *checkpointAuxiliaryClaimContribution) error {
	claim := proof.claim
	// One source owns one publication slot. Finish a previous preload/claim
	// receipt before preparing this contribution; there is no second outbox.
	s.mu.Lock()
	pending := proof.core.Publication.prepared
	s.mu.Unlock()
	if pending != nil {
		if err := s.awaitSelectedAccountPublication(ctx, proof.core, pending); err != nil {
			return err
		}
	}
	s.mu.Lock()
	wire := s.restorationWire()
	expectedEpoch := claim.entityEpoch
	for _, completed := range claim.contributions {
		if completed.prepared != nil && completed.prepared.written {
			expectedEpoch++
		}
	}
	if claim.retired.Load() || s.selectedCore != proof.core || !proof.core.PeerWithdrawn ||
		proof.core.PhaseScenes.occurrence != claim.sourceOccurrence || wire.epoch != expectedEpoch {
		s.mu.Unlock()
		return fmt.Errorf("checkpoint delivered claim outlived its source occurrence")
	}
	before := *wire
	before.entityReleases = cloneEntityReleases(wire.entityReleases)
	before.pendingScene = append([]byte(nil), wire.pendingScene...)
	if wire.current != nil {
		before.current = resourcePointer(*wire.current)
	}
	next := before
	next.epoch++
	// Only the first contribution clears this source's ordinary readiness
	// obligation, even when a later contribution is acknowledged first.
	next.purgeReceived = !claim.otherPending && (claim.firstAcknowledged() || contribution == claim.contributions[0])
	prepared := &selectedAccountPreparedPublication{
		rows:            []SelectedAccountResponse{NewSelectedAccountResponse(s.serviceToken, 0x18, contribution.acknowledgement.acknowledgement(next.epoch))},
		entity:          &selectedAccountEntityPublication{wire: wire, before: before, next: next},
		checkpointClaim: &checkpointAuxiliaryClaimScope{proof: *proof, claim: claim, contribution: contribution},
	}
	contribution.prepared, contribution.ackEpoch = prepared, next.epoch
	proof.core.Publication.prepared = prepared
	s.mu.Unlock()
	return s.awaitSelectedAccountPublication(ctx, proof.core, prepared)
}

type checkpointAuxiliaryClaimScope struct {
	proof        checkpointAuxiliaryReload
	claim        *checkpointAuxiliaryClaim
	contribution *checkpointAuxiliaryClaimContribution
}

func (scope *checkpointAuxiliaryClaimScope) validate(source *Session, receipt *selectedAccountPublicationReceipt) error {
	if err := validateCheckpointAuxiliaryPublication(source, receipt, scope.proof, scope.claim.retired.Load); err != nil {
		return err
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	if scope.claim.retired.Load() || source.selectedCore != scope.proof.core ||
		scope.proof.core.PhaseScenes.occurrence != scope.claim.sourceOccurrence || scope.contribution.prepared != receipt.prepared {
		return fmt.Errorf("checkpoint purge acknowledgement lost its source occurrence")
	}
	return nil
}
