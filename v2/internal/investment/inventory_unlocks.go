package investment

import (
	_ "embed"
	"encoding/json"
)

//go:embed inventory_unlocks.json
var inventoryUnlockJSON []byte

// InventoryDiscoveryFlag returns the selected-character history flag used by
// the PS3 inventory UI to decide whether this equipment bucket was discovered.
// Possession of equipment in the bucket is positive evidence of discovery.
func InventoryDiscoveryFlag(bucketHash uint32) (UnlockFlagDefinition, bool) {
	for _, gate := range inventoryUnlocks.Gates {
		if gate.BucketHash == bucketHash {
			return DefinitionByRuntimeID(gate.RuntimeFlag)
		}
	}
	return UnlockFlagDefinition{}, false
}

type inventoryUnlockCatalog struct {
	Gates []struct {
		BucketHash  uint32 `json:"bucketHash"`
		RuntimeFlag uint16 `json:"runtimeFlag"`
	} `json:"gates"`
}

var inventoryUnlocks = func() inventoryUnlockCatalog {
	var c inventoryUnlockCatalog
	if err := json.Unmarshal(inventoryUnlockJSON, &c); err != nil {
		panic(err)
	}
	for _, g := range c.Gates {
		if _, ok := DefinitionByRuntimeID(g.RuntimeFlag); !ok {
			panic("inventory discovery flag missing from PS3 source table")
		}
	}
	return c
}()
