package bap

// missionEncounter keeps authored routing and member categories separate from
// explicit mission population counts. It does not infer when a cohort starts.
type missionEncounterGroup struct {
	Name                 string
	Selector, Attachment int32
	Counts               []int16
}

type missionEncounter struct {
	MapBubble int32
	Registry  uint32
	Objective string
	Groups    []missionEncounterGroup
}

func missionEncounterCommands(catalog string, encounter missionEncounter, retire bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene(catalog, encounter.MapBubble*8)
	if err != nil {
		return nil, err
	}
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		members, err := missionSquadMembers(catalog, scene, encounter.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		counts := group.Counts
		if retire {
			counts = make([]int16, len(counts))
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{
			Registry: encounter.Registry, Name: group.Name, Objective: encounter.Objective,
			Selector: group.Selector, Attachment: group.Attachment, Members: members,
		}, counts, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
