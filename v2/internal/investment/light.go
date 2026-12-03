package investment

import "github.com/kallsyms/ad-astra/internal/bapwire"

// MaxLightTakenKing includes the April 2016 update, the last Light increase on
// PS3/Xbox 360. Rise of Iron's 400 cap applies only to the newer consoles.
const MaxLightTakenKing = 335

// MaxLightRiseOfIron is supported by build56578's installed equipment range;
// the independently joined native weapon definitions retain a400 primary-stat
// maximum in roi-hunter-gear-fixture-source.json. It does not extend PS3 items.
const MaxLightRiseOfIron = 400

// EquippedLight is D1's weighted mean over equipped Light-bearing slots.
// Weapons have weight 6, main armor 5, and class items/ghosts/artifacts 4.
// Missing slots (e.g. an artifact before unlock) do not enter the denominator.
// Reference: DIM src/app/loadout-drawer/loadout-utils.ts, getLight's D1 branch.
func EquippedLight(powers map[string]int) int {
	return EquippedLightForBuild(powers, bapwire.ClientBuildPS3)
}

// EquippedLightForBuild selects the consumer's supported cap, preserving the
// same bucket weights and missing-slot behavior. Stored item powers are inputs,
// not evidence that a native item creation recipe renders that stat.
func EquippedLightForBuild(powers map[string]int, build bapwire.ClientBuild) int {
	maximum := MaxLightTakenKing
	if build == bapwire.ClientBuildOrbis56578 {
		maximum = MaxLightRiseOfIron
	}
	total, weights := 0, 0
	for bucket, power := range powers {
		weight := 0
		switch bucket {
		case "primary", "special", "heavy":
			weight = 6
		case "helmet", "gauntlets", "chest", "legs":
			weight = 5
		case "class_item", "ghost", "artifact":
			weight = 4
		}
		total += max(0, min(power, maximum)) * weight
		weights += weight
	}
	if weights == 0 {
		return 0
	}
	return total / weights
}

// ContributesToLight distinguishes Attack/Defense from other primary stats
// (for example Sparrow speed). Item base/quality levels are separate fields.
func (d APIItemDefinition) ContributesToLight() bool {
	switch BucketName(d.BucketHash) {
	case "primary", "special", "heavy", "helmet", "gauntlets", "chest", "legs", "class_item", "ghost", "artifact":
		return true
	default:
		return false
	}
}
