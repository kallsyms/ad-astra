package bap

import "fmt"

type shrineOryxFixedActor struct {
	Map                  int32
	Registry             uint32
	Squad, Actor, AI     string
	Selector, Attachment int32
	SquadIndex           int
	Member               uint32
}

var shrineOryxFixedActors = map[string]shrineOryxFixedActor{
	"frigoris": {12, shrineOryxGatehouse, "sq_hall_captain", "sq_hall_captain__captain_major", "obj_uppercitadel_m6", 18, 13, 26, 0x3f823af5},
	"sardok":   {9, shrineOryxReactor, "sq_boss", "sq_boss__knight_ultra", "obj_reactor_m6", 25, 19, 26, 0xe135ad95},
}

func shrineOryxFixed(id string, retire bool) ([]storySensorCommand, error) {
	actor, found := shrineOryxFixedActors[id]
	if !found {
		return nil, fmt.Errorf("unknown Shrine of Oryx actor %q", id)
	}
	scene, err := destinationPackageScene("shrine-oryx", actor.Map*8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("shrine-oryx", scene, actor.Registry, actor.Squad)
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{Registry: actor.Registry, Name: actor.Squad,
		Objective: actor.AI, Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor.Actor, SquadIndex: actor.SquadIndex,
			MemberNameHash: actor.Member, State: ActorSensorState{Enabled: !retire}}},
	}, make([]int16, len(members)), true)
}

// Source AI sets ground routing, not retail counts or health thresholds. These
// finite quantities and the quantized health cutoffs are reconstruction. The
// final core diagnostic neither requires all minions to die nor grants personal
// kill attribution from a category quota.
var shrineOryxEncounters = map[string]missionEncounter{
	"wisdom": {13, shrineOryxWisdom, "obj_wisdom_m6", []missionEncounterGroup{
		{"sq_neck_trooper_a", 8, 6, []int16{2}},
		{"sq_reactor_trooper_a", 10, 8, []int16{2}},
	}},
	"chamber": {9, shrineOryxReactor, "obj_reactor_m6", []missionEncounterGroup{
		{"sq_chamber_trooper_a", 12, 9, []int16{1, 1, 1}},
		{"sq_chamber_trooper_b", 13, 10, []int16{1, 1, 1}},
	}},
	"minions-initial": {9, shrineOryxReactor, "obj_reactor_m6", []missionEncounterGroup{
		{"sq_minions_a_trooper_a", 16, 12, []int16{2}},
		{"sq_minions_a_thrall_a", 16, 12, []int16{2}},
	}},
	"reinforcements-1": {9, shrineOryxReactor, "obj_reactor_m6", []missionEncounterGroup{
		{"sq_minions_b_trooper_a", 20, 15, []int16{2}},
	}},
	"reinforcements-2": {9, shrineOryxReactor, "obj_reactor_m6", []missionEncounterGroup{
		{"sq_minions_c_trooper_a", 24, 18, []int16{2}},
	}},
}

func shrineOryxCohort(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	return shrineOryxCohortState(id, snapshot, false)
}

func shrineOryxCohortState(id string, snapshot map[string]any, retire bool) ([]storySensorCommand, error) {
	encounter, exists := shrineOryxEncounters[id]
	if !exists {
		return nil, fmt.Errorf("unknown Shrine of Oryx cohort %q", id)
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	if id == "minions-initial" || id == "reinforcements-1" || id == "reinforcements-2" {
		retire = retire || snapshot["legacyMinionsUnobserved"] == true
	}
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
	return commands, nil
}
