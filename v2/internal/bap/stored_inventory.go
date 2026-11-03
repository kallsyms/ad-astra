package bap

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// ProjectStoredInventory replaces self inventory instances, including deletions,
// at every outgoing resource boundary. Captures supply choreography, not owned
// items. Sparse updates do not initialize unrelated inventory early.

func loadRuntimeItemStates(ctx context.Context, store *db.Store, cid string, items []db.Item) (map[uint64]RuntimeItemState, error) {
	talents, err := store.ItemTalentsForCharacter(ctx, cid)
	if err != nil {
		return nil, err
	}
	progress, err := store.ListQuestProgress(ctx, cid)
	if err != nil {
		return nil, err
	}
	states := map[uint64]RuntimeItemState{}
	for _, i := range items {
		key, e := parseHexUint64(i.RuntimeKeyHex)
		if e != nil {
			return nil, e
		}
		state := RuntimeItemState{Key: key, RawKind: uint16(i.RawBAPKind), MetadataState: 1, Talents: investment.InitialTalentState(uint16(i.RawBAPKind))}
		state.Talents.ItemLevel = i.PowerLevel
		for n := range state.ValueSelectors {
			state.ValueSelectors[n] = -1
		}
		// Installed value selectors, distinct from the objective-definition
		// references in the item's other component. The native journal resolves its
		// installed definitions and reads positional root.6 counters; the consumer
		// of this transmitted root.5 vector remains unresolved.
		if d, ok := investment.QuestByRawKind(uint16(i.RawBAPKind)); ok {
			if len(d.Objectives) > len(state.ValueSelectors) {
				return nil, fmt.Errorf("too many objectives for item %04x", i.RawBAPKind)
			}
			for n, objective := range d.Objectives {
				state.ValueSelectors[n] = objective.Selector
			}
		}
		states[key] = state
	}
	for _, t := range talents {
		key, e := parseHexUint64(t.RuntimeKeyHex)
		if e != nil {
			return nil, e
		}
		s, ok := states[key]
		if ok {
			s.Talents = t.State
			states[key] = s
		}
	}
	for _, q := range progress {
		key, e := parseHexUint64(q.RuntimeKeyHex)
		if e != nil {
			return nil, e
		}
		s, ok := states[key]
		if ok {
			s.Objectives = q.Values
			states[key] = s
		}
	}
	return states, nil
}
