package bap

import (
	"sort"
)

// The fixed intake reconstruction drives every candidate/control unchanged.
// These finite vectors are not an independently measured retail census.
var scourgeAVQuotas = []map[string][]int{
	{"sq_den_entrance": {1, 1}, "sq_dock01": {1, 1}, "sq_dock_anchor": {1, 1}},
	{"sq_bridge01": {1}, "sq_bridge02": {1, 1}, "sq_bay01": {1}, "sq_bay_captain": {1}, "sq_bay_vandals": {1}},
	{"sq_equipment01": {1, 1}, "sq_hall_dregs": {1}, "sq_hall_vandals": {1}, "sq_control_anchor": {1}, "sq_control_servitor": {1}},
}

func scourgeAVClear(trial *earnedCheckpointTrial, index int) {
	names := make([]string, 0, len(scourgeAVQuotas[index]))
	for name := range scourgeAVQuotas[index] {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		quota := scourgeAVQuotas[index][name]
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"quota": quota, "consumedByTemplate": quota})
	}
}
