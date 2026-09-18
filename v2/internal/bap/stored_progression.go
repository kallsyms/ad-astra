package bap

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// ProjectStoredProgression replaces complete fields in place, rather than
// appending sparse counters after another player's full initialization. Field
// 11 is the same array used by Director eligibility and completion receipts.
func ProjectStoredProgression(ctx context.Context, store *db.Store, cid string, payload []byte) ([]byte, error) {
	c, err := store.Character(ctx, cid)
	if err != nil {
		return nil, err
	}
	nativeValues, err := investment.CharacterNativeValues(c.ProgressionJSON)
	if err != nil {
		return nil, err
	}
	var profile struct {
		Initial [][3]int32 `json:"initial_progressions"`
		History []uint8    `json:"native_history"`
	}
	if err = json.Unmarshal([]byte(c.ProgressionJSON), &profile); err != nil {
		return nil, err
	}
	counters, err := store.ListRewardProgressions(ctx, cid)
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
	definitions := investment.ProgressionDefinitions()
	count := len(definitions)
	for _, p := range counters {
		if p.EntryCount > count {
			count = p.EntryCount
		}
	}
	if count > 127 {
		return nil, fmt.Errorf("invalid stored progression count")
	}
	values := make([][3]int32, count)
	copy(values, profile.Initial)
	for _, p := range counters {
		if p.Slot < 0 || p.Slot >= count {
			return nil, fmt.Errorf("invalid stored progression slot")
		}
		values[p.Slot] = p.Values
	}
	var xp SchemaBitWriter
	xp.WriteBit(true)
	xp.WriteUint(uint64(count), 7)
	runtime := map[int]int{}
	for _, d := range definitions {
		runtime[d.Slot] = d.Runtime
	}
	for slot, v := range values {
		for _, n := range v {
			xp.WriteBit(true)
			xp.WriteUint(uint64(uint32(n)^0x80000000), 32)
		}
		index, ok := runtime[slot]
		if !ok {
			index = -1
		}
		xp.WriteBit(true)
		xp.WriteUint(uint64(uint16(index)^0x8000), 16)
	}
	history := make([]uint8, investment.HistoryEntryCount)
	copy(history, profile.History)
	flags, err := investment.CharacterUnlockFlags(c.ProgressionJSON)
	if err != nil {
		return nil, err
	}
	for slot, raw := range flags {
		// Compatibility with the old three-bit probe format: two value bits
		// followed by the next element's presence bit. Do not write that presence.
		if slot < 0 || slot >= len(history) {
			return nil, fmt.Errorf("invalid history slot")
		}
		history[slot] = raw >> 1
	}
	claims, err := store.ListBountyClaims(ctx, cid)
	if err != nil {
		return nil, err
	}
	for _, claim := range claims {
		if claim.Definition.HistoryIndex < 0 || claim.Definition.HistoryIndex >= len(history) {
			return nil, fmt.Errorf("invalid stored bounty history index")
		}
		history[claim.Definition.HistoryIndex] = investment.HistoryTrue
	}
	var h SchemaBitWriter
	h.WriteBit(true)
	for _, v := range history {
		if v > 3 {
			return nil, fmt.Errorf("invalid native history state")
		}
		h.WriteBit(true)
		h.WriteUint(uint64(v), 2)
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	for pi := range list.Parents {
		p := &list.Parents[pi]
		if p.Type == ResourceParentWorld && p.Key == defaultAccountParentKey {
			for ci := range p.Children {
				ch := &p.Children[ci]
				if ch.Token == BAP7BTokenCharacterState && ch.Key == selectedCharacterResourceKey && len(ch.Body) > 0 {
					ch.Body, err = projectStoredWorldMetadata(ch.Body, c, values, items, talents)
					if err != nil {
						return nil, err
					}
				}
			}
			continue
		}
		if p.Type != ResourceParentInvestment || p.Key != defaultAccountParentKey {
			continue
		}
		for ci := range p.Children {
			ch := &p.Children[ci]
			if ch.Token != selectedCharacterSummaryChildToken || ch.Key != selectedCharacterResourceKey || len(ch.Body) == 0 {
				continue
			}
			spans, e := selectedFieldSpans(ch.Body)
			if e != nil {
				return nil, fmt.Errorf("selected progression: %w", e)
			}
			var w SchemaBitWriter
			for field, span := range spans {
				if (span.Present || (field == 17 && spans[8].Present)) && writeStoredSelectedMetadata(&w, field, c, values, items) {
					continue
				}
				switch {
				case field == 12:
					w.WriteBit(nativeValues != nil && (span.Present || spans[3].Present))
					if nativeValues != nil && (span.Present || spans[3].Present) {
						for _, value := range nativeValues {
							w.WriteUint(uint64(uint32(value)^0x80000000), 32)
						}
					}
				case field == 7 && spans[0].Present && spans[3].Present:
					// Full investment snapshots must not install a previous
					// activity's session. Sparse admission/retirement deltas
					// belong to the activity adapter and its live join projection.
					// Membership-only updates also carry field3; they must not
					// initialize participation while the player is in a mission.
					writeInitialParticipation(&w)
				case field == 8 && span.Present:
					copySchemaBits(&w, xp.Bytes(), 0, xp.BitLen())
				case field == 11 && (span.Present || (len(claims) > 0 && spans[8].Present)):
					copySchemaBits(&w, h.Bytes(), 0, h.BitLen())
				default:
					copySchemaBits(&w, ch.Body, span.Start, span.End)
				}
			}
			ch.Body = w.Bytes()
		}
	}
	return list.MarshalPayload()
}
func copySchemaBits(w *SchemaBitWriter, body []byte, start, end int) {
	for bit := start; bit < end; bit++ {
		w.WriteBit(body[bit/8]&(1<<uint(7-bit%8)) != 0)
	}
}
