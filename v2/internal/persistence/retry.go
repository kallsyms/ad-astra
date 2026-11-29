package persistence

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Retry repeats a whole transaction, never an individual statement. Each
// attempt must close its transaction before returning and publish no external
// effects before commit. Only serialization conflicts and deadlocks qualify;
// unique constraints, validation errors and uncertain commit outcomes do not.
// The shared five-second budget includes attempts and backoff; an earlier
// caller deadline wins. A time budget allows a burst of conflicting writers
// to drain without imposing a fixed limit on how many peers may commit first.
func Retry(ctx context.Context, attempt func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for number := 0; ; number++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		state := &attemptError{}
		attemptCtx := context.WithValue(ctx, attemptKey{}, state)
		err := attempt(attemptCtx)
		// Protocol libraries may translate a database error into a response.
		// Keep the original abort reason so they cannot suppress a safe retry.
		if state.err != nil {
			err = state.err
		}
		if !retryable(err) {
			return err
		}
		ceiling := min(100*time.Millisecond, time.Millisecond<<min(number, 7))
		delay := ceiling/2 + time.Duration(rand.Int64N(int64(ceiling/2)+1))
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

type attemptKey struct{}
type attemptError struct{ err error }

func retryable(err error) bool {
	var state interface{ SQLState() string }
	if errors.As(err, &state) && (state.SQLState() == "40001" || state.SQLState() == "40P01") {
		return true
	}
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) {
		code := sqliteErr.Code() & 0xff
		return code == sqlite3.SQLITE_BUSY || code == sqlite3.SQLITE_LOCKED
	}
	return false
}

// ObserveError preserves an aborted transaction's reason across callers that
// deliberately translate database failures into domain or protocol errors.
func ObserveError(ctx context.Context, err error) {
	if state, ok := ctx.Value(attemptKey{}).(*attemptError); ok && state.err == nil && retryable(err) {
		state.err = err
	}
}

type Scanner interface{ Scan(...any) error }

type observedRow struct {
	context context.Context
	row     Scanner
}

func ObserveRow(ctx context.Context, row Scanner) Scanner {
	return observedRow{context: ctx, row: row}
}

func (r observedRow) Scan(destinations ...any) error {
	err := r.row.Scan(destinations...)
	ObserveError(r.context, err)
	return err
}
