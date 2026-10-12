package bap

import "fmt"

const swordCrotaBanukSquad = "pf_encounter_simple_henge_wave1_b._squad[1]"

type swordCrotaFixedActor struct {
	ID, Squad, Name, Objective string
	SquadIndex                 int
	Member, Combatant          uint32
	Selector, Attachment       int32
}

var swordCrotaFixedActors = []swordCrotaFixedActor{
	{"overlook-knight", "sq_overlook_anchor1", "sq_overlook_anchor1__knight_boomer", "obj_uppercitadel_m4", 9, 0x03e65e8d, 0xcfff7271, 1, 0},
	{"wizard", "sq_chainroom_anchor1", "sq_chainroom_anchor1__wizard", "obj_uppercitadel_m4", 14, 0xbee2e8f0, 0xc8a8589f, 1, 0},
	{"prince-1", "sq_chainroom_wave1_major1", "sq_chainroom_wave1_major1__major_knight_cleaver", "obj_uppercitadel_m4_w1", 35, 0xc8f4d55b, 0xeb3f4988, 1, 0},
	{"prince-2", "sq_chainroom_wave2_major1", "sq_chainroom_wave2_major1__major_knight_cleaver", "obj_uppercitadel_m4_w2", 42, 0xc8f4d55b, 0xeb3f4989, 1, 0},
	{"prince-3", "sq_chainroom_wave3_major1", "sq_chainroom_wave3_major1__major_knight_cleaver", "obj_uppercitadel_m4_w3", 49, 0xc8f4d55b, 0xeb3f498a, 1, 0},
}

// Exact selectors, attachment rows and candidates; finite counts/release timing
// are reconstruction. Supports never duplicate their independent fixed actors.
var swordCrotaSupports = map[string][]missionEncounter{
	"intro": {{12, swordCrotaRoom, "obj_uppercitadel_m4_w0", []missionEncounterGroup{
		{"sq_chainroom_wave0_melee3", 1, 0, []int16{1, 1}},
		{"sq_chainroom_wave0_support2", 1, 0, []int16{1, 1}},
	}}},
	"princes": {
		{12, swordCrotaRoom, "obj_uppercitadel_m4_w1", []missionEncounterGroup{{"sq_chainroom_wave1_melee1", 1, 0, []int16{1, 1}}}},
		{12, swordCrotaRoom, "obj_uppercitadel_m4_w2", []missionEncounterGroup{{"sq_chainroom_wave2_support3", 1, 0, []int16{1, 1}}}},
		{12, swordCrotaRoom, "obj_uppercitadel_m4_w3", []missionEncounterGroup{{"sq_chainroom_wave3_melee3", 1, 0, []int16{1, 1}}}},
	},
}

func swordCrotaFixedCommands(id string, state map[string]any, retire bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("sword-crota", 96)
	if err != nil {
		return nil, err
	}
	cleared, _ := state["clearedActors"].(map[string]any)
	for _, actor := range swordCrotaFixedActors {
		if actor.ID != id {
			continue
		}
		members, err := missionSquadMembers("sword-crota", scene, swordCrotaRoom, actor.Squad)
		if err != nil {
			return nil, err
		}
		return missionSquadCommands(scene, missionSquadDefinition{
			Registry: swordCrotaRoom, Name: actor.Squad, Objective: actor.Objective,
			Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
			FixedActors: []missionFixedActorDefinition{{Name: actor.Name, SquadIndex: actor.SquadIndex,
				MemberNameHash: actor.Member, State: ActorSensorState{Enabled: !retire && cleared[id] != true}}},
		}, make([]int16, len(members)), !retire)
	}
	return nil, fmt.Errorf("unknown Sword of Crota fixed actor %s", id)
}

func swordCrotaSupportCommands(id string, state map[string]any, retire bool) ([]storySensorCommand, error) {
	encounters, exists := swordCrotaSupports[id]
	if !exists {
		return nil, fmt.Errorf("unknown Sword of Crota support stage %s", id)
	}
	cleared, _ := state["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, encounter := range encounters {
		for _, group := range encounter.Groups {
			one := encounter
			one.Groups = []missionEncounterGroup{group}
			batch, err := missionEncounterCommands("sword-crota", one, retire || cleared[group.Name] == true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	}
	return commands, nil
}

func swordCrotaBanukCommands(retire bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("moon_world", 16)
	if err != nil {
		return nil, err
	}
	catalogs, err := publicEncounterCatalogs()
	if err != nil {
		return nil, err
	}
	var found *publicSquadDefinition
	for _, authored := range catalogs["moon_world"] {
		if authored.MapBubble != scene.MapBubble || authored.StateIndex != scene.StateIndex || authored.StateHash != scene.StateHash {
			continue
		}
		for _, squad := range authored.Squads {
			if squad.Key != "bb01bfea" || squad.Index != 53 || squad.Name != swordCrotaBanukSquad {
				continue
			}
			if found != nil {
				return nil, fmt.Errorf("ambiguous Banuk world cohort")
			}
			copy := squad
			found = &copy
		}
	}
	if found == nil || found.AIObjective == nil || len(found.Members) != 2 ||
		found.Members[0].NameHash != "c023e2d2" || found.Members[1].NameHash != "ea0076e8" {
		return nil, fmt.Errorf("missing exact Banuk source cohort")
	}
	counts := []int16{2, 1}
	if retire {
		counts = []int16{0, 0}
	}
	commands, err := missionSquadCommands(scene, missionSquadDefinition{
		Registry: swordCrotaHenge, Name: found.Name, Objective: "pf_encounter_simple_henge_wave1_b._objective",
		Selector: 1, Attachment: 0, Members: found.Members,
	}, counts, true)
	if err != nil {
		return nil, err
	}
	for i := range commands {
		commands[i].Role = 2
		commands[i].RetainWorld = true
	}
	return commands, nil
}
