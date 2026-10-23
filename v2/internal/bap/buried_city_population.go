package bap

import "fmt"

// Selectors and attachment rows are literal installed AI choices. Counts and
// their assignment to ordinary stages reconstruct the retail encounter.
var buriedCityCohorts = map[string]missionEncounter{
	"office": {0, buriedCityAtrium, "obj_atrium_m03_office", []missionEncounterGroup{
		{"sq_office_cabal_support1", 2, 1, []int16{2}},
		{"sq_office_cabal_support2", 2, 1, []int16{2}},
		{"sq_office_cabal_support3", 5, 2, []int16{1}},
		{"sq_office_cabal_support4", 5, 2, []int16{1}},
		{"sq_office_cabal_support5", 6, 3, []int16{1}},
		{"sq_office_cabal_support6", 6, 3, []int16{1}},
	}},
	"atrium": {0, buriedCityAtrium, "obj_atrium_m03_atrium", []missionEncounterGroup{
		{"sq_atrium_dn_cabal_support1", 2, 1, []int16{2}},
		{"sq_atrium_dn_cabal_support2", 2, 1, []int16{2}},
		{"sq_atrium_dn_cabal_support3", 3, 2, []int16{2}},
		{"sq_atrium_dn_cabal_support4", 3, 2, []int16{2}},
		{"sq_atrium_dn_vex_cloud1", 5, 7, []int16{0}},
		{"sq_atrium_dn_vex_cloud2", 5, 7, []int16{0}},
		{"sq_atrium_dn_vex_anchor1", 6, 6, []int16{0}},
		{"sq_atrium_dn_vex_support1", 7, 4, []int16{2}},
		{"sq_atrium_dn_vex_support2", 7, 4, []int16{2}},
		{"sq_atrium_up_cabal_anchor1", 11, 13, []int16{0}},
		{"sq_atrium_up_cabal_support1", 12, 12, []int16{2}},
		{"sq_atrium_up_cabal_support2", 12, 12, []int16{2}},
		{"sq_atrium_up_cabal_support3", 13, 10, []int16{2}},
	}},
	"room-1": {17, buriedCityPenthouse, "obj_penthouse_m03_room0and1", []missionEncounterGroup{
		{"sq_room0_support1", 2, 1, []int16{2}},
		{"sq_room1_anchor1", 3, 2, []int16{1}},
		{"sq_room1_support1", 5, 4, []int16{2}},
		{"sq_room1_support2", 5, 4, []int16{2}},
		{"sq_room1_support3", 6, 8, []int16{1}},
		{"sq_room1_support4", 6, 8, []int16{1}},
		{"sq_room1_support5", 7, 7, []int16{2}},
		{"sq_room1_support6", 7, 7, []int16{2}},
	}},
	"room-2": {17, buriedCityPenthouse, "obj_penthouse_m03_room2", []missionEncounterGroup{
		{"sq_room2_support1", 2, 1, []int16{2}},
		{"sq_room2_support2", 3, 5, []int16{2}},
	}},
	"wave-1": {17, buriedCityPenthouse, "obj_penthouse_m03_room3", []missionEncounterGroup{
		{"sq_room3_wave1_support1", 3, 2, []int16{2}},
		{"sq_room3_wave1_support2", 4, 3, []int16{2}},
		{"sq_room3_wave1_support3", 4, 3, []int16{2}},
	}},
	"wave-2": {17, buriedCityPenthouse, "obj_penthouse_m03_room3", []missionEncounterGroup{
		{"sq_room3_wave2_support1", 6, 5, []int16{2}},
		{"sq_room3_wave2_support2", 6, 5, []int16{2}},
		{"sq_room3_wave2_support3", 7, 9, []int16{2}},
	}},
	"wave-3": {17, buriedCityPenthouse, "obj_penthouse_m03_room3", []missionEncounterGroup{
		{"sq_room3_wave3_support1", 8, 8, []int16{2}},
		{"sq_room3_wave3_support2", 9, 6, []int16{2}},
		{"sq_room3_wave3_support3", 10, 7, []int16{2}},
	}},
}

var buriedCityCohortOrder = []string{"office", "atrium", "room-1", "room-2", "wave-1", "wave-2", "wave-3"}

type buriedCityFixedActor struct {
	ID, Name, Squad      string
	Registry, Member     uint32
	Combatant            uint32
	Map                  int32
	SquadIndex           int
	Selector, Attachment int32
}

