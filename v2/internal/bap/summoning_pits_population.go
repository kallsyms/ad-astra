package bap

type summoningPitsSquad struct {
	Name, Objective      string
	Selector, Attachment int32
	Counts               []int16
}

// Native objective80d4d484 has separate selector and policy row indices. These
// are valid authored routes; assignment/counts are reconstructed strike policy.
var summoningPitsGateWaves = [][]summoningPitsSquad{
	{
		{Name: "sq_wave_left01", Objective: "obj_uppercitadel_objective", Selector: 1, Attachment: 0, Counts: []int16{6}},
		{Name: "sq_wave_left_sustain01", Objective: "obj_uppercitadel_objective", Selector: 2, Attachment: 1, Counts: []int16{2}},
	},
	{
		{Name: "sq_wave_right01", Objective: "obj_uppercitadel_objective", Selector: 3, Attachment: 2, Counts: []int16{6}},
		{Name: "sq_wave_right_sustain01", Objective: "obj_uppercitadel_objective", Selector: 4, Attachment: 3, Counts: []int16{3, 2}},
	},
	{
		{Name: "sq_wave_left03", Objective: "obj_uppercitadel_objective", Selector: 1, Attachment: 0, Counts: []int16{6}},
		{Name: "sq_wave_right03", Objective: "obj_uppercitadel_objective", Selector: 3, Attachment: 2, Counts: []int16{4}},
		{Name: "sq_wave_rear03", Objective: "obj_uppercitadel_objective", Selector: 9, Attachment: 7, Counts: []int16{2, 2, 2}},
		{Name: "sq_wave_boss", Objective: "obj_uppercitadel_objective", Selector: 11, Attachment: 9, Counts: []int16{2, 1}},
	},
}

var summoningPitsBossGuards = []summoningPitsSquad{
	{Name: "sq_bossbattle_hive01", Objective: "obj_bossbattle_hive", Selector: 2, Attachment: 1, Counts: []int16{4}},
	{Name: "sq_bossbattle_hive02", Objective: "obj_bossbattle_hive", Selector: 3, Attachment: 2, Counts: []int16{4}},
	{Name: "sq_bossbattle_snipers01", Objective: "obj_bossbattle_hive", Selector: 4, Attachment: 3, Counts: []int16{1, 2}},
	{Name: "sq_bossbattle_snipers02", Objective: "obj_bossbattle_hive", Selector: 5, Attachment: 4, Counts: []int16{2}},
	{Name: "sq_bossbattle_snipers03", Objective: "obj_bossbattle_hive", Selector: 6, Attachment: 5, Counts: []int16{2, 1}},
}

func summoningPitsPopulation(index int32, registry uint32, groups []summoningPitsSquad) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("summoning-pits", index)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, group := range groups {
		members, err := missionSquadMembers("summoning-pits", scene, registry, group.Name)
		if err != nil {
			return nil, err
		}
		part, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: registry, Name: group.Name, Objective: group.Objective, Members: members,
			Selector: group.Selector, Attachment: group.Attachment,
		}, group.Counts, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, part...)
	}
	return commands, nil
}

func summoningPitsBoss() ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("summoning-pits", 112)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("summoning-pits", scene, summoningPitsArena, "sq_bossbattle_boss01")
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: summoningPitsArena, Name: "sq_bossbattle_boss01", Objective: "obj_bossbattle_hive",
		// Selector1 is FNV1("default_bossbattle_boss01") in80d4d581; row0.
		Selector: 1, Attachment: 0, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: "sq_bossbattle_boss01__ogre", SquadIndex: 4,
			MemberNameHash: 0xce573cc0, State: ActorSensorState{Enabled: true}}},
	}, []int16{0}, true)
}

// Returning after a map unload reconstructs only unfinished cohorts of the
// current wave. A fully cleared cohort keeps zero demand; completed waves
// cannot repopulate from stale retained constructor state.
func summoningPitsRestoreGate(wave int, snapshot map[string]any) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("summoning-pits", 96)
	if err != nil {
		return nil, err
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for number, groups := range summoningPitsGateWaves {
		for _, group := range groups {
			members, err := missionSquadMembers("summoning-pits", scene, summoningPitsGate, group.Name)
			if err != nil {
				return nil, err
			}
			counts := make([]int16, len(members))
			restart := number == wave && cleared[group.Name] != true
			if restart {
				copy(counts, group.Counts)
			}
			batch, err := missionSquadCommands(scene, missionSquadDefinition{
				Registry: summoningPitsGate, Name: group.Name, Objective: group.Objective,
				Selector: group.Selector, Attachment: group.Attachment, Members: members,
			}, counts, restart)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	}
	commands = append(commands, summoningPitsObject(summoningPitsGate, "pf_i_door_placement._object", false))
	return commands, nil
}
