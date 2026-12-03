package investment

import (
	_ "embed"
	"sync"
)

//go:embed api_items.json.gz
var apiItemsGzip []byte

type APIItemDefinition struct {
	Hash            uint32                `json:"itemHash"`
	Name            string                `json:"itemName"`
	Icon            string                `json:"icon"`
	TypeName        string                `json:"itemTypeName"`
	BucketHash      uint32                `json:"bucketTypeHash"`
	ClassType       int                   `json:"classType"`
	Equippable      bool                  `json:"equippable"`
	NonTransferable bool                  `json:"nonTransferrable"`
	MaxStack        int                   `json:"maxStackSize"`
	TierType        int                   `json:"tierType"`
	ItemType        int                   `json:"itemType"`
	ItemSubType     int                   `json:"itemSubType"`
	TalentGridHash  uint32                `json:"talentGridHash"`
	ObjectiveHashes []uint32              `json:"objectiveHashes"`
	QuestlineHash   uint32                `json:"questlineItemHash"`
	RawKind         uint16                `json:"rawBAPKind"`
	Visual          *ItemVisualDefinition `json:"visualDefinition,omitempty"`
}

// These compact indices are supplied by the D1 manifest's equippingBlock.
// They are distinct from the inventory item kind and public item hash.
type ItemVisualDefinition struct {
	DefaultDyes    []DefinitionDye      `json:"defaultDyes"`
	LockedDyes     []DefinitionDye      `json:"lockedDyes"`
	CustomDyes     []DefinitionDye      `json:"customDyes"`
	WeaponPattern  int                  `json:"weaponSandboxPatternIndex"`
	ArtArrangement int                  `json:"gearArtArrangementIndex"`
	Arrangements   []ItemArtArrangement `json:"arrangements"`
}

type DefinitionDye struct {
	ChannelHash uint32 `json:"channelHash"`
	DyeHash     uint32 `json:"dyeHash"`
}

type ItemArtArrangement struct {
	ClassHash uint32 `json:"classHash"`
	Index     int    `json:"gearArtArrangementIndex"`
}

func (v ItemVisualDefinition) ArrangementForClass(class string) int {
	c, _ := ParseClass(class)
	hash := c.Hash()
	for _, a := range v.Arrangements {
		if hash != 0 && a.ClassHash == hash {
			return a.Index
		}
	}
	for _, a := range v.Arrangements {
		if a.ClassHash == 0 {
			return a.Index
		}
	}
	return v.ArtArrangement
}

type apiItemCatalog struct {
	byHash map[uint32]APIItemDefinition
	byKind map[uint16]APIItemDefinition
}

var loadAPIItems = sync.OnceValue(func() apiItemCatalog {
	v := decodeEmbeddedGzipJSON[struct {
		Items []APIItemDefinition `json:"items"`
	}](apiItemsGzip)
	byHash := make(map[uint32]APIItemDefinition, len(v.Items))
	byKind := make(map[uint16]APIItemDefinition, len(v.Items))
	for _, d := range v.Items {
		byHash[d.Hash] = d
		byKind[d.RawKind] = d
	}
	return apiItemCatalog{byHash: byHash, byKind: byKind}
})

func APIItemByHash(hash uint32) (APIItemDefinition, bool) {
	d, ok := loadAPIItems().byHash[hash]
	if !ok {
		if definition, known := roiCampaignItemByHash(hash); known {
			return definition, true
		}
		if hash == ROIRaidFragmentHash {
			return roiRaidFragment, true
		}
		return roiStrikeItemByHash(hash)
	}
	return d, ok
}

// PS3ItemRawKind selects only the original installed PS3 definition catalog.
// Native-only additions cannot borrow an unrelated legacy compact index.
func PS3ItemRawKind(hash uint32) (uint16, bool) {
	definition, known := loadAPIItems().byHash[hash]
	return definition.RawKind, known
}

var BucketHashes = map[string]uint32{
	"primary": 1498876634, "special": 2465295065, "heavy": 953998645,
	"helmet": 3448274439, "gauntlets": 3551918588, "chest": 14239492,
	"legs": 20886954, "class_item": 1585787867, "subclass": 3284755031,
	"ghost": 4023194814, "artifact": 434908299, "shader": 2973005342,
	"emblem": 4274335291, "ship": 284967655, "vehicle": 2025709351,
	"horn": 3796357825, "emote": 3054419239, "material": 3865314626,
	"consumable": 1469714392, "quest": 1801258597, "bounty": 2197472680,
	"mission": 375726501,
	// Installed index19/start209/capacity1. The public definition marks this
	// disabled UI bucket as FIFO; auxiliary component notices use its slot.
	"temporary": 2422292810,
}

// Legacy sandbox tools used plural bucket names; resolve them without adding
// duplicate map values that would make BucketName nondeterministic.
func BucketHash(name string) uint32 {
	switch name {
	case "materials":
		name = "material"
	case "consumables":
		name = "consumable"
	case "class_ability":
		name = "subclass"
	}
	return BucketHashes[name]
}

var bucketNamesByHash = func() map[uint32]string {
	out := make(map[uint32]string, len(BucketHashes))
	for k, v := range BucketHashes {
		out[v] = k
	}
	return out
}()

func BucketName(hash uint32) string {
	return bucketNamesByHash[hash]
}

func APIItemByRawKind(kind uint16) (APIItemDefinition, bool) {
	d, ok := loadAPIItems().byKind[kind]
	if !ok {
		if definition, known := roiCampaignItemByKind(kind); known {
			return definition, true
		}
		if kind == roiRaidFragmentKind {
			return roiRaidFragment, true
		}
		return roiStrikeItemByKind(kind)
	}
	return d, ok
}

// ResolveAPIItem uses a stored public hash when present, even if unknown or in
// conflict with RawBAPKind. Raw kind is a fallback only for missing public IDs.
// Projection, definition expansion and mutations must use the same identity.
func ResolveAPIItem(publicHash uint32, rawKind uint16) (uint32, APIItemDefinition, bool) {
	if publicHash != 0 {
		definition, ok := APIItemByHash(publicHash)
		return publicHash, definition, ok
	}
	definition, ok := APIItemByRawKind(rawKind)
	return definition.Hash, definition, ok
}
