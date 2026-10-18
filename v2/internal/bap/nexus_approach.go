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
	// Admitted only after the three required Servitors. Source categories and
	// available routes are authored. Assignment and guide-sized finite demand
	// are reconstruction; candidate-array lengths never supply a quota.
	"nexus_engineering_clear": {
		{nexusUpperRegistry, "sq_floor2_fallen01", "obj_engineering_strike", 2, 0, []int16{4}},
		{nexusUpperRegistry, "sq_floor2_fallen02", "obj_engineering_strike", 5, 3, []int16{1}},
		{nexusUpperRegistry, "sq_floor2_fallen03", "obj_engineering_strike", 6, 4, []int16{1}},
		{nexusUpperRegistry, "sq_floor2_fallen04", "obj_engineering_strike", 6, 4, []int16{1}},
		{nexusUpperRegistry, "sq_floor2_fallen05", "obj_engineering_strike", 5, 3, []int16{3}},
	},
	"nexus_guards": {
		{nexusEntranceRegistry, "sq_ruins_ledge01", "obj_ruins_strike_entrance", 1, 0, []int16{1}},
		{nexusEntranceRegistry, "sq_ruins_ledge02", "obj_ruins_strike_entrance", 1, 0, []int16{1}},
		{nexusEntranceRegistry, "sq_ruins_ledge03", "obj_ruins_strike_entrance", 1, 0, []int16{1}},
		{nexusEntranceRegistry, "sq_ruins_ledge04", "obj_ruins_strike_entrance", 1, 0, []int16{1}},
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

func nexusApproachCommands(scene packageSceneDefinition, effect string, snapshot map[string]any, retire bool) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	cleared, _ := snapshot["clearedApproachGroups"].(map[string]any)
	for _, group := range nexusApproachGroups[effect] {
		members, err := missionSquadMembers("nexus", scene, group.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		counts := group.Counts
		if retire || cleared["optional:"+group.Name] == true {
			counts = make([]int16, len(counts))
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: group.Registry, Name: group.Name, Objective: group.Objective,
			Selector: group.Selector, Attachment: group.Attachment, Members: members,
		}, counts, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
