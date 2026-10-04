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
		if _, err := tx.ExecContext(ctx, `INSERT INTO imported_progressions(character_id,public_hash,source_json) VALUES(?,?,?) ON CONFLICT(character_id,public_hash) DO NOTHING`, cid, p.Hash, string(raw)); err != nil {
			return err
		}
		d, ok := investment.ProgressionByHash(p.Hash)
		if !ok {
			result.Warnings = append(result.Warnings, fmt.Sprintf("Progression %d retained without a PS3 character-slot mapping", p.Hash))
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO reward_progression_layouts(character_id,entry_count) VALUES(?,37) ON CONFLICT(character_id) DO NOTHING`, cid); err != nil {
			return err
		}
		if res, err := tx.ExecContext(ctx, `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,?,?) ON CONFLICT(character_id,slot) DO NOTHING`, cid, d.Slot, p.Current, p.Daily, p.Weekly); err != nil {
			return err
		} else {
			n, err := res.RowsAffected()
			if err != nil {
				return err
			}
			result.ImportedProgressions += int(n)
		}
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
	result.Warnings = append(result.Warnings, "Mapped activity completion flags, equipment discovery, and the Tower intro access prerequisite are restored. Other activity availability and advisor quest completions are preserved; Bungie does not export the complete PS3 unlock/history state. Missing completion facts are not inferred from availability or reward claims.")
	return nil
}

// ProgressionView overlays gameplay counters onto provider metadata. Imported
// source JSON is provenance, never a replacement for earned/spent live state.
func (s *Store) ProgressionView(ctx context.Context, cid string) ([]map[string]any, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.source_json FROM imported_progressions p JOIN characters c ON c.id=p.character_id WHERE p.character_id=? AND (?='' OR c.account_id=?) ORDER BY p.public_hash`, cid, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for rows.Next() {
		var raw string
		if err = rows.Scan(&raw); err != nil {
			rows.Close()
			return nil, err
		}
		var p map[string]any
		if err = json.Unmarshal([]byte(raw), &p); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, p)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	current, err := s.ListRewardProgressions(ctx, cid)
	if err != nil {
		return nil, err
	}
	character, err := s.Character(ctx, cid)
	if err != nil {
		return nil, err
	}
	var profile struct {
		Initial [][3]int32 `json:"initial_progressions"`
	}
	if err = json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
		return nil, err
	}
	definitions := investment.ProgressionDefinitions()
	bySlot := map[int]RewardProgression{}
	for _, d := range definitions {
		var v [3]int32
		if d.Slot < len(profile.Initial) {
			v = profile.Initial[d.Slot]
		}
		bySlot[d.Slot] = RewardProgression{EntryCount: len(definitions), Slot: d.Slot, Values: v}
	}
	for _, p := range current {
		bySlot[p.Slot] = p
	}
	seen := map[uint32]bool{}
	for _, p := range out {
		if hash, ok := p["progressionHash"].(float64); ok {
			seen[uint32(hash)] = true
		}
	}
	for _, d := range definitions {
		if !seen[d.Hash] {
			out = append(out, map[string]any{"progressionHash": float64(d.Hash), "level": 0, "progressToNextLevel": 0, "nextLevelAt": 0})
		}
	}
	for _, p := range out {
		hash, ok := p["progressionHash"].(float64)
		if !ok {
			continue
		}
		d, ok := investment.ProgressionByHash(uint32(hash))
		if !ok {
			continue
		}
		live, ok := bySlot[d.Slot]
		if !ok {
			continue
		}
		if p["currentProgress"] != float64(live.Values[0]) && len(d.Steps) > 0 {
			rank, progress, next := d.Rank(int64(live.Values[0]))
			p["level"], p["progressToNextLevel"], p["nextLevelAt"] = rank, progress, next
		}
		p["currentProgress"], p["dailyProgress"], p["weeklyProgress"] = live.Values[0], live.Values[1], live.Values[2]
	}
	return out, nil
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
