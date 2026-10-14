package bap

import "fmt"

type queensRansomEncounter struct {
	ID string
	missionEncounter
}

// Selected category alternatives and selector/attachment rows are source-owned.
// Finite quantities/order are reconstruction, never candidate-array lengths.
var queensRansomEncounters = []queensRansomEncounter{
	{"lower-clear", missionEncounter{12, queensRansomLower, "obj_lower_tower_m09", []missionEncounterGroup{
		{"sq_fallen_entrance", 1, 0, []int16{1}},
		{"sq_fallen_btm01", 1, 0, []int16{1}},
		{"sq_major_vandal_blade", 2, 1, []int16{1}},
		{"sq_vex_btm01", 4, 2, []int16{1, 1}},
		// The source names category0 "hydra". sq_cloud is a separate
		// non-AI template, not the combat encounter. One Hydra and no new
		// Goblin in category1 are explicit finite-population reconstruction.
		{"sq_vex_btm03", 5, 3, []int16{1, 0}},
	}}},
	{"upper-clear", missionEncounter{24, queensRansomTop, "obj_tower_m09", []missionEncounterGroup{
		{"sq_top_front01", 2, 0, []int16{1, 1}},
		{"sq_captain", 3, 1, []int16{1}},
	}}},
	{"servitors", missionEncounter{24, queensRansomTop, "obj_tower_m09", []missionEncounterGroup{
		{"sq_servitor01", 6, 3, []int16{1}},
		{"sq_servitor02", 6, 3, []int16{1}},
	}}},
}

func queensRansomPopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	var selected *missionEncounter
	for i := range queensRansomEncounters {
		if queensRansomEncounters[i].ID == id {
			selected = &queensRansomEncounters[i].missionEncounter
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Queen's Ransom population %q", id)
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range selected.Groups {
		one := *selected
		one.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("queens-ransom", one, cleared[group.Name] == true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func queensRansomSkolas(retire bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("queens-ransom", 192)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("queens-ransom", scene, queensRansomTop, "sq_boss")
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: queensRansomTop, Name: "sq_boss", Objective: "obj_tower_m09",
		Selector: 14, Attachment: 11, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: "sq_boss__ultra_captain", SquadIndex: 20,
			MemberNameHash: 0x2deffd64, State: ActorSensorState{Enabled: !retire}}},
	}, make([]int16, len(members)), true)
}
