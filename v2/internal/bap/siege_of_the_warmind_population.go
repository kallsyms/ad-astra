package bap

import "fmt"

// Counts and portal grouping reconstruct the ordinary guide's finite battles.
// Categories, templates and selector/attachment pairs are installed source.
// All six Watchers repeat one identity, so only their separate F1 quotas are
// admitted. They must never become six ambiguous fixed-actor death bindings.
// The four two-category Thrall controllers demand one occurrence per category;
// those widths are installed, while one-per-category totals are reconstructed.
var siegeOfTheWarmindEncounters = map[string]missionEncounter{
	"hall": {17, siegeWarmindHall, "obj_rasputin_m6_hall", []missionEncounterGroup{
		{"sq_hall_trooper_a", 1, 0, []int16{1}},
		{"sq_hall_trooper_b", 2, 1, []int16{1}},
		{"sq_hall_knight_a", 4, 2, []int16{1}},
		{"sq_hall_knight_b", 5, 3, []int16{1}},
		{"sq_hall_thrall_a", 3, 4, []int16{1, 1}},
		{"sq_hall_thrall_b", 3, 4, []int16{1, 1}},
		{"sq_hall_thrall_c", 3, 4, []int16{1, 1}},
	}},
	"control": {17, siegeWarmindHall, "obj_rasputin_m6_hall", []missionEncounterGroup{
		{"sq_control_knight", 6, 5, []int16{1}},
		{"sq_control_thrall", 7, 6, []int16{1, 1}},
		{"sq_control_thrall2", 7, 6, []int16{1, 1}},
		{"sq_control_trooper_a", 8, 7, []int16{1}},
		{"sq_control_trooper_b", 8, 7, []int16{1}},
	}},
	"intro": {17, siegeWarmindBoss, "obj_rasputin_m6", []missionEncounterGroup{
		{"sq_minions_init_thrall", 7, 5, []int16{1}},
		{"sq_minions_init_thrall_1", 7, 5, []int16{1}},
		{"sq_minions_init_thrall_2", 7, 5, []int16{1}},
		{"sq_minions_init_thrall_3", 7, 5, []int16{1}},
		{"sq_minions_init_thrall_4", 7, 5, []int16{1}},
		{"sq_minions_init_thrall_5", 7, 5, []int16{1}},
	}},
	"wave-1": siegeOfTheWarmindPortalEncounter(0, 1),
	"wave-2": siegeOfTheWarmindPortalEncounter(1, 3),
	"wave-3": siegeOfTheWarmindPortalEncounter(3, 6),
	"boss-adds": {17, siegeWarmindBoss, "obj_rasputin_ogre", []missionEncounterGroup{
		{"sq_ogre_minions_r0", 3, 1, []int16{1}},
		{"sq_ogre_minions_l0", 4, 2, []int16{1}},
		{"sq_ogre_minions_r1", 5, 3, []int16{1}},
		{"sq_ogre_minions_l1", 6, 4, []int16{1}},
	}},
}

func siegeOfTheWarmindPortalEncounter(first, end int) missionEncounter {
	encounter := missionEncounter{MapBubble: 17, Registry: siegeWarmindBoss, Objective: "obj_rasputin_m6"}
	for portal := first; portal < end; portal++ {
		for _, kind := range []string{"wizard", "a", "b", "c", "d"} {
			encounter.Groups = append(encounter.Groups, missionEncounterGroup{
				Name: fmt.Sprintf("sq_minions_%s%d", kind, portal), Selector: 6, Attachment: 7, Counts: []int16{1},
			})
		}
	}
	return encounter
}

