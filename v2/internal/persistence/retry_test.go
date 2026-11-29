package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestRetryPreservesAbortAcrossProtocolErrorTranslation(t *testing.T) {
	var reads, commits int
	err := Retry(context.Background(), func(ctx context.Context) error {
		reads++
		if reads == 1 {
			ObserveError(ctx, &pgconn.PgError{Code: "40001"})
			// OAuth libraries can turn a store failure into an HTTP response and nil.
			return nil
		}
		commits++
		return nil
	})
	if err != nil || reads != 2 || commits != 1 {
		t.Fatal(reads, commits, err)
	}
}

func TestRetryDoesNotRepeatRejectedOrUncertainMutations(t *testing.T) {
	for _, failure := range []error{
		&pgconn.PgError{Code: "23505"}, errors.New("invalid ownership"), errors.New("connection lost during commit"),
	} {
		calls := 0
		err := Retry(context.Background(), func(context.Context) error { calls++; return failure })
		if !errors.Is(err, failure) || calls != 1 {
			t.Fatal("repeated nonretryable operation", calls, err)
		}
	}
}

func TestRetryHonorsCancellationAfterConflict(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	err := Retry(ctx, func(context.Context) error {
		calls++
		cancel()
		return fmt.Errorf("transaction: %w", &pgconn.PgError{Code: "40P01"})
	})
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal(calls, err)
	}
}

func TestRetryBoundsAttemptsWithoutCallerDeadline(t *testing.T) {
	failure := errors.New("rejected mutation")
	err := Retry(context.Background(), func(ctx context.Context) error {
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > time.Minute {
			t.Fatal("attempt has no bounded transaction deadline")
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
}

func TestRetryStopsPersistentConflictsAtCallerDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	wantDeadline, _ := ctx.Deadline()
	err := Retry(ctx, func(attemptCtx context.Context) error {
		if deadline, ok := attemptCtx.Deadline(); !ok || !deadline.Equal(wantDeadline) {
			t.Fatal("retry extended the caller deadline")
		}
		return &pgconn.PgError{Code: "40001"}
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestRetryRetriesSQLiteBusyErrors(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "busy.sqlite")
	holder, err := Open(ctx, path, 0755)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if _, err := holder.ExecContext(ctx, `CREATE TABLE items (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	contender, err := sql.Open("sqlite", path+"?_txlock=immediate&_pragma=busy_timeout(1)&_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	defer contender.Close()
	contender.SetMaxOpenConns(1)

	tx, err := holder.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO items (id) VALUES (1)`); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}

	released := make(chan struct{})
	attempts := 0
	err = Retry(ctx, func(attemptCtx context.Context) error {
		attempts++
		if attempts == 2 {
			if err := tx.Commit(); err != nil {
				return err
			}
			close(released)
		}
		wtx, err := contender.BeginTx(attemptCtx, nil)
		if err != nil {
			return err
		}
		defer wtx.Rollback()
		if _, err := wtx.ExecContext(attemptCtx, `INSERT INTO items (id) VALUES (2)`); err != nil {
			return err
		}
		return wtx.Commit()
	})
	select {
	case <-released:
	default:
		tx.Rollback()
	}
	if err != nil {
		t.Fatalf("expected retry after SQLITE_BUSY to succeed, got %v (attempts=%d)", err, attempts)
	}
	if attempts < 2 {
		t.Fatalf("expected at least 2 attempts, got %d", attempts)
	}
}
