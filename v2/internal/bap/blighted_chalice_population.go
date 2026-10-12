package bap

import "fmt"

const (
	blightedChaliceCommon  uint32 = 0x4786c0e0
	blightedChaliceMission uint32 = 0xb7311968
	blightedChalicePits    uint32 = 0xa773c623
	blightedChaliceLower   uint32 = 0x6795a4ee
	blightedChaliceWisdom  uint32 = 0xfd4a8ee2
	blightedChaliceShrine  uint32 = 0x41a5545b
	malokBossPhaseName     uint32 = 0xed8750e2
)

// Malok's808013f3 fallback graph110 compares AI input5 against these values.
// Phase1 selects phase_2_transition and Taken Knight fire-breath; phase2
// selects phase_3_transition. Health thresholds remain mission policy.
type malokAttackPhase int32

const (
	malokInitialPhase malokAttackPhase = iota
	malokFireBreathPhase
	malokFinalPhase
)

func blightedChaliceBossPhase(phase malokAttackPhase) (storySensorCommand, error) {
	if phase < malokInitialPhase || phase > malokFinalPhase {
		return storySensorCommand{}, fmt.Errorf("invalid Malok attack phase %d", phase)
	}
	// This named value is a retained scalar, not an expression input.
	// The shared argument projection preserves the existing actor and route.
	return storySensorCommand{Role: 1, Registry: blightedChaliceShrine,
		Name: "sq_kingpin_boss__knight", Family: 2,
		ActorArguments: []ActorRouteArgument{{Name: malokBossPhaseName,
			Values: [4]float32{float32(phase)}}}}, nil
}

// Population counts are finite encounter policy, not counts inferred from
// candidate arrays. Objective selectors and attachment rows are independent
// native ordinals. Wormway row4 selects the lower floor (selector6); row5
// supplies the upper firing areas (selector7). Wave2 uses the authored broader
// row6 (selector8): exact-earned native comparisons produced visible elite
// movement, both real kills and the second and third Husk deposits. Wave3's
// original Knight kill remains history; its fresh count2 comparison earned two
// additional native deaths before the third deposit. This is reconstructed
// movement policy, not a recovered retail stage schedule or a collision bound.
// See captures/rpcs3/analysis/20261010-chalice-upper-route-diagnostic/native-husk2.
// The separate wave3 proof is under
// captures/rpcs3/analysis/20261010-chalice-upper1-route-diagnostic/native-husk3.
const (
	blightedChaliceArenaSelector   int32 = 8
	blightedChaliceArenaAttachment int32 = 6
)

var blightedChaliceEncounters = map[string]missionEncounter{
	"chalice-introduction": {14, blightedChalicePits, "obj_taken", []missionEncounterGroup{
		{"sq_polyp_taken[0]", 1, 0, []int16{3}},
		{"sq_polyp_taken[1]", 1, 0, []int16{3}},
	}},
	"chalice-hive-1": {14, blightedChalicePits, "obj_wormway", []missionEncounterGroup{
		{"sq_thrall[0]", 6, 4, []int16{4}},
		{"sq_floor_thrall[0]", 6, 4, []int16{4}},
	}},
	"chalice-hive-2": {14, blightedChalicePits, "obj_wormway", []missionEncounterGroup{
		{"sq_thrall[1]", 6, 4, []int16{4}},
		{"sq_floor_thrall[1]", 6, 4, []int16{4}},
		{"sq_upper_anchor[0]", blightedChaliceArenaSelector, blightedChaliceArenaAttachment, []int16{2}},
	}},
	"chalice-hive-3": {14, blightedChalicePits, "obj_wormway", []missionEncounterGroup{
		{"sq_thrall[2]", 6, 4, []int16{4}},
		{"sq_floor_thrall[2]", 6, 4, []int16{4}},
		{"sq_upper_anchor[1]", blightedChaliceArenaSelector, blightedChaliceArenaAttachment, []int16{2}},
	}},
	"chalice-wormway": {5, blightedChaliceLower, "obj_lowercitadel", []missionEncounterGroup{
		{"sq_taken[0]", 3, 0, []int16{4}},
		{"sq_taken[1]", 4, 1, []int16{3, 1}},
		{"sq_taken[2]", 6, 2, []int16{3}},
		{"sq_taken[3]", 5, 3, []int16{1, 3}},
	}},
	"chalice-wisdom": {13, blightedChaliceWisdom, "obj_wisdom", []missionEncounterGroup{
		{"sq_entrance_anchor", 4, 1, []int16{3}},
		{"sq_center", 5, 3, []int16{4}},
		{"sq_reactor_necromancer[0]", 15, 14, []int16{1}},
		{"sq_reactor_shadow_thrall[0]", 13, 12, []int16{4}},
	}},
	"chalice-acolytes": {9, blightedChaliceShrine, "obj_reactor", []missionEncounterGroup{
		{"sq_worshipers", 22, 17, []int16{6}},
	}},
}

