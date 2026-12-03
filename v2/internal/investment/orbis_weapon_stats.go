package investment

import (
	_ "embed"
	"encoding/json"
	"sync"
)

//go:embed orbis_weapon_stats.json
var orbisWeaponStatsSource []byte

var loadOrbisWeaponStats = sync.OnceValue(func() map[uint32][]NativeStat {
	var source struct {
		Version  int `json:"version"`
		Build    int `json:"build"`
		Attack   int `json:"attack_index"`
		Light    int `json:"light_index"`
		Count    int `json:"stat_count"`
		Capacity int `json:"wire_capacity"`
		Items    []struct {
			Public uint32       `json:"public_hash"`
			Native int16        `json:"native_index"`
			Stats  []NativeStat `json:"stats"`
		} `json:"items"`
	}
	if err := json.Unmarshal(orbisWeaponStatsSource, &source); err != nil || source.Version != 1 || source.Build != 56578 ||
		source.Attack != 11 || source.Light != 0 || source.Count != 36 || source.Capacity != 16 {
		panic("invalid native weapon stat source")
	}
	result := make(map[uint32][]NativeStat, len(source.Items))
	for _, item := range source.Items {
		index, qualified := OrbisItemIndex(item.Public)
		if !qualified || index != item.Native || result[item.Public] != nil || len(item.Stats) > source.Capacity {
			panic("native weapon stat identity differs")
		}
		previous := int8(-1)
		attack := false
		for _, stat := range item.Stats {
			if stat.Index <= previous || stat.Index >= int8(source.Count) || stat.Value < 0 {
				panic("invalid native weapon stat vector")
			}
			previous = stat.Index
			if stat.Index == NativeStatAttack {
				if stat.Value != 0 {
					panic("native weapon source has an unexpected explicit Attack")
				}
				attack = true
			}
		}
		if !attack {
			panic("native weapon source lacks Attack")
		}
		result[item.Public] = item.Stats
	}
	return result
})

// OrbisWeaponStats uses the individually joined native base vector. Its caller
// must separately qualify raw Attack from the owned native creation state.
// Public display bars, magazine counts and legacy raw-kind fallback are absent.
func OrbisWeaponStats(publicHash uint32, attack int32) ([]NativeStat, bool) {
	base, qualified := loadOrbisWeaponStats()[publicHash]
	if !qualified || attack < 0 {
		return nil, false
	}
	result := make([]NativeStat, 0, len(base))
	for _, stat := range base {
		if stat.Index == NativeStatLight {
			continue
		}
		if stat.Index == NativeStatAttack {
			stat.Value = attack
		}
		result = append(result, stat)
	}
	return result, true
}
