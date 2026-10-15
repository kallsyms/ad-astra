package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// RelicWarsatCompletionRequest is emitted only by the authenticated patrol
// event controller after successful defense and qualified participation. It
// is not a generic client-supplied activity-completed or strike Warsat fact.
type RelicWarsatCompletionRequest struct {
	AccountID            string `json:"account_id"`
	CharacterID          string `json:"character_id"`
	InstanceID           string `json:"instance_id"`
	EventID              string `json:"event_id"`
	Planet               string `json:"planet"`
	CompletedAtUnixMilli int64  `json:"completed_at_unix_milli"`
}

func (s *Store) ApplyRelicWarsatCompletion(ctx context.Context, request RelicWarsatCompletionRequest) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		return s.applyRelicWarsatCompletionAttempt(ctx, request)
	})
}

func (s *Store) applyRelicWarsatCompletionAttempt(ctx context.Context, request RelicWarsatCompletionRequest) (QuestVendorActionResult, bool, error) {
	fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
	if request.AccountID == "" || request.CharacterID == "" || request.InstanceID == "" || strings.TrimSpace(request.EventID) == "" || len(request.EventID) > 400 || request.CompletedAtUnixMilli <= 0 || request.CompletedAtUnixMilli > time.Now().Add(5*time.Second).UnixMilli() || s.accountID != "" && s.accountID != request.AccountID {
		return fail(fmt.Errorf("invalid patrol Warsat completion identity"))
	}
	var activity string
	var component uint16
	switch request.Planet {
	case "earth":
		activity, component = "cosmodrome-patrol", 37369
	case "moon":
		activity, component = "moon-patrol", 37370
	case "mars":
		activity, component = "mars-patrol", 37371
	default:
		return fail(fmt.Errorf("unsupported patrol Warsat planet"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	if _, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID); err != nil {
		return fail(err)
	}
	identity := fmt.Sprintf("relic-warsat/%x", sha256.Sum256([]byte(request.InstanceID+"\x00"+request.EventID)))
	encodedRequest, _ := json.Marshal(request)
	var oldRequest, raw string
	err = tx.QueryRowContext(ctx, `SELECT request_json,receipt_json FROM quest_fact_receipts WHERE character_id=? AND event_id=?`, request.CharacterID, identity).Scan(&oldRequest, &raw)
	if err == nil {
		if oldRequest != string(encodedRequest) {
			return fail(fmt.Errorf("patrol Warsat identity reused with different input"))
		}
		var previous QuestVendorActionResult
		if err := json.Unmarshal([]byte(raw), &previous); err != nil {
			return fail(err)
		}
		return previous, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	if err := tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, request.InstanceID).Scan(&raw); err != nil {
		return fail(err)
	}
	var snapshot game.Snapshot
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return fail(err)
	}
	if snapshot.ID != request.InstanceID || snapshot.Owner != request.AccountID+"/"+request.CharacterID || snapshot.Activity != activity {
		return fail(fmt.Errorf("warsat component requires its exact owned patrol"))
	}
	result := QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "warsat-completed"}
	// A transient DB failure can delay the first committed decision. Preserve
	// the terminal event clock so acquiring a core during that delay cannot
	// turn an originally ineligible completion into a reward.
	var coreCreatedAt string
	err = tx.QueryRowContext(ctx, `SELECT created_at FROM items WHERE owner_account_id=? AND character_id=? AND raw_bap_kind=37366 AND container IN ('inventory','backpack')`, request.AccountID, request.CharacterID).Scan(&coreCreatedAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	if err == nil {
		created, err := time.Parse(time.RFC3339Nano, coreCreatedAt)
		if err != nil {
			return fail(fmt.Errorf("invalid original core creation clock: %w", err))
		}
		if created.UnixMilli() <= request.CompletedAtUnixMilli {
			if err := applyRelicComponentRewardTx(ctx, tx, request.AccountID, request.CharacterID, component, &result); err != nil {
				return fail(err)
			}
		}
	}
	encodedResult, _ := json.Marshal(result)
	if _, err := tx.ExecContext(ctx, `INSERT INTO quest_fact_receipts(character_id,event_id,request_json,receipt_json) VALUES(?,?,?,?)`, request.CharacterID, identity, string(encodedRequest), string(encodedResult)); err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return result, true, nil
}
