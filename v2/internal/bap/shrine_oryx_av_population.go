package bap

import (
	"fmt"
	"strings"
)

// These source-owned approaches have no clearance gate. One member per selected
// category is a conservative reconstruction; unused siblings remain inventoried.
// AI selectors/rows are installed routing choices, not desired crowd counts.
var shrineOryxApproaches = map[string]missionEncounter{
	"gate-entry": {12, shrineOryxGatehouse, "obj_uppercitadel_m6", []missionEncounterGroup{
		{"sq_entry_trooper_a", 1, 0, []int16{1}},
	}},
	"gate-ledge": {12, shrineOryxGatehouse, "obj_uppercitadel_m6", []missionEncounterGroup{
		{"sq_ledge_dreg_a", 4, 2, []int16{1}},
		{"sq_ledge_vandal_a", 8, 5, []int16{1}},
	}},
	"gate-temple": {12, shrineOryxGatehouse, "obj_uppercitadel_m6", []missionEncounterGroup{
		{"sq_chain_wizard", 9, 6, []int16{1}},
		{"sq_temple_shank_a", 11, 8, []int16{1}},
		{"sq_temple_vandal_a", 13, 9, []int16{1}},
	}},
	"gate-hall": {12, shrineOryxGatehouse, "obj_uppercitadel_m6", []missionEncounterGroup{
		{"sq_hall_dreg_a", 17, 12, []int16{1}},
		{"sq_hall_vandal_a", 17, 12, []int16{1}},
	}},
	"wisdom-fallen": {13, shrineOryxWisdom, "obj_wisdom_m6", []missionEncounterGroup{
		{"sq_slope_dreg_a", 1, 0, []int16{1, 1}},
	}},
	"wisdom-neck": {13, shrineOryxWisdom, "obj_wisdom_m6", []missionEncounterGroup{
		{"sq_ledge_dreg_a", 5, 3, []int16{1}},
		{"sq_neck_knight", 7, 5, []int16{1}},
	}},
	"wisdom-reactor": {13, shrineOryxWisdom, "obj_wisdom_m6", []missionEncounterGroup{
		{"sq_reactor_knight", 9, 7, []int16{1}},
		{"sq_reactor_anchor", 10, 8, []int16{1, 1}},
	}},
	"reactor-entry": {9, shrineOryxReactor, "obj_reactor_m6", []missionEncounterGroup{
		{"sq_ledge_dreg_a", 1, 0, []int16{1}},
		{"sq_entry_trooper_a", 2, 1, []int16{1}},
	}},
	"reactor-storage": {9, shrineOryxReactor, "obj_reactor_m6", []missionEncounterGroup{
		{"sq_storage_trooper_a", 7, 5, []int16{1}},
		{"sq_storage_thrall_a", 7, 5, []int16{1}},
	}},
	"reactor-foyer": {9, shrineOryxReactor, "obj_reactor_m6", []missionEncounterGroup{
		{"sq_foyer_thrall_a", 9, 7, []int16{1}},
		{"sq_foyer_knight", 9, 7, []int16{1}},
	}},
}

var shrineOryxApproachOrder = []string{
	"gate-entry", "gate-ledge", "gate-temple", "gate-hall",
	"wisdom-fallen", "wisdom-neck", "wisdom-reactor",
	"reactor-entry", "reactor-storage", "reactor-foyer",
}

// The normal candidate placement names are the native combat identities;
// fixed member hashes remain separate. Alternate tier identities are not used.
var shrineOryxApproachCombatants = map[string]uint32{
	"servitor": 0xa782a702, "bridge-knight": 0x8b748bb7, "storage-ogre": 0xe130f576,
}

var shrineOryxApproachActors = map[string]string{
	"gate-ledge": "servitor", "wisdom-fallen": "bridge-knight", "reactor-storage": "storage-ogre",
}

func shrineOryxApproachCommands(id string, snapshot map[string]any, retire bool) ([]storySensorCommand, error) {
	encounter, found := shrineOryxApproaches[id]
	if !found {
		return nil, fmt.Errorf("unknown Shrine approach %q", id)
	}
	allClears, _ := snapshot["approachClears"].(map[string]any)
	cleared, _ := allClears[id].(map[string]any)
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		one := encounter
		one.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("shrine-oryx", one, retire || cleared[group.Name] == true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	if actor := shrineOryxApproachActors[id]; actor != "" {
		clearedActors, _ := snapshot["clearedActors"].(map[string]any)
		batch, err := shrineOryxFixed(actor, retire || clearedActors[actor] == true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func shrineOryxResumeCommands(commands []storySensorCommand) {
	for i := range commands {
		command := &commands[i]
		switch state := command.State.(type) {
		case ActorSensorState:
			command.Restart = false
			command.ResumeAllocation = state.Enabled
		case SquadSensorState:
			command.Restart = false
			live := false
			if state.DesiredMemberCounts != nil {
				for _, count := range *state.DesiredMemberCounts {
					live = live || count > 0
				}
			}
			for _, actor := range commands {
				if enabled, ok := actor.State.(ActorSensorState); ok && enabled.Enabled && actor.Registry == command.Registry && strings.HasPrefix(actor.Name, command.Name+"__") {
					live = true
				}
			}
			command.ResumeAllocation = live
		}
	}
}
