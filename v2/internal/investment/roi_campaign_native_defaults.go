package investment

// The native fresh-resource constructor zeroes the selected profile before
// applying its complete installed default program. None of that program's 247
// writes intersects field12's 1,024 signed scalars. This is a fresh-profile
// baseline, never a replacement for an existing or imported vector.
// Source: progress_logs/ps4-port/roi-native-scalar-defaults.json.
const OrbisNativeScalarDefaultsVersion = "orbis-56578-fresh-profile-zero-v1"

func NewOrbisCharacterNativeValues() []int32 {
	return make([]int32, NativeValueEntryCount)
}

// A final committed claim identifies a completed quest whose active child has
// been retired. Other claims do not substitute for an owned active successor.
func OrbisQuestTerminalScalarByStepHash(hash uint32) (int, bool) {
	for _, catalog := range orbisQuestCatalogs() {
		if catalog.Steps[len(catalog.Steps)-1].Item.Hash == hash {
			return catalog.ScalarSlot, true
		}
	}
	return 0, false
}
