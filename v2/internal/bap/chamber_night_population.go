package bap

import (
	"fmt"
	"strings"
)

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

// Source membership and firing-area routing are independent of the conservative
// one-per-category demand. These approach cohorts never gate ritual progress.
var chamberNightApproaches = map[string]missionEncounter{
	"temple-gate": {3, chamberNightTemple, "obj_launchtubes_ch01_m03_friendly", []missionEncounterGroup{
		{"sq_gate_knights", 6, 5, []int16{1}},
	}},
	"temple-court": {3, chamberNightTemple, "obj_launchtubes_ch01_m03_friendly", []missionEncounterGroup{
		{"sq_court_low_b", 5, 4, []int16{1, 1}},
		{"sq_court_high_b", 5, 4, []int16{1, 1}},
	}},
	"temple-tube": {3, chamberNightTemple, "obj_launchtubes_ch01_m03_friendly", []missionEncounterGroup{
		{"sq_tube_rear", 11, 9, []int16{1, 1}},
		{"sq_tube_rear_upper", 11, 9, []int16{1, 1}},
		{"sq_tube_thrall_a", 11, 9, []int16{1, 1}},
	}},
	"temple-exit": {3, chamberNightTemple, "obj_launchtubes_ch01_m03_friendly", []missionEncounterGroup{
		{"sq_end_center_b", 14, 11, []int16{1}},
		{"sq_end_center_thrall", 14, 11, []int16{1, 1}},
	}},
	"grave-cave": {11, chamberNightGrave, "obj_strength_m5", []missionEncounterGroup{
		{"sq_cave_thrall", 3, 2, []int16{1}},
		{"sq_cave_floor", 3, 2, []int16{1, 1}},
		{"sq_cave_ledge", 3, 2, []int16{1, 1}},
	}},
	"grave-tower": {11, chamberNightGrave, "obj_strength_m5", []missionEncounterGroup{
		{"sq_tower", 3, 2, []int16{1, 1, 1}},
		{"sq_bridge", 3, 2, []int16{1}},
	}},
	"grave-guard": {11, chamberNightGrave, "obj_strength_m5", []missionEncounterGroup{
		{"sq_annex_troopers", 7, 6, []int16{1, 1}},
		{"sq_m5_thrall_a", 7, 6, []int16{1, 1, 1}},
	}},
}

func chamberNightApproachCommands(id string, state map[string]any, retire bool) ([]storySensorCommand, error) {
	encounter, exists := chamberNightApproaches[id]
	if !exists {
		return nil, fmt.Errorf("unknown Chamber of Night approach %s", id)
	}
	cleared, _ := state["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		one := encounter
		one.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("chamber-night", one, retire || cleared[group.Name] == true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

// Restore from the published allocation. A zero-demand parent can own enabled
// fixed actors, while cleared actors and retired producers never opt in.
func chamberNightResumeCommands(commands []storySensorCommand) {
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

// Recover only an unavailable required F2 whose old observation proof was lost.
// The mission outbox owns this one intent; its normal restore keeps the new life.
// Zero-demand parents, healthy siblings and support cohorts are not restarted.
func chamberNightRecoverActorCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	name := ""
	for _, witch := range chamberNightWitches {
		if witch.ID == id {
			name = witch.Name
		}
	}
	if name == "" {
		return nil, fmt.Errorf("unknown Chamber required actor %q", id)
	}
	cleared, _ := snapshot["clearedActors"].(map[string]any)
	if snapshot["completed"] == true || cleared[id] == true {
		return nil, nil
	}
	if snapshot["interrupted"] == true {
		return nil, errStoryStreamPending
	}
	if snapshot["scene"] != "grave" || snapshot["phase"] != "kill-witches" || snapshot["ritualReached"] != true || snapshot["witchesCleared"] == true {
		return nil, nil
	}
	batch, err := chamberNightWitchCommands(snapshot, false)
	if err != nil {
		return nil, err
	}
	var recovered []storySensorCommand
	for _, command := range batch {
		if command.Family == 2 && command.Name == name {
			command.Restart, command.ResumeAllocation = true, false
			recovered = append(recovered, command)
		}
	}
	if len(recovered) != 1 {
		return nil, fmt.Errorf("required actor recovery resolved %d F2 controllers", len(recovered))
	}
	return recovered, nil
}
