package db

import "github.com/kallsyms/ad-astra/v2/internal/investment"

// The old create prototype renamed a Warlock loadout for every class but kept
// its item kinds. These starter definitions use the manifest's class-specific
// Lightmail, Prototype and Born Spark sets (the Titan/Warlock sets also occur
// in the intro/create captures). The alternate subclass occupies the existing
// internal class_ability bucket; no weapon is granted before the intro pickup.
func starterLoadoutForClass(class string) []starterLoadoutTemplate {
	out := append([]starterLoadoutTemplate(nil), starterLoadoutTemplates...)
	kinds := map[string]map[string]int{
		"titan": {
			"subclass": 0x82c6, "class_ability": 0x82c7,
			"helmet": 0x80cc, "gauntlets": 0x80c6, "chest": 0x80c8,
			"legs": 0x80ce, "class_item": 0x80ca, "emblem": 0x833a, "quest": 0x9755,
		},
		"hunter": {
			"subclass": 0x82c5, "class_ability": 0x82c4,
			"helmet": 0x8010, "gauntlets": 0x800a, "chest": 0x800c,
			"legs": 0x8012, "class_item": 0x800e, "emblem": 0x8337, "quest": 0x974d,
		},
		"warlock": {
			"subclass": 0x82c9, "class_ability": 0x82c8,
			"helmet": 0x8188, "gauntlets": 0x8182, "chest": 0x8184,
			"legs": 0x818a, "class_item": 0x8186, "emblem": 0x833d, "quest": 0x975d,
		},
	}[class]
	for i := range out {
		if kind, ok := kinds[out[i].Bucket]; ok {
			out[i].RawBAPKind = kind
		}
		if d, ok := investment.APIItemByRawKind(uint16(out[i].RawBAPKind)); ok {
			out[i].PublicHash = int64(d.Hash)
			out[i].Name = d.Name
		}
	}
	return out
}
