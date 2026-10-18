package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

// Bound authored sockets and independently admitted current-world managers
// share this same-source checkpoint continuation. Admission proof remains
// role-specific; retained Requested never authenticates a service or fabricates
// a received Current, readiness report, or authored socket assignment.
// The immutable native request is a continuation of one existing lease and
// checkpoint operation. No Current, incident or player readiness is buffered.
// mu serializes follow-up publication with an actual newer Current; retired
// can be set under the activity lock without waiting for a transport write.
type checkpointAuxiliaryRequested struct {
	mu       sync.Mutex
	retired  atomic.Bool
	request  SelectedAccountRequest
	prepared *selectedAccountPreparedPublication
	applied  bool
}

// Only the locked pre-apply C15 guard produces this outcome. It does not
// reinterpret a transport failure or an already applied snapshot deferral.
var errCheckpointAuxiliaryPublicationBusy = fmt.Errorf("%w: checkpoint preload awaits its source publisher", errStoryStreamPending)

func (p *checkpointAuxiliaryReload) retainRequested(request SelectedAccountRequest) {
	if p.requested != nil {
		return // A duplicate does not apply the same semantic delta twice.
	}
	request.Body = bytes.Clone(request.Body)
	p.requested = &checkpointAuxiliaryRequested{request: request}
	p.retainedRequested = true
}

// Acquire the continuation mutex before the activity lock. Ordinary C15 takes
// admission/publication locks, so its execution must happen after releasing
// a.mu. A source Current waits for any in-flight intent and then supersedes it.
func lockCheckpointAuxiliaryRequested(a *activityInstance, s *Session) *checkpointAuxiliaryRequested {
	for {
		a.mu.Lock()
		pending := a.checkpoint.auxiliaryReloads[s].requested
		a.mu.Unlock()
		if pending != nil {
			pending.mu.Lock()
		}
		a.mu.Lock()
		current := a.checkpoint.auxiliaryReloads[s].requested
		if current == pending {
			// Return with a.mu held so a new intent cannot appear between this
			// snapshot and the caller's Current-supersession decision.
			return pending
		}
		a.mu.Unlock()
		if pending != nil {
			pending.mu.Unlock()
		}
	}
}

// Called before the normal story-delivery TryLock region, including after an
// actual primary C15 completes its acquisition burst. Never recursively enter
// the request dispatcher while holding activity or investment locks.
func (s *Session) resumeCheckpointAuxiliaryRequested(ctx context.Context) error {
	a := s.checkpointAuxiliaryActivity()
	if a == nil {
		return nil
	}
	if !a.mu.TryLock() {
		return nil
	}
	var sources []*Session
	for source, proof := range a.checkpoint.auxiliaryReloads {
		if proof.requested != nil || proof.claim != nil {
			sources = append(sources, source)
		}
	}
	a.mu.Unlock()
	var firstError error
	for _, source := range sources {
		if err := source.resumeOwnedCheckpointAuxiliaryRequested(ctx, a); err != nil {
			if firstError == nil {
				firstError = err
			}
		}
	}
	return firstError
}

