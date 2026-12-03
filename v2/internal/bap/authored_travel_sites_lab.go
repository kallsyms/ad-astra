//go:build d1labtravel

package bap

import "slices"

type labTravelGroup struct {
	hash uint32
	area string
}

type labTravelSite struct {
	slice  int32
	phases []string
	earned string
	clear  bool
	groups []labTravelGroup
}

type labTravelActivity struct {
	catalog  string
	campaign bool
	sites    []labTravelSite
}

// All modern figures are playable slice indices (map ordinal * 8). These
// choices come from the installed spawn tables, not objective markers.
// A compact authored group can still be outside active client collision.
var labTravelActivities = map[DirectorSelection]labTravelActivity{
	roiWretchedEyeSelection: {catalog: roiStrikeCatalog, sites: []labTravelSite{
		// Forgotten Pass, 817da445 -> 817da456. All three precede the Bunker.
		{slice: 3 * 8, phases: []string{"approach"}, groups: []labTravelGroup{
			{0x745596fb, "Forgotten Pass bridge"},
			{0xa3c482dc, "Forgotten Pass bridge approach"},
			{0xa5c3b8a2, "Forgotten Pass lower approach"},
		}},
	}},
	roiRaidNormalSelection: {catalog: roiRaidCatalog, sites: []labTravelSite{
		// Foundry 113, 817e8398 -> 817e83b3. The lower stations and elevated
		// pads have no compact landing group. 58d91a3a spans both map ends.
		{slice: 21 * 8, phases: []string{"foundry"}, groups: []labTravelGroup{
			{0x04eb550b, "Foundry upper entrance"},
			{0xa711310d, "Foundry upper entrance"},
			{0x7a84b838, "Foundry entrance stairs"},
		}},
		// Splicer's Den, 817eb352 -> 817eb374. The downhill arena approach is
		// only available after the high Nest monitor. The tunnel exit group
		// 6327c016 overlaps F29:229 and is excluded from this map.
		{slice: 24 * 8, phases: []string{"nest"}, groups: []labTravelGroup{
			{0x7892b07e, "Nest entrance"},
		}},
		{slice: 24 * 8, phases: []string{"nest-boss"}, groups: []labTravelGroup{
			{0x94da5263, "Vosik arena approach"},
		}},
		{slice: 24 * 8, phases: []string{"nest-boss"}, clear: true, groups: []labTravelGroup{
			{0xdaff91c5, "Vosik lower exit approach"},
		}},
		{slice: 24 * 8, phases: []string{"nest-exit"}, groups: []labTravelGroup{
			{0xdaff91c5, "Vosik lower exit approach"},
		}},
		// Apex, 817ea376 -> 817ea39f. The on-wall group ae5e79e3
		// intersects progression volumes, so only the opening approach.
		{slice: 23 * 8, phases: []string{"horizon"}, groups: []labTravelGroup{
			{0x6327c016, "Siege Engine opening approach"},
		}},
		// Perfection Complex, 817dbf9e -> 817dbfbc. The other groups are
		// on ledges about 94 m above the arena safety and charge volumes.
		{slice: 9 * 8, phases: []string{"guard", "guard-boss"}, groups: []labTravelGroup{
			{0x471ad214, "Aksis arena entrance"},
		}},
	}},
	roiKingChapter().Selection: {catalog: roiKingCatalog, campaign: true, sites: []labTravelSite{
		// Match the authored phase groups in roiKingChapter.
		{slice: 1 * 8, phases: []string{"ascend-mountain"}, earned: "escape-gondola",
			groups: []labTravelGroup{{0x367749bf, "Mountain trail"}}},
		{slice: 1 * 8, phases: []string{"defend-mountaintop", "reach-temple"}, earned: "ascend-mountain",
			groups: []labTravelGroup{{0x8c8553cc, "Mountaintop"}}},
		{slice: 1 * 8, phases: []string{"eliminate-worshippers", "defeat-sepiks"}, earned: "reach-temple",
			groups: []labTravelGroup{{0x351e4961, "Temple approach"}}},
	}},
	roiWallsChapter().Selection: {catalog: "orbis56578_roi_the_walls_come_down", campaign: true, sites: []labTravelSite{
		// Follow the same admitted map only. The later map2 exit group
		// would bypass the catwalk/stairs and is deliberately absent.
		{slice: 2 * 8, phases: []string{"cross-breach", "follow-signs"}, earned: "pursue-sepiks",
			groups: []labTravelGroup{{0x68935472, "Breach catwalk approach"}}},
		{slice: 7 * 8, phases: []string{"find-sensor-grid"}, earned: "investigate-pattern",
			groups: []labTravelGroup{{0xc6a5ac08, "Divide warm-hut approach"}}},
		{slice: 14 * 8, phases: []string{"clear-hive", "activate-sensors", "eliminate-fallen"}, earned: "find-sensor-grid",
			groups: []labTravelGroup{{0xf2131e8b, "Rocketyard entry"}}},
	}},
	roiDownloadChapter().Selection: {catalog: "orbis56578_roi_download_complete", campaign: true, sites: []labTravelSite{
		// Clovis Bray Atrium, 80d2400e -> 80d24025. Native checkpoint
		// recovery already observed this lower archive group active.
		{slice: 0, phases: []string{"clear-archives", "download-archives", "repel-cabal-one", "repel-cabal-two", "repel-cabal-three"},
			earned: "descend-shaft", groups: []labTravelGroup{{0x9d2241e3, "Lower archive entrance"}}},
	}},
	roiPlaguelandsChapter().Selection: {catalog: roiPlagueCatalog, campaign: true, sites: []labTravelSite{
		// Bunker Triglav, 817da493 -> 817da4b3. The compact groups are
		// over 200 m from the barrier. Default spans disconnected areas.
		{slice: 4 * 8, phases: []string{"enter-bunker"}, earned: "capture-bunker",
			groups: []labTravelGroup{{0x2ea8fb98, "Bunker exterior entrance"}}},
		// Splicer Battery, 817e556f -> 817e558b. Land after native
		// F29:49 and use normal attacks for all three guns and Walker.
		{slice: 20 * 8, phases: []string{"disable-guns", "destroy-walker"}, earned: "assault-fortifications",
			groups: []labTravelGroup{{0x46b4bc04, "Battery approach"}, {0x95214d41, "Battery southwest lane"}}},
	}},
	roiTombChapter().Selection: {catalog: roiTombCatalog, campaign: true, sites: []labTravelSite{
		// Site 6, 817e49a2 -> 817e49c1. Use the campaign's existing
		// recovery groups only after their corresponding descent/entry.
		{slice: 19 * 8, phases: []string{"descend-iron-tomb"}, earned: "unlock-elevator",
			groups: []labTravelGroup{{0x52e15803, "Elevator scanner room"}}},
		{slice: 19 * 8, phases: []string{"open-outer-vault", "open-inner-vault", "open-chamber-door", "enter-siva-chamber"},
			earned: "descend-iron-tomb", groups: []labTravelGroup{{0x23b316d7, "Lower vault approach"}}},
		{slice: 19 * 8, phases: []string{"access-replicator", "start-self-destruct", "take-iron-axe"},
			earned: "enter-siva-chamber", groups: []labTravelGroup{{roiTombChamberRespawn, "Replicator chamber"}}},
		// The earned phase-7 recovery physically landed at this group.
		// A fresh scanner use and the full timed passage still follow.
		{slice: 19 * 8, phases: []string{"resume-self-destruct"}, earned: "defeat-remaining-iron-lords",
			groups: []labTravelGroup{{roiTombChamberRespawn, "Replicator chamber"}}},
	}},
}

func labTravelGroups(selection DirectorSelection, catalog string, index int32, state map[string]any) []labTravelGroup {
	activity, exists := labTravelActivities[selection]
	if !exists || activity.catalog != catalog || activity.campaign && state["scene"] != roiCampaignSceneID(index) {
		return nil
	}
	phase, _ := state["phase"].(string)
	earned, _ := state["earnedStages"].(map[string]any)
	var groups []labTravelGroup
	for _, site := range activity.sites {
		if site.slice == index && slices.Contains(site.phases, phase) &&
			(site.earned == "" || earned[site.earned] == true) && (!site.clear || state["phaseCleared"] == true) {
			groups = append(groups, site.groups...)
		}
	}
	return groups
}
