package bap

import (
	"fmt"
	"strconv"
	"strings"
)

// Exact selectors name installed AI policies; finite demand and wave assignment
// reconstruct the ordinary mission. Alternatives remain entity choices.
var exclusionZoneCohorts = map[string]missionEncounter{
	"assault-1": {18, exclusionZoneBunker, "obj_plains_m01", []missionEncounterGroup{
		{"sq_base_phalanx", 4, 2, []int16{2}},
		{"sq_base_legionary_a", 6, 4, []int16{1}},
		{"sq_base_legionary_b", 6, 4, []int16{1}},
		{"sq_base_legionary_c", 6, 4, []int16{1}},
		{"sq_backup_legionary_a", 9, 6, []int16{3}},
		{"sq_backup_legionary_b", 9, 6, []int16{3}},
	}},
	"assault-2": {18, exclusionZoneBunker, "obj_plains_m01", []missionEncounterGroup{
		{"sq_sand_legionary_a", 10, 7, []int16{3}},
		{"sq_sand_legionary_b", 10, 7, []int16{3}},
		{"sq_sand_legionary_c", 10, 7, []int16{3}},
		{"sq_anchor_centurion", 1, 0, []int16{1}},
	}},
	"checkpoint-guards": {3, exclusionZoneCheckpoint, "obj_checkpoint_m01", []missionEncounterGroup{
		{"sq_road_front_phalanx", 2, 0, []int16{1, 1}},
		{"sq_road_overlook_phalanx", 3, 1, []int16{2}},
		{"sq_road_overlook_legionary", 7, 4, []int16{1, 1}},
		{"sq_bunker_legionary_a", 11, 7, []int16{2}},
		{"sq_bunker_legionary_b", 10, 6, []int16{2}},
		{"sq_bunker_legionary_c", 11, 7, []int16{2}},
		{"sq_bunker_legionary_d", 11, 7, []int16{2}},
	}},
	"bracus-support": {3, exclusionZoneCheckpoint, "obj_checkpoint_m01", []missionEncounterGroup{
		{"sq_boss_phalanx_a", 16, 11, []int16{1}},
		{"sq_boss_phalanx_b", 16, 11, []int16{1}},
		{"sq_boss_phalanx_c", 16, 11, []int16{1}},
		{"sq_boss_psion_a", 15, 10, []int16{3}},
		{"sq_boss_psion_b", 15, 10, []int16{3}},
		{"sq_boss_psion_c", 15, 10, []int16{3}},
		{"sq_boss_legionary_a", 12, 8, []int16{2}},
		{"sq_boss_legionary_b", 12, 8, []int16{2}},
	}},
}

var exclusionZoneDeploymentGroups = map[string][]string{
	"base-legionaries":  {"sq_base_legionary_a", "sq_base_legionary_b", "sq_base_legionary_c"},
	"base-phalanx":      {"sq_base_phalanx"},
	"base-backups":      {"sq_backup_legionary_a", "sq_backup_legionary_b"},
	"sand-centurion":    {"sq_anchor_centurion"},
	"sand-legionaries":  {"sq_sand_legionary_a", "sq_sand_legionary_b", "sq_sand_legionary_c"},
	"checkpoint-road":   {"sq_road_front_phalanx", "sq_road_overlook_phalanx", "sq_road_overlook_legionary", "sq_bunker_legionary_a", "sq_bunker_legionary_b"},
	"checkpoint-bunker": {"sq_bunker_legionary_c", "sq_bunker_legionary_d"},
	"boss-phalanxes":    {"sq_boss_phalanx_a", "sq_boss_phalanx_b", "sq_boss_phalanx_c"},
	"boss-psions":       {"sq_boss_psion_a", "sq_boss_psion_b", "sq_boss_psion_c"},
	"boss-legionaries":  {"sq_boss_legionary_a", "sq_boss_legionary_b"},
}

func exclusionZoneDeployment(id string) (missionEncounter, bool) {
	names, found := exclusionZoneDeploymentGroups[id]
	if !found {
		return missionEncounter{}, false
	}
	for _, cohort := range exclusionZoneCohorts {
		var selected []missionEncounterGroup
		for _, name := range names {
			for _, group := range cohort.Groups {
				if group.Name == name {
					selected = append(selected, group)
				}
			}
		}
		if len(selected) == len(names) {
			cohort.Groups = selected
			return cohort, true
		}
	}
	return missionEncounter{}, false
}

func exclusionZoneCohortCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	cohort, ok := exclusionZoneCohorts[id]
	if !ok {
		cohort, ok = exclusionZoneDeployment(id)
	}
	if !ok {
		return nil, fmt.Errorf("unknown Exclusion Zone cohort %q", id)
	}
	scene, err := destinationPackageScene("exclusion-zone", cohort.MapBubble*8)
	if err != nil {
		return nil, err
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range cohort.Groups {
		members, err := missionSquadMembers("exclusion-zone", scene, cohort.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		counts := append([]int16(nil), group.Counts...)
		if cleared[group.Name] == true {
			counts = make([]int16, len(counts))
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{Registry: cohort.Registry, Name: group.Name,
			Objective: cohort.Objective, Selector: group.Selector, Attachment: group.Attachment, Members: members}, counts, false)
		if err != nil {
			return nil, err
		}
		for index := range batch {
			state := batch[index].State.(SquadSensorState)
			if exclusionZonePassengerGroup(group.Name) && snapshot["legacyPopulation"] != true {
				// Original connection20 keeps these F1 generations at zero.
				// The pilot's passenger cohort owns allocation; a ground reset
				// would allocate a second, unattached copy of the same demand.
				state.Generation = resourcePointer(uint32(0))
				state.passengerAllocationEpoch = fmt.Sprintf("%v/%v", snapshot["scene"], snapshot["sceneEpoch"])
				state.Unknown75 = 3
				batch[index].State = state
			} else if cleared[group.Name] != true {
				batch[index].ResumeAllocation = true
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func exclusionZoneBracus(enabled bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("exclusion-zone", 24)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("exclusion-zone", scene, exclusionZoneCheckpoint, "sq_boss")
	if err != nil {
		return nil, err
	}
	commands, err := missionSquadCommands(scene, missionSquadDefinition{
		Registry: exclusionZoneCheckpoint, Name: "sq_boss", Objective: "obj_checkpoint_m01",
		Selector: 19, Attachment: 13, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: "sq_boss__boss", SquadIndex: 14,
			MemberNameHash: 0x5cfe4c22, State: ActorSensorState{Enabled: enabled}}},
	}, []int16{0}, false)
	if err == nil {
		parent := commands[0].State.(SquadSensorState)
		parent.Generation = resourcePointer(uint32(0))
		parent.Unknown75 = 3
		commands[0].State = parent
		if enabled {
			commands[1].ResumeAllocation = true
		}
	}
	return commands, err
}

func exclusionZoneBunkerPassage(name string) storySensorCommand {
	// Both placed wrappers resolve a DeviceGroup component. Target1 is the
	// reconstructed open demand; actual motion and passage require native proof.
	return storySensorCommand{Role: 1, Registry: exclusionZoneBunker, Name: name, Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}}
}

// Passenger membership is source-qualified independently of normal demand.
func exclusionZonePassengerGroup(name string) bool {
	for _, id := range []string{"base-legionaries", "base-phalanx", "base-backups", "sand-centurion", "sand-legionaries", "boss-phalanxes", "boss-psions"} {
		for _, candidate := range exclusionZoneDeploymentGroups[id] {
			if candidate == name {
				return true
			}
		}
	}
	return false
}

func exclusionZoneRoadActors(snapshot map[string]any, initialize bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("exclusion-zone", 24)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("exclusion-zone", scene, exclusionZoneCheckpoint, "sq_road_front_legionary")
	if err != nil {
		return nil, err
	}
	cleared, _ := snapshot["clearedActors"].(map[string]any)
	var actors []missionFixedActorDefinition
	for i, suffix := range []string{"a", "b", "c"} {
		hash, err := strconv.ParseUint(members[i].NameHash, 16, 32)
		if err != nil {
			return nil, err
		}
		actors = append(actors, missionFixedActorDefinition{Name: "sq_road_front_legionary__legionary_" + suffix,
			SquadIndex: 2, MemberNameHash: uint32(hash), State: ActorSensorState{Enabled: cleared["road-legionary-"+suffix] != true}})
	}
	commands, err := missionSquadCommands(scene, missionSquadDefinition{Registry: exclusionZoneCheckpoint,
		Name: "sq_road_front_legionary", Objective: "obj_checkpoint_m01", Selector: 6, Attachment: 3,
		Members: members, FixedActors: actors}, []int16{0, 0, 0}, false)
	for i := range commands {
		if i > 0 && initialize {
			actor := commands[i].State.(ActorSensorState)
			if actor.Enabled {
				actor.Commands = &ActorCommandChanges{Entries: []*ActorCommand{
					exclusionZoneShipCommand(ActorHashCommand{Unknown00: 0xc80e0814}),
				}}
			}
			commands[i].State = actor
		}
		if i == 0 || commands[i].State.(ActorSensorState).Enabled {
			commands[i].ResumeAllocation = true
		}
	}
	return commands, err
}

func exclusionZonePassengerReferences(id string, stage int, snapshot map[string]any) ([]SensorReference, error) {
	stages := map[string][]string{
		"base": {"base-legionaries", "base-phalanx", "base-backups"},
		"sand": {"sand-centurion", "sand-legionaries"},
		"boss": {"boss-phalanxes", "boss-psions", "boss-arrival"},
	}
	if stage < 1 || stage > len(stages[id]) {
		return nil, fmt.Errorf("invalid Exclusion Zone passenger stage")
	}
	transport, _ := exclusionZoneTransportFor(id)
	sceneIndex := int32(144)
	if id == "boss" {
		sceneIndex = 24
	}
	scene, err := destinationPackageScene("exclusion-zone", sceneIndex)
	if err != nil {
		return nil, err
	}
	names := exclusionZoneDeploymentGroups[stages[id][stage-1]]
	if id == "boss" && stage == 3 {
		names = []string{"sq_boss"}
	}
	var refs []SensorReference
	for _, name := range names {
		definition, err := scene.sensorNamed(fmt.Sprintf("%08x", transport.Registry), name, 1)
		if err != nil {
			return nil, err
		}
		refs = append(refs, SensorReference{transport.Registry, 1, int16(definition.Index)})
	}
	return refs, nil
}

func exclusionZonePopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	if id == "recover-bracus" {
		cleared, _ := snapshot["clearedActors"].(map[string]any)
		if snapshot["scene"] != "checkpoint" || snapshot["phase"] != "bracus" || snapshot["bracusDeployed"] != true ||
			snapshot["keyEarned"] == true || snapshot["completed"] == true || cleared["bracus"] == true {
			return nil, nil
		}
		commands, err := exclusionZoneBracus(true)
		if err != nil {
			return nil, err
		}
		for _, command := range commands {
			if command.Family == 2 {
				command.Restart, command.ResumeAllocation = true, false
				return []storySensorCommand{command}, nil
			}
		}
		return nil, fmt.Errorf("exclusion recovery lost its exact fixed actor")
	}

	mapBubble := int32(-1)
	switch snapshot["scene"] {
	case "bunker":
		mapBubble = 18
	case "checkpoint":
		mapBubble = 3
	case "valley":
		mapBubble = 26
	}
	interactionID := ""
	switch snapshot["phase"] {
	case "vent", "control", "console", "monitor":
		interactionID, _ = snapshot["phase"].(string)
	}
	commands, err := exclusionZoneInteractionCommands(mapBubble, interactionID, snapshot["ventOpened"] == true)
	if err != nil {
		return nil, err
	}
	commands = append(commands, exclusionZonePlayerTokens(interactionID))
	commands = append(commands, exclusionZoneTriggerCommands(mapBubble, snapshot)...)
	if mapBubble == 18 {
		if snapshot["ventOpened"] == true {
			commands = append(commands, exclusionZoneBunkerPassage("sp_placement_vent._object"))
		}
		if snapshot["controlHacked"] == true {
			commands = append(commands, exclusionZoneBunkerPassage("o_door"))
		}
	}
	appendCohort := func(name string) error {
		cohort, ok := exclusionZoneDeployment(name)
		if !ok || cohort.MapBubble != mapBubble {
			return nil
		}
		batch, err := exclusionZoneCohortCommands(name, snapshot)
		if err == nil {
			commands = append(commands, batch...)
		}
		return err
	}
	if _, ok := exclusionZoneDeploymentGroups[id]; ok {
		if err := appendCohort(id); err != nil {
			return nil, err
		}
		if id == "checkpoint-road" {
			batch, err := exclusionZoneRoadActors(snapshot, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		return commands, nil
	}
	if strings.HasPrefix(id, "transport-") {
		parts := strings.Split(strings.TrimPrefix(id, "transport-"), "-")
		if len(parts) < 2 {
			return nil, fmt.Errorf("invalid Exclusion Zone transport effect")
		}
		var refs []SensorReference
		if parts[1] == "attach" {
			if len(parts) != 3 {
				return nil, fmt.Errorf("invalid passenger effect")
			}
			stage, err := strconv.Atoi(parts[2])
			if err != nil {
				return nil, err
			}
			refs, err = exclusionZonePassengerReferences(parts[0], stage, snapshot)
			if err != nil {
				return nil, err
			}
		}
		batch, err := exclusionZoneTransportCommands(parts[0], parts[1], refs)
		return append(commands, batch...), err
	}
	switch id {
	case "checkpoint-reset":
		// The actual checkpoint transport performs the native manager reset.
		// Withdraw old demand and attachment facts before the new fight starts;
		// a retained generation0 passenger must not borrow an old ACK/clear.
		for _, cohort := range exclusionZoneCohorts {
			if cohort.MapBubble != mapBubble {
				continue
			}
			for _, group := range cohort.Groups {
				state := SquadSensorState{DesiredMemberCounts: resourcePointer(make([]int16, len(group.Counts))),
					passengerAllocationEpoch: fmt.Sprintf("%v/%v", snapshot["scene"], snapshot["sceneEpoch"])}
				if exclusionZonePassengerGroup(group.Name) {
					state.Generation = resourcePointer(uint32(0))
				}
				commands = append(commands, primarySensorCommand(cohort.Registry, group.Name, 1, state))
			}
		}
		for _, transport := range exclusionZoneTransports {
			if transport.Scene != snapshot["scene"] {
				continue
			}
			batch, err := exclusionZoneTransportCommands(transport.ID, "stop", nil)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		return commands, nil
	case "population-restore":
		issued, _ := snapshot["issuedCohorts"].(map[string]any)
		// Fixed order makes recovery output independent of Go map iteration.
		for _, name := range []string{"base-legionaries", "base-phalanx", "base-backups", "sand-centurion", "sand-legionaries", "checkpoint-road", "checkpoint-bunker", "boss-phalanxes", "boss-psions", "boss-legionaries"} {
			if issued[name] != true {
				continue
			}
			if err := appendCohort(name); err != nil {
				return nil, err
			}
			if name == "checkpoint-road" && mapBubble == 3 {
				batch, err := exclusionZoneRoadActors(snapshot, false)
				if err != nil {
					return nil, err
				}
				commands = append(commands, batch...)
			}
		}
		if mapBubble == 3 && snapshot["bracusDeployed"] == true {
			cleared, _ := snapshot["clearedActors"].(map[string]any)
			batch, err := exclusionZoneBracus(cleared["bracus"] != true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		// Current supported replacement retains complete pilot authority. Do
		// not replay old route commands or attached-cohort vectors on refresh.
		return commands, nil
	case "boss-arrival":
		actors, _ := snapshot["clearedActors"].(map[string]any)
		batch, err := exclusionZoneBracus(actors["bracus"] != true)
		return append(commands, batch...), err
	case "bracus":
		commands = append(commands, exclusionZoneLoot(true))
		return commands, nil
	case "key-earned":
		if mapBubble == 3 {
			commands = append(commands, exclusionZoneLoot(false))
		}
		return commands, nil
	case "vent", "control", "console", "monitor", "travel", "finished":
		return commands, nil
	case "assault-1", "assault-2":
		batch, err := exclusionZoneCohortCommands(id, snapshot)
		return append(commands, batch...), err
	default:
		return nil, fmt.Errorf("unknown Exclusion Zone encounter %q", id)
	}
}
