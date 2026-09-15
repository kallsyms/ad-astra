package investment

// MaxLightTakenKing includes the April 2016 update, the last Light increase on
// PS3/Xbox 360. Rise of Iron's 400 cap applies only to the newer consoles.
const MaxLightTakenKing = 335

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
