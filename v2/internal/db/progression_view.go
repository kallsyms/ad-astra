package db

import (
	"context"
	"encoding/json"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func (s *Store) ProgressionView(ctx context.Context, cid string) ([]map[string]any, error) {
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
	out := make([]map[string]any, 0, len(definitions))
	for _, d := range definitions {
		values := bySlot[d.Slot].Values
		rank, progress, next := d.Rank(int64(values[0]))
		out = append(out, map[string]any{
			"progressionHash": d.Hash, "level": rank, "progressToNextLevel": progress, "nextLevelAt": next,
			"currentProgress": values[0], "dailyProgress": values[1], "weeklyProgress": values[2],
		})
	}
	return out, nil
}
