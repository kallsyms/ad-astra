package destinyapi

import (
	"net/http"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// D1's definitions=true response supplies static metadata separately from item
// instances. All API consumers can use the same PS3-compatible item definitions.
func inventoryData(w http.ResponseWriter, r *http.Request, value any, items []db.Item, currencies []identity.Currency) {
	if r.URL.Query().Get("definitions") != "true" {
		data(w, value)
		return
	}
	defs := map[uint32]investment.APIItemDefinition{}
	for _, item := range items {
		d, ok := investment.APIItemByHash(uint32(item.PublicHash))
		if item.PublicHash == 0 {
			d, ok = investment.APIItemByRawKind(uint16(item.RawBAPKind))
		}
		if ok {
			defs[d.Hash] = d
		}
	}
	for _, currency := range currencies {
		if d, ok := investment.APIItemByHash(currency.Hash); ok {
			defs[d.Hash] = d
		}
	}
	buckets := map[uint32]any{}
	for name, hash := range investment.BucketHashes {
		if layout, ok := investment.InventoryLayout(hash); ok {
			buckets[hash] = map[string]any{"hash": hash, "bucketName": name, "itemCount": layout.Capacity}
		}
	}
	for _, name := range []string{"primary", "helmet", "material"} {
		hash := investment.VaultBucketHash(name)
		if layout, ok := investment.InventoryLayout(hash); ok {
			buckets[hash] = map[string]any{"hash": hash, "itemCount": layout.Capacity}
		}
	}
	reply(w, map[string]any{"data": value, "definitions": map[string]any{"items": defs, "buckets": buckets}})
}
