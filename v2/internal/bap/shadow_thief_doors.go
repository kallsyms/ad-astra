package bap

import "slices"

// These phase wrappers allocate distinct controller entities at the same
// transform and bind the same named map device. One stable controller owns
// each physical gate; aliases cannot publish competing close commands.
// The raw placement and native owner proof is retained in
// captures/rpcs3/analysis/20261010-shadow-depot-overlap/native-and-placement-v2.json.
type shadowPhysicalGate struct {
	Name       string
	Controller string
	Aliases    []string
}

var shadowPhysicalGates = []shadowPhysicalGate{
	{
		Name:       "bay-exit",
		Controller: "phase_moonbay_tank.bay_exit_door_object",
		Aliases: []string{
			"phase_moonbay_pretank.bay_exit_door_object",
			"phase_moonbay_tank.bay_exit_door_object",
		},
	},
	{
		Name:       "depot-entrance",
		Controller: "phase_moonbay_chase.depot_entrance_door_object",
		Aliases: []string{
			"phase_moonbay_pretank.depot_entrance_door_object",
			"phase_moonbay_chase.depot_entrance_door_object",
			"phase_moonbay_boss.depot_entrance_door_object",
		},
	},
	{
		Name:       "bay-entrance",
		Controller: "phase_moonbay_pretank.bay_entrance_door_object",
		Aliases: []string{
			"phase_moonbay_pretank.bay_entrance_door_object",
			"phase_moonbay_tank.bay_entrance_door_object",
		},
	},
}

func shadowPhysicalGateController(name string) string {
	for _, gate := range shadowPhysicalGates {
		if slices.Contains(gate.Aliases, name) {
			return gate.Controller
		}
	}
	return name
}

func shadowDoorInitiallyEnabled(name string) bool {
	return shadowPhysicalGateController(name) == name
}
