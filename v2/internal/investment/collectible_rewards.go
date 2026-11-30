package investment

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed gold_chest_rewards.json.gz
var goldChestRewardsGzip []byte

type CollectibleRewardItem struct {
	Name     string `json:"name"`
	Hash     uint32 `json:"hash"`
	RawKind  uint16 `json:"raw_kind"`
	Quantity int    `json:"quantity"`
}

var goldChestRewardCatalog = sync.OnceValues(func() (map[string][][3]CollectibleRewardItem, error) {
	raw, err := gunzipBytes(goldChestRewardsGzip)
	if err != nil {
		return nil, err
	}
	var catalog struct {
		Worlds map[string][][3]CollectibleRewardItem `json:"worlds"`
	}
	if err := json.Unmarshal(raw, &catalog); err != nil {
		return nil, err
	}
	for world, steps := range catalog.Worlds {
		if len(steps) != 5 {
			return nil, fmt.Errorf("invalid %s gold chest reward sequence", world)
		}
		for _, step := range steps {
			for class, reward := range step {
				definition, ok := APIItemByHash(reward.Hash)
				if !ok || definition.RawKind != reward.RawKind || definition.Name != reward.Name || reward.Quantity < 1 || definition.ClassType != 3 && definition.ClassType != class {
					return nil, fmt.Errorf("invalid %s gold chest reward item", world)
				}
			}
		}
	}
	return catalog.Worlds, nil
})

// GoldChestRewards returns the historical class-specific sequence, independently
// of chest location. Its documented preservation choices are in the embedded
// policy; the native server's original loot tables are unavailable.
func GoldChestRewards(world, className string) ([]CollectibleRewardItem, error) {
	class, ok := ParseClass(className)
	if !ok || int(class) < 0 || int(class) > 2 {
		return nil, fmt.Errorf("invalid gold chest reward class")
	}
	catalog, err := goldChestRewardCatalog()
	if err != nil {
		return nil, err
	}
	steps, ok := catalog[world]
	if !ok {
		return nil, fmt.Errorf("unknown gold chest world")
	}
	items := make([]CollectibleRewardItem, len(steps))
	for i, step := range steps {
		items[i] = step[class]
	}
	return items, nil
}

// These are actual stackable inventory definitions, not same-name quest tokens.
func WorldMaterialHash(world string) (uint32, bool) {
	switch world {
	case "patrol_world":
		return 2882093969, true // Spinmetal.
	case "moon_world":
		return 1797491610, true // Helium Filaments.
	case "venus_world":
		return 2254123540, true // Spirit Bloom.
	case "mars_world":
		return 3242866270, true // Relic Iron.
	default:
		return 0, false
	}
}
