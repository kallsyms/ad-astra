package investment

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

// CrotaRewardCredit describes an original-D1 weekly entitlement. Hard first
// consumes the normal credit too, but both rolls use the hard encounter pool.
// Council and the optional chests share one credit across difficulties.
type CrotaRewardCredit struct {
	Slot  string
	Items []CollectibleRewardItem
}

const (
	radiantShard    uint16 = 0x8a46
	radiantEnergy   uint16 = 0x8a47
	oversoulEdict   uint16 = 0x8b27
	abyssDefiant    uint16 = 0x8b25
	wordOfCrota     uint16 = 0x8b26
	fangOfIrYut     uint16 = 0x8b2d
	blackHammer     uint16 = 0x8b28
	swordbreaker    uint16 = 0x8b29
	hungerOfCrota   uint16 = 0x8b2a
	lightOfTheAbyss uint16 = 0x8b2b
	songOfIrYut     uint16 = 0x8b2c
)

type crotaClassRewards struct {
	Gauntlets, Chest, Boots, ClassItem, Helmet uint16
}

var crotaArmor = [...]crotaClassRewards{
	{0x89cf, 0x89d0, 0x89d3, 0x89d1, 0x89d2}, // Titan: Willbreaker's armor / Mark of the Pit.
	{0x897b, 0x897c, 0x897f, 0x897d, 0x897e}, // Hunter: Dogged, Relentless, Tireless, Flies, Unyielding.
	{0x8a19, 0x8a1a, 0x8a1d, 0x8a1b, 0x8a1c}, // Warlock: Deathsinger's armor / Bone Circlet.
}

func CrotaRewardEncounter(encounter string) bool {
	switch encounter {
	case "abyss", "bridge", "council", "finale", "abyss-chest", "hall-chest":
		return true
	default:
		return false
	}
}

// CrotaEncounterRewards is an explicit preservation policy, not recovered
// Bungie RNG: each available credit gives two of one Radiant material and one
// uniformly selected encounter gear item (chests give materials only). Names,
// class restrictions and difficulty-exclusive weapons come from the packaged
// catalog and original 2015 tables. Exotic/cosmetic/Crux probabilities are not
// guessed. See notes/crotas-end-rewards.md for scope and source disagreements.
func CrotaEncounterRewards(instanceID, characterID, className, encounter string, hard bool) ([]CrotaRewardCredit, error) {
	class, ok := ParseClass(className)
	if !ok || int(class) >= len(crotaArmor) || instanceID == "" || characterID == "" || !CrotaRewardEncounter(encounter) {
		return nil, fmt.Errorf("invalid Crota reward identity or encounter")
	}
	armor := crotaArmor[class]
	var pool []uint16
	switch encounter {
	case "abyss":
		pool = []uint16{armor.Gauntlets}
		if hard {
			pool = append(pool, oversoulEdict)
		}
	case "bridge":
		pool = []uint16{armor.Chest, armor.Boots}
		if hard {
			pool = append(pool, abyssDefiant)
		}
	case "council":
		pool = []uint16{armor.ClassItem}
	case "finale":
		pool = []uint16{armor.Helmet, blackHammer, swordbreaker, hungerOfCrota, lightOfTheAbyss, songOfIrYut}
		if hard {
			pool = []uint16{armor.Helmet, wordOfCrota, fangOfIrYut}
		}
	}
	slots := []string{"normal"}
	if encounter == "council" || encounter == "abyss-chest" || encounter == "hall-chest" {
		slots = []string{"shared"}
	} else if hard {
		slots = append(slots, "hard")
	}
	var rewards []CrotaRewardCredit
	for _, difficulty := range slots {
		slot := "crotas-end/" + encounter + "/" + difficulty
		seed := sha256.Sum256([]byte(fmt.Sprintf("crota-encounter-gear-v1/%s/%s/%s/%t", instanceID, characterID, slot, hard)))
		material := radiantShard
		if seed[0]&1 != 0 {
			material = radiantEnergy
		}
		kinds := []uint16{material}
		if len(pool) > 0 {
			kinds = append(kinds, pool[binary.BigEndian.Uint32(seed[1:5])%uint32(len(pool))])
		}
		credit := CrotaRewardCredit{Slot: slot}
		for i, kind := range kinds {
			definition, exists := APIItemByRawKind(kind)
			if !exists || definition.MaxStack < 1 || definition.ClassType != 3 && definition.ClassType != int(class) {
				return nil, fmt.Errorf("invalid Crota reward catalog item %04x", kind)
			}
			count := 1
			if i == 0 {
				count = 2
			}
			credit.Items = append(credit.Items, CollectibleRewardItem{Name: definition.Name, Hash: definition.Hash, RawKind: kind, Quantity: count})
		}
		rewards = append(rewards, credit)
	}
	return rewards, nil
}
