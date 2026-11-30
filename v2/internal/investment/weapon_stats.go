package investment

import (
	_ "embed"
	"sync"
)

// Native gameplay indices, distinct from public stat hashes and display bars.
const (
	NativeStatLight  int8 = 0
	NativeStatAttack int8 = 11 // Native stat index for Attack/STAT_DAMAGE.
)

type NativeStat struct {
	Index int8  `json:"index"`
	Value int32 `json:"value"`
}

//go:embed weapon_stats.json.gz
var weaponStatsGzip []byte

var loadWeaponStats = sync.OnceValue(func() map[uint16][]NativeStat {
	doc := decodeEmbeddedGzipJSON[struct {
		Weapons []struct {
			RawKind uint16       `json:"rawKind"`
			Stats   []NativeStat `json:"stats"`
		}
	}](weaponStatsGzip)
	out := make(map[uint16][]NativeStat, len(doc.Weapons))
	for _, row := range doc.Weapons {
		out[row.RawKind] = row.Stats
	}
	return out
})

// BaseWeaponStats copies package base values and inserts attack unchanged at
// the native Attack index. It performs no creation-level or display-bar conversion.
// Additional talent-stat arithmetic is not inferred here from display metadata.
func BaseWeaponStats(kind uint16, attack int) []NativeStat {
	var out []NativeStat
	for _, stat := range loadWeaponStats()[kind] {
		if stat.Index == NativeStatLight {
			continue
		}
		if stat.Index == NativeStatAttack {
			stat.Value = int32(attack)
		}
		out = append(out, stat)
	}
	return out
}
