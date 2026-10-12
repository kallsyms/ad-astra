package bap

// These optional cohorts reconstruct the guide's Fallen support in N/GEN,
// mixed upper Dig Site fight, Harpies below, and Vex guarding the descent.
// Native categories and AI routes are exact; their counts are server policy.
// None is a substitute for a required Servitor or arena Minotaur.
type nexusApproachGroup struct {
	Registry             uint32
	Name, Objective      string
	Selector, Attachment int32
	Counts               []int16
}

var nexusApproachGroups = map[string][]nexusApproachGroup{
	"nexus_engineering": {
		{nexusRegistry, "engineering_phase.sq_floor1_fallen01", "engineering_phase.obj_engineering_strike_phase", 2, 1, []int16{2, 3}},
		{nexusRegistry, "engineering_phase.sq_floor1_fallen02", "engineering_phase.obj_engineering_strike_phase", 3, 2, []int16{3, 2}},
	},
	"nexus_servitors_2": {
		{nexusRegistry, "engineering_phase.sq_floor1_fallen04", "engineering_phase.obj_engineering_strike_phase", 7, 6, []int16{3, 1, 3, 2}},
	},
	"nexus_dig_site": {
		{0x5de7d8e2, "sq_strike09", "obj_dig_site", 2, 1, []int16{4}},
		{0x5de7d8e2, "sq_strike01", "obj_dig_site", 1, 0, []int16{4}},
		{0x5de7d8e2, "sq_strike05a", "obj_dig_site", 4, 3, []int16{4}},
		{0x5de7d8e2, "sq_strike02", "obj_dig_site", 3, 2, []int16{4}},
		{0x5de7d8e2, "sq_strike04", "obj_dig_site", 5, 4, []int16{2}},
		{0x5de7d8e2, "sq_strike06", "obj_dig_site", 6, 5, []int16{1}},
		{0x5de7d8e2, "sq_strike07", "obj_dig_site", 5, 4, []int16{4}},
	},
}

func nexusApproachCommands(scene packageSceneDefinition, effect string) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, group := range nexusApproachGroups[effect] {
		members, err := missionSquadMembers("nexus", scene, group.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: group.Registry, Name: group.Name, Objective: group.Objective,
			Selector: group.Selector, Attachment: group.Attachment, Members: members,
		}, group.Counts, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
