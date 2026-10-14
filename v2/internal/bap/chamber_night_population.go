package bap

import "fmt"

type chamberNightWitch struct {
	ID, Name string
	Member   uint32
}

var chamberNightWitches = []chamberNightWitch{
	{"witch-a", "sq_dark_ritual__wizard_a", 0x9ef3847c},
	{"witch-b", "sq_dark_ritual__wizard_b", 0x9ef3847f},
	{"witch-c", "sq_dark_ritual__wizard_c", 0x9ef3847e},
}

// Selector1/row0 addresses only local firing area78. The three finite waves
// and quantities are explicit reconstruction; source member alternatives are
// neither counts nor a decoded retail schedule. Normal tier0 selects one
// Telthor producer, leaving the alternative tier2 controller without demand.
var chamberNightEncounters = map[string]missionEncounter{
	"wave-1": {11, chamberNightRitual, "obj_strength_ch1", []missionEncounterGroup{
		{"sq_thrall", 1, 0, []int16{3}},
		{"sq_knights_a", 1, 0, []int16{1, 1, 1, 1}},
		{"sq_troopers_a", 1, 0, []int16{2}},
	}},
	"wave-2": {11, chamberNightRitual, "obj_strength_ch1", []missionEncounterGroup{
		{"sq_thrall_exploders_b1", 1, 0, []int16{1, 1}},
		{"sq_knights_b", 1, 0, []int16{1, 1}},
		{"sq_troopers_b", 1, 0, []int16{2}},
	}},
	"wave-3": {11, chamberNightRitual, "obj_strength_ch1", []missionEncounterGroup{
		{"sq_minibosses", 1, 0, []int16{1}},
		{"sq_thrall_miniboss", 1, 0, []int16{1, 1, 1}},
		{"sq_troopers_c", 1, 0, []int16{2}},
	}},
}

func chamberNightWitchCommands(state map[string]any, retire bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("chamber-night", 88)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("chamber-night", scene, chamberNightRitual, "sq_dark_ritual")
	if err != nil {
		return nil, err
	}
	definition := missionSquadDefinition{Registry: chamberNightRitual, Name: "sq_dark_ritual",
		Objective: "obj_strength_ch1", Selector: 1, Attachment: 0, Members: members}
	cleared, _ := state["clearedActors"].(map[string]any)
	for _, witch := range chamberNightWitches {
		definition.FixedActors = append(definition.FixedActors, missionFixedActorDefinition{
			Name: witch.Name, SquadIndex: 32, MemberNameHash: witch.Member,
			State: ActorSensorState{Enabled: !retire && cleared[witch.ID] != true},
		})
	}
	return missionSquadCommands(scene, definition, make([]int16, len(members)), !retire)
}

func chamberNightWaveCommands(id string, state map[string]any, retire bool) ([]storySensorCommand, error) {
	encounter, exists := chamberNightEncounters[id]
	if !exists {
		return nil, fmt.Errorf("unknown Chamber of Night wave %s", id)
	}
	cleared, _ := state["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		one := encounter
		one.Groups = []missionEncounterGroup{group}
		name := group.Name
		if name == "sq_minibosses" {
			name = "telthor"
		}
		batch, err := missionEncounterCommands("chamber-night", one, retire || cleared[name] == true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
