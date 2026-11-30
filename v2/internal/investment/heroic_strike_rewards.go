package investment

import "sync"

// These are the installed children of Heroic playlist317/cf3577bb, not every
// activity sharing a strike script or level40. Sources and reconstruction
// boundaries are in progress_logs/2026-10-09-heroic-strike-weekly-plan.md.
var heroicStrikeActivities = map[uint32]string{
	0x440b2150: "will-of-crota",
	0x96f423a5: "fallen-saber",
	0xa9a7de7a: "sunless-cell",
	0xb47b3ff6: "shield-brothers",
	0x9ce51d2b: "echo-chamber",
	0x0961959c: "dust-palace-taken",
	0x823334e3: "cerberus-vae-iii-taken",
	0x13c299a2: "undying-mind-taken",
	0x8df84c41: "shadow-thief",
	0x7b8b5941: "blighted-chalice",
	0x8258ae75: "winters-run-taken",
}

const (
	HeroicStrikeMarksSlot  = "ttk-heroic/marks/v1"
	HeroicStrikeEngramSlot = "ttk-heroic/engram/v1"
	HeroicStrikeMarks      = 10
	HeroicStrikeMarksLimit = 3
	// A supported owned Cryptarch input, not its loot proxy. Choosing a primary
	// engram is preservation policy; the retail weekly slot distribution is not recovered.
	HeroicStrikeEngramHash = 197430987
)

func HeroicStrikeActivity(activityHash uint32) (string, bool) {
	validateHeroicStrikePolicies()
	kind, ok := heroicStrikeActivities[activityHash]
	return kind, ok
}

var heroicStrikePoliciesOnce sync.Once

func validateHeroicStrikePolicies() {
	heroicStrikePoliciesOnce.Do(func() {
		marks, ok := APIItemByHash(LegendaryMarksHash)
		if !ok || marks.RawKind != 37340 || marks.MaxStack != LegendaryMarksCap || marks.TypeName != "Currency" {
			panic("Heroic strike currency definition mismatch")
		}
		engram, ok := APIItemByHash(HeroicStrikeEngramHash)
		if !ok || engram.RawKind != 37715 || engram.ItemType != 8 || engram.TierType != 5 ||
			engram.MaxStack != 1 || engram.BucketHash != BucketHash("primary") {
			panic("Heroic strike engram definition mismatch")
		}
		for _, sale := range loadCryptarchPolicy().Sales {
			if sale.CostKind == engram.RawKind && sale.Vendor == 17 && sale.Sale == 88 {
				return
			}
		}
		panic("Heroic strike engram has no authored Cryptarch input")
	})
}
