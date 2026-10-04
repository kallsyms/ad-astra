package investment

import (
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// CryptarchSale is an authored vendor index and sale index, not an item index.
// RewardProxyKind identifies a package loot proxy, never the granted equipment.
type CryptarchSale struct {
	Vendor          int    `json:"vendor"`
	Sale            int    `json:"sale"`
	CostKind        uint16 `json:"costKind"`
	RewardProxyKind uint16 `json:"rewardProxyKind"`
}

//go:embed cryptarch_policy.json
var cryptarchPolicyJSON []byte

type cryptarchPolicyData struct {
	Sales []CryptarchSale     `json:"sales"`
	Pool  []cryptarchPoolItem `json:"pool"`
}

type cryptarchPoolItem struct {
	Kind uint16 `json:"kind"`
	Hash uint32 `json:"hash"`
}

var cryptarchPolicy = func() cryptarchPolicyData {
	var policy cryptarchPolicyData
	if err := json.Unmarshal(cryptarchPolicyJSON, &policy); err != nil {
		panic(err)
	}
	return policy
}()

func CryptarchSaleByIndex(vendor, sale int) (CryptarchSale, bool) {
	for _, s := range cryptarchPolicy.Sales {
		if s.Vendor == vendor && s.Sale == sale {
			return s, true
		}
	}
	return CryptarchSale{}, false
}

// CryptarchReward implements the preservation policy in notes/cryptarch.md.
// The retail roll table is unavailable. Retain rarity, bucket and class, and
// select only from reviewed ordinary gear. The consumed identity supplies stable
// variation; a committed receipt owns the result after the transaction succeeds.
func CryptarchReward(sale CryptarchSale, className, consumedKey string) (APIItemDefinition, error) {
	class, ok := ParseClass(className)
	cost, exists := APIItemByRawKind(sale.CostKind)
	if !ok || !exists || cost.ItemType != 8 || consumedKey == "" {
		return APIItemDefinition{}, fmt.Errorf("invalid cryptarch input")
	}
	var pool []APIItemDefinition
	for _, entry := range cryptarchPolicy.Pool {
		d, ok := APIItemByRawKind(entry.Kind)
		if !ok || d.Hash != entry.Hash {
			return APIItemDefinition{}, fmt.Errorf("cryptarch definition mismatch: %04x", entry.Kind)
		}
		if d.Equippable && d.TierType == cost.TierType && d.BucketHash == cost.BucketHash && (d.ClassType == 3 || d.ClassType == int(class)) {
			pool = append(pool, d)
		}
	}
	if len(pool) == 0 {
		return APIItemDefinition{}, fmt.Errorf("no supported cryptarch reward for this engram and class")
	}
	sum := sha256.Sum256([]byte("cryptarch-same-rarity-v1/" + consumedKey))
	return pool[binary.BigEndian.Uint64(sum[:8])%uint64(len(pool))], nil
}
