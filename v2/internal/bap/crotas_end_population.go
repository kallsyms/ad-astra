package bap

import "fmt"

// Raid populations keep authored routing separate from reconstructed counts.
// Selector is a hash-table slot; Attachment is an AI policy row. They are not
// interchangeable, even when a particular objective happens to align them.
type raidPopulation struct {
	Name                 string
	Count                int16
	Objective            int16
	Selector, Attachment int32
}

type indexedRaidPopulation struct {
	Index int
	raidPopulation
}

func raidPopulationCommands(registry uint32, groups ...raidPopulation) []storySensorCommand {
	commands := make([]storySensorCommand, 0, len(groups))
	for _, group := range groups {
		state := SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{group.Count})}
		if group.Count > 0 {
			state.AIObjective = resourcePointer(SensorReference{registry, 3, group.Objective})
			state.Unknown68 = resourcePointer(group.Selector)
			state.ObjectiveAttachment = resourcePointer(group.Attachment)
		}
		// A zero quota stops replenishment but does not retire existing actors
		// in native0020d1dc. A fresh generation with reset mode0 also runs
		// 0024808c, disposing and detaching the previous cohort. Publication
		// receipts retain this generation across retries of the same command.
		commands = append(commands, storySensorCommand{Role: 1, Registry: registry,
			Name: group.Name, Family: 1, Restart: true, State: state})
	}
	return commands
}

// The far objective's named rows are recovered from 8108e291. Quotas and
// wave boundaries are reconstructed server policy, following the original
// raid's progression from infantry to Wizards and finally the two Ogres.
var crotasEndBridgeDefense = [][]raidPopulation{
	{
		{"sq_far_left_aco[0]", 3, 6, 8, 7},
		{"sq_far_left_thrall[0]", 3, 6, 11, 10},
		{"sq_far_left_knight[0]", 1, 6, 9, 8},
		{"sq_far_right_aco[0]", 3, 6, 4, 3},
		{"sq_far_right_thrall[0]", 3, 6, 6, 5},
		{"sq_far_right_knight[0]", 1, 6, 5, 4},
	},
	{
		{"sq_far_left_wizard", 1, 6, 10, 9},
		{"sq_far_right_wizard", 1, 6, 7, 6},
	},
	{
		{"sq_boss_left", 1, 6, 2, 1},
		{"sq_boss_right", 1, 6, 3, 2},
	},
}

func crotasEndBridgePopulation(name string) ([]storySensorCommand, bool) {
	if name == "bridge-swordbearer" {
		return raidPopulationCommands(crotasEndBridgeRegistry, raidPopulation{"sq_red_knight", 1, 7, 2, 1}), true
	}
	if name == "bridge-swordbearer-cleared" {
		return raidPopulationCommands(crotasEndBridgeRegistry, raidPopulation{Name: "sq_red_knight"}), true
	}
	for index := range 3 {
		squad := fmt.Sprintf("sq_blue_knight[%d]", index)
		if name == fmt.Sprintf("bridge-gatekeeper-%d", index) {
			return raidPopulationCommands(crotasEndBridgeRegistry, raidPopulation{squad, 1, 6, 1, 0}), true
		}
		if name == fmt.Sprintf("bridge-gatekeeper-cleared-%d", index) {
			return raidPopulationCommands(crotasEndBridgeRegistry, raidPopulation{Name: squad}), true
		}
	}
	for wave, groups := range crotasEndBridgeDefense {
		if name == fmt.Sprintf("bridge-defense-%d", wave) {
			commands := raidPopulationCommands(crotasEndBridgeRegistry, groups...)
			if wave == 0 {
				// Once everyone has crossed, the near-side assault is over.
				commands = append(commands, raidPopulationCommands(crotasEndBridgeRegistry,
					raidPopulation{Name: "sq_red_knight"},
					raidPopulation{Name: "sq_near_lower_aco[0]"}, raidPopulation{Name: "sq_near_lower_aco[1]"},
					raidPopulation{Name: "sq_near_lower_thrall[0]"}, raidPopulation{Name: "sq_near_lower_thrall[1]"})...)
			}
			return commands, true
		}
		for offset, group := range groups {
			indices := [][]int{{31, 33, 35, 38, 40, 42}, {37, 44}, {51, 53}}
			if name == fmt.Sprintf("bridge-cleared-%d", indices[wave][offset]) {
				return raidPopulationCommands(crotasEndBridgeRegistry, raidPopulation{Name: group.Name}), true
			}
		}
	}
	return nil, false
}
