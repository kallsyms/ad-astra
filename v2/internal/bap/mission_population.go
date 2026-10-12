package bap

import (
	"fmt"
	"strconv"
)

// Mission populations keep authored routing separate from reconstructed counts.
// Selector is a hash-table slot; Attachment is an AI policy row. They are not
// interchangeable, even when a particular objective happens to align them.
type missionPopulation struct {
	Name                 string
	Count                int16
	Objective            int16
	Selector, Attachment int32
}

func missionPopulationCommands(registry uint32, groups ...missionPopulation) []storySensorCommand {
	commands := make([]storySensorCommand, 0, len(groups))
	for _, group := range groups {
		state := SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{group.Count})}
		if group.Count > 0 {
			state = missionRoutedSquadState(SensorReference{registry, 3, group.Objective}, group.Selector, group.Attachment, []int16{group.Count})
		}
		// A zero quota stops replenishment but does not retire existing actors
		// in native0020d1dc. A fresh generation with reset mode0 also runs
		// 0024808c, disposing and detaching the previous cohort. Publication
		// receipts retain this generation across retries of the same command.
		commands = append(commands, storySensorCommand{Role: 1, Registry: registry,
			Name: group.Name, Family: 1, Restart: true, State: state})
	}
	return commands
}

func missionRoutedSquadState(objective SensorReference, selector, attachment int32, counts []int16) SquadSensorState {
	return SquadSensorState{
		AIObjective: &objective, DesiredMemberCounts: resourcePointer(append([]int16(nil), counts...)),
		Unknown68: &selector, ObjectiveAttachment: &attachment,
	}
}

// missionSquadDefinition combines authored identities/candidates with one
// explicitly reconstructed AI routing policy. Candidate counts never imply
// desired population. Fixed actor bindings come from their80800904 definitions.
type missionSquadDefinition struct {
	Registry             uint32
	Name, Objective      string
	Selector, Attachment int32
	CandidateSet         int8
	Members              []publicSquadMember
	FixedActors          []missionFixedActorDefinition
}

type missionFixedActorDefinition struct {
	Name           string
	SquadIndex     int
	MemberNameHash uint32
	State          ActorSensorState
}

// Resolve every target before returning any commands. A fixed member has
// independent actor authority and must not also acquire dynamic squad demand.
func missionSquadCommands(scene packageSceneDefinition, definition missionSquadDefinition, counts []int16, restart bool) ([]storySensorCommand, error) {
	registry := fmt.Sprintf("%08x", definition.Registry)
	squad, err := scene.sensorNamed(registry, definition.Name, 1)
	if err != nil {
		return nil, err
	}
	if len(counts) != len(definition.Members) || len(counts) == 0 || len(counts) > 8 || definition.CandidateSet < 0 || definition.CandidateSet > 2 {
		return nil, fmt.Errorf("squad %s demand does not match authored member categories", definition.Name)
	}
	for i, count := range counts {
		if count < 0 || count > 0 && len(definition.Members[i].Alternatives[definition.CandidateSet]) == 0 {
			return nil, fmt.Errorf("squad %s member %d has unsupported demand", definition.Name, i)
		}
	}
	objective, err := scene.sensorNamed(registry, definition.Objective, 3)
	if err != nil {
		return nil, err
	}
	if definition.Selector < 0 || definition.Attachment < 0 {
		return nil, fmt.Errorf("squad %s has invalid AI routing policy", definition.Name)
	}
	state := missionRoutedSquadState(SensorReference{definition.Registry, 3, int16(objective.Index)}, definition.Selector, definition.Attachment, counts)
	state.MemberSelection = &SquadMemberSelection{CandidateSet: definition.CandidateSet}
	commands := []storySensorCommand{{Role: 1, Registry: definition.Registry, Name: definition.Name, Family: 1, Restart: restart, State: state}}
	seen := make(map[string]bool)
	for _, actor := range definition.FixedActors {
		if seen[actor.Name] || actor.SquadIndex != squad.Index {
			return nil, fmt.Errorf("fixed actor %s has duplicate or foreign squad binding", actor.Name)
		}
		seen[actor.Name] = true
		if _, err := scene.sensorNamed(registry, actor.Name, 2); err != nil {
			return nil, err
		}
		memberIndex := -1
		for i, member := range definition.Members {
			hash, err := strconv.ParseUint(member.NameHash, 16, 32)
			if err != nil {
				return nil, fmt.Errorf("invalid authored member hash %q", member.NameHash)
			}
			if uint32(hash) == actor.MemberNameHash {
				if memberIndex >= 0 {
					return nil, fmt.Errorf("fixed actor %s has ambiguous member binding", actor.Name)
				}
				memberIndex = i
			}
		}
		if memberIndex < 0 || counts[memberIndex] != 0 {
			return nil, fmt.Errorf("fixed actor %s requires its own zero-demand member category", actor.Name)
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: definition.Registry, Name: actor.Name, Family: 2, Restart: restart, State: actor.State})
	}
	return commands, nil
}
