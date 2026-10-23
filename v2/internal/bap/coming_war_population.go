package bap

import "fmt"

// Names, candidate categories and selector/attachment pairs are authored.
// Counts and activation grouping are explicit normal-mode reconstruction;
// neither the candidate arrays nor AI area geometry recover retail quotas.
var comingWarEncounters = map[string]missionEncounter{
	"approach": {3, comingWarImpactsite, "mission_darksnow_impactsite_objective", []missionEncounterGroup{
		{"mid_squad", 3, 1, []int16{2}},
		{"mid_anchor_squad", 3, 1, []int16{1}},
	}},
	"survive": {1, comingWarBase, "mission_darksnow_base_objective", []missionEncounterGroup{
		{"psion_ambush_squad01", 3, 1, []int16{3}},
		{"psion_ambush_squad02", 3, 1, []int16{3}},
	}},
	"escape": {1, comingWarBase, "mission_darksnow_base_objective", []missionEncounterGroup{
		{"hall_phalanx_squad01", 7, 4, []int16{1}},
		{"hall_phalanx_squad02", 8, 5, []int16{1}},
		{"hall_psion_squad", 9, 6, []int16{3}},
	}},
	// Each outdoor cohort is earned by its own source F29 spawn volume.
	// AI selectors and attachment rows are authored; counts remain normal-mode
	// reconstruction. In particular, candidate alternatives are not quotas.
	"airfield": {0, comingWarAirfield, "mission_darksnow_airfield_objective", nil},
	"airfield-upper": {0, comingWarAirfield, "mission_darksnow_airfield_objective", []missionEncounterGroup{
		{"upper_phalanx_squad", 10, 9, []int16{1}},
	}},
	"airfield-elevator": {0, comingWarAirfield, "mission_darksnow_airfield_objective", []missionEncounterGroup{
		{"elevator_psion_squad01", 1, 0, []int16{2}},
		{"elevator_phalanx_squad01", 1, 0, []int16{1}},
	}},
	"airfield-bridge": {0, comingWarAirfield, "mission_darksnow_airfield_objective", []missionEncounterGroup{
		{"lower_bridge_psion_squad01", 6, 5, []int16{3}},
		{"lower_bridge_phalanx_squad01", 6, 5, []int16{1}},
	}},
	"airfield-exfil": {0, comingWarAirfield, "mission_darksnow_airfield_objective", []missionEncounterGroup{
		{"bridge_anchor_squad", 9, 8, []int16{1}},
		{"upper_bridge_phalanx_squad01", 7, 6, []int16{1}},
	}},
}

var comingWarAirfieldWaves = []string{"upper", "elevator", "bridge", "exfil"}

// Restoring earned intent keeps native cohort generations and retired clears.
// A committed wipe instead retires every outdoor cohort before fresh volume
// crossings earn their next generations. Neither path adds an objective gate.
func comingWarAirfieldRecovery(state map[string]any, reset bool) ([]storySensorCommand, error) {
	waves, _ := state["airfieldWaves"].(map[string]any)
	clears, _ := state["airfieldClears"].(map[string]any)
	var commands []storySensorCommand
	for _, name := range comingWarAirfieldWaves {
		if !reset && waves[name] != true {
			continue
		}
		encounter := comingWarEncounters["airfield-"+name]
		for _, group := range encounter.Groups {
			single := encounter
			single.Groups = []missionEncounterGroup{group}
			batch, err := missionEncounterCommands("coming-war", single, reset || clears[group.Name] == true)
			if err != nil {
				return nil, err
			}
			for index := range batch {
				batch[index].Restart = reset
				if !reset && clears[group.Name] != true && batch[index].Family == 1 {
					batch[index].ResumeAllocation = true
				}
			}
			commands = append(commands, batch...)
		}
	}
	return commands, nil
}

func comingWarPopulation(effect string) ([]storySensorCommand, error) {
	if effect == "arena-finished" {
		commands, err := missionEncounterCommands("coming-war", comingWarEncounters["survive"], true)
		if err != nil {
			return nil, err
		}
		// The native death already earned the actor terminal. Retire the
		// fixed allocation only after that death and both squad quotas.
		commands = append(commands, storySensorCommand{Role: 1, Registry: comingWarBase,
			Name: "taken_knight_squad__knight", Family: 2, Restart: true, State: ActorSensorState{}})
		return commands, nil
	}
	encounter, ok := comingWarEncounters[effect]
	if !ok {
		return nil, fmt.Errorf("unknown Coming War encounter %q", effect)
	}
	commands, err := missionEncounterCommands("coming-war", encounter, false)
	if err != nil || effect != "survive" {
		return commands, err
	}
	scene, err := destinationPackageScene("coming-war", 8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("coming-war", scene, comingWarBase, "taken_knight_squad")
	if err != nil {
		return nil, err
	}
	boss, err := missionSquadCommands(scene, missionSquadDefinition{
		Registry: comingWarBase, Name: "taken_knight_squad", Objective: "mission_darksnow_base_objective",
		Selector: 4, Attachment: 2, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: "taken_knight_squad__knight", SquadIndex: 5,
			MemberNameHash: 0xa9226ab6, State: ActorSensorState{Enabled: true}}},
	}, []int16{0}, true)
	if err != nil {
		return nil, err
	}
	return append(commands, boss...), nil
}
