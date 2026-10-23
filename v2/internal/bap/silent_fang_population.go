package bap

import "fmt"

type silentFangEncounter struct {
	ID string
	missionEncounter
}

// Quantities and the finite wave order are reconstructed mission policy. Every
// selected member category and AI selector/attachment pair is source-backed;
// a candidate list is never treated as a simultaneous population.
var silentFangEncounters = []silentFangEncounter{
	{"breach", missionEncounter{3, silentFangBreach, "main_objective", []missionEncounterGroup{
		{"sq_intro_bridge", 1, 0, []int16{1}},
		{"sq_bridge_fb", 2, 2, []int16{1}},
		{"sq_bridge_snipe_a", 5, 4, []int16{1}},
		{"sq_bridge_snipe_b", 6, 5, []int16{1}},
		{"sq_corridor_a", 12, 11, []int16{1}},
		{"sq_corridor_b", 13, 12, []int16{1}},
		{"sq_corridor_c", 14, 13, []int16{1}},
		{"sq_bridge_mid", 3, 1, []int16{1}},
		{"sq_bridge_snipe_end", 4, 3, []int16{1}},
	}}},
	{"captain", missionEncounter{14, silentFangHighway, "main_objective", []missionEncounterGroup{
		{"captain_squad", 1, 0, []int16{1}},
		{"dreg_squads[0]", 1, 0, []int16{1}},
		{"dreg_squads[1]", 1, 0, []int16{1}},
	}}},
	{"wave-1", missionEncounter{14, silentFangHighway, "enc_fa_drop_a._objective", []missionEncounterGroup{
		{"enc_fa_drop_a._squad[0]", 1, 1, []int16{1}},
		{"enc_fa_drop_a._squad[1]", 2, 0, []int16{1}},
		{"enc_fa_drop_a._squad[2]", 3, 2, []int16{1}},
		{"enc_fa_drop_a._squad[3]", 4, 3, []int16{1, 1}},
	}}},
	{"wave-2", missionEncounter{14, silentFangHighway, "enc_fa_drop_b._objective", []missionEncounterGroup{
		{"enc_fa_drop_b._squad[0]", 1, 0, []int16{1, 1}},
		{"enc_fa_drop_b._squad[1]", 2, 1, []int16{1}},
		{"enc_fa_drop_b._squad[2]", 3, 2, []int16{1}},
	}}},
	{"wave-3", missionEncounter{14, silentFangHighway, "enc_fa_drop_c._objective", []missionEncounterGroup{
		{"enc_fa_drop_c._squad[0]", 1, 0, []int16{1, 1}},
		{"enc_fa_drop_c._squad[1]", 2, 1, []int16{1}},
		{"enc_fa_drop_c._squad[2]", 4, 2, []int16{1}},
	}}},
}

func silentFangPopulation(id string, snapshot map[string]any, retain ...bool) ([]storySensorCommand, error) {
	var selected *silentFangEncounter
	for i := range silentFangEncounters {
		if silentFangEncounters[i].ID == id {
			selected = &silentFangEncounters[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Silent Fang encounter %q", id)
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range selected.Groups {
		one := selected.missionEncounter
		one.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("the-silent-fang", one, cleared[group.Name] == true)
		if err != nil {
			return nil, err
		}
		for index := range batch {
			if cleared[group.Name] == true {
				batch[index].Restart = false
			} else if len(retain) > 0 && retain[0] && batch[index].Family == 1 {
				// Whole-group clears survive observation resets. Surviving native
				// allocations retain their cumulative consumption and seed.
				batch[index].Restart = false
				batch[index].ResumeAllocation = true
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
