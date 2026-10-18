package bap

import "fmt"

type willOfCrotaPopulation struct {
	MapBubble            int32
	Registry             uint32
	Name, Objective      string
	Selector, Attachment int32
	Counts               []int16
}

// Member categories come from the independent candidate catalog. These finite
// population counts/subwaves are reconstructed policy, never candidate-array
// lengths. Selectors and attachment rows are separately authored AI addresses.
var willOfCrotaPopulations = map[string][]willOfCrotaPopulation{
	"indoor_initial": {
		{9, willTerrestrial, "sq_fallen_initial01", "obj_fallen_trash", 10, 8, []int16{2, 2}},
		{9, willTerrestrial, "sq_fallen_initial02", "obj_fallen_trash", 18, 14, []int16{2, 2, 2}},
		{9, willTerrestrial, "sq_fallen_initial03", "obj_fallen_trash", 19, 15, []int16{2, 2}},
		{9, willTerrestrial, "sq_fallen_shanks", "obj_fallen_trash", 10, 8, []int16{4}},
	},
	"indoor_hive": {
		{9, willTerrestrial, "sq_hive_trash00", "obj_fallen_trash", 7, 6, []int16{2}},
		{9, willTerrestrial, "sq_hive_trash01", "obj_fallen_trash", 7, 6, []int16{2}},
		{9, willTerrestrial, "sq_hive_trash04", "obj_fallen_trash", 10, 8, []int16{8}},
		{9, willTerrestrial, "sq_hive_trash05", "obj_fallen_trash", 18, 14, []int16{8}},
	},
	"indoor_final": {
		{9, willTerrestrial, "sq_fallen_captain02", "obj_fallen_trash", 12, 9, []int16{1}},
		{9, willTerrestrial, "sq_fallen_stealth", "obj_fallen_trash", 18, 14, []int16{3}},
		{9, willTerrestrial, "sq_hive_trash06", "obj_fallen_trash", 19, 15, []int16{8}},
	},
	"outdoor_initial": {
		{9, willTerrestrial, "sq_phase02_initial01", "obj_phase2_new", 13, 10, []int16{2, 3, 1}},
		{9, willTerrestrial, "sq_phase02_initial02", "obj_phase2_new", 14, 11, []int16{2, 3, 1}},
		{9, willTerrestrial, "sq_fallen_sniper01", "obj_phase2_new", 2, 0, []int16{1}},
		{9, willTerrestrial, "sq_fallen_sniper02", "obj_phase2_new", 3, 1, []int16{1}},
	},
	"outdoor_reinforcements": {
		{9, willTerrestrial, "sq_phase02_reinforce01", "obj_phase2_new", 17, 14, []int16{3}},
		{9, willTerrestrial, "sq_phase02_reinforce01_1", "obj_phase2_new", 17, 14, []int16{3}},
		{9, willTerrestrial, "sq_phase02_reinforce02", "obj_phase2_new", 18, 15, []int16{3}},
		{9, willTerrestrial, "sq_phase02_reinforce02_1", "obj_phase2_new", 18, 15, []int16{3}},
	},
	"outdoor_baron": {{9, willTerrestrial, "sq_objective_endsquad", "obj_objective_fallen", 17, 12, []int16{1}}},
	"pursuit": {
		{10, willJovian, "sq_ground_reinforce", "obj_witch_intro", 8, 4, []int16{8, 2}},
	},
	"pursuit_hillside": {
		{10, willJovian, "sq_hillside_wizards", "obj_witch_intro", 12, 7, []int16{1, 1}},
		{10, willJovian, "sq_hillside_cleavers", "obj_witch_intro", 22, 16, []int16{1, 1, 1}},
		{10, willJovian, "sq_hillside_reinforce", "obj_witch_intro", 23, 17, []int16{8}},
		{10, willJovian, "sq_hillside_hive01", "obj_witch_intro", 8, 4, []int16{1}},
	},
	"omnigul": {
		{10, willJovian, "sq_acolytes1", "obj_witch_battle", 10, 6, []int16{4}},
		{10, willJovian, "sq_bossbattle_melee1", "obj_witch_battle", 5, 2, []int16{4, 2}},
	},
	"omnigul_adds_1": {
		{10, willJovian, "sq_bossbattle_melee2", "obj_witch_battle", 6, 3, []int16{4, 2, 1}},
		{10, willJovian, "sq_bossbattle_boomer2", "obj_witch_battle", 17, 11, []int16{2}},
	},
	"omnigul_adds_2": {
		{10, willJovian, "sq_bossbattle_exploder2", "obj_witch_battle", 12, 7, []int16{4, 2}},
		{10, willJovian, "sq_acolytes2", "obj_witch_battle", 10, 6, []int16{4}},
	},
	"omnigul_adds_3": {
		{10, willJovian, "sq_bossbattle_melee3", "obj_witch_battle", 7, 4, []int16{4, 2}},
		{10, willJovian, "sq_bossbattle_exploder3", "obj_witch_battle", 13, 8, []int16{4, 2}},
	},
}

