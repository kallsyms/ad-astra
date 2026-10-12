package bap

import (
	"fmt"
	"maps"
	"slices"
)

// Routes select native AI policy rows. Counts and the timing of these ordinary
// Cabal cohorts reconstruct normal-mode policy, independently of alternatives.
var cerberusEncounters = map[string]missionEncounter{
	"iron-line": {9, cerberusIronLine, "obj_gatehouse_cabal", []missionEncounterGroup{
		{"sq_cave_entry_left_support1", 1, 0, []int16{3, 1}},
		{"sq_cave_entry_left_anchor", 2, 1, []int16{1}},
		{"sq_cave_entry_center_support1", 3, 2, []int16{3, 1}},
		{"sq_cave_entry_center_anchor", 5, 4, []int16{1}},
		{"sq_cave_platform_center_support1", 6, 5, []int16{3, 1}},
		{"sq_cave_platform_center_support2", 6, 5, []int16{3}},
		{"sq_cave_platform_center_anchor", 7, 6, []int16{1}},
		{"sq_cave_platform_left_support1", 8, 7, []int16{3}},
		{"sq_cave_platform_left_anchor", 8, 7, []int16{1}},
		{"sq_cave_exit_support1", 9, 8, []int16{3, 1}},
		{"sq_cave_exit_support2", 9, 8, []int16{3}},
		{"sq_cave_exit_center_anchor", 10, 9, []int16{1}},
		{"sq_cave_exit_back_support1", 11, 10, []int16{3, 1}},
		{"sq_cave_exit_back_anchor", 11, 10, []int16{1}},
	}},
	"first-guard": {10, cerberusTrenchworks, "obj_gatehouse_outer", []missionEncounterGroup{
		{"sq_garage_anchor", 1, 0, []int16{1}},
		{"sq_garage_support1", 2, 1, []int16{3, 1}},
		{"sq_outpost_outer_support1", 4, 3, []int16{3, 1, 1, 1}},
		{"sq_outpost_outer_support2", 5, 4, []int16{3, 1}},
		{"sq_outpost_outer_support3", 6, 5, []int16{3, 1, 1}},
		{"sq_outpost_center_anchor", 7, 6, []int16{1}},
		{"sq_outpost_center_support1", 8, 7, []int16{3}},
		{"sq_outpost_platform_anchor", 9, 8, []int16{1}},
		{"sq_outpost_platform_support1", 10, 9, []int16{3, 1, 1}},
	}},
	"remaining-guards": {10, cerberusTrenchworks, "obj_gatehouse_outer", []missionEncounterGroup{
		{"sq_outpost_drop_anchor2", 12, 11, []int16{1}},
		{"sq_outpost_drop_support1", 13, 12, []int16{3, 1}},
		{"sq_outpost_drop_support2", 14, 13, []int16{3}},
		{"sq_outpost_push_support1", 17, 16, []int16{3, 1}},
		{"sq_outpost_push_support2", 19, 18, []int16{3, 1}},
	}},
	"goliath": {10, cerberusTrenchworks, "obj_gatehouse_outer", []missionEncounterGroup{
		{"sq_arena_anchor", 21, 20, []int16{1}},
		{"sq_arena_support1", 22, 21, []int16{3, 1}},
		{"sq_arena_support2", 23, 22, []int16{3, 1}},
		{"sq_arena_support3", 24, 23, []int16{3, 1}},
	}},
	"land-tank": {23, cerberusLandTank, "obj_tank_staging", []missionEncounterGroup{
		{"sq_staging_anchor1", 2, 1, []int16{1}},
		{"sq_staging_support1", 3, 2, []int16{3, 1}},
		{"sq_staging_support2", 4, 3, []int16{3, 1}},
		{"sq_staging_support3", 5, 4, []int16{3, 1}},
	}},
	"arena-residents": {23, cerberusLandTank, "obj_tank_repair", []missionEncounterGroup{
		// The contemporary normal strike guide independently describes two
		// Legionaries in the final room before Valus makes his entrance.
		{"sq_repair_resident_anchor1", 1, 0, []int16{2}},
	}},
	"valus": {23, cerberusLandTank, "obj_tank_repair", []missionEncounterGroup{
		{"sq_repair_ultra_support1", 2, 1, []int16{3, 1}},
		{"sq_repair_ultra_support1a", 3, 2, []int16{3, 1}},
	}},
	"valus-reinforcements-1": {23, cerberusLandTank, "obj_tank_repair", []missionEncounterGroup{
		{"sq_repair_ultra_reinf_anchor1", 5, 4, []int16{1}},
		{"sq_repair_ultra_reinf_support1", 6, 5, []int16{3, 1}},
		{"sq_repair_ultra_reinf_support1a", 7, 6, []int16{3, 1}},
		{"sq_repair_ultra_reinf_support2", 8, 7, []int16{3, 1}},
	}},
	"valus-reinforcements-2": {23, cerberusLandTank, "obj_tank_repair", []missionEncounterGroup{
		{"sq_repair_ultra_reinf_support2a", 9, 8, []int16{3, 1}},
		{"sq_repair_ultra_reinf_support3", 10, 9, []int16{3}},
		{"sq_repair_ultra_reinf_support3a", 11, 10, []int16{3}},
		{"sq_repair_ultra_reinf_ammo", 12, 11, []int16{3, 1}},
	}},
}

