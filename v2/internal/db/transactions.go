package db

import (
	"context"

	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

// Each attempt owns and closes its transaction. Values are returned only from
// the committed attempt; retrying invokes the operation with fresh local state.
func retryWrite(ctx context.Context, attempt func(context.Context) error) error {
	return persistence.Retry(ctx, attempt)
}

func retryValue[T any](ctx context.Context, attempt func(context.Context) (T, error)) (T, error) {
	var value T
	err := persistence.Retry(ctx, func(ctx context.Context) error {
		var err error
		value, err = attempt(ctx)
		return err
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return value, nil
}

func retryReceipt[T any](ctx context.Context, attempt func(context.Context) (T, bool, error)) (T, bool, error) {
	var value T
	var changed bool
	err := persistence.Retry(ctx, func(ctx context.Context) error {
		var err error
		value, changed, err = attempt(ctx)
		return err
	})
	if err != nil {
		var zero T
		return zero, false, err
	}
	return value, changed, nil
}
