package bap

import (
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

func awaitLeaveResult(t *testing.T, ctx context.Context, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		t.Fatal(ctx.Err())
		return ctx.Err()
	}
}

func TestLeaveDrainsExistingReplicationBeforeRetirement(t *testing.T) {
	t.Parallel()
	for _, late := range []bool{false, true} {
		name := "failed_write_retry"
		if late {
			name = "canceled_wait_late_write"
		}
		t.Run(name, func(t *testing.T) {
			s, core, ctx := pendingWithdrawalForTest(t)
			// A C15 withdrawal with no following C20 remains ordinary replication.
			core.Publication.pending.globals = []SelectedAccountResponse{NewSelectedAccountResponse(s.serviceToken, 2, []byte{1})}
			core.Publication.ctx = ctx
			operation, cancel := context.WithCancel(ctx)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- s.leaveSelectedAccount(operation, core) }()
			batch := nextStoryBatch(t, ctx, s)
			rows := feedbackBatchRows(t, batch)
			if len(rows) != 2 || rows[0].RowKind != SAReplicateMembership || rows[1].RowKind != 2 {
				t.Fatal("leave lost ordinary pending replication")
			}
			if late {
				cancel()
				if err := awaitLeaveResult(t, ctx, done); !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
				if err := finishStoryBatch(s, batch); err != nil {
					t.Fatal(err)
				}
			} else {
				s.conn = &storyPartialWriteConn{fail: true}
				if err := finishStoryBatch(s, batch); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
				if err := awaitLeaveResult(t, ctx, done); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal(err)
				}
			}
			if s.selectedCore != core || core.Publication.timer != nil || !core.Publication.leaving {
				t.Fatal("unfinished leave retired its owner or retained scheduling")
			}
			s.conn = &storyPartialWriteConn{}
			go func() { done <- s.leaveSelectedAccount(ctx, core) }()
			if !late {
				retry := nextStoryBatch(t, ctx, s)
				if err := finishStoryBatch(s, retry); err != nil {
					t.Fatal(err)
				}
			}
			if err := awaitLeaveResult(t, ctx, done); err != nil {
				t.Fatal(err)
			}
			if s.selectedCore != nil {
				t.Fatal("delivered leave retained selected owner")
			}
			select {
			case <-s.outbound:
				t.Fatal("leave manufactured additional output")
			default:
			}
		})
	}
}

func TestLeaveWaiterWakesWhenEnqueueFailsAfterReplacement(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s, core, ctx := pendingWithdrawalForTest(t)
		operation, cancel := context.WithCancel(ctx)
		defer cancel()
		s.outbound = make(chan outboundBatch) // Hold enqueue before any writer owns it.
		queued := make(chan error, 1)
		go func() {
			_, err := s.queuePreparedSelectedAccountPublication(operation, core, nil)
			queued <- err
		}()
		synctest.Wait()
		s.mu.Lock()
		prepared := core.Publication.prepared
		if prepared == nil || !prepared.enqueued || prepared.finished == nil {
			s.mu.Unlock()
			t.Fatal("enqueue did not reach its owned attempt")
		}
		finished := prepared.finished
		s.mu.Unlock()
		left := make(chan error, 1)
		go func() { left <- s.leaveSelectedAccount(ctx, core) }()
		synctest.Wait()
		replacement := &selectedAccountCore{Published: true}
		s.mu.Lock()
		s.selectedCore = replacement
		s.resourceJoinGeneration++
		s.mu.Unlock()
		cancel()
		if err := awaitLeaveResult(t, ctx, queued); !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		if err := awaitLeaveResult(t, ctx, left); err == nil {
			t.Fatal("old leave succeeded on a replacement")
		}
		select {
		case <-finished:
		default:
			t.Fatal("failed enqueue stranded another waiter")
		}
		if s.selectedCore != replacement {
			t.Fatal("old leave retired replacement")
		}
	})
}

func TestLeaveRechecksConcurrentCoordinatorCommit(t *testing.T) {
	t.Parallel()
	s, core, ctx := pendingWithdrawalForTest(t)
	s.projectionMu.Lock()
	left := make(chan error, 1)
	go func() { left <- s.leaveSelectedAccount(ctx, core) }()
	// Mutex waits are not durable waits for testing/synctest. Observe the
	// prepared boundary under its protecting lock with a bounded polling loop.
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	var prepared *selectedAccountPreparedPublication
	for prepared == nil {
		s.mu.Lock()
		prepared = core.Publication.prepared
		s.mu.Unlock()
		if prepared != nil {
			break
		}
		select {
		case <-ctx.Done():
			s.projectionMu.Unlock()
			t.Fatal(ctx.Err())
		case <-ticker.C:
		}
	}
	// Finish the earlier coordinator's exact operation before leave can enqueue
	// it. The leave must recheck a nil queue result and recognize the receipt.
	s.mu.Lock()
	prepared.finished = make(chan struct{})
	prepared.enqueued = true
	receipt := &selectedAccountPublicationReceipt{core: core, prepared: prepared, generation: s.resourceJoinGeneration, finished: prepared.finished, ctx: ctx}
	s.mu.Unlock()
	messages := selectedAccountResponseBatch(prepared.rows)
	messages[len(messages)-1].selectedPublication = receipt
	if err := s.writeMessages(messages); err != nil {
		s.projectionMu.Unlock()
		t.Fatal(err)
	}
	s.projectionMu.Unlock()
	if err := awaitLeaveResult(t, ctx, left); err != nil {
		t.Fatal(err)
	}
	if s.selectedCore != nil {
		t.Fatal("concurrent successful publication prevented leave")
	}
}
