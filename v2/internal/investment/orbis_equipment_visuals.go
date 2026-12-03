package investment

import (
	_ "embed"
	"encoding/json"
	"sync"
)

// Each row joins installed 56578 item/80801020/8080101a source data to an
// independent public definition. Other items must acquire their own join.
// Regenerate with tools/ps4/item_visuals.py; these are not legacy ordinals.
//
//go:embed orbis_equipment_visuals.json
var orbisEquipmentVisualJSON []byte

type orbisEquipmentVisual struct {
	PublicHash   uint32               `json:"public_hash"`
	NativeIndex  int16                `json:"native_index"`
	Pattern      int16                `json:"pattern"`
	Arrangements []ItemArtArrangement `json:"arrangements"`
}

var loadOrbisEquipmentVisuals = sync.OnceValue(func() map[uint32]orbisEquipmentVisual {
	var source struct {
		Build int                    `json:"build"`
		Items []orbisEquipmentVisual `json:"items"`
	}
	if err := json.Unmarshal(orbisEquipmentVisualJSON, &source); err != nil || source.Build != 56578 {
		panic("invalid installed Orbis equipment visual catalog")
	}
	result := make(map[uint32]orbisEquipmentVisual, len(source.Items))
	for _, item := range source.Items {
		index, known := OrbisItemIndex(item.PublicHash)
		if !known || index != item.NativeIndex || item.Pattern < -1 {
			panic("Orbis equipment visual identity differs from native catalog")
		}
		if _, duplicate := result[item.PublicHash]; duplicate {
			panic("duplicate Orbis equipment visual identity")
		}
		for _, arrangement := range item.Arrangements {
			if arrangement.Index < -1 || arrangement.Index > 32767 {
				panic("Orbis equipment arrangement outside native short range")
			}
		}
		result[item.PublicHash] = item
	}
	return result
})

func OrbisEquipmentVisual(publicHash uint32, class string) (pattern, arrangement int16, qualified bool) {
	item, known := loadOrbisEquipmentVisuals()[publicHash]
	if !known {
		return -1, -1, false
	}
	visual := ItemVisualDefinition{ArtArrangement: -1, Arrangements: item.Arrangements}
	return item.Pattern, int16(visual.ArrangementForClass(class)), true
}
