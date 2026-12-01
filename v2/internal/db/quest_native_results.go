package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const nativeActivityResultsSchema = `CREATE TABLE IF NOT EXISTS native_activity_results (
 instance_id TEXT NOT NULL REFERENCES game_instances(id) ON DELETE CASCADE,
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 request_json TEXT NOT NULL,
 prepared_json TEXT NOT NULL,
 receipt_json TEXT,
 PRIMARY KEY(instance_id,character_id))`

type NativeActivityResultRequest struct {
	AccountID     string `json:"account_id"`
	CharacterID   string `json:"character_id"`
	InstanceID    string `json:"instance_id"`
	EventID       string `json:"event_id"`
	ActivityHash  uint32 `json:"activity_hash"`
	PayloadSHA256 string `json:"payload_sha256"`
}

type preparedNativeQuest struct {
	Cinematic         *preparedNativeCinematicReward `json:"cinematic,omitempty"`
	Key               string                         `json:"key"`
	Definition        investment.QuestDefinition     `json:"definition"`
	DefinitionVersion string                         `json:"definition_version,omitempty"`
	Objectives        []QuestObjectiveChange         `json:"objectives"`
}

func nativeResultInstanceTx(ctx context.Context, tx *transaction, request NativeActivityResultRequest) (game.Snapshot, error) {
	var snapshot game.Snapshot
	digest, err := hex.DecodeString(request.PayloadSHA256)
	if request.AccountID == "" || request.CharacterID == "" || request.InstanceID == "" || strings.TrimSpace(request.EventID) == "" || len(request.EventID) > 200 || request.ActivityHash == 0 || err != nil || len(digest) != sha256.Size || request.PayloadSHA256 != strings.ToLower(request.PayloadSHA256) {
		return snapshot, fmt.Errorf("invalid native activity result identity")
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, request.InstanceID).Scan(&raw); err != nil {
		return snapshot, err
	}
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return snapshot, err
	}
	participant, err := gameParticipantTx(ctx, tx, request.InstanceID, snapshot.Owner, request.AccountID, request.CharacterID, true)
	if err != nil {
		return snapshot, err
	}
	if snapshot.ID != request.InstanceID || !participant || snapshot.ActivityHash != request.ActivityHash || snapshot.Activity == "" {
		return snapshot, fmt.Errorf("native result requires its exact owned admitted activity")
	}
	return snapshot, nil
}

