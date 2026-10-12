package bap

import "fmt"

// Counts are finite reconstruction policy. Native selector slots and policy
// rows are independently recovered from each80800688 objective definition.
func (p undyingMindPolicy) populations() map[string][]missionEncounter {
	lower, upper, boss := p.lower, p.upper, p.boss
	groups := map[string][]missionEncounter{
		"lower-initial": {{13, lower, "obj_lowergarden_portal3", []missionEncounterGroup{
			{"sq_harpy_right", 1, 0, []int16{3}}, {"sq_harpy_left", 1, 0, []int16{3}},
			{"sq_sniper_right", 2, 1, []int16{2}}, {"sq_sniper_left", 2, 1, []int16{2}},
		}}},
		"lower-wave-1": {
			{13, lower, "wave_1_back._objective", []missionEncounterGroup{{"wave_1_back._squad[0]", 1, 0, []int16{1, 4, 2}}}},
			{13, lower, "wave_1_front._objective", []missionEncounterGroup{{"wave_1_front._squad[0]", 1, 0, []int16{4, 2}}}},
			{13, lower, "wave_1_front_1._objective", []missionEncounterGroup{{"wave_1_front_1._squad[0]", 1, 0, []int16{1, 4}}}},
		},
		"lower-wave-2": {
			{13, lower, "wave_2_front._objective", []missionEncounterGroup{{"wave_2_front._squad[0]", 1, 0, []int16{2, 4}}}},
			{13, lower, "wave_2_top._objective", []missionEncounterGroup{{"wave_2_top._squad[0]", 1, 0, []int16{2}}}},
			{13, lower, "wave_2_top_1._objective", []missionEncounterGroup{{"wave_2_top_1._squad[0]", 1, 0, []int16{2}}}},
			{13, lower, "wave_2_harpy1._objective", []missionEncounterGroup{{"wave_2_harpy1._squad[0]", 1, 0, []int16{3}}}},
			{13, lower, "wave_2_harpy2._objective", []missionEncounterGroup{{"wave_2_harpy2._squad[0]", 1, 0, []int16{3}}}},
		},
		"lower-wave-3": {
			{13, lower, "wave_3_back._objective", []missionEncounterGroup{{"wave_3_back._squad[0]", 1, 0, []int16{1, 5}}}},
			{13, lower, "wave_boss._objective", []missionEncounterGroup{{"wave_boss._squad[0]", 1, 0, []int16{1}}}},
			{13, lower, "wave_3_harpy1._objective", []missionEncounterGroup{{"wave_3_harpy1._squad[0]", 1, 0, []int16{3}}}},
			{13, lower, "wave_3_harpy2._objective", []missionEncounterGroup{{"wave_3_harpy2._squad[0]", 1, 0, []int16{3}}}},
		},
		"upper-residents": {{25, upper, "obj_uppergarden_portal3", []missionEncounterGroup{
			{"sq_bottom", 9, 8, []int16{4, 1}}, {"sq_bottom_1", 8, 7, []int16{1}},
			{"sq_stair_a", 2, 1, []int16{2}}, {"sq_stair_b", 3, 2, []int16{3}},
			{"sq_stair_c", 6, 5, []int16{2}}, {"sq_stair_d", 7, 6, []int16{3}},
			{"sq_stair_upper", 4, 3, []int16{3}},
		}}},
		"cyclops": {{25, upper, "obj_uppergarden_portal3", []missionEncounterGroup{
			{"sq_turret_minions", 1, 0, []int16{4}},
		}}},
		"boss-entry": {{11, boss, "obj_hypogeum_portal3", []missionEncounterGroup{
			{"sq_entry_probe", 2, 0, []int16{1, 3}}, {"sq_entry_anchor", 3, 1, []int16{1, 3}},
			{"sq_entry_upper", 8, 7, []int16{3}},
		}}},
		"boss": {{11, boss, "obj_hypogeum_portal3", []missionEncounterGroup{
			{"sq_initial_sac", 5, 3, []int16{4}}, {"sq_bouncer360", 6, 4, []int16{3}},
		}}},
		"boss-adds-1": {{11, boss, "obj_hypogeum_portal3", []missionEncounterGroup{
			{"sq_sac_1", 5, 3, []int16{4, 2}}, {"sq_vex_warped", 11, 8, []int16{2, 3}},
			{"sq_vex_warped_1", 12, 9, []int16{2, 3}},
		}}},
		"boss-adds-2": {{11, boss, "obj_hypogeum_portal3", []missionEncounterGroup{
			{"sq_sac_2", 6, 4, []int16{4, 2}}, {"sq_vex_warped_2", 13, 10, []int16{2, 1}},
			{"sq_vex_warped_3", 14, 11, []int16{2, 1}}, {"sq_vex_warped_4", 15, 12, []int16{2, 1}},
			{"sq_vex_warped_5", 16, 13, []int16{1, 2}},
		}}},
	}
	if !p.taken {
		return groups
	}
	groups["lower-initial"] = []missionEncounter{{13, lower, "obj_lowergarden_portal3", []missionEncounterGroup{
		{"sq_initial_vex_left_1", 1, 0, []int16{3}}, {"sq_initial_vex_left_2", 1, 0, []int16{3, 1}},
		{"sq_initial_vex_right_1", 1, 0, []int16{3}}, {"sq_initial_vex_right_2", 1, 0, []int16{2, 1}},
		{"sq_initial_vex_sniper", 2, 1, []int16{2}}, {"sq_initial_taken_base", 1, 0, []int16{3}},
		{"sq_initial_taken_center", 1, 0, []int16{3}}, {"sq_initial_taken_left", 1, 0, []int16{3}},
		{"sq_initial_taken_right", 1, 0, []int16{3}},
	}}}
	groups["lower-polyps"] = []missionEncounter{{13, lower, "obj_lowergarden_portal3", []missionEncounterGroup{
		{"sq_taken_polyp_a_1", 1, 0, []int16{2}}, {"sq_taken_polyp_b_1", 1, 0, []int16{3}},
		{"sq_taken_polyp_b_2", 1, 0, []int16{3}}, {"sq_taken_polyp_b_3", 1, 0, []int16{3}},
	}}}
	groups["lower-taken-boss"] = []missionEncounter{{13, lower, "obj_lowergarden_portal3", []missionEncounterGroup{
		{"sq_taken_blight_boss_1", 1, 0, []int16{1}}, {"sq_taken_blight_boss_2", 1, 0, []int16{1}},
	}}}
	groups["upper-residents"] = []missionEncounter{{25, upper, "obj_uppergarden_portal3", []missionEncounterGroup{
		{"sq_initial_taken_1", 9, 8, []int16{3}}, {"sq_initial_taken_2", 8, 7, []int16{2}},
		{"sq_initial_vex_1", 2, 1, []int16{3}}, {"sq_initial_vex_2", 3, 2, []int16{3}},
	}}}
	groups["upper-polyps"] = []missionEncounter{{25, upper, "obj_uppergarden_portal3", []missionEncounterGroup{
		{"sq_ext_polyp_1", 3, 2, []int16{2}}, {"sq_ext_polyp_2", 6, 5, []int16{2}},
		{"sq_ext_beast_1", 3, 2, []int16{2}}, {"sq_ext_beast_2", 6, 5, []int16{2}},
	}}}
	groups["upper-necro"] = []missionEncounter{{25, upper, "obj_uppergarden_portal3", []missionEncounterGroup{
		{"sq_int_shadow_1", 4, 3, []int16{3}}, {"sq_int_shadow_2", 5, 4, []int16{3}},
		{"sq_int_shadow_3", 1, 0, []int16{3}},
	}}}
	groups["boss-entry"] = []missionEncounter{{11, boss, "obj_hypogeum_portal3", []missionEncounterGroup{
		{"sq_hypo_vex_intro", 2, 0, []int16{2}}, {"sq_hypo_vex_gate", 3, 1, []int16{3}},
	}}}
	groups["morgath"] = []missionEncounter{{11, boss, "obj_hypogeum_portal3", []missionEncounterGroup{
		{"sq_named_knight", 7, 5, []int16{1}},
	}}}
	delete(groups, "lower-wave-1")
	delete(groups, "lower-wave-2")
	delete(groups, "lower-wave-3")
	return groups
}

