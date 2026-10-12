package bap

import "fmt"

const (
	saberCommon        uint32 = 0xf29221f5
	saberScenario      uint32 = 0xcb4a0b0c
	saberWarsat        uint32 = 0x3e36929d
	saberBunker        uint32 = 0x31978f1d
	saberArena         uint32 = 0xd420fc29
	saberBossPhaseName uint32 = 0xed8750e2
)

type fallenSaberPopulation struct {
	MapBubble            int32
	Registry             uint32
	Name, Objective      string
	Selector, Attachment int32
	Counts               []int16
}

// These finite counts are reconstruction policy for the ordinary Fallen
// version. Authored candidate categories and AI addresses are independent;
// neither the alternate Hive/Taken roster nor candidate lengths supply counts.
var fallenSaberPopulations = map[string][]fallenSaberPopulation{
	"warsat_wave_1": {
		{15, saberWarsat, "sq_fallen_warsat_wave1", "obj_hive_shore", 1, 0, []int16{6}},
		{15, saberWarsat, "sq_fallen_warsat_wave1_anchor", "obj_hive_shore", 1, 0, []int16{1}},
	},
	"warsat_wave_2": {
		{15, saberWarsat, "sq_fallen_warsat_wave2", "obj_hive_shore", 2, 1, []int16{6}},
		{15, saberWarsat, "sq_fallen_warsat_wave2_anchor_1", "obj_hive_shore", 2, 1, []int16{2, 1}},
	},
	"warsat_wave_3": {
		{15, saberWarsat, "sq_fallen_warsat_wave3_1", "obj_hive_shore", 3, 2, []int16{4, 2}},
		{15, saberWarsat, "sq_fallen_warsat_wave3_anchor", "obj_hive_shore", 3, 2, []int16{1}},
	},
	"bunker_defense": {
		{16, saberBunker, "sq_mind_a_fodder", "objective_reliquary_mind_a", 1, 0, []int16{6}},
		{16, saberBunker, "sq_mind_a_fallen", "objective_reliquary_mind_a", 2, 1, []int16{6}},
		{16, saberBunker, "sq_mind_a_fallen_1", "objective_reliquary_mind_a", 3, 2, []int16{4, 3}},
		{16, saberBunker, "sq_mind_a_fallen_anchor", "objective_reliquary_mind_a", 2, 1, []int16{1}},
	},
	"arc_hall": {
		{16, saberBunker, "sq_mind_a_arc_hall", "objective_reliquary_mind_a", 17, 16, []int16{4}},
		{16, saberBunker, "sq_mind_a_arc_hall_3", "objective_reliquary_mind_a", 18, 17, []int16{4}},
	},
	"arena_guards": {
		{5, saberArena, "sq_intro_servitor_1", "objective_reliquary_crypt", 4, 3, []int16{1}},
		{5, saberArena, "sq_intro_servitor_2", "objective_reliquary_crypt", 4, 3, []int16{1}},
	},
	"saber": {
		{5, saberArena, "sq_stage1_minigunners", "objective_reliquary_crypt", 4, 3, []int16{4}},
		{5, saberArena, "sq_stage1_minigunners_4", "objective_reliquary_crypt", 4, 3, []int16{4}},
	},
	"boss_phase_1": {
		{5, saberArena, "sq_stage2_exploders", "objective_reliquary_crypt", 4, 3, []int16{4}},
		{5, saberArena, "sq_stage2_exploders_4", "objective_reliquary_crypt", 4, 3, []int16{4}},
	},
	"boss_phase_2": {
		{5, saberArena, "sq_stage3_snipers", "objective_reliquary_crypt", 5, 4, []int16{3}},
		{5, saberArena, "sq_stage3_snipers_3", "objective_reliquary_crypt", 5, 4, []int16{3}},
	},
}

func fallenSaberPopulationCommands(name string) ([]storySensorCommand, error) {
	groups, known := fallenSaberPopulations[name]
	if !known {
		return nil, fmt.Errorf("unknown Fallen SABER population %q", name)
	}
	var commands []storySensorCommand
	for _, group := range groups {
		scene, err := destinationPackageScene("fallen-saber", group.MapBubble*8)
		if err != nil {
			return nil, err
		}
		members, err := missionSquadMembers("fallen-saber", scene, group.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		rows, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: group.Registry, Name: group.Name, Objective: group.Objective,
			Selector: group.Selector, Attachment: group.Attachment, Members: members,
		}, group.Counts, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, rows...)
	}
	return commands, nil
}

func fallenSaberBossCommands(phase int32, create bool) ([]storySensorCommand, error) {
	if phase < 0 || phase > 2 || create && phase != 0 {
		return nil, fmt.Errorf("invalid Fallen SABER boss phase")
	}
	scene, err := destinationPackageScene("fallen-saber", 40)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("fallen-saber", scene, saberArena, "test_squad_anchor")
	if err != nil {
		return nil, err
	}
	definition := missionSquadDefinition{Registry: saberArena, Name: "test_squad_anchor", Objective: "objective_reliquary_crypt",
		Selector: phase + 1, Attachment: phase, Members: members}
	// Selector hashes are lexical boss_stage1/2/3. The squad controls native
	// routing; retained boss_phase independently controls scalar/component state.
	if create {
		definition.FixedActors = []missionFixedActorDefinition{{Name: "test_squad_anchor__ultra", SquadIndex: 55,
			MemberNameHash: 0x357db49d, State: ActorSensorState{Enabled: true, Route: &ActorRouteState{
				Reference: nullSensorReference(), Operation: -1,
				Arguments: []ActorRouteArgument{{Name: saberBossPhaseName}},
			}}}}
	}
	commands, err := missionSquadCommands(scene, definition, []int16{0}, create)
	if err != nil {
		return nil, err
	}
	if !create {
		commands = append(commands, storySensorCommand{Role: 1, Registry: saberArena, Name: "test_squad_anchor__ultra", Family: 2,
			ActorArguments: []ActorRouteArgument{{Name: saberBossPhaseName, Values: [4]float32{float32(phase)}}}})
	}
	return commands, nil
}
