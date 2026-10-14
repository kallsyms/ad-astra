package bap

import "fmt"

// Exact selectors name installed AI policies; finite demand and wave assignment
// reconstruct the ordinary mission. Alternatives remain entity choices.
var exclusionZoneCohorts = map[string]missionEncounter{
	"assault-1": {18, exclusionZoneBunker, "obj_plains_m01", []missionEncounterGroup{
		{"sq_base_phalanx", 2, 1, []int16{2}},
		{"sq_base_legionary_a", 2, 1, []int16{2}},
		{"sq_base_legionary_b", 2, 1, []int16{2}},
		{"sq_base_legionary_c", 2, 1, []int16{2}},
	}},
	"assault-2": {18, exclusionZoneBunker, "obj_plains_m01", []missionEncounterGroup{
		{"sq_sand_legionary_a", 4, 2, []int16{3}},
		{"sq_sand_legionary_b", 5, 3, []int16{3}},
		{"sq_sand_legionary_c", 6, 4, []int16{2}},
		{"sq_anchor_phalanx", 8, 5, []int16{2}},
		{"sq_anchor_centurion", 8, 5, []int16{1}},
	}},
	"checkpoint-guards": {3, exclusionZoneCheckpoint, "obj_checkpoint_m01", []missionEncounterGroup{
		{"sq_bunker_legionary_a", 6, 3, []int16{1}},
		{"sq_bunker_legionary_b", 7, 4, []int16{1}},
		{"sq_bunker_legionary_c", 8, 5, []int16{1}},
		{"sq_bunker_legionary_d", 8, 5, []int16{1}},
		{"sq_bunker_phalanx", 8, 5, []int16{1}},
	}},
	"bracus-support": {3, exclusionZoneCheckpoint, "obj_checkpoint_m01", []missionEncounterGroup{
		{"sq_boss_phalanx_a", 11, 7, []int16{1}},
		{"sq_boss_phalanx_b", 11, 7, []int16{1}},
		{"sq_boss_phalanx_c", 11, 7, []int16{1}},
		{"sq_boss_psion_a", 12, 8, []int16{1}},
		{"sq_boss_psion_b", 12, 8, []int16{1}},
		{"sq_boss_psion_c", 12, 8, []int16{1}},
		{"sq_boss_legionary_a", 14, 9, []int16{1}},
		{"sq_boss_legionary_b", 15, 10, []int16{1}},
	}},
}

func exclusionZoneCohortCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	cohort, ok := exclusionZoneCohorts[id]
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
			Objective: cohort.Objective, Selector: group.Selector, Attachment: group.Attachment, Members: members}, counts, true)
		if err != nil {
			return nil, err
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
	return missionSquadCommands(scene, missionSquadDefinition{
		Registry: exclusionZoneCheckpoint, Name: "sq_boss", Objective: "obj_checkpoint_m01",
		Selector: 16, Attachment: 11, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: "sq_boss__boss", SquadIndex: 14,
			MemberNameHash: 0x5cfe4c22, State: ActorSensorState{Enabled: enabled}}},
	}, []int16{0}, true)
}

func exclusionZoneBunkerPassage(name string) storySensorCommand {
	// Both placed wrappers resolve a DeviceGroup component. Target1 is the
	// reconstructed open demand; actual motion and passage require native proof.
	return storySensorCommand{Role: 1, Registry: exclusionZoneBunker, Name: name, Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}}
}

func exclusionZonePopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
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
	for _, interaction := range exclusionZoneInteractions {
		if interaction.ID == id && interaction.Map == mapBubble {
			interactionID = id
		}
	}
	commands, err := exclusionZoneInteractionCommands(mapBubble, interactionID, snapshot["ventOpened"] == true)
	if err != nil {
		return nil, err
	}
	commands = append(commands, exclusionZonePlayerTokens(interactionID))
	if mapBubble == 18 {
		if snapshot["ventOpened"] == true {
			commands = append(commands, exclusionZoneBunkerPassage("sp_placement_vent._object"))
		}
		if snapshot["controlHacked"] == true {
			commands = append(commands, exclusionZoneBunkerPassage("o_door"))
		}
	}
	if _, ok := exclusionZoneCohorts[id]; ok {
		batch, err := exclusionZoneCohortCommands(id, snapshot)
		if err != nil {
			return nil, err
		}
		return append(commands, batch...), nil
	}
	switch id {
	case "vent", "control", "monitor", "travel", "finished":
		return commands, nil
	case "console":
		guards, err := exclusionZoneCohortCommands("checkpoint-guards", snapshot)
		if err != nil {
			return nil, err
		}
		return append(commands, guards...), nil
	case "bracus":
		actors, _ := snapshot["clearedActors"].(map[string]any)
		boss, err := exclusionZoneBracus(actors["bracus"] != true)
		if err != nil {
			return nil, err
		}
		guards, err := exclusionZoneCohortCommands("bracus-support", snapshot)
		if err != nil {
			return nil, err
		}
		commands = append(commands, exclusionZoneLoot(true))
		commands = append(commands, boss...)
		return append(commands, guards...), nil
	case "key-earned":
		if mapBubble == 3 {
			commands = append(commands, exclusionZoneLoot(false))
		}
		return commands, nil
	default:
		return nil, fmt.Errorf("unknown Exclusion Zone encounter %q", id)
	}
}
