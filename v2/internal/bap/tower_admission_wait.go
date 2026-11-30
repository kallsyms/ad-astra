package bap

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
)

type towerPendingAdmission struct {
	join   SelectedAccountJoin
	main   *Session
	cancel context.CancelFunc
	done   chan struct{}
}

type towerDirectorReservationReceipt struct {
	host     *Session
	identity [32]byte
}

func (s *Session) towerAdmissionMain(a *towerInstance) (*Session, error) {
	if s.server == nil || s.server.Registry == nil {
		return s.sharedTowerMain, nil // Detached codec/behavior fixtures.
	}
	r := s.server.Registry
	r.towerMu.Lock()
	defer r.towerMu.Unlock()
	if s.sharedTower != a || s.sharedTowerMain == nil {
		return nil, fmt.Errorf("tower admission lost its original room binding")
	}
	return s.sharedTowerMain, nil
}

// Caller holds room.mu. Closing and replacing the channel makes registration
// and every state recheck atomic without holding the gameplay event lock.
func (a *towerInstance) notifyTowerAdmissionLocked() {
	if a.admissionChanged != nil {
		close(a.admissionChanged)
		a.admissionChanged = nil
	}
}

// Public Director membership already authorizes this account's own C03. Direct
// fireteam joins instead require the host's C0c. Both retain the original host's
// typed bootstrap; neither may synthesize its scoreboard/global/world state.
func (a *towerInstance) guestAdmissionReadyLocked(main *Session, identity []byte) (bool, error) {
	if a.retired || !a.members[main] || a.host == nil || a.host.closed.Load() {
		return false, fmt.Errorf("tower host retired before guest admission")
	}
	if a.world == nil || a.world.closed.Load() || a.scoreboard == nil || !a.bootstrapReady {
		return false, nil
	}
	if a.directorMembers[main] {
		return true, nil
	}
	if a.state.Counters[1] != nil {
		hostSlot := a.streams[a.world]
		for slot, group := range a.state.Slots {
			if slot < worldPlayerLimit("tower") && slot != hostSlot && *a.state.Counters[1]&(1<<slot) != 0 &&
				len(group.Identity) == 40 && bytes.Equal(group.Identity[:32], identity[:32]) {
				return true, nil
			}
		}
	}
	return false, nil
}

// A service lease has a selection/connection lifetime, not a fifteen-second
// write deadline. Defer startup without blocking the reader: its EOF cancels
// the connection context, selection exit cancels the pending request, and host
// retirement wakes the same exact room waiter. Actual writes remain bounded.
func (s *Session) deferTowerHostAdmission(ctx context.Context, a *towerInstance, req SelectedAccountRequest) (bool, error) {
	main, err := s.towerAdmissionMain(a)
	if err != nil {
		return false, err
	}
	a.mu.Lock()
	isGuest := main != a.host
	a.mu.Unlock()
	if !isGuest {
		return false, nil
	}
	_, join, err := ParseSelectedAccountJoinRequest(req.Marshal())
	if err != nil {
		return false, err
	}
	identity := join.Identity.Marshal()
	a.mu.Lock()
	if pending := a.pendingAdmissions[s]; pending != nil {
		a.mu.Unlock()
		if pending.join.Identity != join.Identity || pending.join.ServiceToken != join.ServiceToken {
			return false, fmt.Errorf("pending Tower admission changed identity")
		}
		return true, nil
	}
	ready, err := a.guestAdmissionReadyLocked(main, identity)
	if ready || err != nil {
		a.mu.Unlock()
		return false, err
	}
	wait, cancel := context.WithCancel(ctx)
	pending := &towerPendingAdmission{join: join, main: main, cancel: cancel, done: make(chan struct{})}
	if a.pendingAdmissions == nil {
		a.pendingAdmissions = make(map[*Session]*towerPendingAdmission)
	}
	a.pendingAdmissions[s] = pending
	a.mu.Unlock()
	go func() {
		defer close(pending.done)
		defer cancel()
		defer func() {
			a.mu.Lock()
			if a.pendingAdmissions[s] == pending {
				delete(a.pendingAdmissions, s)
			}
			a.mu.Unlock()
		}()
		err := s.awaitTowerHostAdmission(wait, a, main, identity)
		if err == nil {
			err = s.completeDeferredTowerAdmission(wait, a, main, req, join)
		}
		if err != nil && wait.Err() == nil {
			slog.Warn("deferred Tower admission failed", "session", s.id, "error", err)
			if s.conn != nil {
				_ = s.conn.Close()
			}
		}
	}()
	return true, nil
}

