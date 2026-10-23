package bap

import "fmt"

type aKellRisingFixedActor struct {
	ID                   string
	Map                  int32
	Registry             uint32
	Squad, Actor         string
	Selector, Attachment int32
	SquadIndex           int
	Member               uint32
}

var aKellRisingFixedActors = []aKellRisingFixedActor{
	{"walker", 1, aKellRisingCoves, "pool_spider_tank_squad", "pool_spider_tank_squad__spider_tank", 2, 1, 3, 0x500bb361},
	{"dock-skolas", 6, aKellRisingDock, "skolas_squad", "skolas_squad__skolas", 1, 0, 10, 0xa52b984e},
	{"den-skolas", 23, aKellRisingDen, "skolas_squad", "skolas_squad__skolas", 1, 0, 1, 0xa52b984e},
}

func aKellRisingFixed(id string, retire bool) ([]storySensorCommand, error) {
	var selected *aKellRisingFixedActor
	for i := range aKellRisingFixedActors {
		if aKellRisingFixedActors[i].ID == id {
			selected = &aKellRisingFixedActors[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown A Kell Rising fixed actor %q", id)
	}
	scene, err := destinationPackageScene("a-kell-rising", selected.Map*8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("a-kell-rising", scene, selected.Registry, selected.Squad)
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: selected.Registry, Name: selected.Squad, Objective: "main_objective",
		Selector: selected.Selector, Attachment: selected.Attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: selected.Actor, SquadIndex: selected.SquadIndex,
			MemberNameHash: selected.Member, State: ActorSensorState{Enabled: !retire}}},
	}, make([]int16, len(members)), true)
}

type aKellRisingEncounterPlan struct {
	ID string
	missionEncounter
}

// One category per selected squad is grounded in all three authored tiers.
// These finite quantities and group ordering are reconstructed. They are not
// candidate-array lengths, personal kill counts or recovered retail timing.
var aKellRisingEncounters = []aKellRisingEncounterPlan{
	// Optional Coves cohorts reuse the normal source categories and AI rows.
	// One actor per group is reconstruction, not a count inferred from Hard video.
	{"coves-tunnel", missionEncounter{1, aKellRisingCoves, "main_objective", []missionEncounterGroup{
		{"tunnel_dreg_squads[0]", 1, 0, []int16{1}},
		{"tunnel_dreg_squads[1]", 1, 0, []int16{1}},
	}}},
	{"pool-support", missionEncounter{1, aKellRisingCoves, "main_objective", []missionEncounterGroup{
		{"pool_wave1_dreg_squads[0]", 3, 2, []int16{1}},
		{"pool_wave1_dreg_squads[1]", 3, 2, []int16{1}},
		{"pool_wave1_dreg_squads[2]", 3, 2, []int16{1}},
		{"pool_wave1_dreg_squads[3]", 3, 2, []int16{1}},
	}}},
	{"pool-after-walker", missionEncounter{1, aKellRisingCoves, "main_objective", []missionEncounterGroup{
		{"pool_wave3_vandal_squads[0]", 5, 4, []int16{1}},
		{"pool_wave3_vandal_squads[1]", 5, 4, []int16{1}},
		{"pool_wave3_vandal_squads[2]", 5, 4, []int16{1}},
		{"pool_wave3_captain_squads[0]", 5, 4, []int16{1}},
		{"pool_wave3_captain_squads[1]", 5, 4, []int16{1}},
	}}},
	{"deck", missionEncounter{1, aKellRisingCoves, "main_objective", []missionEncounterGroup{
		{"deck_servitor_major_squads[0]", 8, 6, []int16{1}},
		{"deck_shank_shock_turret_squads[0]", 9, 7, []int16{1}},
		{"deck_shank_shock_turret_squads[1]", 9, 7, []int16{1}},
	}}},
	{"pursuit", missionEncounter{6, aKellRisingDock, "main_objective", []missionEncounterGroup{
		{"cliff_shank_sniper_squads[0]", 4, 3, []int16{2}},
		{"cliff_dreg_squads[0]", 5, 4, []int16{2}},
		{"cliff_servitor_squads[0]", 6, 5, []int16{1}},
	}}},
	{"summit-clear", missionEncounter{6, aKellRisingDock, "main_objective", []missionEncounterGroup{
		{"summit_vandal_squads[0]", 7, 6, []int16{2}},
		{"summit_captain_major_squads[0]", 7, 6, []int16{1}},
	}}},
	{"den-captains", missionEncounter{23, aKellRisingDen, "main_objective", []missionEncounterGroup{
		{"mesa_captain_spear_squad", 3, 2, []int16{1}},
		{"mesa_dreg_squads[0]", 3, 2, []int16{2}},
	}}},
	{"defense-1", missionEncounter{23, aKellRisingDen, "main_objective", []missionEncounterGroup{
		{"pit_shank_sniper_squads[0]", 4, 3, []int16{2}},
		{"pit_dreg_squads[0]", 5, 4, []int16{2}},
	}}},
	{"defense-2", missionEncounter{23, aKellRisingDen, "main_objective", []missionEncounterGroup{
		{"pit_shank_exploder_squads[0]", 6, 5, []int16{2}},
		{"pit_vandal_stealth_squads[0]", 6, 5, []int16{1}},
	}}},
	{"defense-3", missionEncounter{23, aKellRisingDen, "main_objective", []missionEncounterGroup{
		{"pit_captain_spear_squads[0]", 7, 6, []int16{1}},
		{"pit_servitor_major_squads[0]", 7, 6, []int16{1}},
		{"pit_vandal_major_squads[0]", 7, 6, []int16{2}},
	}}},
}

func aKellRisingCohort(id string, snapshot map[string]any, retain ...bool) ([]storySensorCommand, error) {
	var selected *missionEncounter
	for i := range aKellRisingEncounters {
		if aKellRisingEncounters[i].ID == id {
			selected = &aKellRisingEncounters[i].missionEncounter
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown A Kell Rising cohort %q", id)
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range selected.Groups {
		one := *selected
		one.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("a-kell-rising", one, cleared[group.Name] == true)
		if err != nil {
			return nil, err
		}
		for index := range batch {
			if cleared[group.Name] == true {
				batch[index].Restart = false
			} else if len(retain) > 0 && retain[0] && batch[index].Family == 1 {
				// Whole-group clears are durable; same-life cumulative consumed
				// counts remain meaningful for surviving native allocations.
				batch[index].Restart = false
				batch[index].ResumeAllocation = true
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
