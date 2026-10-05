package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Investment resources and activity-script exports must see the same history:
// persisted native values, explicit unlock edits, then retained claim receipts.
func loadCharacterHistory(ctx context.Context, store *db.Store, character db.Character) ([]uint8, error) {
	history, err := investment.StoredCharacterHistory(character.ProgressionJSON)
	if err != nil {
		return nil, err
	}
	claims, err := store.ListBountyClaims(ctx, character.ID)
	if err != nil {
		return nil, err
	}
	for _, claim := range claims {
		slot := claim.Definition.HistoryIndex
		if slot < 0 || slot >= len(history) {
			return nil, fmt.Errorf("invalid bounty history slot")
		}
		history[slot] = investment.HistoryTrue
	}
	return history, nil
}
