package bap

// The authored member label "vandal" is not a combatant identity: the three
// control ambush placements override it to3152fa45. Independent installed
// initializer/interface joins and original actor enables pin these rows.
type lastArrayFixedActor struct {
	ID, Stage, Squad, Name string
	Index, ParentIndex     int
	Member, Combatant      uint32
	Selector, Attachment   int32
	CommandHash            uint32
}

var lastArrayFixedActors = []lastArrayFixedActor{
	{"corridor-fixed", "corridor-ambush", "sq_fallen_corridor01c1", "sq_fallen_corridor01c1__vandal", 14, 13, 0x74bdfeeb, 0xf0b819f4, 6, 3, 0xb16e26c0},
	{"guards-fixed-1", "guards", "sq_fallen_ctrlambush01", "sq_fallen_ctrlambush01__vandal", 33, 32, 0x74bdfeeb, 0x3152fa45, 22, 21, 0xb16e26c0},
	{"guards-fixed-2", "guards", "sq_fallen_ctrlambush02", "sq_fallen_ctrlambush02__vandal", 35, 34, 0x74bdfeeb, 0x3152fa45, 22, 21, 0x4ecfa2f9},
	{"guards-fixed-3", "guards", "sq_fallen_ctrlambush03", "sq_fallen_ctrlambush03__vandal", 37, 36, 0x74bdfeeb, 0x3152fa45, 22, 21, 0xb16e26c0},
}

func lastArrayFixedActorCommands(state map[string]any) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("last-array", 72)
	if err != nil {
		return nil, err
	}
	released, _ := state["routeReleased"].(map[string]any)
	cleared, _ := state["fixedClears"].(map[string]any)
	var commands []storySensorCommand
	for _, actor := range lastArrayFixedActors {
		if released[actor.Stage] != true {
			continue
		}
		members, err := missionSquadMembers("last-array", scene, lastArrayRoom, actor.Squad)
		if err != nil {
			return nil, err
		}
		// b16e26c0 names act_fallen_intro_vandal_drop in both installed AI
		// interfaces. The second captured hash remains unnamed. Preserve the
		// typed request and stable cursor revision, without inventing its action.
		actorState := ActorSensorState{Enabled: cleared[actor.ID] != true,
			Commands: &ActorCommandChanges{Revision: 1, Entries: []*ActorCommand{{
				Key: ActorHashCommand{Unknown00: actor.CommandHash}, Value: ActorEmptyValue{Schema: 0x808007b3},
			}}}}
		definition := missionSquadDefinition{Registry: lastArrayRoom, Name: actor.Squad, Objective: "obj_dome_c_m4_fallen",
			Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
			FixedActors: []missionFixedActorDefinition{{Name: actor.Name, SquadIndex: actor.ParentIndex, MemberNameHash: actor.Member, State: actorState}}}
		// Fixed actors allocate independently. Their parent categories stay0;
		// fresh admission restores a missing allocation, never refresh-refills.
		batch, err := missionSquadCommands(scene, definition, make([]int16, len(members)), false)
		if err != nil {
			return nil, err
		}
		for index := range batch {
			switch value := batch[index].State.(type) {
			case SquadSensorState:
				batch[index].ResumeAllocation = true
			case ActorSensorState:
				batch[index].ResumeAllocation = value.Enabled
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}
