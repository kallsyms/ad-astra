package bap

import (
	"bytes"
	"context"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// BuildTalentStateDelta sets 80801732.root.4 alone. This must follow full
// fixture-backed item rows, or their captured talent state replaces the roll.
func BuildTalentStateDelta(s investment.TalentState) []byte {
	var w SchemaBitWriter
	optional := func(v uint64, n int) { w.WriteBit(true); w.WriteUint(v, n) }
	for range 4 {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	w.WriteBit(true)
	for _, xp := range s.XP {
		optional(uint64(uint32(xp)^0x80000000), 32)
	}
	optional(uint64(s.Progression+32768), 16)
	w.WriteBit(true)
	for _, a := range s.Abilities {
		for _, v := range a {
			w.WriteUint(uint64(int(v)+128), 8)
		}
	}
	optional(uint64(s.Grid+32768), 16)
	w.WriteBit(true)
	for _, v := range s.Nodes {
		w.WriteUint(uint64(v), 8)
	}
	w.WriteBit(true)
	for _, v := range s.Rolls {
		w.WriteUint(uint64(v), 8)
	}
	w.WriteBit(false) // material requirement variant is not exported by D1 API.
	w.WriteBit(false)
	w.WriteBit(false)
	return w.Bytes()
}

func ProjectPersistedItemTalents(ctx context.Context, store *db.Store, cid string, payload []byte) ([]byte, error) {
	states, err := store.ItemTalentsForCharacter(ctx, cid)
	if err != nil || len(states) == 0 {
		return payload, err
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
		for _, state := range states {
			key, err := parseHexUint64(state.RuntimeKeyHex)
			if err != nil {
				return nil, err
			}
			touched := false
			delta := buildImportedItemDelta(state.State)
			kept := p.Children[:0]
			for _, child := range p.Children {
				if child.Token == runtimeItemChildToken && child.Key == key && len(child.Body) > 0 {
					touched = true
					if bytes.Equal(child.Body, delta) {
						continue
					}
				}
				kept = append(kept, child)
			}
			p.Children = kept
			if touched {
				p.Children = append(p.Children, ResourceChild{Token: runtimeItemChildToken, Key: key, Body: delta})
			}
		}
	}
	return list.MarshalPayload()
}

// Imported items must not inherit the template's base/required/quality levels
// (80801711). The talent-only helper remains useful for sparse perk updates.
func buildImportedItemDelta(s investment.TalentState) []byte {
	var w SchemaBitWriter
	w.WriteBit(false)
	w.WriteBit(false)
	w.WriteBit(true)
	for _, v := range []int{s.ItemLevel, s.RequiredLevel} {
		w.WriteBit(true)
		w.WriteUint(uint64(uint32(v)^0x80000000), 32)
	}
	w.WriteBit(true)
	w.WriteUint(uint64(s.QualityLevel+32768), 16)
	w.WriteBit(false)
	talent := BuildTalentStateDelta(s)
	// The talent-only message has four absent root fields followed by root.4,
	// root.5 and root.6. Its meaningful length is 617 bits (7 padding bits).
	for at := 4; at < 617; at++ {
		w.WriteBit(readMSBUintBits(talent, at, 1) != 0)
	}
	return w.Bytes()
}
