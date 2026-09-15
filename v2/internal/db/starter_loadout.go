package db

import "github.com/kallsyms/ad-astra/v2/internal/investment"

// The old create prototype renamed a Warlock loadout for every class but kept
// its item kinds. These starter definitions use the manifest's class-specific
// Lightmail, Prototype and Born Spark sets (the Titan/Warlock sets also occur
// in the intro/create captures). The alternate subclass occupies the existing
// internal class_ability bucket; no weapon is granted before the intro pickup.
func starterLoadoutForClass(class string) []starterLoadoutTemplate {
	out := append([]starterLoadoutTemplate(nil), starterLoadoutTemplates...)
	kinds := map[string][7]int{
		"titan":   {0x82c6, 0x82c7, 0x80cc, 0x80c6, 0x80c8, 0x80ce, 0x80ca},
		"hunter":  {0x82c5, 0x82c4, 0x8010, 0x800a, 0x800c, 0x8012, 0x800e},
		"warlock": {0x82c9, 0x82c8, 0x8188, 0x8182, 0x8184, 0x818a, 0x8186},
	}[class]
	for i := range out {
		if i < len(kinds) {
			out[i].RawBAPKind = kinds[i]
		}
		if out[i].Bucket == "emblem" {
			out[i].RawBAPKind = map[string]int{"titan": 0x833a, "hunter": 0x8337, "warlock": 0x833d}[class]
		}
		if out[i].Bucket == "quest" {
			out[i].RawBAPKind = map[string]int{"titan": 0x9755, "hunter": 0x974d, "warlock": 0x975d}[class]
		}
		if d, ok := investment.APIItemByRawKind(uint16(out[i].RawBAPKind)); ok {
			out[i].PublicHash = int64(d.Hash)
			out[i].Name = d.Name
		}
	}
	return out
}
