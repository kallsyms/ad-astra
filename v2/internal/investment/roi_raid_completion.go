package investment

const (
	ROIRaidNormalHash           uint32 = 260765522
	ROIRaidNormalCompletionFlag uint32 = 3546642005
	ROIRaidFragmentHash         uint32 = 2206724918

	// Orbis-only item identity in persistence. Native inventory uses the
	// installed compact index (6185) resolved from its public hash.
	roiRaidFragmentKind = uint16(0xa190)

	ROIRaidNormalCompletedKey = "orbis_wrath_normal_completed"
)

func ROIRaidNormalActivity(kind string, hash uint32) bool {
	return kind == "wrath-of-the-machine" && hash == ROIRaidNormalHash
}
