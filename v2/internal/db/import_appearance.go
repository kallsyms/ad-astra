package db

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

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
		var wire [30]byte
		bit := 0
		write := func(value uint64, width int) {
			for n := width - 1; n >= 0; n-- {
				if value>>n&1 != 0 {
					wire[bit/8] |= 1 << (7 - bit%8)
				}
				bit++
			}
		}
		read := func(name string) (uint32, error) {
			var v uint32
			if err := json.Unmarshal(fields[name], &v); err != nil {
				return 0, fmt.Errorf("missing or invalid customization %s", name)
			}
			return v, nil
		}
		selector := func(name string, face bool) error {
			hash, err := read(name)
			if err != nil {
				return err
			}
			n, ok := investment.CustomizationIndex(hash, face)
			if !ok {
				return fmt.Errorf("customization %s hash %d is unavailable in PS3", name, hash)
			}
			write(uint64(n+32768), 16)
			return nil
		}
		encode := func() error {
			if err := selector("face", true); err != nil {
				return err
			}
			for _, name := range []string{"hairIndex", "featureIndex", "decalIndex"} {
				n, err := read(name)
				if err != nil {
					return err
				}
				if n > 127 {
					return fmt.Errorf("invalid %s", name)
				}
				write(uint64(n+128), 8)
			}
			for _, name := range []string{"skinColor", "lipColor", "eyeColor"} {
				if err := selector(name, false); err != nil {
					return err
				}
			}
			for _, name := range []string{"hairColor", "featureColor"} {
				if err := selector(name, false); err != nil {
					return err
				}
				// D1's customization API exposes one hash, whereas the PS3 schema
				// carries three channels. Do not invent the two unexported choices.
				write(0x7fff, 16)
				write(0x7fff, 16)
			}
			if err := selector("decalColor", false); err != nil {
				return err
			}
			personality, err := read("personality")
			if err != nil {
				return err
			}
			write(uint64(personality), 32)
			var helmet bool
			if err := json.Unmarshal(fields["wearHelmet"], &helmet); err != nil {
				return err
			}
			value := uint64(1)
			if helmet {
				value = 2
			}
			write(value, 2)
			return nil
		}
		if err := encode(); err != nil {
			warnings = append(warnings, err.Error())
		} else {
			profile["schema_8080181a_hex"] = hex.EncodeToString(wire[:])
			warnings = append(warnings, "D1 exports one hair/feature color channel; the two additional PS3 channels use the unset selector because Bungie does not export them.")
		}
	}
	data, err := json.Marshal(profile)
	return string(data), warnings, err
}
