package bap

type regicideEncounter struct {
	Phase string
	missionEncounter
}

// Counts are finite ordinary reconstruction: one actor per authored category.
// Candidate alternatives, routing slots and attachment rows are source data.
// Only the eleven Asylum door cohorts gate progress; Oryx's adds do not turn
// timed attacks or an approximate retail mist threshold into kill prerequisites.
var regicideEncounters = []regicideEncounter{
	{"wall-portal", missionEncounter{19, regicideWall, "assault_objective", []missionEncounterGroup{
		{"hive_minion1_squad", 2, 0, []int16{1}},
		{"hive_minion2_squad", 2, 0, []int16{1}},
		{"hive_anchor1_squad", 2, 0, []int16{1}},
		{"taken_minion1_squad", 2, 0, []int16{1}},
		{"taken_anchor1_squad", 2, 0, []int16{1}},
	}}},
	{"asylum", missionEncounter{17, regicideTower, "door_objective", []missionEncounterGroup{
		{"door_minion1_squad", 2, 0, []int16{1}},
		{"door_minion2_squad", 2, 0, []int16{1}},
		{"door_minion3_squad", 2, 0, []int16{1}},
		{"door_minion4_squad", 2, 0, []int16{1}},
		{"door_minion5_squad", 2, 0, []int16{1}},
		{"door_minion6_squad", 2, 0, []int16{1}},
		{"door_minion7_squad", 2, 0, []int16{1}},
		{"door_minion8_squad", 2, 0, []int16{1}},
		{"door_anchor1_squad", 2, 0, []int16{1}},
		{"door_anchor2_squad", 2, 0, []int16{1}},
		{"door_anchor3_squad", 2, 0, []int16{1}},
	}}},
	{"henchmen", missionEncounter{17, regicideTower, "henchmen_objective", []missionEncounterGroup{
		{"arena_minion1_squad", 2, 0, []int16{1}},
		{"arena_minion2_squad", 2, 0, []int16{1}},
	}}},
	{"oryx", missionEncounter{13, regicideAltar, "minion_objective", []missionEncounterGroup{
		{"stage1_minion1_squad", 2, 0, []int16{1}},
		{"stage1_minion2_squad", 3, 1, []int16{1}},
		{"stage1_minion3_squad", 5, 2, []int16{1}},
		{"stage1_anchor1_squad", 2, 0, []int16{1}},
		{"stage1_anchor2_squad", 3, 1, []int16{1}},
		{"stage1_anchor3_squad", 5, 2, []int16{1}},
	}}},
}

type regicideObjectDefinition struct {
	registry uint32
	name     string
	enabled  bool
}

type regicideDeviceDefinition struct {
	Registry uint32
	Name     string
	Current  int32
}

var regicideDevices = []regicideDeviceDefinition{
	{regicideWall, "wall_gateway.gateway_device", 152},
	{regicideGateway, "cell_door_device", 136},
	{regicideGateway, "tower_arena_door_device", 136},
	{regicideGateway, "tower_gateway.gateway_device", 136},
	{regicideOuter, "orb_outter_door_device", 128},
	{regicideAltar, "orb_inner_door_device", 104},
}

func regicideDevice(door regicideDeviceDefinition, open bool) storySensorCommand {
	var target float32
	if open {
		target = 1
	}
	// Source class80803087/8080297b is the existing DeviceController.
	// Endpoint1's physical aperture and portal effects remain native candidates.
	return storySensorCommand{Role: 1, Registry: door.Registry, Name: door.Name, Family: 22,
		DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: target}}}
}

func regicideCurrent(state map[string]any) int32 {
	id, _ := state["scene"].(string)
	// Population and restored lifetime use the same canonical scene identity
	// as native admission. A second table previously kept Founts at Transept144.
	for _, scene := range regicideSpec().Scenes {
		if scene.ID == id {
			return scene.Index
		}
	}
	return -1
}

func regicideFixedActor(actor regicideActorDefinition, active, restart bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("regicide", actor.Current)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("regicide", scene, actor.Registry, actor.Squad)
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: actor.Registry, Name: actor.Squad, Objective: actor.Objective,
		Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor.Actor, SquadIndex: actor.SquadIndex,
			MemberNameHash: actor.Member, State: ActorSensorState{Enabled: active}}},
	}, []int16{0}, restart)
}

