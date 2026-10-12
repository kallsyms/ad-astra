package bap

import "fmt"

type darkBeyondFixedActor struct {
	ID, Squad, Name      string
	Registry             uint32
	Map, SquadIndex      int32
	Member, Combatant    uint32
	Selector, Attachment int32
}

// These fixed members have independent Family2 placement authority. Every
// corresponding Family1 category receives zero dynamic demand. Combatant names
// use initializer+10 or the base AI interface+4 fallback, in normal tier zero.
var darkBeyondFixedActors = []darkBeyondFixedActor{
	{"interior-back-1", "sq_interior_back", "sq_interior_back__dreg_pistol", darkBeyondAccelerator, 1, 11, 0xa2d60243, 0x54cfab9c, 2, 1},
	{"interior-back-2", "sq_interior_back", "sq_interior_back__dreg_pistol_1", darkBeyondAccelerator, 1, 11, 0x6a6058e3, 0xda8e81b1, 2, 1},
	{"interior-back-3", "sq_interior_back", "sq_interior_back__dreg_pistol_2", darkBeyondAccelerator, 1, 11, 0x6a6058e0, 0x54cfab9c, 2, 1},
	{"interior-melee", "sq_interior_melee", "sq_interior_melee__dreg_knife", darkBeyondAccelerator, 1, 15, 0x9c044c39, 0x3152fa45, 2, 1},
	{"interior-front-1", "sq_interior_front", "sq_interior_front__dreg_pistol", darkBeyondAccelerator, 1, 17, 0xa2d60243, 0x54cfab9c, 2, 1},
	{"interior-front-2", "sq_interior_front", "sq_interior_front__dreg_pistol_1", darkBeyondAccelerator, 1, 17, 0x6a6058e3, 0x54cfab9c, 2, 1},
	{"interior-front-3", "sq_interior_front", "sq_interior_front__dreg_pistol_2", darkBeyondAccelerator, 1, 17, 0x6a6058e0, 0x54cfab9c, 2, 1},
	{"interior-captain", "sq_interior_front", "sq_interior_front__vandal", darkBeyondAccelerator, 1, 17, 0x74bdfeeb, 0xf0b819f4, 2, 1},
	{"gate-knight", "sq_gate_knights", "sq_gate_knights__knight", darkBeyondTemple, 3, 14, 0xa9226ab6, 0xcfff7271, 6, 4},
	{"gate-acolyte-a", "sq_gate_knights", "sq_gate_knights__trooper_a", darkBeyondTemple, 3, 14, 0x0d746c0a, 0xb0d362c7, 6, 4},
	{"gate-acolyte-b", "sq_gate_knights", "sq_gate_knights__trooper_b", darkBeyondTemple, 3, 14, 0x0d746c09, 0xb0d362c7, 6, 4},
	{"gate-acolyte-c", "sq_gate_knights", "sq_gate_knights__trooper_c", darkBeyondTemple, 3, 14, 0x0d746c08, 0xb0d362c7, 6, 4},
	{"gate-thrall-a", "sq_gate_thrall_intro", "sq_gate_thrall_intro__thrall_a", darkBeyondTemple, 3, 19, 0x271e0082, 0x7f0881b5, 6, 4},
	{"gate-thrall-b", "sq_gate_thrall_intro", "sq_gate_thrall_intro__thrall_b", darkBeyondTemple, 3, 19, 0x271e0081, 0x7f0881b5, 6, 4},
	{"gate-thrall-c", "sq_gate_thrall_intro", "sq_gate_thrall_intro__thrall_c", darkBeyondTemple, 3, 19, 0x271e0080, 0x7f0881b5, 6, 4},
	{"vurok", "sq_court_high_b", "sq_court_high_b__major", darkBeyondTemple, 3, 31, 0x4a3554b4, 0x781045b0, 8, 6},
}

// Both dynamic cohorts have an authored placement region. These quantities and
// the finite two-wave ordering are explicit reconstruction, not candidate counts.
var darkBeyondDynamicEncounters = map[string]missionEncounter{
	"defense-1":    {1, darkBeyondAccelerator, "obj_accelerator_ch1", []missionEncounterGroup{{"sq_drop_initial", 6, 4, []int16{3, 1}}}},
	"defense-2":    {1, darkBeyondAccelerator, "obj_accelerator_ch1", []missionEncounterGroup{{"sq_drop_d", 6, 4, []int16{3, 1, 1, 1}}}},
	"temple-court": {3, darkBeyondTemple, "obj_launchtubes_ch01_m03_friendly", []missionEncounterGroup{{"sq_court_low_b", 8, 6, []int16{3, 1}}}},
}

func darkBeyondFixedCommands(mapBubble int32, squadName string, snapshot map[string]any, retire bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("moon", mapBubble*8)
	if err != nil {
		return nil, err
	}
	var definition missionSquadDefinition
	cleared, _ := snapshot["clearedActors"].(map[string]any)
	for _, actor := range darkBeyondFixedActors {
		if actor.Map != mapBubble || actor.Squad != squadName {
			continue
		}
		if definition.Name == "" {
			objective := "obj_accelerator_ch1"
			if mapBubble == 3 {
				objective = "obj_launchtubes_ch01_m03_friendly"
			}
			members, err := missionSquadMembers("moon", scene, actor.Registry, squadName)
			if err != nil {
				return nil, err
			}
			definition = missionSquadDefinition{Registry: actor.Registry, Name: squadName, Objective: objective,
				Selector: actor.Selector, Attachment: actor.Attachment, Members: members}
		}
		definition.FixedActors = append(definition.FixedActors, missionFixedActorDefinition{
			Name: actor.Name, SquadIndex: int(actor.SquadIndex), MemberNameHash: actor.Member,
			State: ActorSensorState{Enabled: !retire && cleared[actor.ID] != true}})
	}
	if definition.Name == "" {
		return nil, fmt.Errorf("unknown Dark Beyond fixed squad %s", squadName)
	}
	return missionSquadCommands(scene, definition, make([]int16, len(definition.Members)), !retire)
}
