package bap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Account root.6 is the 326-entry shared inventory. Its layout comes from
// 80a5f239; retail June 9 deposit places a weapon at 200, while June 8 login
// places Glimmer at 308 with key zero and the balance in metadata field zero.
func buildImportedAccountReferences(items []db.Item, currencies []identity.Currency) ([]byte, error) {
	entries := map[int]SelectedReferenceEntry{}
	used := map[uint32]int{}
	sort.Slice(items, func(i, j int) bool { return items[i].RuntimeKeyHex < items[j].RuntimeKeyHex })
	for _, item := range items {
		if item.Container != "vault" {
			continue
		}
		hash := investment.VaultBucketHash(item.Bucket)
		layout, ok := investment.InventoryLayout(hash)
		if !ok || used[hash] >= layout.Capacity {
			return nil, fmt.Errorf("vault bucket %d exceeds PS3 capacity", hash)
		}
		slot := layout.Start + used[hash]
		used[hash]++
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return nil, err
		}
		kind := uint16(item.RawBAPKind)
		count, order, zero := int32(item.StackCount), int32(slot+1), int32(0)
		entries[slot] = SelectedReferenceEntry{Slot: slot, Kind: &kind, Key: &key, Meta: [3]*int32{&count, &order, &zero}}
	}
	for _, currency := range currencies {
		d, ok := investment.APIItemByHash(currency.Hash)
		if !ok {
			continue
		}
		layout, ok := investment.InventoryLayout(d.BucketHash)
		if !ok || !layout.Shared || layout.Capacity != 1 {
			continue
		}
		kind, key := d.RawKind, uint64(0)
		count, order, zero := int32(currency.Value), int32(layout.Start+1), int32(0)
		entries[layout.Start] = SelectedReferenceEntry{Slot: layout.Start, Kind: &kind, Key: &key, Meta: [3]*int32{&count, &order, &zero}}
	}
	var w SchemaBitWriter
	for range 6 {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	w.WriteBit(true)
	w.WriteUint(0x80000000+326, 32)
	w.WriteBit(true)
	for slot := 0; slot < 326; slot++ {
		entry, ok := entries[slot]
		if !ok {
			kind, key, zero := uint16(0x7fff), uint64(0), int32(0)
			entry = SelectedReferenceEntry{Kind: &kind, Key: &key, Meta: [3]*int32{&zero, &zero, &zero}}
		}
		writeOptionalSelectedUint16(&w, entry.Kind)
		writeOptionalSelectedUint64(&w, entry.Key)
		for _, value := range entry.Meta {
			writeOptionalSelectedBiasedInt32(&w, value)
		}
	}
	for field := 7; field < 26; field++ {
		w.WriteBit(false)
	}
	return w.Bytes(), nil
}

func projectImportedAccountState(ctx context.Context, store *db.Store, payload []byte) ([]byte, error) {
	enabled, err := store.HasAccountImport(ctx)
	if err != nil || !enabled {
		return payload, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	currencies, err := store.AccountCurrencies(ctx)
	if err != nil {
		return nil, err
	}
	items, err := store.ListItems(ctx)
	if err != nil {
		return nil, err
	}
	for pi := range list.Parents {
		p := &list.Parents[pi]
		if p.Type != 4 {
			continue
		}
		touched := false
		for _, ch := range p.Children {
			if ch.Token == accountSummaryChildToken && len(ch.Body) > 0 {
				touched = true
			}
		}
		if !touched {
			continue
		}
		body, err := buildImportedAccountReferences(items, currencies)
		if err != nil {
			return nil, err
		}
		kept := p.Children[:0]
		installed := map[uint64]bool{}
		for _, ch := range p.Children {
			if ch.Token == accountSummaryChildToken && bytes.Equal(ch.Body, body) {
				continue
			}
			if ch.Token == runtimeItemChildToken && len(ch.Body) > 0 {
				installed[ch.Key] = true
			}
			kept = append(kept, ch)
		}
		p.Children = kept
		for _, item := range items {
			if item.Container != "vault" {
				continue
			}
			key, err := parseHexUint64(item.RuntimeKeyHex)
			if err != nil {
				return nil, err
			}
			if installed[key] {
				continue
			}
			row := projectRuntimeItemRow(key, uint16(item.RawBAPKind))
			rewriteRuntimeItemRowForDBItem(row, key, item)
			p.Children = append(p.Children, ResourceChild{Token: runtimeItemChildToken, Key: key, Body: row})
		}
		p.Children = append(p.Children, ResourceChild{Token: accountSummaryChildToken, Key: p.Key, Body: body})
	}
	return list.MarshalPayload()
}

// Replace the imported character's entire membership when a captured update
// touches it; sparse overlays alone leave captured items in unoccupied slots.
func projectImportedCharacterReferences(ctx context.Context, store *db.Store, cid string, payload []byte) ([]byte, error) {
	c, err := store.Character(ctx, cid)
	if err != nil {
		return nil, err
	}
	var profile struct {
		CreatedBy string `json:"created_by"`
	}
	if err = json.Unmarshal([]byte(c.ProgressionJSON), &profile); err != nil {
		return nil, err
	}
	if profile.CreatedBy != "bungie-import" {
		return payload, nil
	}
	refs, err := store.ListSelectedItemReferences(ctx, cid)
	if err != nil {
		return nil, err
	}
	entries := make([]SelectedReferenceEntry, 320)
	for slot := range entries {
		kind, key, zero := uint16(0x7fff), uint64(0), int32(0)
		entries[slot] = SelectedReferenceEntry{Slot: slot, Kind: &kind, Key: &key, Meta: [3]*int32{&zero, &zero, &zero}}
	}
	for _, ref := range refs {
		if ref.Slot < 0 || ref.Slot >= len(entries) {
			return nil, fmt.Errorf("invalid imported slot")
		}
		key, err := parseHexUint64(ref.RuntimeKeyHex)
		if err != nil {
			return nil, err
		}
		kind := uint16(ref.RawBAPKind)
		entry := SelectedReferenceEntry{Slot: ref.Slot, Kind: &kind, Key: &key}
		for n, p := range []*int{ref.Meta0, ref.Meta1, ref.Meta2} {
			v := int32(0)
			if p != nil {
				v = int32(*p)
			}
			entry.Meta[n] = &v
		}
		entries[ref.Slot] = entry
	}
	body, err := BuildSelectedReferenceDeltaBody(320, entries)
	if err != nil {
		return nil, err
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	for pi := range list.Parents {
		p := &list.Parents[pi]
		if p.Type != 4 || p.Key != defaultAccountParentKey {
			continue
		}
		touched := false
		for _, ch := range p.Children {
			if ch.Token == selectedCharacterSummaryChildToken && len(ch.Body) > 0 {
				r := newBubbleReader(ch.Body)
				skipSelectedAppearancePrefix(r)
				touched = touched || (r.bit() && r.err == nil)
			}
		}
		if touched {
			p.Children = appendUniqueSelected(p.Children, body)
		}
	}
	return list.MarshalPayload()
}
