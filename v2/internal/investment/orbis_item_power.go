package investment

import (
	_ "embed"
	"encoding/json"
	"math"
	"sync"
)

// Installed global80a5e244/8080173d curves and individually joined item
// definitions. Regenerate with tools/ps4/item_power.py; consumer281a20 applies
// the quality curve, selected creation level, level curve, scale and truncation.
//
//go:embed orbis_item_power.json
var orbisItemPowerJSON []byte

type orbisPrimaryCurve struct {
	PublicHash uint32       `json:"public_hash"`
	Level      [][2]float32 `json:"level"`
	Quality    [][2]float32 `json:"quality"`
}

type orbisItemPower struct {
	PublicHash  uint32 `json:"public_hash"`
	NativeIndex int16  `json:"native_index"`
	StatIndex   int    `json:"stat_index"`
	RawBase     int    `json:"raw_base"`
}

type orbisItemPowerCatalog struct {
	Build  int                          `json:"build"`
	Curves map[string]orbisPrimaryCurve `json:"curves"`
	Items  []orbisItemPower             `json:"items"`
}

var loadOrbisItemPower = sync.OnceValue(func() orbisItemPowerCatalog {
	var source orbisItemPowerCatalog
	if err := json.Unmarshal(orbisItemPowerJSON, &source); err != nil || source.Build != 56578 || len(source.Items) == 0 {
		panic("invalid installed Orbis primary-stat catalog")
	}
	for key, hash := range map[string]uint32{"1": 3897883278, "11": 368428387} {
		curve := source.Curves[key]
		if curve.PublicHash != hash || len(curve.Level) != 9 || len(curve.Quality) != 2 {
			panic("invalid installed Orbis primary-stat curve")
		}
		for _, points := range [][][2]float32{curve.Level, curve.Quality} {
			for index, point := range points {
				if math.IsNaN(float64(point[0])) || math.IsInf(float64(point[0]), 0) ||
					math.IsNaN(float64(point[1])) || math.IsInf(float64(point[1]), 0) ||
					index > 0 && point[0] <= points[index-1][0] {
					panic("invalid installed Orbis primary-stat curve point")
				}
			}
		}
	}
	seen := map[uint32]bool{}
	for _, item := range source.Items {
		index, known := OrbisItemIndex(item.PublicHash)
		if !known || index != item.NativeIndex || seen[item.PublicHash] || item.RawBase != 0 ||
			item.StatIndex != 1 && item.StatIndex != 11 {
			panic("Orbis primary-stat item differs from its native definition")
		}
		seen[item.PublicHash] = true
	}
	return source
})

// Native1017530/1017640 clamp to their endpoints and linearly interpolate.
// Explicit float32 conversions retain the native scalar-operation rounding.
func orbisPrimaryCurveValue(points [][2]float32, value float32) float32 {
	if value <= points[0][0] {
		return points[0][1]
	}
	for index := 1; index < len(points); index++ {
		right, left := points[index], points[index-1]
		if value < right[0] {
			distance := float32(value - left[0])
			fraction := float32(distance / float32(right[0]-left[0]))
			delta := float32(float32(right[1]-left[1]) * fraction)
			return float32(left[1] + delta)
		}
	}
	return points[len(points)-1][1]
}

// OrbisItemPrimaryStat computes the qualified base primary stat for installed
// definitions at creation level50 and quality0..100. Selector0, unit scale and
// zero talent qualityDelta are required. This is neither an infusion operation
// nor support for other definitions or active gear-perk arithmetic.
func OrbisItemPrimaryStat(publicHash uint32, itemLevel, qualityLevel int) (int32, bool) {
	if itemLevel != 50 || qualityLevel < 0 || qualityLevel > 100 {
		return 0, false
	}
	source := loadOrbisItemPower()
	for _, item := range source.Items {
		if item.PublicHash != publicHash {
			continue
		}
		key := "1"
		if item.StatIndex == 11 {
			key = "11"
		}
		curve := source.Curves[key]
		quality := orbisPrimaryCurveValue(curve.Quality, float32(qualityLevel))
		level := float32(float32(itemLevel) + quality)
		primary := orbisPrimaryCurveValue(curve.Level, level)
		if primary <= 0 || primary > MaxLightRiseOfIron {
			return 0, false
		}
		return int32(primary), true
	}
	return 0, false
}

// OrbisItemAttack restricts the primary-stat computation to qualified weapons.
func OrbisItemAttack(publicHash uint32, itemLevel, qualityLevel int) (int32, bool) {
	for _, item := range loadOrbisItemPower().Items {
		if item.PublicHash == publicHash && item.StatIndex == 11 {
			return OrbisItemPrimaryStat(publicHash, itemLevel, qualityLevel)
		}
	}
	return 0, false
}