func (s *Session) awaitTowerHostAdmission(ctx context.Context, a *towerInstance, main *Session, identity []byte) error {
	for {
		a.mu.Lock()
		ready, err := a.guestAdmissionReadyLocked(main, identity)
		if ready || err != nil {
			a.mu.Unlock()
			return err
		}
		if a.admissionChanged == nil {
			a.admissionChanged = make(chan struct{})
		}
		changed := a.admissionChanged
		a.mu.Unlock()
		select {
		case <-changed:
		case <-s.connectionDone():
			return fmt.Errorf("tower guest disconnected before host admission")
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (s *Session) completeDeferredTowerAdmission(ctx context.Context, a *towerInstance, main *Session, req SelectedAccountRequest, join SelectedAccountJoin) error {
	if main == nil || s.associatedMain() != main {
		return fmt.Errorf("deferred Tower admission lost investment owner")
	}
	a.events.Lock()
	defer a.events.Unlock()
	main.resourcePublishMu.Lock()
	leaseErr := s.validateActivityServiceLease(join)
	main.resourcePublishMu.Unlock()
	if leaseErr != nil {
		return leaseErr
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := a.flushDepartures(ctx); err != nil {
		return err
	}
	bound, err := s.towerAdmissionMain(a)
	if err != nil || bound != main {
		return fmt.Errorf("deferred Tower admission changed investment binding")
	}
	_, err = s.joinSharedTowerForMain(ctx, a, main, req)
	return err
}

// Caller holds room.events. Public discovery authorizes the selected account,
// while its own validated C03 supplies the native identity. Publish that typed
// reservation to the original host before making the guest a live recipient.
func (s *Session) reserveDirectorTowerGuest(ctx context.Context, a *towerInstance, main *Session, join SelectedAccountJoin) error {
	a.mu.Lock()
	if !a.directorMembers[main] {
		a.mu.Unlock()
		return nil
	}
	ready, err := a.guestAdmissionReadyLocked(main, join.Identity.Marshal())
	if err != nil || !ready {
		a.mu.Unlock()
		if err != nil {
			return err
		}
		return fmt.Errorf("public Tower guest arrived before host bootstrap")
	}
	identity := join.Identity.Marshal()
	var prefix [32]byte
	copy(prefix[:], identity)
	host := a.world
	if receipt := a.directorReservations[main]; receipt.host == host && receipt.identity == prefix {
		a.mu.Unlock()
		return nil
	}
	delta, err := reserveTowerPeers(a.state, a.streams[a.world], [][]byte{identity})
	if err != nil {
		a.mu.Unlock()
		return err
	}
	delta.Revision = a.state.Revision + 1
	mergeTowerMembership(&a.state, delta)
	for slot, group := range delta.Slots {
		if group.Identity != nil {
			a.reservationRevision[slot] = delta.Revision
			a.deferredReservationRelease[slot] = nil
		}
	}
	a.notifyTowerAdmissionLocked()
	a.mu.Unlock()
	if err := a.publishMembership(ctx, delta, nil); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired || a.world != host || host.closed.Load() || !a.members[main] {
		return fmt.Errorf("public Tower reservation lost host publication")
	}
	if a.directorReservations == nil {
		a.directorReservations = make(map[*Session]towerDirectorReservationReceipt)
	}
	a.directorReservations[main] = towerDirectorReservationReceipt{host: host, identity: prefix}
	return nil
}
