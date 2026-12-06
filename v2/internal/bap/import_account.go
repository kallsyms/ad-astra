package bap

import (
	"fmt"
	"slices"
	"sort"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Account root.6 is the 326-entry shared inventory. Its layout comes from
// 80a5f239; retail June 9 deposit places a weapon at 200, while June 8 login
// places Glimmer at 308 with key zero and the balance in metadata field zero.
func buildStoredAccountReferences(items []db.Item, currencies []identity.Currency) ([]byte, error) {
	var w SchemaBitWriter
	for range 6 {
		w.WriteBit(false)
	}
	if err := writeAccountInventoryReferences(&w, items, currencies, bapwire.ClientBuildPS3); err != nil {
		return nil, err
	}
	for field := 7; field < 26; field++ {
		w.WriteBit(false)
	}
	return w.Bytes(), nil
}

// Both account descriptors have 326 shared references. Select the bucket ranges
// and definition indices from the client that will consume those references.
func writeAccountInventoryReferences(w *SchemaBitWriter, items []db.Item, currencies []identity.Currency, build bapwire.ClientBuild) error {
	layoutFor := investment.InventoryLayout
	if build == bapwire.ClientBuildOrbis56578 {
		layoutFor = investment.OrbisInventoryLayout
	}
	wireKind := func(hash uint32, canonical uint16) (uint16, error) {
		if build == bapwire.ClientBuildOrbis56578 {
			index, ok := investment.OrbisItemIndex(hash)
			if !ok {
				return 0, fmt.Errorf("missing native definition for shared item %d", hash)
			}
			return uint16(index) ^ 0x8000, nil
		}
		return canonical, nil
	}
	entries := map[int]SelectedReferenceEntry{}
	used := map[uint32]int{}
	items = slices.Clone(items)
	sort.Slice(items, func(i, j int) bool { return items[i].RuntimeKeyHex < items[j].RuntimeKeyHex })
	for _, item := range items {
		if item.Container != "vault" {
			continue
		}
		hash := investment.VaultBucketHash(item.Bucket)
		layout, ok := layoutFor(hash)
		if !ok || !layout.Shared || used[hash] >= layout.Capacity {
			return fmt.Errorf("vault bucket %d exceeds capacity", hash)
		}
		slot := layout.Start + used[hash]
		used[hash]++
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil {
			return err
		}
		kind, err := wireKind(uint32(item.PublicHash), uint16(item.RawBAPKind))
		if err != nil {
			return err
		}
		count, order, flags := int32(item.StackCount), int32(slot+1), inventoryReferenceFlags(0, item.Locked)
		entries[slot] = SelectedReferenceEntry{Slot: slot, Kind: &kind, Key: &key, Meta: [3]*int32{&count, &order, &flags}}
	}
	for _, currency := range currencies {
		d, ok := investment.APIItemByHash(currency.Hash)
		if !ok {
			continue
		}
		layout, ok := layoutFor(d.BucketHash)
		if !ok || !layout.Shared || layout.Capacity != 1 {
			continue
		}
		kind, err := wireKind(currency.Hash, d.RawKind)
		if err != nil {
			return err
		}
		key := uint64(0)
		count, order, zero := int32(currency.Value), int32(layout.Start+1), int32(0)
		entries[layout.Start] = SelectedReferenceEntry{Slot: layout.Start, Kind: &kind, Key: &key, Meta: [3]*int32{&count, &order, &zero}}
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
		entry.writeTo(w)
	}
	return nil
}

// Shared item instances are projected even before a character is selected.
func storedVaultItemBody(item db.Item, states map[string]investment.TalentState) []byte {
	return BuildRuntimeItemState(vaultItemState(item, states))
}

func vaultItemState(item db.Item, states map[string]investment.TalentState) RuntimeItemState {
	key, _ := parseHexUint64(item.RuntimeKeyHex) // validated by the caller
	state := RuntimeItemState{Key: key, RawKind: uint16(item.RawBAPKind), MetadataState: 1, Talents: investment.InitialTalentState(uint16(item.RawBAPKind))}
	state.Talents.ItemLevel = item.PowerLevel
	if saved, ok := states[item.RuntimeKeyHex]; ok {
		state.Talents = saved
	}
	for n := range state.ValueSelectors {
		state.ValueSelectors[n] = -1
	}
	return state
}

// 80801714.root.3 and 808018c7.root.6 share 32-byte inventory references.
// Native lock handler 007c1e90 reads bit zero of reference +0x18 (Meta2);
// 007e12fc operations 8/9 set/clear it. Other flags are independent.
const inventoryReferenceLocked int32 = investment.ItemStateLocked

func inventoryReferenceFlags(flags int32, locked bool) int32 {
	flags &^= inventoryReferenceLocked
	if locked {
		flags |= inventoryReferenceLocked
	}
	return flags
}
