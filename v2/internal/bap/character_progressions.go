package bap

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Persisted reward counters override the imported/initial progression values.
// All gameplay and investment projections consume the same complete slot vector.
func loadCharacterProgressions(ctx context.Context, store *db.Store, character db.Character) ([][3]int32, int, error) {
	var profile struct {
		Initial [][3]int32 `json:"initial_progressions"`
	}
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
		return nil, 0, err
	}
	values := make([][3]int32, 127)
	if len(profile.Initial) > len(values) {
		return nil, 0, fmt.Errorf("invalid initial progression count")
	}
	copy(values, profile.Initial)
	progress, err := store.ListRewardProgressions(ctx, character.ID)
	if err != nil {
		return nil, 0, err
	}
	count := len(investment.ProgressionDefinitions())
	for _, p := range progress {
		count = max(count, p.EntryCount)
		if count > len(values) || p.Slot < 0 || p.Slot >= count {
			return nil, 0, fmt.Errorf("invalid stored progression slot/count")
		}
		values[p.Slot] = p.Values
	}
	return values, count, nil
}
