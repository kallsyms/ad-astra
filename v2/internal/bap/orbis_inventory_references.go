package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Installed bucket 1626737477 is the temporary Results reward reserve. A
// deferred award retains its own reference there until ordinary return delivery.
const orbisResultsRewardBucket uint32 = 1626737477

func orbisStoredReferenceEntries(items []db.Item, references []db.SelectedItemReference, tracked map[string]bool, awards []db.ActivityAward) ([]SelectedReferenceEntry, error) {
	canonical, err := storedReferenceEntries(items, references, tracked, investment.StoredCharacterReferenceCapacity)
	if err != nil {
		return nil, err
	}
	owned := make(map[uint64]db.Item, len(items))
	for _, item := range items {
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil || key == 0 {
			return nil, fmt.Errorf("invalid owned Orbis reference identity")
		}
		owned[key] = item
	}
	reserved := make(map[uint64]int)
	for _, award := range awards {
		if !award.DeferItemsUntilReturn {
			return nil, fmt.Errorf("pending native award is not deferred")
		}
		for _, grant := range award.Items {
			key, err := parseHexUint64(grant.RuntimeKeyHex)
			if err != nil || key == 0 || grant.SelectedRef == nil || grant.SelectedRef.RuntimeKeyHex != grant.RuntimeKeyHex {
				return nil, fmt.Errorf("invalid pending native award reference")
			}
			if _, known := investment.OrbisCharacterReferenceSlot(orbisResultsRewardBucket, grant.SelectedRef.Slot); !known {
				return nil, fmt.Errorf("pending native award is outside the installed reward reserve")
			}
			if _, duplicate := reserved[key]; duplicate {
				return nil, fmt.Errorf("duplicate pending native award identity")
			}
			reserved[key] = grant.SelectedRef.Slot
		}
	}
	entries := make([]SelectedReferenceEntry, investment.OrbisSelectedReferenceCapacity)
	for slot := range entries {
		kind, key, zero := uint16(0x7fff), uint64(0), int32(0)
		entries[slot] = SelectedReferenceEntry{Slot: slot, Kind: &kind, Key: &key, Meta: [3]*int32{&zero, &zero, &zero}}
	}
	for _, entry := range canonical {
		if entry.Key == nil || *entry.Key == 0 {
			continue
		}
		item, known := owned[*entry.Key]
		if !known || item.Container == "vault" {
			return nil, fmt.Errorf("owned Orbis reference has no character item")
		}
		bucket := investment.BucketHash(item.Bucket)
		if item.Container == "postmaster" {
			bucket = investment.BucketLostItems
		}
		if slot, pending := reserved[*entry.Key]; pending && slot == entry.Slot && item.Container == "inventory" {
			bucket = orbisResultsRewardBucket
		}
		slot, qualified := investment.OrbisCharacterReferenceSlot(bucket, entry.Slot)
		if !qualified {
			return nil, fmt.Errorf("unqualified Orbis reference bucket %08x/slot %d", bucket, entry.Slot)
		}
		if entries[slot].Key != nil && *entries[slot].Key != 0 {
			return nil, fmt.Errorf("duplicate Orbis reference slot %d", slot)
		}
		entry.Slot = slot
		entries[slot] = entry
	}
	return entries, nil
}
