package bap

import "fmt"

type indexedRaidPopulation struct {
	Index int
	missionPopulation
}

// The far objective's named rows are recovered from 8108e291. Quotas and
// wave boundaries are reconstructed server policy, following the original
// raid's progression from infantry to Wizards and finally the two Ogres.
var crotasEndBridgeDefense = [][]missionPopulation{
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
		return missionPopulationCommands(crotasEndBridgeRegistry, missionPopulation{"sq_red_knight", 1, 7, 2, 1}), true
	}
	if name == "bridge-swordbearer-cleared" {
		return missionPopulationCommands(crotasEndBridgeRegistry, missionPopulation{Name: "sq_red_knight"}), true
	}
	for index := range 3 {
		squad := fmt.Sprintf("sq_blue_knight[%d]", index)
		if name == fmt.Sprintf("bridge-gatekeeper-%d", index) {
			return missionPopulationCommands(crotasEndBridgeRegistry, missionPopulation{squad, 1, 6, 1, 0}), true
		}
		if name == fmt.Sprintf("bridge-gatekeeper-cleared-%d", index) {
			return missionPopulationCommands(crotasEndBridgeRegistry, missionPopulation{Name: squad}), true
		}
	}
	for wave, groups := range crotasEndBridgeDefense {
		if name == fmt.Sprintf("bridge-defense-%d", wave) {
			commands := missionPopulationCommands(crotasEndBridgeRegistry, groups...)
			if wave == 0 {
				// Once everyone has crossed, the near-side assault is over.
				commands = append(commands, missionPopulationCommands(crotasEndBridgeRegistry,
					missionPopulation{Name: "sq_red_knight"},
					missionPopulation{Name: "sq_near_lower_aco[0]"}, missionPopulation{Name: "sq_near_lower_aco[1]"},
					missionPopulation{Name: "sq_near_lower_thrall[0]"}, missionPopulation{Name: "sq_near_lower_thrall[1]"})...)
			}
			return commands, true
		}
		for offset, group := range groups {
			indices := [][]int{{31, 33, 35, 38, 40, 42}, {37, 44}, {51, 53}}
			if name == fmt.Sprintf("bridge-cleared-%d", indices[wave][offset]) {
				return missionPopulationCommands(crotasEndBridgeRegistry, missionPopulation{Name: group.Name}), true
			}
		}
	}
	return nil, false
}
