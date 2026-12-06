package db

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestReceiptHelpersRoundTripAndConflictDetection(t *testing.T) {
	ctx := context.Background()
	store, err := openFixture(ctx, filepath.Join(t.TempDir(), "receipts.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	_, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}

	type testRequest struct {
		Action string `json:"action"`
		Value  int    `json:"value"`
	}
	type testReceipt struct {
		Outcome string `json:"outcome"`
		Count   int    `json:"count"`
	}

	reqA, err := marshalReceiptRequest(testRequest{Action: "grant", Value: 7})
	if err != nil {
		t.Fatalf("marshalReceiptRequest(A): %v", err)
	}
	reqB, err := marshalReceiptRequest(testRequest{Action: "grant", Value: 9})
	if err != nil {
		t.Fatalf("marshalReceiptRequest(B): %v", err)
	}

	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	// Missing row returns found=false and no error.
	_, found, err := loadCheckedJSONReceiptTx[testReceipt](
		ctx, tx, reqA, "request mismatch",
		`SELECT request_json,receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`,
		character.ID, "test-receipt-1",
	)
	if err != nil || found {
		t.Fatalf("missing row: found=%v err=%v", found, err)
	}

	// Save and load matching request.
	want := testReceipt{Outcome: "ok", Count: 3}
	if err := saveQuestFactReceiptTx(ctx, tx, character.ID, "test-receipt-1", reqA, want); err != nil {
		t.Fatalf("saveQuestFactReceiptTx: %v", err)
	}
	got, found, err := loadCheckedJSONReceiptTx[testReceipt](
		ctx, tx, reqA, "request mismatch",
		`SELECT request_json,receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`,
		character.ID, "test-receipt-1",
	)
	if err != nil || !found || got != want {
		t.Fatalf("loadCheckedJSONReceiptTx(match): got=%+v found=%v err=%v", got, found, err)
	}

	// Reusing the same key with a different request returns the conflict message.
	_, found, err = loadCheckedJSONReceiptTx[testReceipt](
		ctx, tx, reqB, "request mismatch",
		`SELECT request_json,receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`,
		character.ID, "test-receipt-1",
	)
	if err == nil || found || !strings.Contains(err.Error(), "request mismatch") {
		t.Fatalf("loadCheckedJSONReceiptTx(conflict): found=%v err=%v", found, err)
	}

	// Update and read back via loadJSONReceiptTx.
	updated := testReceipt{Outcome: "updated", Count: 5}
	if err := updateJSONReceiptTx(
		ctx, tx, updated,
		`UPDATE quest_fact_receipts SET receipt_json=? WHERE character_id=? AND event_id=?`,
		character.ID, "test-receipt-1",
	); err != nil {
		t.Fatalf("updateJSONReceiptTx: %v", err)
	}
	gotUpdated, found, err := loadJSONReceiptTx[testReceipt](
		ctx, tx,
		`SELECT receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`,
		character.ID, "test-receipt-1",
	)
	if err != nil || !found || gotUpdated != updated {
		t.Fatalf("loadJSONReceiptTx(updated): got=%+v found=%v err=%v", gotUpdated, found, err)
	}
}
