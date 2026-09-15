package investment

import (
	_ "embed"
	"encoding/json"
)

// Native gameplay indices, distinct from public stat hashes and display bars.
const (
	NativeStatLight  int8 = 0
	NativeStatAttack int8 = 11
)

type NativeStat struct {
	Index int8  `json:"index"`
	Value int32 `json:"value"`
}

//go:embed weapon_stats.json
var weaponStatsJSON []byte
var weaponStats = func() map[uint16][]NativeStat {
	var doc struct {
		Weapons []struct {
			RawKind uint16       `json:"rawKind"`
			Stats   []NativeStat `json:"stats"`
		}
	}
	if err := json.Unmarshal(weaponStatsJSON, &doc); err != nil {
		panic(err)
	}
	out := map[uint16][]NativeStat{}
	for _, row := range doc.Weapons {
		out[row.RawKind] = row.Stats
	}
	return out
}()

// BaseWeaponStats supplies package base values and the stored item's Attack.
// The server must not send public interpolated bars or another item's values.
// Additional talent-stat arithmetic is not inferred here from display metadata.
func BaseWeaponStats(kind uint16, attack int) []NativeStat {
	var out []NativeStat
	for _, stat := range weaponStats[kind] {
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
