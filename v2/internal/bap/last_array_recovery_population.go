package bap

import "fmt"

const lastArrayRecoverySquad = "amb_smpl_fallen_domec01._squad[1]"

func lastArrayRecoveryExhausted(state map[string]any) bool {
	return state["recoveryExhausted"] == true
}

// The public source declares this cohort and its regular-only candidates. Three
// is reconstructed mission supply, not an authored retail count or kill credit.
// Keep each occurrence's total quota stable as its actual pickups arrive.
func lastArrayRecoveryQuota(state map[string]any) (int16, error) {
	if state == nil {
		return 3, nil
	}
	value, present := state["recoveryQuota"]
	if !present {
		// Older earned snapshots predate this demand. They retain their real
		// pickup serials, and need only the remaining supply on first resume.
		recovered, ok := state["recoveredGhosts"].(float64)
		if !ok || recovered < 0 || recovered > 2 || recovered != float64(int16(recovered)) {
			return 0, fmt.Errorf("invalid Last Array retained pickup count")
		}
		return 3 - int16(recovered), nil
	}
	quota, ok := value.(float64)
	if !ok || quota < 1 || quota > 3 || quota != float64(int16(quota)) {
		return 0, fmt.Errorf("invalid Last Array recovery quota")
	}
	return int16(quota), nil
}

func lastArrayRecoveryPopulation(quota int16, restart bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("patrol_world", 0)
	if err != nil {
		return nil, err
	}
	catalogs, err := publicEncounterCatalogs()
	if err != nil {
		return nil, err
	}
	var found *publicSquadDefinition
	for _, authored := range catalogs["patrol_world"] {
		if authored.MapBubble != scene.MapBubble || authored.StateIndex != scene.StateIndex || authored.StateHash != scene.StateHash {
			continue
		}
		for _, squad := range authored.Squads {
			if squad.Key != "34e80eed" || squad.Index != 7 || squad.Name != lastArrayRecoverySquad {
				continue
			}
			if found != nil {
				return nil, fmt.Errorf("ambiguous Last Array recovery cohort")
			}
			copy := squad
			found = &copy
		}
	}
	if found == nil || found.AIObjective == nil || len(found.Members) != 1 || found.Members[0].NameHash != "74bdfeeb" {
		return nil, fmt.Errorf("missing Last Array recovery source cohort")
	}
	for _, candidates := range found.Members[0].Alternatives {
		if len(candidates) != 1 || candidates[0] != "80cd02c5" {
			return nil, fmt.Errorf("last array recovery candidate differs from observed drop template")
		}
	}
	objective, err := scene.sensorNamed(found.Key, found.AIObjective.Name, 3)
	if err != nil {
		return nil, err
	}
	attachment, err := publicSquadPolicyRow(*found, objective)
	if err != nil {
		return nil, err
	}
	if attachment != 0 || len(found.AIObjective.Policies) == 0 || found.AIObjective.Policies[0].Selector != 2 {
		return nil, fmt.Errorf("last array recovery routing differs from authored policy")
	}
	commands, err := missionSquadCommands(scene, missionSquadDefinition{
		Registry: lastArrayRecoveryWorld, Name: found.Name, Objective: found.AIObjective.Name,
		Selector: 2, Attachment: attachment, CandidateSet: 0, Members: found.Members,
	}, []int16{quota}, restart)
	if err != nil {
		return nil, err
	}
	for i := range commands {
		commands[i].Role = 2
		commands[i].RetainWorld = true
	}
	return commands, nil
}
