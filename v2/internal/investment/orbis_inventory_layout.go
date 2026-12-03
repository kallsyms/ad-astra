package investment

import (
	_ "embed"
	"encoding/json"
	"sync"
)

const OrbisSelectedReferenceCapacity = 340

//go:embed orbis_inventory_layout.json
var orbisInventoryLayoutJSON []byte

// Native bucket identity and reference ranges come from installed 80a5e238
// and 80a5ffb6. The Ornaments insertion shifts Bounties, Artifacts and Quests;
// neither the legacy bucket ordinal nor its absolute reference slot is stable.
var loadOrbisInventoryLayouts = sync.OnceValue(func() map[uint32]InventoryBucketLayout {
	var source struct {
		Build    int                     `json:"build"`
		Capacity int                     `json:"character_reference_capacity"`
		Buckets  []InventoryBucketLayout `json:"buckets"`
	}
	if err := json.Unmarshal(orbisInventoryLayoutJSON, &source); err != nil || source.Build != 56578 || source.Capacity != OrbisSelectedReferenceCapacity {
		panic("invalid installed Orbis inventory reference layout")
	}
	result := make(map[uint32]InventoryBucketLayout, len(source.Buckets))
	for _, bucket := range source.Buckets {
		if bucket.Capacity <= 0 || bucket.Start < 0 || bucket.Start+bucket.Capacity > OrbisSelectedReferenceCapacity {
			panic("Orbis inventory bucket outside reference array")
		}
		if _, duplicate := result[bucket.Hash]; duplicate {
			panic("duplicate Orbis inventory bucket")
		}
		result[bucket.Hash] = bucket
	}
	return result
})

func OrbisInventoryLayout(hash uint32) (InventoryBucketLayout, bool) {
	layout, known := loadOrbisInventoryLayouts()[hash]
	return layout, known
}

// Persistent reference slots retain the server's canonical layout. Project a
// character item by public bucket and its position within that bucket only.
func OrbisCharacterReferenceSlot(bucketHash uint32, canonicalSlot int) (int, bool) {
	canonical, known := InventoryLayout(bucketHash)
	native, qualified := OrbisInventoryLayout(bucketHash)
	if !known || !qualified || canonical.Shared || native.Shared || canonicalSlot < canonical.Start || canonicalSlot >= canonical.Start+canonical.Capacity {
		return 0, false
	}
	offset := canonicalSlot - canonical.Start
	if offset >= native.Capacity {
		return 0, false
	}
	return native.Start + offset, true
}
