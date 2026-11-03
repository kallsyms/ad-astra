package db

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"
)

// PublicEventCheckpoint is private state of an admitted, unscripted patrol
// world. It has an independent revision while sharing the activity's atomic
// snapshot, so a retry cannot overwrite a newer event or unrelated state.
type PublicEventCheckpoint struct {
	Revision           uint64          `json:"revision"`
	State              json.RawMessage `json:"state"`
	ParticipationEpoch uint64          `json:"participation_epoch,omitempty"`
}

type PublicEventCheckpointRequest struct {
	AccountID, CharacterID, InstanceID string
	PreviousRevision                   uint64
	State                              json.RawMessage
}

func (s *Store) LoadPublicEventCheckpoint(ctx context.Context, account, character, instance string) (PublicEventCheckpoint, error) {
	data, err := s.LoadGameState(ctx, instance)
	if err != nil {
		return PublicEventCheckpoint{}, err
	}
	var snapshot struct {
		Owner    string                     `json:"owner"`
		Activity string                     `json:"activity"`
		State    map[string]json.RawMessage `json:"state"`
	}
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return PublicEventCheckpoint{}, err
	}
	if snapshot.Owner != account+"/"+character || !publicEventPatrolKind(snapshot.Activity) {
		return PublicEventCheckpoint{}, fmt.Errorf("public event checkpoint activity ownership mismatch")
	}
	var checkpoint PublicEventCheckpoint
	if raw := snapshot.State["public_events"]; len(raw) != 0 {
		if err := json.Unmarshal(raw, &checkpoint); err != nil {
			return checkpoint, err
		}
	}
	if raw := snapshot.State["public_event_participation_epoch"]; len(raw) != 0 {
		if err := json.Unmarshal(raw, &checkpoint.ParticipationEpoch); err != nil {
			return checkpoint, err
		}
	}
	return checkpoint, nil
}

// Admission already authenticated the exact participant and locked this
// unfinished instance. Keep the join clock separate from event checkpoint CAS:
// a guest can join and leave before the event's next callback or process reload.
func recordPublicEventParticipantAdmissionTx(ctx context.Context, tx *transaction, instance string, revision uint64, raw []byte) error {
	var snapshot map[string]json.RawMessage
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return err
	}
	var activity, script string
	if err := json.Unmarshal(snapshot["activity"], &activity); err != nil {
		return err
	}
	if !publicEventPatrolKind(activity) {
		return nil
	}
	if err := json.Unmarshal(snapshot["script_hash"], &script); err != nil {
		return err
	}
	if script != "" {
		return nil
	}
	var state map[string]json.RawMessage
	if err := json.Unmarshal(snapshot["state"], &state); err != nil {
		return err
	}
	if state == nil {
		return fmt.Errorf("public event admission lacks activity state")
	}
	var epoch uint64
	if previous := state["public_event_participation_epoch"]; len(previous) != 0 {
		if err := json.Unmarshal(previous, &epoch); err != nil {
			return err
		}
	}
	if epoch == math.MaxUint64 {
		return fmt.Errorf("public event participation epoch exhausted")
	}
	state["public_event_participation_epoch"], _ = json.Marshal(epoch + 1)
	snapshot["state"], _ = json.Marshal(state)
	snapshot["revision"], _ = json.Marshal(revision + 1)
	updated, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, "UPDATE game_instances SET revision=?,state_json=?,updated_at=? WHERE id=? AND revision=?", revision+1, string(updated), time.Now().UTC().Format(time.RFC3339Nano), instance, revision)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("public event admission revision conflict")
	}
	event, _ := json.Marshal(map[string]any{"type": "public-events.participant-admitted", "participation_epoch": epoch + 1})
	_, err = tx.ExecContext(ctx, "INSERT INTO game_events(instance_id,revision,event_json) VALUES(?,?,?)", instance, revision+1, string(event))
	return err
}

func publicEventPatrolKind(kind string) bool {
	return kind == "cosmodrome-patrol" || kind == "moon-patrol" || kind == "mars-patrol"
}

func (s *Store) SavePublicEventCheckpoint(ctx context.Context, request PublicEventCheckpointRequest) error {
	if request.AccountID == "" || request.CharacterID == "" || request.InstanceID == "" || !json.Valid(request.State) {
		return fmt.Errorf("invalid public event checkpoint")
	}
	if s.accountID != "" && s.accountID != request.AccountID {
		return fmt.Errorf("public event checkpoint account mismatch")
	}
	return retryWrite(ctx, func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := lockQuestCharacterTx(ctx, tx, request.AccountID, request.CharacterID); err != nil {
			return err
		}
		var revision uint64
		var data []byte
		query := "SELECT revision,state_json FROM game_instances WHERE id=?"
		if tx.postgres {
			query += " FOR UPDATE"
		}
		if err := tx.QueryRowContext(ctx, query, request.InstanceID).Scan(&revision, &data); err != nil {
			return err
		}
		var snapshot map[string]json.RawMessage
		if err := json.Unmarshal(data, &snapshot); err != nil {
			return err
		}
		var owner, activity, script string
		if err := json.Unmarshal(snapshot["owner"], &owner); err != nil {
			return err
		}
		if err := json.Unmarshal(snapshot["activity"], &activity); err != nil {
			return err
		}
		if err := json.Unmarshal(snapshot["script_hash"], &script); err != nil {
			return err
		}
		if owner != request.AccountID+"/"+request.CharacterID || !publicEventPatrolKind(activity) || script != "" {
			return fmt.Errorf("public event checkpoint requires owned unscripted patrol")
		}
		var state map[string]json.RawMessage
		if err := json.Unmarshal(snapshot["state"], &state); err != nil {
			return err
		}
		if state == nil {
			return fmt.Errorf("public event checkpoint lacks activity state")
		}
		var previous PublicEventCheckpoint
		if raw := state["public_events"]; len(raw) != 0 {
			if err := json.Unmarshal(raw, &previous); err != nil {
				return err
			}
		}
		if previous.Revision != request.PreviousRevision {
			return fmt.Errorf("public event checkpoint revision conflict")
		}
		checkpoint, err := json.Marshal(PublicEventCheckpoint{Revision: previous.Revision + 1, State: request.State})
		if err != nil {
			return err
		}
		state["public_events"] = checkpoint
		snapshot["state"], err = json.Marshal(state)
		if err != nil {
			return err
		}
		snapshot["revision"], err = json.Marshal(revision + 1)
		if err != nil {
			return err
		}
		data, err = json.Marshal(snapshot)
		if err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, "UPDATE game_instances SET revision=?,state_json=?,updated_at=? WHERE id=? AND revision=?", revision+1, string(data), time.Now().UTC().Format(time.RFC3339Nano), request.InstanceID, revision)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count != 1 {
			return fmt.Errorf("public event activity revision conflict")
		}
		event, err := json.Marshal(map[string]any{"type": "public-events.checkpoint", "revision": previous.Revision + 1})
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO game_events(instance_id,revision,event_json) VALUES(?,?,?)", request.InstanceID, revision+1, string(event)); err != nil {
			return err
		}
		return tx.Commit()
	})
}