type undyingMindFixedActor struct {
	ID, Squad, Actor     string
	Map                  int32
	Registry, Member     uint32
	Combatant            uint32
	Selector, Attachment int32
	Counts               []int16
}

func (p undyingMindPolicy) fixedActors() []undyingMindFixedActor {
	// C12 actor+04 carries the resolved AI initializer+10. Sentinel values
	// inherit interface+04; the placement name and initializer+14 are separate.
	actors := []undyingMindFixedActor{
		{"cyclops", "sq_turret", "sq_turret__cyclops", 25, p.upper, 0xbffbe674, 0x4a7bc317, 1, 0, []int16{0}},
		{"undying-mind", "sq_boss", "sq_boss__ultra_hydra", 11, p.boss, 0xa1c3e84c, 0x98628da9, 7, 5, []int16{0}},
	}
	if p.taken {
		actors = append(actors, undyingMindFixedActor{
			ID: "necromancer", Squad: "sq_int_necro", Actor: "sq_int_necro__necromancer_major", Map: 25,
			Registry: p.upper, Member: 0x318fd02c, Combatant: 0x177e24da,
			Selector: 1, Attachment: 0, Counts: []int16{0, 3},
		})
	}
	return actors
}

func (p undyingMindPolicy) fixedActorCommands(id string) ([]storySensorCommand, error) {
	for _, actor := range p.fixedActors() {
		if actor.ID != id {
			continue
		}
		scene, err := destinationPackageScene(p.catalog, actor.Map*8)
		if err != nil {
			return nil, err
		}
		members, err := missionSquadMembers(p.catalog, scene, actor.Registry, actor.Squad)
		if err != nil {
			return nil, err
		}
		squad, err := scene.sensorNamed(fmt.Sprintf("%08x", actor.Registry), actor.Squad, 1)
		if err != nil {
			return nil, err
		}
		objective := "obj_uppergarden_portal3"
		if actor.Map == 11 {
			objective = "obj_hypogeum_portal3"
		}
		return missionSquadCommands(scene, missionSquadDefinition{
			Registry: actor.Registry, Name: actor.Squad, Objective: objective, Members: members,
			Selector: actor.Selector, Attachment: actor.Attachment,
			FixedActors: []missionFixedActorDefinition{{Name: actor.Actor, SquadIndex: squad.Index,
				MemberNameHash: actor.Member, State: ActorSensorState{Enabled: true}}},
		}, actor.Counts, true)
	}
	return nil, fmt.Errorf("unknown Undying Mind fixed actor %q", id)
}

func (p undyingMindPolicy) populationCommands(name string) ([]storySensorCommand, error) {
	encounters, exists := p.populations()[name]
	if !exists {
		return nil, fmt.Errorf("unknown Undying Mind encounter %q", name)
	}
	var commands []storySensorCommand
	for _, encounter := range encounters {
		batch, err := missionEncounterCommands(p.catalog, encounter, false)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	actorID := ""
	switch name {
	case "cyclops":
		actorID = "cyclops"
	case "upper-necro":
		actorID = "necromancer"
	case "boss":
		actorID = "undying-mind"
	}
	if actorID != "" {
		batch, err := p.fixedActorCommands(actorID)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