// Preparation reserves the producer identity and the original owned quest set.
// It does not apply objective credit before the native whole-write succeeds.
func (s *Store) PrepareNativeActivityResult(ctx context.Context, request NativeActivityResultRequest) error {
	return retryWrite(ctx, func(ctx context.Context) error {
		if s.accountID != "" && s.accountID != request.AccountID {
			return fmt.Errorf("native result account ownership mismatch")
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		character, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID)
		if err != nil {
			return err
		}
		snapshot, err := nativeResultInstanceTx(ctx, tx, request)
		if err != nil {
			return err
		}
		encodedRequest, err := marshalReceiptRequest(request)
		if err != nil {
			return err
		}
		var previous string
		err = tx.QueryRowContext(ctx, `SELECT request_json FROM native_activity_results WHERE instance_id=? AND character_id=?`, request.InstanceID, request.CharacterID).Scan(&previous)
		if err == nil {
			return checkReceiptRequestConflict(previous, encodedRequest, "native result producer or payload changed")
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var bindings []investment.QuestObjectiveEventBinding
		for _, binding := range investment.QuestObjectiveEventBindings() {
			if binding.EventKind != "activity-completed" || binding.ActivityHash == 0 {
				continue
			}
			if binding.ActivityHash != 0 && binding.ActivityHash != snapshot.ActivityHash || binding.ActivityKind != "" && binding.ActivityKind != snapshot.Activity {
				continue
			}
			bindings = append(bindings, binding)
		}
		cinematicReward, cinematicSource, err := prepareROICinematicRewardTx(ctx, tx, request, snapshot.Activity)
		if err != nil {
			return err
		}
		if len(bindings) == 0 && !cinematicSource {
			return fmt.Errorf("native result quest source binding unavailable")
		}
		items, err := activeQuestItemsTx(ctx, tx, request.AccountID, request.CharacterID)
		if err != nil {
			return err
		}
		prepared := []preparedNativeQuest{}
		for _, item := range items {
			definition, known := investment.QuestByRawKind(item.kind)
			if !known || item.publicHash != 0 && item.publicHash != definition.PublicHash {
				continue
			}
			candidate := preparedNativeQuest{Key: item.key, Definition: definition}
			for _, binding := range bindings {
				if binding.RawKind != item.kind {
					continue
				}
				for _, objective := range definition.Objectives {
					if objective.Hash == binding.ObjectiveHash {
						candidate.Objectives = append(candidate.Objectives, QuestObjectiveChange{Hash: objective.Hash, Value: objective.Target})
					}
				}
			}
			if len(candidate.Objectives) == 0 {
				continue
			}
			progress, err := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE runtime_key_hex=?`, item.key))
			if err == nil {
				if !reflect.DeepEqual(progress.Definition, definition) {
					return fmt.Errorf("native result quest definition changed; explicit migration required")
				}
				transition, supported := investment.QuestStepTransitionByKind(item.kind)
				if err := validateQuestProgressPolicyTx(ctx, tx, request.CharacterID, item.key, progress, transition, supported); err != nil {
					return err
				}
				if supported {
					predicate, err := questEligibilityTx(ctx, tx, request.AccountID, request.CharacterID, character, transition.Eligibility, 0)
					if err != nil {
						return err
					}
					if !predicate.known || !predicate.matches {
						continue
					}
					completed, err := questCompletedTx(ctx, tx, request.CharacterID, transition.QuestHash)
					if err != nil {
						return err
					}
					if completed {
						continue
					}
				}
				candidate.DefinitionVersion = progress.DefinitionVersion
			} else if errors.Is(err, sql.ErrNoRows) {
				if len(candidate.Objectives) != len(definition.Objectives) {
					continue
				}
			} else {
				return err
			}
			prepared = append(prepared, candidate)
		}
		if cinematicReward != nil {
			prepared = append(prepared, *cinematicReward)
		}
		encodedPrepared, _ := json.Marshal(prepared)
		if _, err := tx.ExecContext(ctx, `INSERT INTO native_activity_results(instance_id,character_id,account_id,request_json,prepared_json) VALUES(?,?,?,?,?)`, request.InstanceID, request.CharacterID, request.AccountID, encodedRequest, string(encodedPrepared)); err != nil {
			return err
		}
		return tx.Commit()
	})
}

// The normal producer calls Commit only after a successful complete transport
// write. Retries return the retained decision, including an originally empty set.
func (s *Store) CommitNativeActivityResult(ctx context.Context, request NativeActivityResultRequest) (QuestVendorActionResult, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestVendorActionResult, bool, error) {
		fail := func(err error) (QuestVendorActionResult, bool, error) { return QuestVendorActionResult{}, false, err }
		if s.accountID != "" && s.accountID != request.AccountID {
			return fail(fmt.Errorf("native result account ownership mismatch"))
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fail(err)
		}
		defer tx.Rollback()
		if _, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID); err != nil {
			return fail(err)
		}
		snapshot, err := nativeResultInstanceTx(ctx, tx, request)
		if err != nil {
			return fail(err)
		}
		var previous, preparedJSON string
		var receiptJSON sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT request_json,prepared_json,receipt_json FROM native_activity_results WHERE instance_id=? AND character_id=? AND account_id=?`, request.InstanceID, request.CharacterID, request.AccountID).Scan(&previous, &preparedJSON, &receiptJSON); err != nil {
			return fail(err)
		}
		encodedRequest, err := marshalReceiptRequest(request)
		if err != nil {
			return fail(err)
		}
		if err := checkReceiptRequestConflict(previous, encodedRequest, "native result producer or payload changed"); err != nil {
			return fail(err)
		}
		if receiptJSON.Valid {
			var result QuestVendorActionResult
			if err := json.Unmarshal([]byte(receiptJSON.String), &result); err != nil {
				return fail(err)
			}
			return result, false, nil
		}
		var prepared []preparedNativeQuest
		if err := json.Unmarshal([]byte(preparedJSON), &prepared); err != nil {
			return fail(err)
		}
		result := QuestVendorActionResult{CharacterID: request.CharacterID, Outcome: "credited"}
		for _, candidate := range prepared {
			if candidate.Cinematic != nil {
				granted, err := commitROICinematicRewardTx(ctx, tx, request, snapshot.Activity, *candidate.Cinematic)
				if err != nil {
					return fail(err)
				}
				mergeQuestChanges(&result, granted)
				continue
			}
			var kind uint16
			var hash uint32
			err := tx.QueryRowContext(ctx, `SELECT i.raw_bap_kind,i.public_hash FROM items i JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind WHERE i.runtime_key_hex=? AND i.owner_account_id=? AND i.character_id=? AND i.bucket='quest'`, candidate.Key, request.AccountID, request.CharacterID).Scan(&kind, &hash)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return fail(err)
			}
			definition, known := investment.QuestByRawKind(kind)
			if !known || !reflect.DeepEqual(candidate.Definition, definition) || hash != 0 && hash != definition.PublicHash {
				return fail(fmt.Errorf("prepared native result quest identity changed"))
			}
			progress, err := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE runtime_key_hex=?`, candidate.Key))
			if err == nil && progress.DefinitionVersion != candidate.DefinitionVersion {
				return fail(fmt.Errorf("prepared native result quest policy changed"))
			}
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fail(err)
			}
			eventID := fmt.Sprintf("native-result/%x", sha256.Sum256([]byte(encodedRequest)))
			if _, _, err := s.applyQuestProgressTx(ctx, tx, QuestProgressMutation{CharacterID: request.CharacterID, RuntimeKeyHex: candidate.Key, EventID: eventID, Mode: "set", Objectives: candidate.Objectives}); err != nil {
				return fail(err)
			}
			if err := appendQuestClaimByKeyTx(ctx, tx, request.CharacterID, candidate.Key, &result); err != nil {
				return fail(err)
			}
		}
		if err := updateJSONReceiptTx(ctx, tx, result, `UPDATE native_activity_results SET receipt_json=? WHERE instance_id=? AND character_id=?`, request.InstanceID, request.CharacterID); err != nil {
			return fail(err)
		}
		if err := tx.Commit(); err != nil {
			return fail(err)
		}
		return result, true, nil
	})
}
