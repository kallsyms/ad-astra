package db

import (
	"encoding/json"

	"github.com/kallsyms/ad-astra/internal/bapwire"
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
	appearance, err := bapwire.DecodeAppearance(body)
	if err != nil {
		return out
	}
	selector := func(name string, value int16, face bool) {
		if hash, ok := investment.CustomizationHash(int(value), face); ok {
			out[name] = hash
		}
	}
	selector("face", appearance.Face, true)
	out["hairIndex"] = int(appearance.HairIndex)
	out["featureIndex"] = int(appearance.FeatureIndex)
	out["decalIndex"] = int(appearance.DecalIndex)
	selector("skinColor", appearance.SkinColor, false)
	selector("lipColor", appearance.LipColor, false)
	selector("eyeColor", appearance.EyeColor, false)
	selector("hairColor", appearance.HairColor[0], false)
	selector("featureColor", appearance.FeatureColor[0], false)
	selector("decalColor", appearance.DecalColor, false)
	out["personality"] = appearance.Personality
	out["wearHelmet"] = appearance.HelmetMode == 2
	return out
}
