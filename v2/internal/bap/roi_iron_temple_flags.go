package bap

import (
	"context"
	"fmt"
	"slices"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// The authored 298a interactions require these character flags before their
// distance/view checks. Installed flag metadata maps them to source1499..1501,
// not their runtime IDs6241..6243. Source: roi-iron-temple-interaction-contract.json.
var roiTempleAvailabilityFlags = [3]uint32{0xcced544a, 0x3dfae873, 0x3eb92400}

func roiTempleCharacterHistory(ctx context.Context, store *db.Store, character db.Character, history []uint8) ([]uint8, error) {
	state, err := store.ROITempleQuestState(ctx, character.AccountID, character.ID)
	if err != nil {
		return nil, err
	}
	return roiTempleAvailabilityHistory(history, state)
}

// Availability is a reconstructed quest policy, derived from durable ownership
// and distinct native-use receipts. It neither lights a torch nor credits an
// objective. Recompute on every native profile publication, including reconnect;
// the stored legacy history and unrelated native entries remain unchanged.
func roiTempleAvailabilityHistory(history []uint8, state db.ROITempleQuestState) ([]uint8, error) {
	out := slices.Clone(history)
	for index, hash := range roiTempleAvailabilityFlags {
		slot, known := investment.OrbisCharacterHistoryIndex(hash)
		if !known || slot < 0 || int(slot) >= len(out) {
			return nil, fmt.Errorf("native Temple availability flag %08x lacks its character source", hash)
		}
		out[slot] = investment.HistoryFalse
		if state.Active && state.StepKey != "" && !state.Lit[index] {
			out[slot] = investment.HistoryTrue
		}
	}
	return out, nil
}
