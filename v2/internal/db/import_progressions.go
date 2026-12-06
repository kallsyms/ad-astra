package db

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func importProgressionsTx(ctx context.Context, tx *transaction, snapshot identity.Snapshot, cid string, result *ImportResult) error {
	var source struct {
		Progressions []json.RawMessage `json:"progressions"`
		Level        json.RawMessage   `json:"levelProgression"`
	}
	if len(snapshot.Progression) > 0 {
		if err := json.Unmarshal(snapshot.Progression, &source); err != nil {
			return err
		}
	}
	all := append([]json.RawMessage(nil), source.Progressions...)
	if len(source.Level) > 0 && string(source.Level) != "null" {
		all = append(all, source.Level)
	}
	native := map[uint32]bool{}
	for _, d := range investment.OrbisProgressions() {
		native[d.PublicHash] = true
	}
	layoutSize := len(investment.ProgressionDefinitions())
	seen := map[uint32]identity.Progression{}
	for _, raw := range all {
		var p identity.Progression
		if err := json.Unmarshal(raw, &p); err != nil {
			return err
		}
		if p.Hash == 0 || p.Current < 0 || p.Daily < 0 || p.Weekly < 0 {
			return fmt.Errorf("invalid imported progression")
		}
		if previous, exists := seen[p.Hash]; exists {
			if previous != p {
				return fmt.Errorf("conflicting progression %d", p.Hash)
			}
			continue
		}
		if p.Hash == investment.ProgressionCharacterLevel {
			var counter struct {
				Current *int32 `json:"currentProgress"`
			}
			if err := json.Unmarshal(raw, &counter); err != nil || counter.Current == nil {
				return fmt.Errorf("imported character level requires an explicit XP baseline")
			}
			definition, ok := investment.ProgressionByHash(p.Hash)
			if !ok {
				return fmt.Errorf("character level progression definition unavailable")
			}
			level, _, _ := definition.Rank(int64(p.Current))
			if min(40, max(1, level)) != snapshot.Character.Level {
				return fmt.Errorf("imported character level does not match its XP baseline")
			}
		}
		seen[p.Hash] = p
		inserted, err := tx.ExecContext(ctx, `INSERT INTO imported_progressions(character_id,public_hash,source_json) VALUES(?,?,?) ON CONFLICT(character_id,public_hash) DO NOTHING`, cid, p.Hash, string(raw))
		if err != nil {
			return err
		}
		if d, modeled := investment.ProgressionByHash(p.Hash); modeled {
			if _, err := tx.ExecContext(ctx, `INSERT INTO reward_progression_layouts(character_id,entry_count) VALUES(?,?) ON CONFLICT(character_id) DO NOTHING`, cid, layoutSize); err != nil {
				return err
			}
			inserted, err = tx.ExecContext(ctx, `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,?,?) ON CONFLICT(character_id,slot) DO NOTHING`, cid, d.Slot, p.Current, p.Daily, p.Weekly)
			if err != nil {
				return err
			}
		} else if !native[p.Hash] {
			result.Warnings = append(result.Warnings, fmt.Sprintf("Progression %d retained without an installed character progression definition", p.Hash))
			continue
		}
		n, err := inserted.RowsAffected()
		if err != nil {
			return err
		}
		result.ImportedProgressions += int(n)
	}
	if _, ok := seen[investment.ProgressionCharacterLevel]; !ok {
		return fmt.Errorf("imported character level progression is missing; fetch a complete snapshot before importing")
	}
	var activities struct {
		Available []json.RawMessage `json:"available"`
	}
	if len(snapshot.Activities) > 0 {
		if err := json.Unmarshal(snapshot.Activities, &activities); err != nil {
			return err
		}
	}
	for _, raw := range activities.Available {
		var a struct {
			Hash uint32 `json:"activityHash"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return err
		}
		if a.Hash == 0 {
			return fmt.Errorf("invalid activity hash")
		}
		if res, err := tx.ExecContext(ctx, `INSERT INTO imported_activity_access(character_id,public_hash,source_json) VALUES(?,?,?) ON CONFLICT(character_id,public_hash) DO NOTHING`, cid, a.Hash, string(raw)); err != nil {
			return err
		} else {
			n, err := res.RowsAffected()
			if err != nil {
				return err
			}
			result.ImportedActivities += int(n)
		}
	}
	var advisors struct {
		Quests map[string]json.RawMessage `json:"quests"`
	}
	if len(snapshot.Advisors) > 0 {
		if err := json.Unmarshal(snapshot.Advisors, &advisors); err != nil {
			return err
		}
	}
	for _, raw := range advisors.Quests {
		var q struct {
			Hash      uint32 `json:"questHash"`
			Completed bool   `json:"completed"`
		}
		if err := json.Unmarshal(raw, &q); err != nil {
			return err
		}
		if !q.Completed {
			continue
		}
		if q.Hash == 0 {
			return fmt.Errorf("invalid completed quest hash")
		}
		if res, err := tx.ExecContext(ctx, `INSERT INTO imported_quest_history(character_id,public_hash,source_json) VALUES(?,?,?) ON CONFLICT(character_id,public_hash) DO NOTHING`, cid, q.Hash, string(raw)); err != nil {
			return err
		} else {
			n, err := res.RowsAffected()
			if err != nil {
				return err
			}
			result.ImportedQuestHistory += int(n)
		}
	}
	result.Warnings = append(result.Warnings, "Bungie exports individual activity and quest facts, so only mapped completion, discovery and access flags can be restored.")
	return nil
}

// ImportedProgressionCounters exposes provider baselines by public hash. The
// native encoder uses these for installed counters outside server reward policy.
func (s *Store) ImportedProgressionCounters(ctx context.Context, cid string) (map[uint32][3]int32, error) {
	rows, err := s.importedFacts(ctx, cid, "imported_progressions")
	if err != nil {
		return nil, err
	}
	counters := make(map[uint32][3]int32, len(rows))
	for _, raw := range rows {
		var progression identity.Progression
		if err := json.Unmarshal(raw, &progression); err != nil {
			return nil, err
		}
		counters[progression.Hash] = [3]int32{progression.Current, progression.Daily, progression.Weekly}
	}
	return counters, nil
}

// ImportedActivityAccess and ImportedQuestHistory return explicitly exported
// facts. Activity availability is not inverted into ambiguous unlock predicates.
func (s *Store) ImportedActivityAccess(ctx context.Context, cid string) ([]json.RawMessage, error) {
	return s.importedFacts(ctx, cid, "imported_activity_access")
}
func (s *Store) ImportedQuestHistory(ctx context.Context, cid string) ([]json.RawMessage, error) {
	return s.importedFacts(ctx, cid, "imported_quest_history")
}
func (s *Store) importedFacts(ctx context.Context, cid, table string) ([]json.RawMessage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.source_json FROM `+table+` p JOIN characters c ON c.id=p.character_id WHERE p.character_id=? AND (?='' OR c.account_id=?) ORDER BY p.public_hash`, cid, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var raw string
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		out = append(out, json.RawMessage(raw))
	}
	return out, rows.Err()
}
