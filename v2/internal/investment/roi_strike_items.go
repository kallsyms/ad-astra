package investment

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

const ROISkeletonKeyHash uint32 = 614056762

//go:embed roi_strike_items.json
var roiStrikeItemsJSON []byte

// These stable server identities occupy a separate namespace from the PS3
// compact item order. Every Orbis packet resolves their persisted public hash.
var loadROIStrikeItems = sync.OnceValue(func() []APIItemDefinition {
	var catalog struct {
		Version int                 `json:"version"`
		Items   []APIItemDefinition `json:"items"`
	}
	if err := json.Unmarshal(roiStrikeItemsJSON, &catalog); err != nil {
		panic(err)
	}
	if catalog.Version != 1 || len(catalog.Items) != 3 {
		panic("invalid Rise of Iron strike item catalog")
	}
	for index, item := range catalog.Items {
		if item.RawKind != 0xa180+uint16(index) || item.Hash == 0 || item.Name == "" || item.MaxStack < 1 {
			panic("invalid Rise of Iron strike item identity")
		}
		if _, present := OrbisItemIndex(item.Hash); !present {
			panic("Rise of Iron strike item absent from installed Orbis index")
		}
	}
	return catalog.Items
})

func roiStrikeItemByHash(hash uint32) (APIItemDefinition, bool) {
	for _, item := range loadROIStrikeItems() {
		if item.Hash == hash {
			return item, true
		}
	}
	return APIItemDefinition{}, false
}

func roiStrikeItemByKind(kind uint16) (APIItemDefinition, bool) {
	if kind < 0xa180 || kind > 0xa182 {
		return APIItemDefinition{}, false
	}
	return loadROIStrikeItems()[kind-0xa180], true
}

// WretchedEyeHoardReward uses the documented exclusive pool. Class filtering
// and equal choice weights are preservation policy, not recovered retail RNG.
// The immutable claim receipt owns the decision after it has been committed.
func WretchedEyeHoardReward(instance, character, class string) (APIItemDefinition, error) {
	if instance == "" || character == "" {
		return APIItemDefinition{}, fmt.Errorf("strike Hoard identity required")
	}
	pool := []uint32{1387145760} // Devil's Dawn, available to every class.
	switch class {
	case "titan":
		pool = append(pool, 149060560) // Anathema Cannon Mark.
	case "hunter":
		pool = append(pool, 3872841536) // Hood of Malok.
	case "warlock":
	default:
		return APIItemDefinition{}, fmt.Errorf("unknown strike Hoard class %q", class)
	}
	seed := sha256.Sum256([]byte("wretched-eye-hoard-v1/" + instance + "/" + character))
	definition, known := APIItemByHash(pool[int(seed[0])%len(pool)])
	if !known || !definition.Equippable || definition.TierType != 5 {
		return APIItemDefinition{}, fmt.Errorf("strike Hoard reward is not an installed legendary item")
	}
	return definition, nil
}
