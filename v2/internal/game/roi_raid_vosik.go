package game

import _ "embed"

//go:embed scripts/roi_raid_vosik.js
var roiRaidVosikSource string

func roiRaidVosikScript() string {
	return MustLoadScript("roi_raid_vosik.js", roiRaidVosikSource)
}
