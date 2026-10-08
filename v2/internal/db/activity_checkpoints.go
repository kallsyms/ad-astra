package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const activityCheckpointsSchema = `CREATE TABLE IF NOT EXISTS activity_checkpoints (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 activity TEXT NOT NULL,
 period_start BIGINT NOT NULL,
 ordinal BIGINT NOT NULL,
 instance_id TEXT NOT NULL,
 launch_started_at BIGINT NOT NULL,
 PRIMARY KEY(character_id,activity)
)`

type CheckpointOperation string

const (
	CheckpointAdmit    CheckpointOperation = "admit"
	CheckpointAdvance  CheckpointOperation = "advance"
	CheckpointComplete CheckpointOperation = "complete"
)

// CheckpointMutation is server policy within an immutable ActivityAward receipt.
// Instance ownership is validated by ApplyActivityAward before this runs. A new
// admission transfers the write epoch; delayed commands from an old mission
// cannot restore a checkpoint after Restart or a newer launch.
type CheckpointMutation struct {
	Operation               CheckpointOperation `json:"operation"`
	Ordinal                 int                 `json:"ordinal"`
	LaunchStartedAtUnixNano int64               `json:"launch_started_at_unix_nano,omitempty"`
	Applied                 bool                `json:"applied"`
}

type activityCheckpoint struct {
	Period          int64
	Ordinal         int
	Instance        string
	LaunchStartedAt int64
}

func checkpointPeriod(policy investment.ActivityCheckpointPolicy, at time.Time) int64 {
	if policy.Weekly {
		return DestinyWeeklyReset(at).Unix()
	}
	return 0
}

func readActivityCheckpoint(ctx context.Context, q rowQuery, cid, activity string) (activityCheckpoint, error) {
	state := activityCheckpoint{Ordinal: -1}
	err := q.QueryRowContext(ctx, `SELECT period_start,ordinal,instance_id,launch_started_at FROM activity_checkpoints WHERE character_id=? AND activity=?`, cid, activity).Scan(&state.Period, &state.Ordinal, &state.Instance, &state.LaunchStartedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return state, err
}

func applyCheckpointMutationTx(ctx context.Context, tx *transaction, award *ActivityAward, activity string) error {
	if award.Checkpoint == nil {
		return nil
	}
	policy, ok := investment.CheckpointPolicy(activity)
	if !ok || award.CompletedAtUnixMilli <= 0 || award.CompletedAtUnixMilli > time.Now().UnixMilli() {
		return fmt.Errorf("checkpoint policy/time unavailable")
	}
	change := *award.Checkpoint
	change.Applied = false
	if change.Ordinal < -1 || change.Ordinal >= len(policy.HistorySlots) {
		return fmt.Errorf("checkpoint ordinal outside authored policy")
	}
	state, err := readActivityCheckpoint(ctx, tx, award.CharacterID, activity)
	if err != nil {
		return err
	}
	period := checkpointPeriod(policy, time.UnixMilli(award.CompletedAtUnixMilli))
	if state.Period > period {
		if change.Operation == CheckpointAdmit {
			return fmt.Errorf("checkpoint admission precedes current period")
		}
		change.Applied = false
		award.Checkpoint = &change
		return nil
	}
	if state.Period < period {
		state.Ordinal = -1
	}
	switch change.Operation {
	case CheckpointAdmit:
		if change.LaunchStartedAtUnixNano <= 0 || change.LaunchStartedAtUnixNano > time.Now().UnixNano() {
			return fmt.Errorf("invalid checkpoint launch epoch")
		}
		if change.LaunchStartedAtUnixNano < state.LaunchStartedAt || change.LaunchStartedAtUnixNano == state.LaunchStartedAt && state.Instance != award.InstanceID {
			return fmt.Errorf("checkpoint admission belongs to an older launch")
		}
		state.LaunchStartedAt = change.LaunchStartedAtUnixNano
		if change.Ordinal >= 0 && change.Ordinal != state.Ordinal {
			return fmt.Errorf("requested checkpoint is not earned in this period")
		}
		state.Ordinal = change.Ordinal
		state.Instance = award.InstanceID
	case CheckpointAdvance:
		if change.Ordinal < 0 {
			return fmt.Errorf("checkpoint advance requires ordinal")
		}
		if state.Instance != award.InstanceID {
			award.Checkpoint = &change
			return nil
		}
		state.Ordinal = max(state.Ordinal, change.Ordinal)
	case CheckpointComplete:
		if state.Instance != award.InstanceID {
			award.Checkpoint = &change
			return nil
		}
		state.Ordinal = -1
		// Keep the terminal epoch closed, including delayed advances from it.
		state.Instance = ""
	default:
		return fmt.Errorf("unsupported checkpoint mutation")
	}
	state.Period = period
	if _, err = tx.ExecContext(ctx, `INSERT INTO activity_checkpoints(character_id,activity,period_start,ordinal,instance_id,launch_started_at) VALUES(?,?,?,?,?,?)
 ON CONFLICT(character_id,activity) DO UPDATE SET period_start=excluded.period_start,ordinal=excluded.ordinal,instance_id=excluded.instance_id,launch_started_at=excluded.launch_started_at`, award.CharacterID, activity, state.Period, state.Ordinal, state.Instance, state.LaunchStartedAt); err != nil {
		return err
	}
	var raw string
	if err = tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, award.CharacterID).Scan(&raw); err != nil {
		return err
	}
	updated, err := checkpointHistoryJSON(raw, policy, state.Ordinal)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, updated, award.CharacterID); err != nil {
		return err
	}
	change.Applied = true
	award.Checkpoint = &change
	return nil
}

