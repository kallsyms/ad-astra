package bap

import (
	"sort"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Equipment carries resolved material palettes, not just inventory overrides.
// An empty override list still needs the item's definition defaults and locked
// weapon/gear palettes. Otherwise fresh models can sample uninitialized colors.
func resolvedEquipmentDyes(item db.Item, equipped []db.Item) []db.ItemDye {
	colors := map[int]int{}
	apply := func(dyes []investment.DefinitionDye, onlyExisting bool) {
		for _, dye := range dyes {
			channel, ok := investment.DyeChannelIndex(dye.ChannelHash)
			if !ok {
				continue
			}
			color, ok := investment.CustomizationIndex(dye.DyeHash, false)
			if !ok {
				continue
			}
			if _, exists := colors[channel]; onlyExisting && !exists {
				continue
			}
			colors[channel] = color
		}
	}
	def, ok := investment.APIItemByRawKind(uint16(item.RawBAPKind))
	if ok && def.Visual != nil {
		apply(def.Visual.DefaultDyes, false)
		for _, shader := range equipped {
			if shader.CharacterID != item.CharacterID || shader.Container != "equipped" || shader.Bucket != "shader" {
				continue
			}
			if d, ok := investment.APIItemByRawKind(uint16(shader.RawBAPKind)); ok && d.Visual != nil {
				apply(d.Visual.CustomDyes, true)
			}
		}
	}
	// Imported/native overrides describe this instance's active appearance.
	for _, dye := range item.Dyes {
		colors[dye.PaletteLookupIndex] = dye.Color
	}
	if ok && def.Visual != nil {
		apply(def.Visual.LockedDyes, false)
	}
	out := make([]db.ItemDye, 0, len(colors))
	for channel, color := range colors {
		out = append(out, db.ItemDye{PaletteLookupIndex: channel, Color: color})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PaletteLookupIndex < out[j].PaletteLookupIndex })
	return out
}
