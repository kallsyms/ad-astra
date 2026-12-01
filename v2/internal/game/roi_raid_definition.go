package game

import _ "embed"

//go:embed scripts/roi_raid.js
var roiRaidSource string

// ROIRaidDefinition reconstructs the original normal raid's server policy.
// It deliberately has no builtin/Director registration until the Orbis adapter
// can qualify every native mechanic producer. Semantic roi.* events are trusted
// adapter inputs, never client-provided completion flags. See the raid contract
// in progress_logs/ps4-port/roi-raid.md for source facts and unresolved consumers.
func ROIRaidDefinition() Definition {
	phases := []string{"foundry", "nest", "nest-boss", "nest-exit", "horizon-cinematic", "horizon", "horizon-trench", "guard-caves", "guard", "guard-boss"}
	return Definition{
		Activity: "wrath-of-the-machine", ActivityHash: 260765522,
		Source: missionCommonScript(MustLoadScript("roi_raid.js", roiRaidSource)),
		Commands: []CommandCapability{
			{Type: "activity.stats", Names: []string{"current"}},
			{Type: "strike.quest.credit", Names: []string{"roi-raid.vosik", "roi-raid.siege", "roi-raid.aksis"}},
			{Type: "objective.activate", Names: phases},
			{Type: "objective.complete", Names: phases},
			{Type: "encounter.activate", Names: []string{
				"foundry-opening", "foundry-charges", "foundry-damage", "foundry-shield", "foundry-retreat",
				"vosik-opening", "vosik-charges", "vosik-monitor", "vosik-damage", "vosik-density", "vosik-rearm",
				"siege-opening", "siege-core", "siege-breach", "siege-repair", "siege-ramp", "siege-operational",
				"aksis-containment", "aksis-containment-round", "aksis-containment-clear",
				"aksis-opening", "aksis-charges", "aksis-teleport", "aksis-stun", "aksis-density", "aksis-rearm", "aksis-final-stand",
				"raid-wipe", "raid-reset", "raid-player-expired", "raid-player-lost", "raid-native-release",
			}},
			{Type: "activity.complete", Names: []string{"wrath-of-the-machine"}},
			{Type: "activity.results", Names: []string{"wrath-of-the-machine"}},
		},
	}
}
