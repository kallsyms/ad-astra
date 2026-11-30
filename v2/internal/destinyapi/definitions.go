package destinyapi

import (
	"net/http"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type bucketDefinitionDTO struct {
	Hash       uint32 `json:"hash"`
	BucketName string `json:"bucketName"`
	ItemCount  int    `json:"itemCount"`
}

type inventoryDefinitionsDTO struct {
	Items   map[uint32]investment.APIItemDefinition `json:"items"`
	Buckets map[uint32]bucketDefinitionDTO          `json:"buckets"`
}

type inventoryWithDefinitionsDTO struct {
	Data        any                     `json:"data"`
	Definitions inventoryDefinitionsDTO `json:"definitions"`
}

// D1's definitions=true response supplies static metadata separately from item
// instances. All API consumers can use the same PS3-compatible item definitions.
func inventoryData(w http.ResponseWriter, r *http.Request, value any, items []db.Item, currencies []identity.Currency) {
	if r.URL.Query().Get("definitions") != "true" {
		data(w, value)
		return
	}
	defs := map[uint32]investment.APIItemDefinition{}
	for _, item := range items {
		_, d, ok := investment.ResolveAPIItem(uint32(item.PublicHash), uint16(item.RawBAPKind))
		if ok {
			defs[d.Hash] = d
		}
	}
	for _, currency := range currencies {
		if d, ok := investment.APIItemByHash(currency.Hash); ok {
			defs[d.Hash] = d
		}
	}
	buckets := map[uint32]bucketDefinitionDTO{}
	for name, hash := range investment.BucketHashes {
		if layout, ok := investment.InventoryLayout(hash); ok {
			buckets[hash] = bucketDefinitionDTO{Hash: hash, BucketName: name, ItemCount: layout.Capacity}
		}
	}
	for _, vault := range investment.VaultBuckets {
		if layout, ok := investment.InventoryLayout(vault.Hash); ok {
			buckets[vault.Hash] = bucketDefinitionDTO{Hash: vault.Hash, BucketName: vault.Name, ItemCount: layout.Capacity}
		}
	}
	reply(w, inventoryWithDefinitionsDTO{
		Data:        value,
		Definitions: inventoryDefinitionsDTO{Items: defs, Buckets: buckets},
	})
}
