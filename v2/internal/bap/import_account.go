package bap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Account root.6 is the 326-entry shared inventory. Its layout comes from
// 80a5f239; retail June 9 deposit places a weapon at 200, while June 8 login
// places Glimmer at 308 with key zero and the balance in metadata field zero.
func buildStoredAccountReferences(items []db.Item, currencies []identity.Currency) ([]byte, error) {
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
		count, order, flags := int32(item.StackCount), int32(slot+1), inventoryReferenceFlags(0, item.Locked)
		entries[slot] = SelectedReferenceEntry{Slot: slot, Kind: &kind, Key: &key, Meta: [3]*int32{&count, &order, &flags}}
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

func projectStoredAccountInventory(ctx context.Context, store *db.Store, payload []byte) ([]byte, error) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	account, _, err := store.SelectedAccount(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if account.ID == "" {
		return payload, nil
	}
	store, err = store.WithAccount(ctx, account.ID)
	if err != nil {
		return nil, err
	}
	preferences, err := store.AccountPreferences(ctx)
	if err != nil {
		return nil, err
	}
	history, err := store.AccountHistory(ctx)
	if err != nil {
		return nil, err
	}
	offers, err := store.AccountOffers(ctx)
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
	talents, err := store.ItemTalentsForAccount(ctx)
	if err != nil {
		return nil, err
	}
	owned := map[uint64]db.Item{}
	for _, item := range items {
		key, e := parseHexUint64(item.RuntimeKeyHex)
		if e != nil {
			return nil, e
		}
		owned[key] = item
	}
	states := map[string]investment.TalentState{}
	for _, v := range talents {
		states[v.RuntimeKeyHex] = v.State
	}
	for pi := range list.Parents {
		p := &list.Parents[pi]
		if p.Type != ResourceParentInvestment || (p.Key != defaultAccountParentKey && fmt.Sprintf("%016x", p.Key) != account.ParentKeyHex) {
			continue
		}
		touched, selected := false, false
		for _, ch := range p.Children {
			selected = selected || ch.Token == selectedCharacterSummaryChildToken
			if ch.Token == accountSummaryChildToken && len(ch.Body) > 0 {
				touched = true
			}
		}
		if !touched {
			continue
		}
		body, err := buildStoredAccountReferences(items, currencies)
		if err != nil {
			return nil, err
		}
		kept := p.Children[:0]
		installed := map[uint64]bool{}
		for _, ch := range p.Children {
			if ch.Token == accountSummaryChildToken && len(ch.Body) > 0 {
				ch.Body, err = projectAccountPreferences(ch.Body, preferences, history, offers)
				if err != nil {
					return nil, err
				}
				ch.Body, err = replaceSchemaField(ch.Body, 6, body, SchemaAccountInvestment)
				if err != nil {
					return nil, fmt.Errorf("account inventory schema: %w", err)
				}
			}
			if ch.Token == runtimeItemChildToken {
				item, ok := owned[ch.Key]
				if !ok || (item.Container != "vault" && !selected) {
					continue
				}
				if item.Container == "vault" {
					ch.Body = storedVaultItemBody(item, states)
				}
				if len(ch.Body) > 0 {
					installed[ch.Key] = true
				}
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
			row := storedVaultItemBody(item, states)
			p.Children = append(p.Children, ResourceChild{Token: runtimeItemChildToken, Key: key, Body: row})
		}
	}
	return list.MarshalPayload()
}

// Shared item instances are projected even before a character is selected.
func storedVaultItemBody(item db.Item, states map[string]investment.TalentState) []byte {
	key, _ := parseHexUint64(item.RuntimeKeyHex) // validated by the caller
	state := RuntimeItemState{Key: key, RawKind: uint16(item.RawBAPKind), MetadataState: 1, Talents: investment.InitialTalentState(uint16(item.RawBAPKind))}
	state.Talents.ItemLevel = item.PowerLevel
	if saved, ok := states[item.RuntimeKeyHex]; ok {
		state.Talents = saved
	}
	for n := range state.ObjectiveSelectors {
		state.ObjectiveSelectors[n] = -1
	}
	return BuildRuntimeItemState(state)
}

// Replace the stored character's entire membership when a captured update
// touches it; sparse overlays alone leave captured items in unoccupied slots.
func projectStoredCharacterReferences(ctx context.Context, store *db.Store, cid string, payload []byte) ([]byte, error) {
	_, err := store.Character(ctx, cid)
	if err != nil {
		return nil, err
	}
	refs, err := store.ListSelectedItemReferences(ctx, cid)
	if err != nil {
		return nil, err
	}
	items, err := store.ItemsForCharacter(ctx, cid)
	if err != nil {
		return nil, err
	}
	locked := make(map[string]bool, len(items))
	for _, item := range items {
		locked[item.RuntimeKeyHex] = item.Locked
	}
	entries := make([]SelectedReferenceEntry, 320)
	for slot := range entries {
		kind, key, zero := uint16(0x7fff), uint64(0), int32(0)
		entries[slot] = SelectedReferenceEntry{Slot: slot, Kind: &kind, Key: &key, Meta: [3]*int32{&zero, &zero, &zero}}
	}
	for _, ref := range refs {
		if ref.Slot < 0 || ref.Slot >= len(entries) {
			return nil, fmt.Errorf("invalid stored slot")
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
		flags := inventoryReferenceFlags(*entry.Meta[2], locked[ref.RuntimeKeyHex])
		entry.Meta[2] = &flags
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
		if p.Type != ResourceParentInvestment || p.Key != defaultAccountParentKey {
			continue
		}
		for ci := range p.Children {
			ch := &p.Children[ci]
			if ch.Token != selectedCharacterSummaryChildToken || ch.Key != selectedCharacterResourceKey || len(ch.Body) == 0 {
				continue
			}
			ch.Body, err = replaceSelectedField(ch.Body, 3, body)
			if err != nil {
				return nil, err
			}
		}
	}
	return list.MarshalPayload()
}

// 80801714.root.3 and 808018c7.root.6 share 32-byte inventory references.
// Native lock handler 007c1e90 reads bit zero of reference +0x18 (Meta2);
// 007e12fc operations 8/9 set/clear it. Other flags are independent.
const inventoryReferenceLocked int32 = 1

func inventoryReferenceFlags(flags int32, locked bool) int32 {
	flags &^= inventoryReferenceLocked
	if locked {
		flags |= inventoryReferenceLocked
	}
	return flags
}

// Optional account timestamps, counters, notifications and ancillary state have
// no stored implementation yet. Keep identity/membership/selection, shared
// inventory and stored account history/offers; never copy another player's state.
// Only fields present in an outgoing delta are replaced. A fresh account has
// no preferences and the client performs its normal first-login setup.
func projectAccountPreferences(body, settings []byte, history, offers []uint8) ([]byte, error) {
	spans, err := schemaFieldSpans(body, SchemaAccountInvestment)
	if err != nil {
		return nil, err
	}
	desired, err := accountPreferencesDelta(settings)
	if err != nil {
		return nil, err
	}
	desiredSpans, err := schemaFieldSpans(desired, SchemaAccountInvestment)
	if err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	for field, span := range spans {
		switch {
		case field == 5 && span.Present:
			copySchemaBits(&w, desired, desiredSpans[field].Start, desiredSpans[field].End)
		case field == 10 && (span.Present || spans[0].Present):
			if err := writeStoredAccountHistory(&w, history); err != nil {
				return nil, err
			}
		case field == 14 && offers != nil && (span.Present || spans[0].Present):
			if err := writeStoredAccountOffers(&w, offers); err != nil {
				return nil, err
			}
		case field == 4 || field >= 7:
			w.WriteBit(false)
		default:
			copySchemaBits(&w, body, span.Start, span.End)
		}
	}
	return w.Bytes(), nil
}
