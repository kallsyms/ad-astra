package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const gameParticipantsSchema = `CREATE TABLE IF NOT EXISTS game_participants (
 instance_id TEXT NOT NULL REFERENCES game_instances(id) ON DELETE CASCADE,
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 admitted_at_unix_milli BIGINT NOT NULL,
 active BIGINT NOT NULL CHECK(active IN (0,1)),
 PRIMARY KEY(instance_id,character_id))`

// AdmitGameParticipant records the recipient authorized by a native host peer
// reservation. The BAP admission adapter owns that proof and calls this only
// after matching the guest's authenticated selection and complete C03 identity.
// A durable admission is scoped to one account/character and an unfinished
// launch; it is not permission to create an arbitrary award.
func (s *Store) AdmitGameParticipant(ctx context.Context, instanceID, accountID, characterID string) error {
	return retryWrite(ctx, func(ctx context.Context) error {
		if instanceID == "" || accountID == "" || characterID == "" || s.accountID != "" && s.accountID != accountID {
			return fmt.Errorf("invalid game participant ownership")
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := lockQuestCharacterTx(ctx, tx, accountID, characterID); err != nil {
			return err
		}
		query := `SELECT revision,state_json FROM game_instances WHERE id=?`
		if tx.postgres {
			query += ` FOR UPDATE`
		}
		var raw string
		var revision uint64
		if err := tx.QueryRowContext(ctx, query, instanceID).Scan(&revision, &raw); err != nil {
			return err
		}
		var snapshot struct {
			Owner, Activity string
			State           map[string]any
			Pending         []completionAwardCommand
		}
		if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
			return err
		}
		owner := strings.SplitN(snapshot.Owner, "/", 2)
		if len(owner) != 2 || owner[0] == "" || owner[1] == "" || snapshot.Activity == "" ||
			snapshot.State["completed"] == true || snapshot.State["phase"] == "postgame" {
			return fmt.Errorf("game participant requires an unfinished admitted launch")
		}
		for _, command := range snapshot.Pending {
			if command.Type == "activity.complete" || command.Type == "activity.results" {
				return fmt.Errorf("game participant cannot join a completing launch")
			}
		}
		if _, err := questCharacterTx(ctx, tx, owner[0], owner[1], false); err != nil {
			return fmt.Errorf("game participant host ownership mismatch: %w", err)
		}
		var active int
		prior := tx.QueryRowContext(ctx, `SELECT active FROM game_participants WHERE instance_id=? AND account_id=? AND character_id=?`, instanceID, accountID, characterID).Scan(&active)
		if prior != nil && !errors.Is(prior, sql.ErrNoRows) {
			return prior
		}
		newAdmission := errors.Is(prior, sql.ErrNoRows) || active == 0
		if _, err := tx.ExecContext(ctx, `INSERT INTO game_participants(instance_id,account_id,character_id,admitted_at_unix_milli,active) VALUES(?,?,?,?,1)
ON CONFLICT(instance_id,character_id) DO UPDATE SET
	admitted_at_unix_milli=CASE WHEN game_participants.active=0 THEN excluded.admitted_at_unix_milli ELSE game_participants.admitted_at_unix_milli END,
	active=1`, instanceID, accountID, characterID, time.Now().UnixMilli()); err != nil {
			return err
		}
		if newAdmission {
			if err := recordPublicEventParticipantAdmissionTx(ctx, tx, instanceID, revision, []byte(raw)); err != nil {
				return err
			}
		}
		return tx.Commit()
	})
}

// Departure prevents new awards. Already committed character receipts remain
// recoverable, including a pending item delivery or completion quest decision.
func (s *Store) DepartGameParticipant(ctx context.Context, instanceID, accountID, characterID string) error {
	if instanceID == "" || accountID == "" || characterID == "" || s.accountID != "" && s.accountID != accountID {
		return fmt.Errorf("invalid game participant ownership")
	}
	return retryWrite(ctx, func(ctx context.Context) error {
		_, err := s.db.ExecContext(ctx, `UPDATE game_participants SET active=0 WHERE instance_id=? AND account_id=? AND character_id=?`, instanceID, accountID, characterID)
		return err
	})
}

// The original owner keeps the existing solo contract. A guest must have its
// exact durable admission; callers choose whether an earned receipt permits
// reconciliation after departure or whether new authority requires active=1.
func gameParticipantTx(ctx context.Context, tx *transaction, instanceID, owner, accountID, characterID string, active bool) (bool, error) {
	if owner == accountID+"/"+characterID {
		return true, nil
	}
	query := `SELECT 1 FROM game_participants WHERE instance_id=? AND account_id=? AND character_id=?`
	if active {
		query += ` AND active=1`
	}
	var found int
	err := tx.QueryRowContext(ctx, query, instanceID, accountID, characterID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// A guest's membership alone cannot grant an unrelated event. New awards must
// correspond to a persisted common completion or a personal combat-XP command
// issued after admission. The character receipt, when present, wins on retries.
func validateParticipantAwardTx(ctx context.Context, tx *transaction, award ActivityAward, pending []completionAwardCommand) error {
	var admitted int64
	if err := tx.QueryRowContext(ctx, `SELECT admitted_at_unix_milli FROM game_participants WHERE instance_id=? AND account_id=? AND character_id=? AND active=1`, award.InstanceID, award.AccountID, award.CharacterID).Scan(&admitted); err != nil {
		return fmt.Errorf("activity award participant admission required: %w", err)
	}
	for _, command := range pending {
		if command.IssuedAtUnixMilli < admitted || command.IssuedAtUnixMilli <= 0 {
			continue
		}
		if award.EventID == "mission-complete" && award.CompletionCommandID != "" &&
			command.ID == award.CompletionCommandID && command.Type == "activity.complete" {
			return nil
		}
		if command.ID != award.EventID || command.Type != "activity.xp" || command.Objective != "combat" ||
			command.Participant != award.AccountID+"/"+award.CharacterID || command.Amount <= 0 || command.Amount > 250 {
			continue
		}
		expected := investment.CharacterXPProgressions()
		if len(award.Progressions) != len(expected) || award.CompletionCommandID != "" || award.ActivityHash != 0 ||
			len(award.Items) != 0 || len(award.Stacks) != 0 || len(award.Weekly) != 0 || len(award.AccountWeekly) != 0 ||
			len(award.CompletedHistory) != 0 || award.Glimmer != 0 || award.Checkpoint != nil || award.Discovery != nil || award.CompleteGuardianIntro {
			continue
		}
		valid := true
		for index, progression := range expected {
			valid = valid && award.Progressions[index].Slot == progression.Slot && award.Progressions[index].Amount == command.Amount
		}
		if valid {
			return nil
		}
	}
	return fmt.Errorf("activity award requires the participant's pending command")
}