func regicidePopulation(state map[string]any, finished bool) ([]storySensorCommand, error) {
	current := regicideCurrent(state)
	phase, _ := state["phase"].(string)
	reset := state["populationReset"] == true || finished
	cleared, _ := state["clearedOptional"].(map[string]any)
	asylumClears, _ := state["asylumClears"].(map[string]any)
	henchmenDead, _ := state["henchmenDead"].(map[string]any)
	var commands []storySensorCommand
	for _, trigger := range regicideTriggers {
		if trigger.Current == current {
			commands = append(commands, regicideTrigger(trigger, !finished && phase == trigger.Phase))
		}
	}
	for _, encounter := range regicideEncounters {
		if encounter.MapBubble*8 != current {
			continue
		}
		for _, group := range encounter.Groups {
			cohort := encounter.missionEncounter
			cohort.Groups = []missionEncounterGroup{group}
			prefix := "optional:"
			if encounter.Phase == "asylum" {
				prefix = "asylum:"
			}
			retire := finished || phase != encounter.Phase || cleared[prefix+group.Name] == true || asylumClears[prefix+group.Name] == true
			batch, err := missionEncounterCommands("regicide", cohort, retire)
			if err != nil {
				return nil, err
			}
			for i := range batch {
				batch[i].Restart = reset
			}
			commands = append(commands, batch...)
		}
	}
	for _, actor := range regicideActors {
		if actor.Current != current {
			continue
		}
		active := !finished && (actor.ID == "oryx" && phase == "oryx" ||
			actor.ID != "oryx" && phase == "henchmen" && henchmenDead[actor.ID] != true &&
				(actor.ID != "baxx" || state["baxxReleased"] == true || henchmenDead["taaun"] == true))
		batch, err := regicideFixedActor(actor, active, reset)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	for _, door := range regicideDevices {
		if door.Current != current {
			continue
		}
		open := false
		switch door.Name {
		case "wall_gateway.gateway_device":
			open = state["wallReached"] == true
		case "cell_door_device":
			open = state["asylumCleared"] == true
		case "tower_arena_door_device":
			open = phase != "henchmen"
		case "tower_gateway.gateway_device":
			open = henchmenDead["taaun"] == true && henchmenDead["baxx"] == true
		case "orb_outter_door_device":
			open = state["towerPortalEntered"] == true
		case "orb_inner_door_device":
			open = phase != "oryx"
		}
		commands = append(commands, regicideDevice(door, open || finished))
	}
	// Wrapper activation is source-scoped. Native teleport, bridge construction,
	// veil rendering and boss AI cadence are not invented motion channels.
	var wrappers []regicideObjectDefinition
	switch current {
	case 152:
		wrappers = append(wrappers, regicideObjectDefinition{regicideWall, "wall_gateway.gateway_object", state["wallReached"] == true})
	case 136:
		for _, name := range []string{"tower_gateway.gateway_object", "tower_gateway_source",
			"tower_gateway1_destination", "tower_gateway2_destination", "tower_gateway3_destination"} {
			wrappers = append(wrappers, regicideObjectDefinition{regicideGateway, name, phase == "tower-portal"})
		}
	case 128:
		for _, name := range []string{"bridge00", "bridge01", "bridge02", "bridge03", "bridge04"} {
			wrappers = append(wrappers, regicideObjectDefinition{regicideBridge, name, true})
		}
	case 104:
		for _, name := range []string{"veil", "deadking_camo", "deadking_teleport_p1_destination",
			"deadking_teleport_p2_destination", "deadking_teleport_p3_destination", "deadking_teleport_p4_destination"} {
			wrappers = append(wrappers, regicideObjectDefinition{regicideAltar, name, phase == "oryx"})
		}
	}
	for _, object := range wrappers {
		commands = append(commands, storySensorCommand{Role: 1, Registry: object.registry, Name: object.name,
			Family: 4, State: ObjectInitialState{Enabled: object.enabled && !finished}})
	}
	return commands, nil
}