// Binding aliases describe controller roles. The native floor/upper candidate
// groups contain alternatives; they do not establish a fixed Knight/Wizard
// subtype for every member.
var blightedChaliceSquadBindings = map[string]string{
	"sq_polyp_taken[0]":  "opening-taken-left",
	"sq_polyp_taken[1]":  "opening-taken-right",
	"sq_thrall[0]":       "hive-thrall-1",
	"sq_floor_thrall[0]": "hive-floor-1",
	"sq_thrall[1]":       "hive-thrall-2",
	"sq_floor_thrall[1]": "hive-floor-2",
	"sq_upper_anchor[0]": "hive-upper-2",
	"sq_thrall[2]":       "hive-thrall-3",
	"sq_floor_thrall[2]": "hive-floor-3",
	"sq_upper_anchor[1]": "hive-upper-3",
	"sq_worshipers":      "shrine-worshipers",
}

func blightedChaliceBossPopulation(introduction, restart bool) ([]storySensorCommand, error) {
	mapBubble, registry := int32(9), blightedChaliceShrine
	squad, actor := "sq_kingpin_boss", "sq_kingpin_boss__knight"
	selector, attachment := int32(22), int32(17)
	if introduction {
		mapBubble, registry = 14, blightedChalicePits
		squad, actor = "sq_boss", "sq_boss__knight"
		selector, attachment = 3, 2 // Native boss_summon policy.
	}
	scene, err := destinationPackageScene("blighted-chalice", mapBubble*8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("blighted-chalice", scene, registry, squad)
	if err != nil {
		return nil, err
	}
	sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", registry), squad, 1)
	if err != nil {
		return nil, err
	}
	objective := "obj_reactor"
	if introduction {
		objective = "obj_wormway"
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: registry, Name: squad, Objective: objective, Members: members,
		Selector: selector, Attachment: attachment,
		FixedActors: []missionFixedActorDefinition{{
			Name: actor, SquadIndex: sensor.Index, MemberNameHash: 0xa9226ab6,
			State: ActorSensorState{Enabled: true, Route: &ActorRouteState{
				Reference: nullSensorReference(), Operation: -1,
				Arguments: []ActorRouteArgument{{Name: malokBossPhaseName}},
			}},
		}},
	}, []int16{0}, restart)
}

// The three miasma sectors use separate authored attachment policies. Each
// refresh replaces the current cohort, avoiding an unbounded accumulation
// when a large hit crosses multiple health intervals.
func blightedChaliceMiasmaEncounters(phase malokAttackPhase) []missionEncounter {
	encounters := make([]missionEncounter, 0, 3)
	for sector := 0; sector < 3; sector++ {
		groups := []missionEncounterGroup{{fmt.Sprintf("pf_miasma.sq_bouncers[%d]", sector), int32(sector + 2), int32(sector), []int16{2}}}
		if phase >= malokFireBreathPhase {
			groups = append(groups, missionEncounterGroup{fmt.Sprintf("pf_miasma.sq_polyp_stage2[%d]", sector), int32(sector + 5), int32(sector + 3), []int16{2}})
		}
		if phase >= malokFinalPhase {
			groups = append(groups, missionEncounterGroup{fmt.Sprintf("pf_miasma.sq_polyp_stage3[%d]", sector), int32(sector + 5), int32(sector + 3), []int16{2}})
		}
		encounters = append(encounters, missionEncounter{9, blightedChaliceShrine, "pf_miasma.obj_blights", groups})
	}
	return encounters
}
