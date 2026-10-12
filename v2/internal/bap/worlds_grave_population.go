package bap

import "fmt"

type worldsGraveFixedActor struct {
	ID, Squad, Name   string
	Registry          uint32
	Map, SquadIndex   int32
	Member, Combatant uint32
}

var worldsGraveFixedActors = []worldsGraveFixedActor{
	{"kranox", "sq_arena", "sq_arena__boss", worldsGraveCircle, 5, 1, 0x5cfe4c22, 0x455a147a},
	{"arena-trooper-1", "sq_arena_minions", "sq_arena_minions__trooper1", worldsGraveCircle, 5, 3, 0x4a7e10a7, 0xb0d362c7},
	{"arena-trooper-2", "sq_arena_minions", "sq_arena_minions__trooper2", worldsGraveCircle, 5, 3, 0x4a7e10a4, 0xb0d362c7},
	{"arena-wizard", "sq_arena_minions", "sq_arena_minions__wizard", worldsGraveCircle, 5, 3, 0xbee2e8f0, 0xc8a8589f},
	{"front-1", "sq_m3_guard_front", "sq_m3_guard_front__trooper", worldsGraveRoom, 11, 20, 0xc023e2d2, 0xb0d362c7},
	{"front-2", "sq_m3_guard_front", "sq_m3_guard_front__trooper_1", worldsGraveRoom, 11, 20, 0x0d746c5a, 0xb0d362c7},
	{"front-3", "sq_m3_guard_front", "sq_m3_guard_front__trooper_2", worldsGraveRoom, 11, 20, 0x0d746c59, 0xb0d362c7},
	{"front-4", "sq_m3_guard_front", "sq_m3_guard_front__trooper_3", worldsGraveRoom, 11, 20, 0x0d746c58, 0xb0d362c7},
	{"rear-1", "sq_m3_guard_rear", "sq_m3_guard_rear__trooper", worldsGraveRoom, 11, 25, 0xc023e2d2, 0xb0d362c7},
	{"rear-2", "sq_m3_guard_rear", "sq_m3_guard_rear__trooper_1", worldsGraveRoom, 11, 25, 0x0d746c5a, 0xb0d362c7},
	{"rear-knight-1", "sq_m3_guard_rear", "sq_m3_guard_rear__knight", worldsGraveRoom, 11, 25, 0xa9226ab6, 0xcfff7271},
	{"rear-knight-2", "sq_m3_guard_rear", "sq_m3_guard_rear__knight_1", worldsGraveRoom, 11, 25, 0xfa650fd6, 0xcfff7271},
}

// Source selectors/attachment rows resolve fully local authored firing areas.
// Counts and three sequential cohorts are explicit reconstruction. Desired
// quota consumption is encounter exhaustion, not per-victim player kill credit.
var worldsGraveEncounters = map[string]missionEncounter{
	"defense-1": {11, worldsGraveRoom, "obj_strength_m3", []missionEncounterGroup{{"sq_m3_thrall_intro", 4, 2, []int16{1, 1, 1, 0, 0, 0, 0, 0}}}},
	"defense-2": {11, worldsGraveRoom, "obj_strength_m3", []missionEncounterGroup{{"sq_m3_push_a_c", 6, 4, []int16{2, 1}}}},
	"defense-3": {11, worldsGraveRoom, "obj_strength_m3", []missionEncounterGroup{
		{"sq_m3_push_b_a", 7, 5, []int16{1}}, {"sq_m3_push_b_c", 7, 5, []int16{1}},
	}},
}

func worldsGraveFixedCommands(mapBubble int32, squad string, snapshot map[string]any, retire bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("worlds-grave", mapBubble*8)
	if err != nil {
		return nil, err
	}
	var definition missionSquadDefinition
	cleared, _ := snapshot["clearedActors"].(map[string]any)
	for _, actor := range worldsGraveFixedActors {
		if actor.Map != mapBubble || actor.Squad != squad {
			continue
		}
		if definition.Name == "" {
			objective, selector, attachment := "obj_lowercitadel_amb1", int32(3), int32(2)
			if mapBubble == 11 {
				objective, selector, attachment = "obj_strength_m3", 4, 2
			}
			members, err := missionSquadMembers("worlds-grave", scene, actor.Registry, squad)
			if err != nil {
				return nil, err
			}
			definition = missionSquadDefinition{Registry: actor.Registry, Name: squad, Objective: objective,
				Selector: selector, Attachment: attachment, Members: members}
		}
		definition.FixedActors = append(definition.FixedActors, missionFixedActorDefinition{
			Name: actor.Name, SquadIndex: int(actor.SquadIndex), MemberNameHash: actor.Member,
			State: ActorSensorState{Enabled: !retire && cleared[actor.ID] != true},
		})
	}
	if definition.Name == "" {
		return nil, fmt.Errorf("unknown World's Grave fixed squad %s", squad)
	}
	return missionSquadCommands(scene, definition, make([]int16, len(definition.Members)), !retire)
}
