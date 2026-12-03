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

// The installed public item, bucket, and compact index identify the material.
// The weekly quantities come from Bungie's November 8, 2016 balance update.
var roiRaidFragment = APIItemDefinition{
	RawKind: roiRaidFragmentKind, Hash: ROIRaidFragmentHash, Name: "SIVA Key Fragments",
	Icon:     "/common/destiny_content/icons/e6519b448a304e3ca46256d75050e8b0.jpg",
	TypeName: "Material", BucketHash: 3865314626, ClassType: 3, MaxStack: 200, TierType: 2,
}
