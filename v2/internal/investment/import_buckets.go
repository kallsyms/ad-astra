package investment

import (
	_ "embed"
	"encoding/json"
	"sync"
)

type InventoryBucketLayout struct {
	Hash     uint32 `json:"hash"`
	Index    int    `json:"index"`
	Start    int    `json:"start"`
	Capacity int    `json:"capacity"`
	Shared   bool   `json:"shared"`
}

//go:embed import_buckets.json
var importBucketsJSON []byte

var loadImportBuckets = sync.OnceValue(func() map[uint32]InventoryBucketLayout {
	var c struct{ Buckets []InventoryBucketLayout }
	if err := json.Unmarshal(importBucketsJSON, &c); err != nil {
		panic(err)
	}
	out := make(map[uint32]InventoryBucketLayout, len(c.Buckets))
	for _, d := range c.Buckets {
		out[d.Hash] = d
	}
	return out
})

func InventoryLayout(hash uint32) (InventoryBucketLayout, bool) {
	d, ok := loadImportBuckets()[hash]
	return d, ok
}

// VaultBuckets are the three public vault categories. Their internal names are
// carried in definitions=true metadata; presentation labels belong to clients.
type VaultBucket struct {
	Hash uint32
	Name string
}

// GeneralVaultBucketHash identifies the installed shared bucket at slots 128..199.
const GeneralVaultBucketHash uint32 = 138197802

var VaultBuckets = [...]VaultBucket{
	{Hash: 4046403665, Name: "primary"},
	{Hash: 3003523923, Name: "helmet"},
	{Hash: GeneralVaultBucketHash, Name: "material"},
}

func VaultBucketHash(bucket string) uint32 {
	switch bucket {
	case "primary", "special", "heavy":
		return VaultBuckets[0].Hash
	case "helmet", "gauntlets", "chest", "legs", "class_item", "artifact":
		return VaultBuckets[1].Hash
	default:
		return VaultBuckets[2].Hash
	}
}
