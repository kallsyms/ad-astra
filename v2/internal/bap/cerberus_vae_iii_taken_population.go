package bap

import (
	"fmt"
	"maps"
	"slices"
)

// Quantities and cohort timing are finite reconstruction policy. The objective
// selectors and attachment rows below belong to the com01 resource, whose
// firing-area geometry is preserved in taken-encounter-contracts.json.
var cerberusTakenEncounters = map[string][]missionEncounter{
	"iron-line": {{9, cerberusTakenIronLine, "obj_taken_cave", []missionEncounterGroup{
		{"sq_taken_cave_entrance_front", 3, 2, []int16{3}},
		{"sq_taken_cave_entrance_back", 3, 2, []int16{3}},
		{"sq_taken_cave_platform", 7, 6, []int16{3}},
		{"sq_taken_cave_platform_anchor", 7, 6, []int16{1}},
		{"sq_taken_cave_platform_support", 7, 6, []int16{3}},
		{"sq_taken_cave_bridge_left", 8, 7, []int16{3}},
		{"sq_taken_cave_exit", 17, 16, []int16{1}},
	}}},
	"outpost-wave-1": {{10, cerberusTakenTrenchworks, "obj_outpost_taken", []missionEncounterGroup{
		{"sq_taken_outpost_garage", 2, 1, []int16{1, 3}},
		{"sq_taken_outpost_tower", 3, 2, []int16{2, 2}},
		{"sq_taken_outpost_wave1_platform_major", 4, 3, []int16{1}},
		{"sq_taken_outpost_wave1_platform_support", 4, 3, []int16{2}},
		{"sq_taken_outpost_wave1_fork_right", 8, 7, []int16{3}},
		{"sq_taken_outpost_wave1_fork_left", 9, 8, []int16{3}},
	}}},
	"outpost-wave-2": {{10, cerberusTakenTrenchworks, "obj_outpost_taken", []missionEncounterGroup{
		{"sq_taken_outpost_wave2_behind_major", 7, 6, []int16{1}},
		{"sq_taken_outpost_wave2_behind_support1", 9, 8, []int16{3}},
		{"sq_taken_outpost_wave2_behind_support2", 9, 8, []int16{3}},
		{"sq_taken_outpost_wave2_garage_major", 2, 1, []int16{1}},
		{"sq_taken_outpost_wave2_garage_support1", 8, 7, []int16{2, 2}},
		{"sq_taken_outpost_wave2_garage_support2", 8, 7, []int16{2, 2}},
		{"sq_taken_outpost_wave2_center_major", 3, 2, []int16{1}},
		{"sq_taken_outpost_wave2_center_support", 10, 9, []int16{3}},
	}}},
	"arena-wave-1": {{10, cerberusTakenTrenchworks, "obj_gatehouse_arena_taken", []missionEncounterGroup{
		{"sq_taken_gatehouse_arena_stage1[0]", 5, 4, []int16{3, 2}},
		{"sq_taken_gatehouse_arena_stage1[1]", 8, 7, []int16{3, 2}},
		{"sq_taken_gatehouse_arena_stage1[2]", 6, 5, []int16{3}},
		{"sq_taken_gatehouse_arena_stage1[3]", 7, 6, []int16{4}},
	}}},
	"arena-wave-2": {{10, cerberusTakenTrenchworks, "obj_gatehouse_arena_taken", []missionEncounterGroup{
		{"sq_taken_gatehouse_arena_stage2[0]", 10, 9, []int16{3}},
		{"sq_taken_gatehouse_arena_stage2[1]", 11, 10, []int16{3}},
		{"sq_taken_gatehouse_arena_stage2[2]", 5, 4, []int16{4}},
		{"sq_taken_gatehouse_arena_stage2[3]", 3, 2, []int16{1}},
	}}},
	"arena-wave-3": {{10, cerberusTakenTrenchworks, "obj_gatehouse_arena_taken", []missionEncounterGroup{
		{"sq_taken_gatehouse_arena_stage3[0]", 7, 6, []int16{3}},
		{"sq_taken_gatehouse_arena_stage3[1]", 6, 5, []int16{3}},
		{"sq_taken_gatehouse_arena_stage3[2]", 8, 7, []int16{3}},
		{"sq_taken_gatehouse_arena_stage3[3]", 5, 4, []int16{4}},
	}}},
	"gate-lord": {{10, cerberusTakenTrenchworks, "obj_gatehouse_arena_taken", []missionEncounterGroup{
		{"sq_taken_arena_cliff_center", 1, 0, []int16{3}},
		{"sq_taken_arena_cliff_left", 2, 1, []int16{3}},
		{"sq_taken_arena_cliff_right", 2, 1, []int16{3}},
	}}},
	"land-tank": {{23, cerberusTakenLandTank, "obj_tank_taken_staging", []missionEncounterGroup{
		{"sq_tank_taken_upper", 1, 0, []int16{1}},
		{"sq_tank_taken_middle_right", 2, 1, []int16{3}},
		{"sq_tank_taken_middle_center", 2, 1, []int16{3, 2}},
		{"sq_tank_taken_middle_left", 2, 1, []int16{1, 2}},
		{"sq_tank_taken_middle_back", 2, 1, []int16{1, 2}},
		{"sq_tank_taken_exit", 3, 2, []int16{3, 2}},
	}}},
	"clear-arena": {{23, cerberusTakenLandTank, "obj_tank_repair", []missionEncounterGroup{
		{"sq_tank_taken_bossroom_anchor", 1, 0, []int16{1}},
		{"sq_tank_taken_bossroom_fodder", 1, 0, []int16{5}},
		{"sq_tank_cabal_bossroom_defenders", 1, 0, []int16{3}},
	}}},
}

