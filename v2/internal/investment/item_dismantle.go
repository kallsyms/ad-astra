package investment

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// WeaponDismantleMinimumSalvageVersion identifies a preservation minimum,
// rather than the unrecovered retail dismantle table or its random yields.
const WeaponDismantleMinimumSalvageVersion = "d1-weapon-minimum-salvage-v1"

const (
	weaponPartsHash uint32 = 1898539128
	exoticShardHash uint32 = 452597397

	dismantleTierUncommon  = 3
	dismantleTierRare      = 4
	dismantleTierLegendary = 5
)

type WeaponDismantleReward struct {
	Version string
	Glimmer int
	Marks   int
	Items   []QuestRewardItem
}

type weaponDismantlePermission struct {
	RawKind uint16 `json:"rawKind"`
	Hash    uint32 `json:"hash"`
}

type weaponDismantleExoticXP struct {
	RawKind          uint16 `json:"rawKind"`
	GridHash         uint32 `json:"gridHash"`
	GridIndex        int    `json:"gridIndex"`
	ProgressionIndex int    `json:"progressionIndex"`
	MinimumGridRank  int    `json:"minimumGridRank"`
	MinimumXP        int32  `json:"minimumXP"`
}

// Generated from the active PS3 kind/talent tables and the public D1 manifest.
// Only exact instanced, enabled, deleting Dismantle actions become permissions.
// The native activation ranks and progression curve qualify earned XP, without
// requiring the player to spend materials on the available talent nodes.
//
//go:embed weapon_dismantle_catalog.json
var weaponDismantleCatalogJSON []byte

var weaponDismantleCatalog = func() struct {
	permissions map[uint16]weaponDismantlePermission
	exoticXP    map[uint16]weaponDismantleExoticXP
} {
	var catalog struct {
		FormatVersion int                         `json:"formatVersion"`
		Permissions   []weaponDismantlePermission `json:"permissions"`
		ExoticXP      []weaponDismantleExoticXP   `json:"exoticXP"`
	}
	if err := json.Unmarshal(weaponDismantleCatalogJSON, &catalog); err != nil {
		panic(err)
	}
	if catalog.FormatVersion != 1 || len(catalog.Permissions) == 0 {
		panic("invalid weapon dismantle catalog")
	}
	permissions := make(map[uint16]weaponDismantlePermission, len(catalog.Permissions))
	for _, permission := range catalog.Permissions {
		definition, known := APIItemByRawKind(permission.RawKind)
		_, duplicate := permissions[permission.RawKind]
		if !known || definition.Hash != permission.Hash || definition.ItemType != ItemTypeWeapon || duplicate {
			panic("invalid weapon dismantle permission")
		}
		permissions[permission.RawKind] = permission
	}
	exoticXP := make(map[uint16]weaponDismantleExoticXP, len(catalog.ExoticXP))
	for _, threshold := range catalog.ExoticXP {
		definition, known := APIItemByRawKind(threshold.RawKind)
		grid, gridKnown := TalentGridByHash(threshold.GridHash)
		_, permitted := permissions[threshold.RawKind]
		_, duplicate := exoticXP[threshold.RawKind]
		if !known || !gridKnown || !permitted || duplicate || definition.TierType != TierExotic ||
			definition.TalentGridHash != threshold.GridHash || grid.Index != threshold.GridIndex ||
			grid.Progression != threshold.ProgressionIndex || threshold.MinimumGridRank <= 0 || threshold.MinimumXP <= 0 {
			panic("invalid Exotic dismantle XP threshold")
		}
		exoticXP[threshold.RawKind] = threshold
	}
	return struct {
		permissions map[uint16]weaponDismantlePermission
		exoticXP    map[uint16]weaponDismantleExoticXP
	}{permissions: permissions, exoticXP: exoticXP}
}()

// WeaponDismantlePolicy returns ordinary salvage independently of quest credit.
// A single Weapon Part is a deliberate minimum for uncommon-or-better weapons,
// whose material type is independently documented by the public Weapon Parts
// definition and contemporaneous guides. Exact part counts remain unrecovered.
// Exotic gear adds one Shard, or two at the source-qualified full-XP threshold.
//
// Glimmer, Year 2 Legendary Marks, Motes and legacy/raid materials are omitted:
// their yields and the necessary item-year classifier remain unrecovered. The
// manifest's expansionIndex is not a reliable year discriminator. Common and
// unknown tiers reject explicitly, so unsupported weapons never delete for zero.
// Sources and regeneration are documented in notes/investment-policy.md.
func WeaponDismantlePolicy(rawKind uint16, state TalentState) (WeaponDismantleReward, error) {
	definition, known := APIItemByRawKind(rawKind)
	permission, permitted := weaponDismantleCatalog.permissions[rawKind]
	if !known || !permitted || definition.Hash != permission.Hash || definition.ItemType != ItemTypeWeapon ||
		!definition.Equippable || definition.MaxStack != 1 || !dismantleWeaponBucket(definition.BucketHash) {
		return WeaponDismantleReward{}, fmt.Errorf("weapon %04x has no qualified Dismantle action", rawKind)
	}
	switch definition.TierType {
	case dismantleTierUncommon, dismantleTierRare, dismantleTierLegendary, TierExotic:
	default:
		return WeaponDismantleReward{}, fmt.Errorf("weapon %04x has no qualified nonzero salvage for tier %d", rawKind, definition.TierType)
	}
	parts, err := weaponDismantleMaterial(weaponPartsHash, 1)
	if err != nil {
		return WeaponDismantleReward{}, err
	}
	reward := WeaponDismantleReward{
		Version: WeaponDismantleMinimumSalvageVersion,
		Items:   []QuestRewardItem{parts},
	}
	if definition.TierType == TierExotic {
		shards := 1
		threshold, qualified := weaponDismantleCatalog.exoticXP[rawKind]
		if qualified && state.Grid == threshold.GridIndex && state.Progression == threshold.ProgressionIndex &&
			state.XP[0] >= threshold.MinimumXP {
			shards = 2
		}
		material, err := weaponDismantleMaterial(exoticShardHash, shards)
		if err != nil {
			return WeaponDismantleReward{}, err
		}
		reward.Items = append(reward.Items, material)
	}
	return reward, nil
}

func dismantleWeaponBucket(hash uint32) bool {
	return hash == BucketHashes["primary"] || hash == BucketHashes["special"] || hash == BucketHashes["heavy"]
}

func weaponDismantleMaterial(hash uint32, quantity int) (QuestRewardItem, error) {
	definition, known := APIItemByHash(hash)
	if !known || definition.Equippable || definition.TypeName != "Material" ||
		definition.MaxStack < quantity || definition.BucketHash != BucketHashes["material"] {
		return QuestRewardItem{}, fmt.Errorf("unqualified weapon dismantle material %d", hash)
	}
	return QuestRewardItem{Hash: hash, RawKind: definition.RawKind, Quantity: quantity}, nil
}
