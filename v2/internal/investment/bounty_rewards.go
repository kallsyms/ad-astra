package investment

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

// PackageReward is a declaration in an active 80801908 component. Zero values
// and unfamiliar item types are retained as data, not interpreted as grants.
type PackageReward struct {
	RawKind uint16 `json:"raw_kind"`
	Hash    uint32 `json:"hash"`
	Amount  int32  `json:"amount"`
}

type BountyRewardDeclaration struct {
	RawKind       uint16          `json:"raw_kind"`
	PublicHash    uint32          `json:"public_hash"`
	Name          string          `json:"name"`
	DefinitionTag uint32          `json:"definition_tag"`
	RowSHA256     string          `json:"row_sha256"`
	Rewards       []PackageReward `json:"rewards"`
}

// Generated from package rows and checked against the manifest. See
// tools/generate_bounty_rewards.py. No package files are needed at runtime.
//
//go:embed bounty_rewards.json.gz
var bountyRewardCatalogGzip []byte

var loadBountyRewardCatalog = sync.OnceValue(func() map[uint16]BountyRewardDeclaration {
	definitions, err := loadBountyRewardDefinitions(mustGunzipBytes(bountyRewardCatalogGzip))
	if err != nil {
		panic(err)
	}
	return definitions
})

func loadBountyRewardDefinitions(data []byte) (map[uint16]BountyRewardDeclaration, error) {
	var catalog struct {
		Schema   string                    `json:"schema"`
		Bounties []BountyRewardDeclaration `json:"bounties"`
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		return nil, err
	}
	if catalog.Schema != "80801908" || len(catalog.Bounties) == 0 {
		return nil, fmt.Errorf("invalid bounty reward catalog schema")
	}
	out := make(map[uint16]BountyRewardDeclaration, len(catalog.Bounties))
	for _, d := range catalog.Bounties {
		if _, exists := out[d.RawKind]; exists || d.RawKind < 0x8000 || d.RawKind == 0xffff || d.PublicHash == 0 || len(d.Rewards) > 6 {
			return nil, fmt.Errorf("invalid bounty reward identity %04x", d.RawKind)
		}
		seen := map[uint32]bool{}
		for _, r := range d.Rewards {
			if r.RawKind < 0x8000 || r.RawKind == 0xffff || r.Hash == 0 || r.Amount < 0 || seen[r.Hash] {
				return nil, fmt.Errorf("invalid bounty reward entry %04x", d.RawKind)
			}
			seen[r.Hash] = true
		}
		out[d.RawKind] = d
	}
	return out, nil
}

func BountyRewardsByRawKind(kind uint16) (BountyRewardDeclaration, bool) {
	d, ok := loadBountyRewardCatalog()[kind]
	d.Rewards = append([]PackageReward(nil), d.Rewards...)
	return d, ok
}
