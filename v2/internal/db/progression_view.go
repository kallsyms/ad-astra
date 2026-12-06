package db

import (
	"context"
	"encoding/json"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// ProgressionView overlays gameplay counters onto provider metadata. Imported
// source JSON is provenance, never a replacement for earned/spent live state.
func (s *Store) ProgressionView(ctx context.Context, cid string) ([]map[string]any, error) {
	sources, err := s.importedFacts(ctx, cid, "imported_progressions")
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(sources))
	for _, raw := range sources {
		var progression map[string]any
		if err := json.Unmarshal(raw, &progression); err != nil {
			return nil, err
		}
		out = append(out, progression)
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
