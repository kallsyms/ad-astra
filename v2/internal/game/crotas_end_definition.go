package game

import (
	_ "embed"
	"fmt"
)

//go:embed scripts/crotas_end.js
var crotasEndSource string

//go:embed scripts/crotas_end_council.js
var crotasEndCouncilSource string

//go:embed scripts/crotas_end_finale.js
var crotasEndFinaleSource string

//go:embed scripts/crotas_end_chests.js
var crotasEndChestsSource string

func CrotasEndDefinition(hard bool) Definition {
	activity := "crotas-end"
	if hard {
		activity = "crotas-end-hard"
	}
	definition := Definition{Activity: activity, Source: missionCommonScript(fmt.Sprintf(`(function(ctx) {
        var policy = {hard: %t};
        var raid = (%s)(ctx, policy);
        (%s)(ctx, policy, raid);
        (%s)(ctx, policy, raid);
        (%s)(ctx);
    })`, hard,
		MustLoadScript("crotas_end.js", crotasEndSource),
		MustLoadScript("crotas_end_council.js", crotasEndCouncilSource),
		MustLoadScript("crotas_end_finale.js", crotasEndFinaleSource),
		MustLoadScript("crotas_end_chests.js", crotasEndChestsSource),
	)), Commands: []CommandCapability{
		{Type: "activity.stats", Names: []string{"current"}},
		{Type: "objective.activate", Names: []string{"hellmouth-descent", "abyss", "bridge", "hall", "council", "finale"}},
		{Type: "objective.complete", Names: []string{"hellmouth-descent", "abyss", "bridge", "hall", "council", "finale"}},
		{Type: "encounter.activate", Names: []string{"bridge-travel",
			"bridge-opening", "bridge-gatekeeper", "bridge-gatekeeper-cleared",
			"bridge-exit-open", "bridge-passage-open", "hall-prepare", "hall-opening", "hall-shrieker-cleared-0", "hall-shrieker-cleared-1",
			"hall-barrier-close-0", "hall-barrier-close-1", "hall-barrier-open-0", "hall-barrier-open-1",
			"hall-chest-open", "hall-chest-close",
			"bridge-totem-charge-0", "bridge-totem-charge-1", "bridge-totem-charge-2", "bridge-totem-charge-3",
			"bridge-totem-idle-0", "bridge-totem-idle-1", "bridge-totem-idle-2", "bridge-totem-idle-3",
			"bridge-totem-wipe-0", "bridge-totem-wipe-1", "bridge-totem-wipe-2", "bridge-totem-wipe-3",
			"bridge-raise-0", "bridge-raise-1", "bridge-raise-2", "bridge-raise-3", "bridge-raise-4", "bridge-raise-5", "bridge-raise-6",
			"bridge-lower-0", "bridge-lower-1", "bridge-lower-2", "bridge-lower-3", "bridge-lower-4", "bridge-lower-5", "bridge-lower-6",
			"hellmouth-bridge", "abyss-thrall-0", "abyss-thrall-1", "abyss-thrall-2", "abyss-thrall-3", "abyss-grid-middle", "abyss-grid-upper",
			"abyss-defense", "abyss-defense-thrall", "abyss-defense-knights", "abyss-ogres", "abyss-path-clear",
			"abyss-maze-knights",
			"abyss-bridge-segment-0", "abyss-bridge-segment-1", "abyss-bridge-segment-2", "abyss-bridge-segment-3",
			"abyss-bridge-segment-4", "abyss-bridge-segment-5", "abyss-bridge-segment-6",
		}},
	}}
	definition.Commands[2].Names = append(definition.Commands[2].Names, "abyss-chest", "hall-chest")
	for index := range 7 {
		definition.Commands[3].Names = append(definition.Commands[3].Names, fmt.Sprintf("abyss-chest-%d", index))
	}
	for index := range 3 {
		definition.Commands[3].Names = append(definition.Commands[3].Names,
			fmt.Sprintf("bridge-gatekeeper-%d", index),
			fmt.Sprintf("bridge-gatekeeper-cleared-%d", index),
			fmt.Sprintf("bridge-defense-%d", index))
	}
	definition.Commands[3].Names = append(definition.Commands[3].Names, "bridge-swordbearer", "bridge-swordbearer-cleared")
	definition.Commands[3].Names = append(definition.Commands[3].Names,
		"council-prepare", "council-opening", "council-barriers-close", "council-barriers-open",
		"council-hall-0", "council-hall-1", "council-wizard-cleared-0", "council-wizard-cleared-1",
		"council-shrieker-0", "council-shrieker-1", "council-shrieker-cleared-0", "council-shrieker-cleared-1",
		"council-vulnerable", "council-boss-cleared", "council-cleared", "council-song-start", "council-boss-retire")
	for _, index := range []int{11, 12, 13, 14, 15, 16, 17, 18, 21, 22, 23, 24, 25, 26, 29, 30, 31, 32, 33, 34, 35, 38, 39, 40, 41, 42, 49, 50, 51, 52} {
		definition.Commands[3].Names = append(definition.Commands[3].Names, fmt.Sprintf("council-guard-cleared-%d", index))
	}
	for _, index := range []int{31, 33, 35, 38, 40, 42, 37, 44, 51, 53} {
		definition.Commands[3].Names = append(definition.Commands[3].Names, fmt.Sprintf("bridge-cleared-%d", index))
	}
	definition.Commands[3].Names = append(definition.Commands[3].Names,
		"finale-prepare", "finale-summon", "finale-combat-normal", "finale-combat-hard", "finale-clear",
		"finale-oversoul-start", "finale-oversoul-clear", "finale-oversoul-impact",
		"finale-position-0", "finale-position-1", "finale-position-2", "finale-enraged")
	for _, index := range []int{9, 11, 12, 13, 15, 17, 18, 19, 20, 22, 23, 27, 29, 31, 32, 37} {
		definition.Commands[3].Names = append(definition.Commands[3].Names,
			fmt.Sprintf("finale-spawn-%d", index), fmt.Sprintf("finale-clear-%d", index))
	}
	definition.Commands = append(definition.Commands,
		CommandCapability{Type: "activity.complete", Names: []string{activity}},
		CommandCapability{Type: "activity.results", Names: []string{activity}})
	return definition

}