func siegeOfTheWarmindCohorts(id string, snapshot map[string]any, retire bool) ([]storySensorCommand, error) {
	encounter, ok := siegeOfTheWarmindEncounters[id]
	if !ok {
		return nil, fmt.Errorf("unknown Siege cohorts %q", id)
	}
	squads, _ := snapshot["squads"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		state, _ := squads[group.Name].(map[string]any)
		cohort := encounter
		cohort.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("siege-warmind", cohort, retire || state["cleared"] == true)
		if err != nil {
			return nil, err
		}
		if !retire && state["cleared"] != true {
			for i := range batch {
				batch[i].Restart, batch[i].ResumeAllocation = false, true
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func siegeOfTheWarmindFixed(id string, retire bool, snapshot map[string]any) ([]storySensorCommand, error) {
	squad, actor, objective := "sq_omnigul", "sq_omnigul__wizard", "obj_rasputin_m6"
	index, member, selector, attachment := 16, uint32(0xbee2e8f0), int32(1), int32(0)
	if id == "watch" {
		squad, actor, index, selector, attachment = "sq_omnigul_watch", "sq_omnigul_watch__wizard", 18, 5, 4
	} else if id == "might" {
		squad, actor, objective = "sq_boss", "sq_boss__ultra_ogre", "obj_rasputin_ogre"
		index, member = 20, 0xa1bf7f39
	} else if id != "omnigul" {
		return nil, fmt.Errorf("unknown Siege fixed actor %q", id)
	}
	scene, err := destinationPackageScene("siege-warmind", 136)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("siege-warmind", scene, siegeWarmindBoss, squad)
	if err != nil {
		return nil, err
	}
	commands, err := missionSquadCommands(scene, missionSquadDefinition{
		Registry: siegeWarmindBoss, Name: squad, Objective: objective, Selector: selector, Attachment: attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor, SquadIndex: index, MemberNameHash: member,
			State: ActorSensorState{Enabled: !retire}}},
	}, make([]int16, len(members)), true)
	if err != nil || retire {
		return commands, err
	}
	for i := range commands {
		commands[i].Restart, commands[i].ResumeAllocation = false, true
	}
	return commands, nil
}

// The script emits this distinct durable command only after invalidating an
// acknowledged current-generation retired zero without an earned terminal.
// Command identity survives the final snapshot; an immediately cleared flag
// cannot carry an allocation decision into the later outbox projector.
func siegeOfTheWarmindRecoverActor(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	valid := id == "omnigul" && snapshot["phase"] == "intro" && snapshot["omnigulRetreated"] != true ||
		id == "might" && snapshot["phase"] == "boss"
	if !valid || snapshot["completed"] == true || snapshot["scene"] != "vault" {
		return nil, fmt.Errorf("siege unavailable actor recovery is outside its owned phase %q", id)
	}
	commands, err := siegeOfTheWarmindFixed(id, false, snapshot)
	if err != nil {
		return nil, err
	}
	for _, command := range commands {
		if command.Family == 2 {
			command.Restart, command.ResumeAllocation = true, false
			return []storySensorCommand{command}, nil
		}
	}
	return nil, fmt.Errorf("siege recovery actor is absent %q", id)
}

func siegeOfTheWarmindWatch(invulnerable bool) []storySensorCommand {
	filter := nullSensorReference()
	if invulnerable {
		filter = SensorReference{siegeWarmindBoss, 33, 209}
	}
	return []storySensorCommand{
		{Role: 1, Registry: siegeWarmindBoss, Name: "of_omnigul_invulnerable", Family: 33,
			State: ObjectFilterState{Predicates: []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{siegeWarmindBoss, 2, 19}}}}},
		{Role: 1, Registry: siegeWarmindBoss, Name: "ho_invulnerable", Family: 24, State: HolderSensorState{Filter: filter}},
	}
}

func siegeOfTheWarmindActiveCore() []storySensorCommand {
	return []storySensorCommand{objectDeviceMotion(siegeWarmindHall, "o_door_core", true),
		siegeOfTheWarmindTrigger("console", false),
		objectDeviceMotion(siegeWarmindBoss, "o_core_lights", true),
		objectDeviceMotion(siegeWarmindBoss, "o_rasputin_controls", true),
		objectDeviceMotion(siegeWarmindBoss, "o_door_minions01", true),
		objectDeviceMotion(siegeWarmindBoss, "o_door_minions02", true)}
}

func siegeOfTheWarmindPopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	if id == "bunker" || id == "bunker-open" {
		return []storySensorCommand{siegeOfTheWarmindTrigger("bunker", id == "bunker"),
			objectDeviceMotion(siegeWarmindVendor, "o_door", id == "bunker-open")}, nil
	}
	if id == "hall" || id == "control" {
		commands, err := siegeOfTheWarmindCohorts(id, snapshot, false)
		return append(commands, siegeOfTheWarmindTrigger("console", false)), err
	}
	if id == "console" {
		return []storySensorCommand{objectDeviceMotion(siegeWarmindHall, "o_door_core", true),
			siegeOfTheWarmindTrigger("console", true)}, nil
	}
	if id == "intro" {
		commands, err := siegeOfTheWarmindCohorts("intro", snapshot, false)
		if err != nil {
			return nil, err
		}
		if snapshot["omnigulRetreated"] != true {
			batch, err := siegeOfTheWarmindFixed("omnigul", false, snapshot)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		return append(commands, siegeOfTheWarmindActiveCore()...), nil
	}
	if id == "retreat" {
		commands, err := siegeOfTheWarmindFixed("omnigul", true, snapshot)
		if err != nil {
			return nil, err
		}
		watch, err := siegeOfTheWarmindFixed("watch", false, snapshot)
		return append(append(commands, watch...), siegeOfTheWarmindWatch(true)...), err
	}
	if id == "wave-1" || id == "wave-2" || id == "wave-3" {
		commands, err := siegeOfTheWarmindCohorts(id, snapshot, false)
		return append(append(commands, siegeOfTheWarmindWatch(true)...), siegeOfTheWarmindActiveCore()...), err
	}
	if id == "boss" {
		commands, err := siegeOfTheWarmindFixed("might", false, snapshot)
		if err != nil {
			return nil, err
		}
		adds, err := siegeOfTheWarmindCohorts("boss-adds", snapshot, false)
		return append(append(append(commands, adds...), siegeOfTheWarmindWatch(true)...), siegeOfTheWarmindActiveCore()...), err
	}
	if id == "finished" {
		var commands []storySensorCommand
		for _, actor := range []string{"omnigul", "watch", "might"} {
			batch, err := siegeOfTheWarmindFixed(actor, true, snapshot)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		for _, encounter := range []string{"intro", "wave-1", "wave-2", "wave-3", "boss-adds"} {
			batch, err := siegeOfTheWarmindCohorts(encounter, snapshot, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		return append(append(commands, siegeOfTheWarmindWatch(false)...), siegeOfTheWarmindTrigger("console", false)), nil
	}
	return nil, fmt.Errorf("unknown Siege encounter %q", id)
}
