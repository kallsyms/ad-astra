package investment

import (
	_ "embed"
	"encoding/json"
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

//go:embed demo_inventory.json
var demoInventoryJSON []byte

func DemoInventory(intro bool) DemoInventorySeed {
	var seeds map[string]DemoInventorySeed
	if err := json.Unmarshal(demoInventoryJSON, &seeds); err != nil {
		panic(err)
	}
	name := "tower-solo-gold"
	if intro {
		name = "guardian-intro"
	}
	return seeds[name]
}
