package investment

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

// DevilsLairRewards reconstructs ordinary Director-strike loot, not a retail
// drop table. See notes/devils-lair-rewards.md for sources and policy choices.
// The server-generated instance ID supplies variation; domain-separated hashes
// keep retries stable before the durable award receipt exists. Once committed,
// the receipt (not this function or current character state) owns the results.
func DevilsLairRewards(instanceID, characterID, className string, level int) ([]uint16, error) {
	return OrdinaryStrikeRewards("devils-lair", instanceID, characterID, className, level)
}

// OrdinaryStrikeRewards shares the curated world-gear fallback between ordinary
// Director strikes. The strike name separates pre-commit reward choices; named
// exclusive drops, playlists and weekly rewards require their own policies.
// Pool membership and probabilities are preservation tuning, not retail RNG.
func OrdinaryStrikeRewards(strike, instanceID, characterID, className string, level int) ([]uint16, error) {
	class, ok := ParseClass(className)
	if !ok || strike == "" || instanceID == "" || characterID == "" {
		return nil, fmt.Errorf("invalid strike reward identity")
	}
	// Explicit base-game world-gear subset. Do not admit every item of a rarity:
	// that would include faction, quest and activity-exclusive gear.
	weapons := [2][]uint16{
		{0x88e6, 0x88e7, 0x88ed, 0x88f2, 0x88f6}, // Cydonia, Shingen, Psi Tempus, Jigoku, Nox Cantor
		{0x8898, 0x88b6, 0x88d2, 0x88dd},         // Silvered Hushwind, Galahad, Shingen, Acheron
	}
	armor := [3][2][]uint16{
		{{0x813c, 0x8140, 0x8145, 0x8149}, {0x8110, 0x8116, 0x811d, 0x8123}}, // Agema / Arihant
		{{0x8080, 0x8084, 0x8089, 0x808d}, {0x8054, 0x805a, 0x8061, 0x8067}}, // Sinaa Jaguar / Cryptid
		{{0x81f8, 0x81fc, 0x8201, 0x8205}, {0x81cc, 0x81d2, 0x81d9, 0x81df}}, // Enigma Burn / Tengu Operant
	}
	out := make([]uint16, 2)
	for slot := range out {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%s-world-gear-v1/%s/%s/%d", strike, instanceID, characterID, slot)))
		tier := 0
		// Explicit preservation tuning, not a measured Bungie probability. Avoid
		// awarding higher-level rare gear to a new level-eight Guardian.
		if level >= 20 && sum[0] < 64 {
			tier = 1
		}
		pool := weapons[tier]
		if slot == 1 {
			pool = armor[class][tier]
		}
		kind := pool[binary.BigEndian.Uint32(sum[1:5])%uint32(len(pool))]
		d, exists := APIItemByRawKind(kind)
		if !exists || !d.Equippable || d.TierType != tier+3 ||
			(slot == 0 && d.ItemType != 3) || (slot == 1 && (d.ItemType != 2 || d.ClassType != int(class))) {
			return nil, fmt.Errorf("invalid strike reward definition %04x", kind)
		}
		out[slot] = kind
	}
	return out, nil
}
