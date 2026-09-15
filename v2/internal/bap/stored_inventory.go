package bap

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// ProjectStoredInventory replaces self inventory instances, including deletions,
// at every outgoing resource boundary. Captures supply choreography, not owned
// items. Sparse updates do not initialize unrelated inventory early.
func ProjectStoredInventory(ctx context.Context, store *db.Store, cid string, payload []byte) ([]byte, error) {
	c, err := store.Character(ctx, cid)
	if err != nil {
		return nil, err
	}
	items, err := store.ItemsForCharacter(ctx, cid)
	if err != nil {
		return nil, err
	}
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
		for n := range state.ObjectiveSelectors {
			state.ObjectiveSelectors[n] = -1
		}
		// Definition indices, not progress or packed-byte replay fragments.
		if d, ok := investment.QuestByRawKind(uint16(i.RawBAPKind)); ok {
			if len(d.Objectives) > len(state.ObjectiveSelectors) {
				return nil, fmt.Errorf("too many objectives for item %04x", i.RawBAPKind)
			}
			for n, objective := range d.Objectives {
				state.ObjectiveSelectors[n] = objective.Selector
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
	aliases := map[uint64]uint64{}
	var profile struct {
		Aliases map[string]string `json:"fixture_runtime_key_aliases"`
	}
	if err = json.Unmarshal([]byte(c.ProgressionJSON), &profile); err != nil {
		return nil, err
	}
	for from, to := range profile.Aliases {
		a, e := parseHexUint64(from)
		if e != nil {
			return nil, e
		}
		b, e := parseHexUint64(to)
		if e != nil {
			return nil, e
		}
		aliases[a] = b
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	for n := range list.Parents {
		p := &list.Parents[n]
		if p.Type != ResourceParentInvestment || p.Key != defaultAccountParentKey {
			continue
		}
		membership := false
		for _, ch := range p.Children {
			if ch.Token == selectedCharacterSummaryChildToken {
				r := newBubbleReader(ch.Body)
				skipSelectedAppearancePrefix(r)
				membership = membership || (r.bit() && r.err == nil)
			}
		}
		installed := map[uint64]bool{}
		kept := p.Children[:0]
		for _, ch := range p.Children {
			if ch.Token != runtimeItemChildToken {
				kept = append(kept, ch)
				continue
			}
			key := ch.Key
			if alias, ok := aliases[key]; ok {
				key = alias
			}
			state, ok := states[key]
			if !ok {
				continue
			} // no captured inventory resurrection
			if installed[key] {
				continue
			}
			ch.Key = key
			ch.Body = BuildRuntimeItemState(state)
			kept = append(kept, ch)
			installed[key] = true
		}
		p.Children = kept
		if membership {
			for _, i := range items {
				key, _ := parseHexUint64(i.RuntimeKeyHex)
				if installed[key] {
					continue
				}
				state, ok := states[key]
				if !ok {
					return nil, fmt.Errorf("missing inventory state")
				}
				p.Children = append(p.Children, ResourceChild{Token: runtimeItemChildToken, Key: key, Body: BuildRuntimeItemState(state)})
				installed[key] = true
			}
		}
	}
	return list.MarshalPayload()
}
