package game

import (
	_ "embed"
	"fmt"
	"math/bits"
)

// Guides establish a short back-use window, two short damage windows, a longer
// third window and time to reach a pillar. These bounded normal-mode values are
// reconstruction policy; the original authoritative script timers are absent.
const (
	ROIRaidAksisStunWindowMillis    int64 = 5_000
	ROIRaidAksisShortDamageMillis   int64 = 10_000
	ROIRaidAksisLongDamageMillis    int64 = 20_000
	ROIRaidAksisDensityWindowMillis int64 = 10_000
)

//go:embed scripts/roi_raid_aksis_schedule.js
var roiRaidAksisScheduleSource string

func roiRaidAksisScheduleScript() string {
	policy := fmt.Sprintf("var ROIRaidAksisSchedulePolicy = {shortDamage:%d,longDamage:%d,density:%d};\n",
		ROIRaidAksisShortDamageMillis, ROIRaidAksisLongDamageMillis, ROIRaidAksisDensityWindowMillis)
	return policy + MustLoadScript("roi_raid_aksis_schedule.js", roiRaidAksisScheduleSource)
}

// The round and remaining target mask travel in the durable command name.
// A delayed projection must not reinterpret a previous round from newer state.
func roiRaidAksisScheduleCapability() CommandCapability {
	capability := CommandCapability{Type: "encounter.activate"}
	for round, maximum := range []int{2, 3, 7} {
		for mask := range 128 {
			if bits.OnesCount(uint(mask)) <= maximum {
				capability.Names = append(capability.Names,
					fmt.Sprintf("aksis-containment-targets-%d-%d", round, mask))
			}
		}
	}
	return capability
}
