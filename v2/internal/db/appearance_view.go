package db

import (
	"encoding/json"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func CharacterGrimoireScore(c Character) int {
	var p struct {
		Score    *int `json:"grimoire_score"`
		Imported struct {
			Base struct {
				Score int `json:"grimoireScore"`
			} `json:"characterBase"`
		} `json:"bungie_character"`
	}
	json.Unmarshal([]byte(c.ProgressionJSON), &p)
	if p.Score != nil {
		return max(0, *p.Score)
	}
	return max(0, p.Imported.Base.Score)
}

// CharacterCustomization translates current native selections back to public
// asset hashes. Provider JSON is only used when no native appearance is stored.
func CharacterCustomization(c Character) map[string]any {
	out := map[string]any{}
	var profile struct {
		Customization map[string]any `json:"customization"`
	}
	json.Unmarshal([]byte(c.AppearanceJSON), &profile)
	body, err := CharacterAppearance(c.AppearanceJSON)
	if err != nil || body == nil {
		if profile.Customization != nil {
			return profile.Customization
		}
		return out
	}
	bit := 0
	read := func(width int) uint32 {
		var v uint32
		for range width {
			v = v<<1 | uint32(body[bit/8]>>uint(7-bit%8)&1)
			bit++
		}
		return v
	}
	selector := func(name string, face bool) {
		n := int(read(16)) - 32768
		if hash, ok := investment.CustomizationHash(n, face); ok {
			out[name] = hash
		}
	}
	selector("face", true)
	for _, name := range []string{"hairIndex", "featureIndex", "decalIndex"} {
		out[name] = int(read(8)) - 128
	}
	for _, name := range []string{"skinColor", "lipColor", "eyeColor"} {
		selector(name, false)
	}
	for _, name := range []string{"hairColor", "featureColor"} {
		selector(name, false)
		read(16)
		read(16)
	}
	selector("decalColor", false)
	out["personality"] = read(32)
	out["wearHelmet"] = read(2) == 2
	return out
}