// Every fixed member has zero dynamic quota and a separate actor allocation.
// Ordinary candidate set0 supplies these identities;196 is not enabled here.
var buriedCityFixedActors = []buriedCityFixedActor{
	{"harpy-1", "sq_atrium_dn_vex_cloud1__vex_cloud", "sq_atrium_dn_vex_cloud1", buriedCityAtrium, 0xf4ade490, 0x3dd6a2d6, 0, 22, 5, 7},
	{"harpy-2", "sq_atrium_dn_vex_cloud2__vex_cloud", "sq_atrium_dn_vex_cloud2", buriedCityAtrium, 0xf4ade490, 0x3dd6a2d6, 0, 24, 5, 7},
	{"minotaur", "sq_atrium_dn_vex_anchor1__minotaur", "sq_atrium_dn_vex_anchor1", buriedCityAtrium, 0xa21827b6, 0x424e0f82, 0, 26, 6, 6},
	{"centurion", "sq_atrium_up_cabal_anchor1__centurion", "sq_atrium_up_cabal_anchor1", buriedCityAtrium, 0xd3d162d4, 0x19647884, 0, 30, 11, 13},
	{"major", "sq_room3_wave3_major1__major_centurion", "sq_room3_wave3_major1", buriedCityPenthouse, 0x1a40f1fa, 0x39b7aab6, 17, 20, 11, 10},
}

func buriedCityCohortCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	cohort, ok := buriedCityCohorts[id]
	if !ok {
		return nil, fmt.Errorf("unknown Buried City cohort %q", id)
	}
	scene, err := destinationPackageScene("buried-city", cohort.MapBubble*8)
	if err != nil {
		return nil, err
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	actors, _ := snapshot["clearedActors"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range cohort.Groups {
		members, err := missionSquadMembers("buried-city", scene, cohort.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		counts := append([]int16(nil), group.Counts...)
		if cleared[group.Name] == true {
			counts = make([]int16, len(counts))
		}
		definition := missionSquadDefinition{Registry: cohort.Registry, Name: group.Name,
			Objective: cohort.Objective, Selector: group.Selector, Attachment: group.Attachment, Members: members}
		for _, actor := range buriedCityFixedActors {
			if actor.Registry == cohort.Registry && actor.Squad == group.Name {
				definition.FixedActors = []missionFixedActorDefinition{{Name: actor.Name, SquadIndex: actor.SquadIndex,
					MemberNameHash: actor.Member, State: ActorSensorState{Enabled: actors[actor.ID] != true}}}
			}
		}
		batch, err := missionSquadCommands(scene, definition, counts, false)
		if err != nil {
			return nil, err
		}
		for index := range batch {
			switch state := batch[index].State.(type) {
			case SquadSensorState:
				batch[index].ResumeAllocation = cleared[group.Name] != true
			case ActorSensorState:
				batch[index].ResumeAllocation = state.Enabled
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func buriedCityMajor(enabled bool) ([]storySensorCommand, error) {
	actor := buriedCityFixedActors[len(buriedCityFixedActors)-1]
	scene, err := destinationPackageScene("buried-city", 136)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("buried-city", scene, actor.Registry, actor.Squad)
	if err != nil {
		return nil, err
	}
	commands, err := missionSquadCommands(scene, missionSquadDefinition{
		Registry: actor.Registry, Name: actor.Squad, Objective: "obj_penthouse_m03_room3",
		Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor.Name, SquadIndex: actor.SquadIndex,
			MemberNameHash: actor.Member, State: ActorSensorState{Enabled: enabled}}},
	}, []int16{0}, false)
	if err != nil {
		return nil, err
	}
	for index := range commands {
		commands[index].ResumeAllocation = commands[index].Family == 1 || enabled
	}
	return commands, nil
}

func buriedCitySceneMap(snapshot map[string]any) int32 {
	switch snapshot["scene"] {
	case "barrens":
		return 18
	case "hollows":
		return 6
	case "atrium":
		return 0
	case "penthouse":
		return 17
	default:
		return -1
	}
}

func buriedCityTriggerEnabled(id string, snapshot map[string]any) bool {
	switch id {
	case "city":
		return snapshot["cityReached"] != true && snapshot["feedScanned"] != true
	case "downtown-overlook":
		return snapshot["cityReached"] == true && snapshot["signalLocated"] != true && snapshot["downtownOverlookReached"] != true && snapshot["feedScanned"] != true
	case "signal":
		return snapshot["cityReached"] == true && snapshot["signalLocated"] != true && snapshot["feedScanned"] != true
	case "atrium-entry":
		return snapshot["feedScanned"] == true && snapshot["atriumEntered"] != true
	case "atrium-exit":
		return snapshot["officeCleared"] == true && snapshot["atriumTraversed"] != true
	case "overwatch":
		return snapshot["atriumTraversed"] == true && snapshot["penthouseReached"] != true
	case "recon":
		return snapshot["penthouseReached"] == true && snapshot["reconReached"] != true
	case "room-2":
		return snapshot["reconReached"] == true && snapshot["room2Entered"] != true
	case "room-3":
		return snapshot["room1Cleared"] == true && snapshot["room3Entered"] != true
	case "major-entry":
		return snapshot["reconReached"] == true && snapshot["majorEntered"] != true
	default:
		return false
	}
}

func buriedCityTriggerCommands(mapBubble int32, snapshot map[string]any) []storySensorCommand {
	var commands []storySensorCommand
	for _, trigger := range buriedCityTriggers {
		if trigger.Map == mapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: trigger.Registry, Name: trigger.Name,
				Family: 29, State: TriggerInitialState{Enabled: snapshot["completed"] != true && buriedCityTriggerEnabled(trigger.ID, snapshot)}})
		}
	}
	return commands
}

var buriedCityAtriumDoors = []string{
	"o_dummy_door_low", "o_dummy_up_ele_door_ne", "o_dummy_up_ele_door_nw", "o_dummy_up_ele_door_se", "o_dummy_up_ele_door_sw",
	"o_dummy_dn_ele_door_sw", "o_dummy_dn_ele_door_ne", "o_dummy_dn_ele_door_nw", "o_dummy_dn_ele_door_se", "o_dummy_door_atrium_to_dt_portal",
}

func buriedCityPhysicalCommands(mapBubble int32, snapshot map[string]any, cold bool) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	appendObject := func(registry uint32, name string, open bool) error {
		target := float32(0)
		if open {
			target = 1
		}
		targets := []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}}
		command := storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4}
		if cold {
			state, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets(targets)
			if err != nil {
				return err
			}
			command.State = state
		} else {
			// The typed updater retains the enabled allocation and advances
			// the current channel revision; a fresh revision1 would be stale.
			command.DeviceTargets = targets
		}
		commands = append(commands, command)
		return nil
	}
	if mapBubble == 0 {
		for _, name := range buriedCityAtriumDoors {
			if err := appendObject(buriedCityAtrium, name, snapshot["officeCleared"] == true); err != nil {
				return nil, err
			}
		}
	} else if mapBubble == 17 {
		if err := appendObject(buriedCityPenthouse, "o_courtyard_door_dummy", snapshot["atriumTraversed"] == true); err != nil {
			return nil, err
		}
		for _, name := range []string{"phase_m03_penthouse_close.o_penthouse_ai_dummy", "phase_m03_penthouse_close.o_ghost_bottom_cage", "phase_m03_penthouse_close.o_ghost_top_cage"} {
			if err := appendObject(buriedCityMission, name, snapshot["machineScanned"] == true); err != nil {
				return nil, err
			}
		}
	}
	// Target1 is reconstructed motion demand. Named DeviceGroup joins are
	// source facts; physical opening and passage remain native boundaries.
	return commands, nil
}

func buriedCityPopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	if id == "recover-major" {
		cleared, _ := snapshot["clearedActors"].(map[string]any)
		if snapshot["scene"] != "penthouse" || snapshot["phase"] != "wave-3" || snapshot["majorEntered"] != true ||
			snapshot["completed"] == true || cleared["major"] == true {
			return nil, nil
		}
		commands, err := buriedCityMajor(true)
		if err != nil {
			return nil, err
		}
		for _, command := range commands {
			if command.Family == 2 {
				command.Restart, command.ResumeAllocation = true, false
				return []storySensorCommand{command}, nil
			}
		}
		return nil, fmt.Errorf("buried city recovery lost its exact fixed actor")
	}

	mapBubble := buriedCitySceneMap(snapshot)
	interactionID := ""
	if id == "feed" && mapBubble == 6 || id == "machine" && mapBubble == 17 {
		interactionID = id
	}
	consumed := mapBubble == 6 && snapshot["feedScanned"] == true || mapBubble == 17 && snapshot["machineScanned"] == true
	commands, err := buriedCityInteractionCommands(mapBubble, interactionID, consumed)
	if err != nil {
		return nil, err
	}
	commands = append(commands, buriedCityPlayerTokens(interactionID))
	commands = append(commands, buriedCityTriggerCommands(mapBubble, snapshot)...)
	physical, err := buriedCityPhysicalCommands(mapBubble, snapshot, false)
	if err != nil {
		return nil, err
	}
	commands = append(commands, physical...)
	if mapBubble == 6 && snapshot["feedScanned"] == true {
		commands = append(commands, storySensorCommand{Role: 2, Registry: buriedCityHollows,
			Name: "pf_placement_m03_button._object", Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
	}
	if _, ok := buriedCityCohorts[id]; ok {
		batch, err := buriedCityCohortCommands(id, snapshot)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
		if id == "wave-3" {
			actors, _ := snapshot["clearedActors"].(map[string]any)
			major, err := buriedCityMajor(actors["major"] != true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, major...)
		}
		return commands, nil
	}
	switch id {
	case "travel", "refresh", "city", "signal", "feed", "overwatch", "recon", "await-major", "machine", "finished":
		return commands, nil
	default:
		return nil, fmt.Errorf("unknown Buried City encounter %q", id)
	}
}