var cerberusTakenFixedActors = []cerberusFixedActor{
	{"gate-lord", "sq_taken_gatehouse_arena_boss", "sq_taken_gatehouse_arena_boss__taken_gate_lord", "obj_gatehouse_arena_taken", 10,
		cerberusTakenTrenchworks, 101, 0x30c06242, 0x1861f34c, 3, 2},
	{"valus", "sq_repair_ultra_gladiator", "sq_repair_ultra_gladiator__ultra_gladiator", "obj_tank_repair", 23,
		cerberusTakenLandTank, 35, 0x4db44a8f, 0xdf116285, 4, 3},
}

func cerberusTakenPopulations() map[string][]missionEncounter {
	result := make(map[string][]missionEncounter, len(cerberusTakenEncounters)+3)
	for name, encounters := range cerberusTakenEncounters {
		result[name] = encounters
	}
	// The authored final Cabal policy retains its selector table in com01. The
	// controller registry and actor/squad indices are distinct from the original.
	for _, name := range []string{"valus", "valus-reinforcements-1", "valus-reinforcements-2"} {
		encounter := cerberusEncounters[name]
		encounter.Registry = cerberusTakenLandTank
		result[name] = []missionEncounter{encounter}
	}
	return result
}

func cerberusTakenFixedCommands(actor cerberusFixedActor) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene(cerberusTakenCatalog, actor.Map*8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers(cerberusTakenCatalog, scene, actor.Registry, actor.Squad)
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: actor.Registry, Name: actor.Squad, Objective: actor.Objective,
		Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor.Actor, SquadIndex: actor.SquadIndex,
			MemberNameHash: actor.Member, State: ActorSensorState{Enabled: true}}},
	}, []int16{0}, true)
}

func cerberusTakenRetire(mapBubble int32) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	populations := cerberusTakenPopulations()
	for _, name := range slices.Sorted(maps.Keys(populations)) {
		for _, encounter := range populations[name] {
			if encounter.MapBubble != mapBubble {
				continue
			}
			batch, err := missionEncounterCommands(cerberusTakenCatalog, encounter, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	}
	for _, actor := range cerberusTakenFixedActors {
		if actor.Map == mapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: actor.Registry,
				Name: actor.Actor, Family: 2, State: ActorSensorState{Enabled: false}})
		}
	}
	return commands, nil
}

func cerberusTakenPopulation(name string) ([]storySensorCommand, error) {
	encounters, ok := cerberusTakenPopulations()[name]
	if !ok {
		return nil, fmt.Errorf("unknown Taken Cerberus population %q", name)
	}
	var commands []storySensorCommand
	for _, encounter := range encounters {
		batch, err := missionEncounterCommands(cerberusTakenCatalog, encounter, false)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
