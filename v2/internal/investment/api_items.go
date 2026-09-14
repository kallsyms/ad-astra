package investment

import (
	_ "embed"
	"encoding/json"
)

//go:embed api_items.json
var apiItemsJSON []byte

type APIItemDefinition struct {
	Hash            uint32   `json:"itemHash"`
	Name            string   `json:"itemName"`
	BucketHash      uint32   `json:"bucketTypeHash"`
	ClassType       int      `json:"classType"`
	Equippable      bool     `json:"equippable"`
	NonTransferable bool     `json:"nonTransferrable"`
	MaxStack        int      `json:"maxStackSize"`
	TierType        int      `json:"tierType"`
	ItemType        int      `json:"itemType"`
	ItemSubType     int      `json:"itemSubType"`
	TalentGridHash  uint32   `json:"talentGridHash"`
	ObjectiveHashes []uint32 `json:"objectiveHashes"`
	QuestlineHash   uint32   `json:"questlineItemHash"`
	RawKind         uint16   `json:"rawBAPKind"`
}

var apiItems = func() map[uint32]APIItemDefinition {
	var v struct {
		Items []APIItemDefinition `json:"items"`
	}
	if e := json.Unmarshal(apiItemsJSON, &v); e != nil {
		panic(e)
	}
	out := map[uint32]APIItemDefinition{}
	for _, d := range v.Items {
		out[d.Hash] = d
	}
	return out
}()

func APIItemByHash(hash uint32) (APIItemDefinition, bool) { d, ok := apiItems[hash]; return d, ok }

var BucketHashes = map[string]uint32{"primary": 1498876634, "special": 2465295065, "heavy": 953998645, "helmet": 3448274439, "gauntlets": 3551918588, "chest": 14239492, "legs": 20886954, "class_item": 1585787867, "subclass": 3284755031, "ghost": 4023194814, "artifact": 434908299, "shader": 2973005342, "emblem": 4274335291, "ship": 284967655, "vehicle": 2025709351, "horn": 3796357825, "emote": 3054419239, "material": 3865314626, "consumable": 1469714392, "quest": 1801258597, "bounty": 2197472680, "mission": 375726501}

func BucketName(hash uint32) string {
	for k, v := range BucketHashes {
		if v == hash {
			return k
		}
	}
	return ""
}

var apiItemsByKind = func() map[uint16]APIItemDefinition {
	out := map[uint16]APIItemDefinition{}
	for _, d := range apiItems {
		out[d.RawKind] = d
	}
	return out
}()

func APIItemByRawKind(kind uint16) (APIItemDefinition, bool) {
	d, ok := apiItemsByKind[kind]
	return d, ok
}