func checkpointHistoryJSON(raw string, policy investment.ActivityCheckpointPolicy, ordinal int) (string, error) {
	var profile map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &profile); err != nil {
		return "", err
	}
	if profile == nil {
		profile = make(map[string]json.RawMessage)
	}
	history, err := investment.StoredCharacterHistory(raw)
	if err != nil {
		return "", err
	}
	flags, err := investment.CharacterUnlockFlags(raw)
	if err != nil {
		return "", err
	}
	if flags == nil {
		flags = map[int]uint8{}
	}
	for i, slot := range policy.HistorySlots {
		history[slot] = investment.HistoryFalse
		flags[slot] = investment.LegacyHistoryFalse
		if i == ordinal {
			history[slot] = investment.HistoryTrue
			flags[slot] = investment.LegacyHistoryTrue
		}
	}
	profile["native_history"], err = json.Marshal(history)
	if err != nil {
		return "", err
	}
	profile[investment.UnlockFlagProgressionKey], err = json.Marshal(flags)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(profile)
	return string(encoded), err
}

// Expiry affects Director projection without altering a live encounter. The
// next earned command can save progress in the new week, while delayed commands
// from the old week cannot re-advertise an expired checkpoint. Legacy captured
// flags alone never authorize a saved raid checkpoint.
func (s *Store) projectActivityCheckpoints(ctx context.Context, character *Character, at time.Time) error {
	for _, policy := range investment.ActivityCheckpointPolicies() {
		state, err := readActivityCheckpoint(ctx, s.db, character.ID, policy.Activity)
		if err != nil {
			return err
		}
		ordinal := -1
		if state.Period == checkpointPeriod(policy, at) {
			ordinal = state.Ordinal
		}
		history, err := investment.StoredCharacterHistory(character.ProgressionJSON)
		if err != nil {
			return err
		}
		changed := false
		for i, slot := range policy.HistorySlots {
			if (history[slot] == investment.HistoryTrue) != (i == ordinal) {
				changed = true
				break
			}
		}
		if !changed {
			continue
		}
		character.ProgressionJSON, err = checkpointHistoryJSON(character.ProgressionJSON, policy, ordinal)
		if err != nil {
			return err
		}
	}
	return nil
}
