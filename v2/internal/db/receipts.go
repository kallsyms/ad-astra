package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// marshalReceiptRequest encodes a request payload to canonical JSON for
// idempotency-receipt fingerprinting.
func marshalReceiptRequest(request any) (string, error) {
	encoded, err := json.Marshal(request)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// checkReceiptRequestConflict verifies that a replayed request's canonical JSON
// matches the request recorded on the original idempotency receipt.
func checkReceiptRequestConflict(previousJSON, currentJSON, conflictMessage string) error {
	if previousJSON != currentJSON {
		return fmt.Errorf("%s", conflictMessage)
	}
	return nil
}

// loadJSONReceiptTx loads a single receipt_json column within tx and unmarshals
// it into T. When no receipt row exists it returns (zero, false, nil).
func loadJSONReceiptTx[T any](ctx context.Context, tx *transaction, query string, args ...any) (T, bool, error) {
	var zero T
	var raw string
	err := tx.QueryRowContext(ctx, query, args...).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return zero, false, nil
	}
	if err != nil {
		return zero, false, err
	}
	var receipt T
	if err := json.Unmarshal([]byte(raw), &receipt); err != nil {
		return zero, false, err
	}
	return receipt, true, nil
}

// loadCheckedJSONReceiptTx loads a (request_json, receipt_json) row within tx,
// rejects reuse with a different canonical request payload, and unmarshals the
// stored receipt into T. When no receipt row exists it returns (zero, false, nil).
func loadCheckedJSONReceiptTx[T any](
	ctx context.Context,
	tx *transaction,
	expectedRequestJSON string,
	conflictMessage string,
	query string,
	args ...any,
) (T, bool, error) {
	var zero T
	var previous, raw string
	err := tx.QueryRowContext(ctx, query, args...).Scan(&previous, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return zero, false, nil
	}
	if err != nil {
		return zero, false, err
	}
	if err := checkReceiptRequestConflict(previous, expectedRequestJSON, conflictMessage); err != nil {
		return zero, false, err
	}
	var receipt T
	if err := json.Unmarshal([]byte(raw), &receipt); err != nil {
		return zero, false, err
	}
	return receipt, true, nil
}

// saveJSONReceiptTx marshals receipt to JSON and executes an INSERT query whose
// final bind parameter is the encoded receipt_json column.
func saveJSONReceiptTx[T any](ctx context.Context, tx *transaction, receipt T, query string, args ...any) error {
	encoded, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	bindArgs := make([]any, 0, len(args)+1)
	bindArgs = append(bindArgs, args...)
	bindArgs = append(bindArgs, string(encoded))
	_, err = tx.ExecContext(ctx, query, bindArgs...)
	return err
}

// updateJSONReceiptTx marshals receipt to JSON and executes an UPDATE query
// whose first bind parameter is the encoded receipt_json column.
func updateJSONReceiptTx[T any](ctx context.Context, tx *transaction, receipt T, query string, whereArgs ...any) error {
	encoded, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	bindArgs := make([]any, 0, len(whereArgs)+1)
	bindArgs = append(bindArgs, string(encoded))
	bindArgs = append(bindArgs, whereArgs...)
	_, err = tx.ExecContext(ctx, query, bindArgs...)
	return err
}

// saveQuestFactReceiptTx inserts a (character_id, event_id, request_json,
// receipt_json) row into quest_fact_receipts within tx.
func saveQuestFactReceiptTx[T any](ctx context.Context, tx *transaction, characterID, eventID, requestJSON string, receipt T) error {
	return saveJSONReceiptTx(
		ctx,
		tx,
		receipt,
		`INSERT INTO quest_fact_receipts(character_id,event_id,request_json,receipt_json) VALUES(?,?,?,?)`,
		characterID,
		eventID,
		requestJSON,
	)
}