func willOfCrotaEncounter(name string) ([]storySensorCommand, error) {
	if name == "pursuit_thralls" {
		return willHillsideThrallCommands(true)
	}
	groups, ok := willOfCrotaPopulations[name]
	if !ok {
		return nil, fmt.Errorf("unknown Will of Crota encounter %q", name)
	}
	var commands []storySensorCommand
	for _, group := range groups {
		scene, err := destinationPackageScene("will-of-crota", group.MapBubble*8)
		if err != nil {
			return nil, err
		}
		members, err := missionSquadMembers("will-of-crota", scene, group.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		rows, err := missionSquadCommands(scene, missionSquadDefinition{Registry: group.Registry,
			Name: group.Name, Objective: group.Objective, Selector: group.Selector, Attachment: group.Attachment, Members: members}, group.Counts, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, rows...)
	}
	if name == "pursuit" || name == "omnigul" {
		boss, err := willOmnigulCommands(name == "omnigul")
		if err != nil {
			return nil, err
		}
		commands = append(commands, boss...)
	}
	return commands, nil
}

// These six placed actors join separate zero-demand parent squads. The named
// exploder1..6 routes come from obj_witch_intro; their one-shot activation at
// pt_final_hillside after the first hill is reconstruction policy.
func willHillsideThrallCommands(enabled bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("will-of-crota", 80)
	if err != nil {
		return nil, err
	}
	groups := []struct {
		Name                 string
		Selector, Attachment int32
	}{
		{"sq_hillside_thrall01", 16, 10},
		{"sq_hillside_thrall02", 17, 11},
		{"sq_hillside_thrall03", 18, 12},
		{"sq_hillside_thrall04", 19, 13},
		{"sq_hillside_thrall05", 20, 14},
		{"sq_hillside_thrall06", 21, 15},
	}
	var commands []storySensorCommand
	for _, group := range groups {
		members, err := missionSquadMembers("will-of-crota", scene, willJovian, group.Name)
		if err != nil {
			return nil, err
		}
		squad, err := scene.sensorNamed(fmt.Sprintf("%08x", willJovian), group.Name, 1)
		if err != nil {
			return nil, err
		}
		rows, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: willJovian, Name: group.Name, Objective: "obj_witch_intro",
			Selector: group.Selector, Attachment: group.Attachment, Members: members,
			FixedActors: []missionFixedActorDefinition{{Name: group.Name + "__exploder", SquadIndex: squad.Index,
				MemberNameHash: 0x72c51822, State: ActorSensorState{Enabled: enabled}}},
		}, []int16{0}, enabled)
		if err != nil {
			return nil, err
		}
		commands = append(commands, rows...)
	}
	return commands, nil
}

func willOmnigulActor(final, enabled bool) storySensorCommand {
	name := "sq_bossbattle_boss01__wizard01"
	if final {
		name = "sq_finalboss__boss"
	}
	return storySensorCommand{Role: 1, Registry: willJovian, Name: name, Family: 2, Restart: enabled, State: ActorSensorState{Enabled: enabled}}
}

func willOmnigulCommands(final bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("will-of-crota", 80)
	if err != nil {
		return nil, err
	}
	name, objective, selector, attachment, member := "sq_bossbattle_boss01", "obj_witch_intro", int32(4), int32(2), uint32(0xeff40391)
	if final {
		name, objective, selector, attachment, member = "sq_finalboss", "obj_witch_battle", 1, 0, 0x5cfe4c22
	}
	members, err := missionSquadMembers("will-of-crota", scene, willJovian, name)
	if err != nil {
		return nil, err
	}
	squad, err := scene.sensorNamed(fmt.Sprintf("%08x", willJovian), name, 1)
	if err != nil {
		return nil, err
	}
	actor := willOmnigulActor(final, true)
	commands, err := missionSquadCommands(scene, missionSquadDefinition{
		Registry: willJovian, Name: name, Objective: objective, Selector: selector, Attachment: attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor.Name, SquadIndex: squad.Index, MemberNameHash: member, State: actor.State.(ActorSensorState)}},
	}, []int16{0}, true)
	if err != nil {
		return nil, err
	}
	return append([]storySensorCommand{willOmnigulActor(!final, false)}, commands...), nil
}