func (s *Session) resumeOwnedCheckpointAuxiliaryRequested(ctx context.Context, a *activityInstance) error {
	if !a.mu.TryLock() {
		return nil
	}
	pending := a.checkpoint.auxiliaryReloads[s].requested
	a.mu.Unlock()
	if pending != nil && !pending.mu.TryLock() {
		return nil
	}
	if pending != nil {
		defer pending.mu.Unlock()
	}
	if !a.mu.TryLock() {
		return nil
	}
	c := &a.checkpoint
	proof, found := c.auxiliaryReloads[s]
	live := found && proof.requested == pending && (pending == nil || !pending.retired.Load()) && proof.live(ctx, c, s)
	acquired := live && proof.primaryAcquired(c)
	if !live && found && proof.requested == pending {
		proof.retireRequested(s)
		delete(c.auxiliaryReloads, s)
	}
	if live && proof.claim != nil && !proof.claim.retired.Load() {
		if proof.claim.hasAcknowledgement() {
			if err := s.flushCheckpointAuxiliaryClaim(ctx, &proof); err != nil {
				a.mu.Unlock()
				return err
			}
		}
	}
	a.mu.Unlock()
	if !live || !acquired || pending == nil {
		return nil
	}
	if proof.withdrawal != nil {
		if err := s.awaitSelectedAccountPublication(ctx, proof.core, proof.withdrawal); err != nil {
			return err
		}
	}
	if pending.prepared == nil {
		if pending.applied {
			return fmt.Errorf("checkpoint requested continuation lost its publication")
		}
		pending.applied = true
		s.mu.Lock()
		if pending.retired.Load() || s.selectedCore != proof.core || s.resourceJoinGeneration != proof.generation || s.closed.Load() {
			s.mu.Unlock()
			return errStoryStreamPending
		}
		proof.core.Publication.leaving = false
		s.mu.Unlock()
		_, err := s.handleSelectedAccountCoreWithAuthorityPublication(ctx, pending.request, func(rows []SelectedAccountResponse) error {
			if pending.retired.Load() {
				return errStoryStreamPending
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			if pending.retired.Load() || s.selectedCore != proof.core || s.resourceJoinGeneration != proof.generation || s.closed.Load() {
				return errStoryStreamPending
			}
			prepared := &selectedAccountPreparedPublication{rows: clonePublicationRows(rows),
				checkpointRequested: &checkpointAuxiliaryRequestedScope{proof: proof, pending: pending}}
			proof.core.Publication.prepared = prepared
			pending.prepared = prepared
			return nil
		})
		if errors.Is(err, errCheckpointAuxiliaryPublicationBusy) {
			pending.applied = false
			return nil
		}
		if err != nil {
			return err
		}
	}
	if pending.prepared == nil {
		return fmt.Errorf("checkpoint requested continuation produced no preload publication")
	}
	if pending.retired.Load() {
		return nil
	}
	if err := s.awaitSelectedAccountPublication(ctx, proof.core, pending.prepared); err != nil {
		return err
	}
	// Keep the successful receipt until a real Current or retirement. A repeated
	// native Requested before Current must not apply another preload or revision.
	return nil
}

// Caller holds a.mu. Cancel/replacement cannot schedule a failed old preload
// or commit its publication receipt later; authentication remains quarantined
// behind PeerWithdrawn until a real new admission owns another operation.
func (c *checkpointSession) retireCheckpointAuxiliaryRequested() {
	for source, proof := range c.auxiliaryReloads {
		if proof.socket != 0 && proof.requested == nil && proof.claim == nil {
			continue
		}
		proof.retireRequested(source)
	}
}

func (p checkpointAuxiliaryReload) retireRequested(source *Session) {
	if p.claim != nil {
		p.claim.retired.Store(true)
	}
	if p.requested != nil {
		p.requested.retired.Store(true)
	}
	source.mu.Lock()
	if source.selectedCore == p.core && source.resourceJoinGeneration == p.generation {
		p.core.Publication.stop()
		p.core.Publication.leaving = true
	}
	source.mu.Unlock()
}

// The writer cannot take the activity lock: another publisher may own it while
// waiting for this transport. Operation cancellation/supersession retires the
// atomic scope; admission identities and leases have their existing locks.
// These locks are taken separately, never while holding another session lock.
type checkpointAuxiliaryRequestedScope struct {
	proof   checkpointAuxiliaryReload
	pending *checkpointAuxiliaryRequested
}

func (scope *checkpointAuxiliaryRequestedScope) validate(source *Session, receipt *selectedAccountPublicationReceipt) error {
	return validateCheckpointAuxiliaryPublication(source, receipt, scope.proof, scope.pending.retired.Load)
}

// Both preload demand and completion of a delivered old claim belong to the
// exact same authenticated checkpoint operation. Their writer fence shares
// these lease/core checks without acquiring the activity lock.
func validateCheckpointAuxiliaryPublication(source *Session, receipt *selectedAccountPublicationReceipt, p checkpointAuxiliaryReload, retired func() bool) error {
	if retired() || source.closed.Load() || p.primary.closed.Load() || p.main.closed.Load() || source.associatedMain() != p.main {
		return fmt.Errorf("checkpoint preload publication outlived its operation")
	}
	p.main.mu.Lock()
	auxiliary, auxExists := p.main.activityServiceLeases[source.id]
	primary, primaryExists := p.main.activityServiceLeases[p.primary.id]
	bound := p.main.activity == p.activity && p.main.resourceActivity.Generation == p.generation && p.main.resourceActivity.Selection == p.selection &&
		auxExists && auxiliary.Session == source && auxiliary.Generation == p.generation && auxiliary.Role == SelectedAccountCurrentWorldStream && binary.BigEndian.Uint64(auxiliary.Token[:]) == p.token &&
		primaryExists && primary.Session == p.primary && primary.Generation == p.generation && primary.Role == SelectedAccountPrimaryStream && binary.BigEndian.Uint64(primary.Token[:]) == p.primaryToken
	p.main.mu.Unlock()
	p.primary.mu.Lock()
	bound = bound && p.primary.selectedCore == p.primaryCore && p.primary.resourceJoinGeneration == p.generation &&
		p.primaryCore.Join.Identity == p.primaryJoin && p.primaryCore.Join.ServiceToken == p.primaryToken
	p.primary.mu.Unlock()
	source.mu.Lock()
	defer source.mu.Unlock()
	roleBound := source.activity == nil && source.restorationSocket == 0
	if p.socket != 0 {
		roleBound = source.activity == p.activity && source.restorationSocket == p.socket
	}
	bound = bound && !retired() && !source.closed.Load() && !p.primary.closed.Load() && !p.main.closed.Load() &&
		source.selectedCore == p.core && receipt.core == p.core && receipt.generation == p.generation && source.resourceJoinGeneration == p.generation &&
		source.selectedCoreOwned && source.resourceServiceOwned && source.resourceJoinRole == SelectedAccountCurrentWorldStream && roleBound &&
		source.resourceJoin != nil && source.resourceJoin.Identity == p.join && source.resourceJoin.ServiceToken == p.token && binary.BigEndian.Uint64(source.serviceToken[:]) == p.token &&
		source.restorationWire().sensorEpoch == p.sourceEpoch && p.core.Publication.prepared == receipt.prepared && receipt.prepared.finished == receipt.finished
	if !bound {
		return fmt.Errorf("checkpoint preload publication lost its admitted owner")
	}
	return nil
}

// Caller holds a.mu. Primary publication must have committed, not merely
// prepared source acquisition or observed descriptive auxiliary Requested.
func (p checkpointAuxiliaryReload) primaryAcquired(c *checkpointSession) bool {
	return c.primarySceneAcquired(p.primary)
}
