package bap

// Population counts are preservation policy: the installed categories and AI
// routes determine what/where, the retail guide specifies three final Wizards.
// Ambient ascent cohorts are finite and never gate the chest or mission reward.
var shadowCallGroups = []missionEncounterGroup{
	{Name: "sq_taken_thrall00", Selector: 1, Attachment: 0, Counts: []int16{3}},
	{Name: "sq_taken00", Selector: 2, Attachment: 1, Counts: []int16{3}},
	{Name: "sq_taken01", Selector: 3, Attachment: 2, Counts: []int16{3}},
	{Name: "sq_taken_wizard00", Selector: 4, Attachment: 3, Counts: []int16{1}},
	{Name: "sq_hive_wizard01", Selector: 5, Attachment: 4, Counts: []int16{1}},
	{Name: "sq_taken_wizard01", Selector: 6, Attachment: 5, Counts: []int16{1}},
	{Name: "sq_taken_wizard02", Selector: 7, Attachment: 6, Counts: []int16{1}},
	{Name: "sq_hive_major_wizard_boss", Selector: 15, Attachment: 14, Counts: []int16{3}},
}

func shadowCallPopulation(state map[string]any, finished bool) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	squads, _ := state["squads"].(map[string]any)
	for _, group := range shadowCallGroups {
		id := group.Name
		boss := group.Name == "sq_hive_major_wizard_boss"
		if boss {
			id = "wizards"
		}
		observed, _ := squads[id].(map[string]any)
		retire := finished || observed["cleared"] == true || boss && state["phase"] != "wizards"
		batch, err := missionEncounterCommands("shadow-call", missionEncounter{MapBubble: 1, Registry: shadowCallSpire, Objective: "helium_ai_objective", Groups: []missionEncounterGroup{group}}, retire)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	commands = append(commands, storySensorCommand{Role: 1, Registry: shadowCallSpire, Name: "chest_object", Family: 4,
		State: ObjectInitialState{Enabled: !finished && state["phase"] == "ascent"}})
	return commands, nil
}
