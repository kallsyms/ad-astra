package investment

import (
	_ "embed"
	"maps"
	"slices"
	"sync"
)

// DemoInventorySeed is explicit initial database data for the capture-derived
// research profiles. Runtime projection must never consult it to restore items.
type DemoInventorySeed struct {
	GrimoireScore int                 `json:"grimoireScore"`
	Source        string              `json:"source"`
	PayloadSHA256 string              `json:"payloadSHA256"`
	Appearance    string              `json:"appearance"`
	UnlockFlags   map[int]uint8       `json:"unlockFlags"`
	Progressions  [][3]int32          `json:"progressions"`
	History       []uint8             `json:"history"`
	Items         []DemoInventoryItem `json:"items"`
}
type DemoInventoryItem struct {
	Key        string      `json:"key"`
	Kind       uint16      `json:"kind"`
	Bucket     string      `json:"bucket"`
	Equipped   bool        `json:"equipped"`
	Slot       int         `json:"slot"`
	Count      int         `json:"count"`
	Order      int         `json:"order"`
	Talents    TalentState `json:"talents"`
	Objectives [8]int32    `json:"objectives"`
}

//go:embed demo_inventory.json.gz
var demoInventoryGzip []byte

var loadDemoInventories = sync.OnceValue(func() map[string]DemoInventorySeed {
	return decodeEmbeddedGzipJSON[map[string]DemoInventorySeed](demoInventoryGzip)
})

func demoProfileName(intro bool) string {
	if intro {
		return "guardian-intro"
	}
	return "tower-solo-gold"
}

func DemoInventory(intro bool) DemoInventorySeed {
	seed := loadDemoInventories()[demoProfileName(intro)]
	seed.UnlockFlags = maps.Clone(seed.UnlockFlags)
	seed.Progressions = slices.Clone(seed.Progressions)
	seed.History = slices.Clone(seed.History)
	// DemoInventoryItem and TalentState contain only value fields/arrays.
	seed.Items = slices.Clone(seed.Items)
	return seed
}
