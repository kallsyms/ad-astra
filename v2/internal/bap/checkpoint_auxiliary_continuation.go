package bap

import "context"

// This is scheduling ownership for an existing immutable Requested, not another
// request queue. The admitted source's ordinary publication timer retries the
// same continuation when a nonblocking activity/intent lock attempt misses.
// Session.mu protects the pointer; the operation's atomic retirement and the
// existing publication writer fence still govern all semantic work and bytes.
type checkpointAuxiliaryContinuation struct {
	proof   checkpointAuxiliaryReload
	pending *checkpointAuxiliaryRequested
	ctx     context.Context
}

// Caller holds the activity lock. Arm at retention, including before primary
// acquisition: a successful acquire callback must not be the only wake source.
func (p checkpointAuxiliaryReload) scheduleRequestedContinuation(ctx context.Context, source *Session) {
	if p.requested == nil || p.requested.retired.Load() {
		return
	}
	if source.lifetime != nil {
		ctx = source.lifetime
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	if source.selectedCore != p.core || source.resourceJoinGeneration != p.generation || source.closed.Load() || ctx.Err() != nil {
		return
	}
	publication := &p.core.Publication
	if publication.continuation == nil || publication.continuation.pending != p.requested {
		// The one timer closes over its wake owner. Rebind it when a newer
		// intent takes this same core; an old callback cannot strand that work.
		if publication.timer != nil {
			publication.timer.Stop()
			publication.timer = nil
		}
		publication.continuation = &checkpointAuxiliaryContinuation{proof: p, pending: p.requested, ctx: ctx}
	}
	source.scheduleSelectedAccountPublication(ctx, p.core)
}

// Caller holds source.mu. Receipt completion is checked under its writer lock;
// the intent mutex is never acquired while holding a session lock.
func (s *Session) ownsCheckpointAuxiliaryContinuation(core *selectedAccountCore, wake *checkpointAuxiliaryContinuation) bool {
	return wake != nil && core == wake.proof.core && core.Publication.continuation == wake && s.selectedCore == core &&
		s.resourceJoinGeneration == wake.proof.generation && !s.closed.Load() &&
		!wake.pending.retired.Load() && wake.ctx.Err() == nil
}

// No activity/intent lock is held on entry. A busy attempt leaves the exact
// wake installed for the same half-second publication worker, without needing
// another client packet. Cancellation/supersession clears only its own owner.
func (s *Session) resumeCheckpointAuxiliaryContinuation(core *selectedAccountCore, wake *checkpointAuxiliaryContinuation) error {
	s.mu.Lock()
	owned := s.ownsCheckpointAuxiliaryContinuation(core, wake)
	if !owned && core.Publication.continuation == wake {
		core.Publication.continuation = nil
	}
	s.mu.Unlock()
	if !owned {
		return nil
	}
	err := s.resumeOwnedCheckpointAuxiliaryRequested(wake.ctx, wake.proof.activity)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ownsCheckpointAuxiliaryContinuation(core, wake) {
		if core.Publication.continuation == wake {
			core.Publication.continuation = nil
		}
		return nil // An old waiter cannot close or reschedule its replacement.
	}
	if prepared := wake.pending.prepared; prepared != nil && prepared.written {
		core.Publication.continuation = nil
		if core.Publication.timer != nil {
			core.Publication.timer.Stop()
			core.Publication.timer = nil
		}
		s.scheduleSelectedAccountPublication(wake.ctx, core)
	} else {
		s.scheduleSelectedAccountPublication(wake.ctx, core)
	}
	return err
}
