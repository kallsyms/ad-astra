package db

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func importAppearance(raw json.RawMessage) (string, []string, error) {
	profile := map[string]any{"source": "bungie-import", "customization": raw}
	warnings := []string{}
	if len(raw) == 0 || string(raw) == "null" {
		warnings = append(warnings, "Bungie did not export character customization.")
	} else {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return "", nil, err
		}
		read := func(name string) (uint32, error) {
			var value uint32
			if err := json.Unmarshal(fields[name], &value); err != nil {
				return 0, fmt.Errorf("missing or invalid customization %s", name)
			}
			return value, nil
		}
		selector := func(name string, face bool) (int16, error) {
			hash, err := read(name)
			if err != nil {
				return 0, err
			}
			index, ok := investment.CustomizationIndex(hash, face)
			if !ok {
				return 0, fmt.Errorf("customization %s hash %d is unavailable in PS3", name, hash)
			}
			return int16(index), nil
		}
		index := func(name string) (int8, error) {
			value, err := read(name)
			if err != nil {
				return 0, err
			}
			if value > 127 {
				return 0, fmt.Errorf("invalid %s", name)
			}
			return int8(value), nil
		}
		encode := func() ([]byte, error) {
			var appearance bapwire.Appearance
			var err error
			if appearance.Face, err = selector("face", true); err != nil {
				return nil, err
			}
			if appearance.HairIndex, err = index("hairIndex"); err != nil {
				return nil, err
			}
			if appearance.FeatureIndex, err = index("featureIndex"); err != nil {
				return nil, err
			}
			if appearance.DecalIndex, err = index("decalIndex"); err != nil {
				return nil, err
			}
			if appearance.SkinColor, err = selector("skinColor", false); err != nil {
				return nil, err
			}
			if appearance.LipColor, err = selector("lipColor", false); err != nil {
				return nil, err
			}
			if appearance.EyeColor, err = selector("eyeColor", false); err != nil {
				return nil, err
			}
			for channel, name := range []string{"hairColor", "featureColor"} {
				color, colorErr := selector(name, false)
				if colorErr != nil {
					return nil, colorErr
				}
				if channel == 0 {
					appearance.HairColor = [3]int16{color, -1, -1}
				} else {
					appearance.FeatureColor = [3]int16{color, -1, -1}
				}
			}
			if appearance.DecalColor, err = selector("decalColor", false); err != nil {
				return nil, err
			}
			if appearance.Personality, err = read("personality"); err != nil {
				return nil, err
			}
			var helmet bool
			if err := json.Unmarshal(fields["wearHelmet"], &helmet); err != nil {
				return nil, err
			}
			appearance.HelmetMode = 1
			if helmet {
				appearance.HelmetMode = 2
			}
			return appearance.Encode(), nil
		}
		wire, err := encode()
		if err != nil {
			warnings = append(warnings, err.Error())
		} else {
			profile["schema_8080181a_hex"] = hex.EncodeToString(wire)
			warnings = append(warnings, "D1 exports one hair/feature color channel; the two additional PS3 channels use the unset selector because Bungie does not export them.")
		}
	}
	data, err := json.Marshal(profile)
	return string(data), warnings, err
}
