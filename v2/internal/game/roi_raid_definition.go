package game

import (
	_ "embed"
	"fmt"
)

//go:embed scripts/roi_raid.js
var roiRaidSource string

// ROIRaidDefinition reconstructs the original normal raid's server policy.
// It deliberately has no builtin/Director registration until the Orbis adapter
// can qualify every native mechanic producer. Semantic roi.* events are trusted
// adapter inputs, never client-provided completion flags. See the raid contract
// in progress_logs/ps4-port/roi-raid.md for source facts and unresolved consumers.
func ROIRaidDefinition() Definition {
	phases := []string{"foundry", "nest", "nest-boss", "nest-exit", "horizon-cinematic", "horizon", "horizon-trench", "guard-caves", "guard", "guard-boss"}
	beaconSuccessors := CommandCapability{Type: "encounter.activate"}
	for pool := range 4 {
		for member := range 10 {
			beaconSuccessors.Names = append(beaconSuccessors.Names, fmt.Sprintf("foundry-beacon-next-%d-%d", pool, member))
		}
	}
	stationPositions := CommandCapability{Type: "encounter.activate"}
	for station := range 3 {
		for quarter := range 5 {
			stationPositions.Names = append(stationPositions.Names, fmt.Sprintf("foundry-station-%d-%d", station, quarter))
		}
	}
	return Definition{
		Activity: "wrath-of-the-machine", ActivityHash: 260765522,
		Source: missionCommonScript(roiRaidVosikScript() + "\n" + roiRaidAksisScheduleScript() + "\n" + MustLoadScript("roi_raid.js", roiRaidSource)),
		Commands: []CommandCapability{
			{Type: "cinematic.activate", Names: []string{"siege-intro"}},
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "strike.quest.credit", Names: []string{"roi-raid.vosik", "roi-raid.siege", "roi-raid.aksis"}},
			{Type: "objective.activate", Names: phases},
			{Type: "objective.complete", Names: phases},
			{Type: "encounter.activate", Names: []string{
				"foundry-opening", "foundry-charge-gate", "foundry-charges", "foundry-damage", "foundry-shield", "foundry-retreat",
				"foundry-refill-lower", "foundry-refill-raise",
				"vosik-opening", "vosik-charges", "vosik-damage", "vosik-density", "vosik-rearm", "vosik-monitor-cleared", "vosik-await-density",
				"vosik-density-offer", "vosik-density-withdraw",
				"vosik-monitor-0", "vosik-monitor-1", "vosik-monitor-2", "vosik-monitor-3", "vosik-monitor-4",
				"vosik-monitor-5", "vosik-monitor-6", "vosik-monitor-7", "vosik-monitor-8", "vosik-monitor-9",
				"vosik-monitor-10", "vosik-monitor-11", "vosik-monitor-12", "vosik-monitor-13", "vosik-monitor-14",
				"siege-opening", "siege-core", "siege-breach", "siege-repair", "siege-parts", "siege-ramp", "siege-operational",
				"aksis-containment", "aksis-containment-round-1", "aksis-containment-round-2", "aksis-containment-clear",
				"aksis-containment-refill-3", "aksis-containment-refill-1",
				"aksis-opening", "aksis-charges", "aksis-teleport-0", "aksis-teleport-1", "aksis-teleport-2", "aksis-teleport-3",
				"aksis-empowerment-1", "aksis-empowerment-2", "aksis-empowerment-3", "aksis-empowerment-4",
				"aksis-empowerment-5", "aksis-empowerment-6", "aksis-empowerment-7", "aksis-empowerment-8",
				"aksis-empowerment-9", "aksis-empowerment-10", "aksis-empowerment-11", "aksis-empowerment-12",
				"aksis-empowerment-13", "aksis-empowerment-14", "aksis-empowerment-15",
				"aksis-stun", "aksis-density", "aksis-rearm-0", "aksis-rearm-1", "aksis-rearm-2", "aksis-final-stand",
				"aksis-pillar-used-0", "aksis-pillar-used-1", "aksis-pillar-used-2", "aksis-pillar-used-3",
				"raid-wipe", "raid-reset", "raid-player-expired", "raid-player-lost", "raid-native-release",
			}},
			beaconSuccessors,
			stationPositions,
			roiRaidAksisScheduleCapability(),
			{Type: "activity.complete", Names: []string{"wrath-of-the-machine"}},
			{Type: "activity.results", Names: []string{"wrath-of-the-machine"}},
		},
	}
}