type cerberusFixedActor struct {
	ID, Squad, Actor, Objective string
	Map                         int32
	Registry                    uint32
	SquadIndex                  int
	Member, Combatant           uint32
	Selector, Attachment        int32
}

// C12 actor+04 carries resolved AI initializer+10, including interface+04
// fallback for Goliath. Candidate placement names and fixed member hashes
// identify separate authored objects.
var cerberusFixedActors = []cerberusFixedActor{
	{"guard-2", "sq_outpost_drop_anchor1", "sq_outpost_drop_anchor1__major_phalanx", "obj_gatehouse_outer", 10, cerberusTrenchworks, 11, 0x8e97cd23, 0x1e17aa92, 11, 10},
	{"guard-3", "sq_outpost_push_anchor2", "sq_outpost_push_anchor2__major_phalanx", "obj_gatehouse_outer", 10, cerberusTrenchworks, 20, 0x8e97cd23, 0x1e17aa90, 18, 17},
	{"goliath", "sq_arena_major", "sq_arena_major__goliath", "obj_gatehouse_outer", 10, cerberusTrenchworks, 24, 0x0bf213eb, 0xddc332db, 20, 19},
	{"valus", "sq_repair_ultra_gladiator", "sq_repair_ultra_gladiator__ultra_gladiator", "obj_tank_repair", 23, cerberusLandTank, 28, 0x4db44a8f, 0xdf116285, 4, 3},
}

func cerberusFixedCommands(actor cerberusFixedActor, enabled, restart bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("cerberus-vae-iii", actor.Map*8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("cerberus-vae-iii", scene, actor.Registry, actor.Squad)
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: actor.Registry, Name: actor.Squad, Objective: actor.Objective,
		Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor.Actor, SquadIndex: actor.SquadIndex,
			MemberNameHash: actor.Member, State: ActorSensorState{Enabled: enabled}}},
	}, []int16{0}, restart)
}

func cerberusRetire(mapBubble int32) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, name := range slices.Sorted(maps.Keys(cerberusEncounters)) {
		encounter := cerberusEncounters[name]
		if encounter.MapBubble != mapBubble {
			continue
		}
		batch, err := missionEncounterCommands("cerberus-vae-iii", encounter, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	for _, actor := range cerberusFixedActors {
		if actor.Map == mapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: actor.Registry,
				Name: actor.Actor, Family: 2, State: ActorSensorState{Enabled: false}})
		}
	}
	return commands, nil
}

func cerberusPopulation(name string) ([]storySensorCommand, error) {
	encounter, ok := cerberusEncounters[name]
	if !ok {
		return nil, fmt.Errorf("unknown Cerberus population %q", name)
	}
	return missionEncounterCommands("cerberus-vae-iii", encounter, false)
}
