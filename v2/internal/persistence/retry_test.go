package persistence

import (
	"context"
	"errors"
	"fmt"
	"testing"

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
