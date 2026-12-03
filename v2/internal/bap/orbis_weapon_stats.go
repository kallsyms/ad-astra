package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Each native weapon vector is rebuilt from the selected owner's equipped item
// and its persisted creation inputs. An empty vector explicitly clears an old
// weapon's cache; omission would retain it in a sparse native update.
func orbisOwnedWeaponStats(character db.Character, items []db.Item, talents []db.ItemTalentState) (map[int][]investment.NativeStat, error) {
	result := make(map[int][]investment.NativeStat)
	seen := make(map[int]bool)
	for _, item := range items {
		field := map[string]int{"primary": 13, "special": 14, "heavy": 15}[item.Bucket]
		if field == 0 || item.Container != "equipped" || item.CharacterID != character.ID || item.OwnerAccountID != character.AccountID {
			continue
		}
		if seen[field] {
			return nil, fmt.Errorf("duplicate equipped native weapon in %s", item.Bucket)
		}
		seen[field] = true
		key, err := parseHexUint64(item.RuntimeKeyHex)
		if err != nil || key == 0 {
			return nil, fmt.Errorf("invalid native weapon key")
		}
		definition, known := investment.APIItemByHash(uint32(item.PublicHash))
		if !known || int64(definition.Hash) != item.PublicHash || int(definition.RawKind) != item.RawBAPKind || definition.BucketHash != investment.BucketHash(item.Bucket) {
			continue
		}
		var creation *investment.TalentState
		for index := range talents {
			if talents[index].RuntimeKeyHex != item.RuntimeKeyHex {
				continue
			}
			if creation != nil {
				return nil, fmt.Errorf("duplicate stored native weapon creation state")
			}
			creation = &talents[index].State
		}
		if creation == nil {
			continue
		}
		attack, qualified := investment.OrbisItemAttack(definition.Hash, creation.ItemLevel, creation.QualityLevel)
		if !qualified {
			continue
		}
		if stats, qualified := investment.OrbisWeaponStats(definition.Hash, attack); qualified {
			result[field] = stats
		}
	}
	return result, nil
}
