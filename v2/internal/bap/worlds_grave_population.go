package bap

import "fmt"

type worldsGraveFixedActor struct {
	ID, Squad, Name   string
	Registry          uint32
	Map, SquadIndex   int32
	Member, Combatant uint32
}

var worldsGraveFixedActors = []worldsGraveFixedActor{
	// Distinct pool slots and the late side-stair pair; source identities do
	// not by themselves establish a complete retail population census.
	{"pool-thrall-a", "sq_m3_thrall_a", "sq_m3_thrall_a__thrall_a", worldsGraveRoom, 11, 41, 0x271e0082, 0x7f0881b5},
	{"pool-thrall-b", "sq_m3_thrall_a", "sq_m3_thrall_a__thrall_b", worldsGraveRoom, 11, 41, 0x271e0081, 0x7f0881b5},
	{"pool-thrall-c", "sq_m3_thrall_a", "sq_m3_thrall_a__thrall_c", worldsGraveRoom, 11, 41, 0x271e0080, 0xd0cf5fd7},
	{"pool-thrall-d", "sq_m3_thrall_a", "sq_m3_thrall_a__thrall_d", worldsGraveRoom, 11, 41, 0x271e0087, 0x7f0881b5},
	{"late-cleaver-1", "sq_m3_push_b_b", "sq_m3_push_b_b__knight_cleaver1", worldsGraveRoom, 11, 37, 0xfa586062, 0xcfff7271},
	{"late-cleaver-2", "sq_m3_push_b_b", "sq_m3_push_b_b__knight_cleaver2", worldsGraveRoom, 11, 37, 0xfa586061, 0xcfff7271},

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
	"grave-entry": {11, worldsGraveRoom, "obj_strength_m3", []missionEncounterGroup{{"sq_m3_thrall_intro", 8, 6, []int16{1, 1, 1, 0, 0, 0, 0, 0}}}},
	// Hall groups retain exact category alternatives and authored placement.
	// One per category is conservative finite demand, not a retail census.
	"hall-landing": {13, worldsGraveHall, "obj_wisdom_amb1", []missionEncounterGroup{
		{"sq_landing_wizard", 1, 0, []int16{1, 1}},
		{"sq_landing_trooper", 1, 0, []int16{1}},
		{"sq_hub_wizard", 2, 1, []int16{1}},
		{"sq_hub_trooper", 2, 1, []int16{1}},
	}},
	"hall-bridge": {13, worldsGraveHall, "obj_wisdom_amb1", []missionEncounterGroup{
		{"sq_bridge_wizard", 7, 6, []int16{1, 1}},
		{"sq_bridge_thrall", 8, 7, []int16{1}},
		{"sq_bridge_trooper", 7, 6, []int16{1, 1}},
		{"sq_bridge_nightmask", 7, 6, []int16{1}},
	}},
	// Original ordinary S05@8500 explicitly publishes [3,1] and encoded6/4, typed5/3.
	// Allocation alone does not establish a mandatory death gate.
	"defense-rear": {11, worldsGraveRoom, "obj_strength_m3", []missionEncounterGroup{{"sq_m3_rear", 5, 3, []int16{3, 1}}}},
	"defense-2":    {11, worldsGraveRoom, "obj_strength_m3", []missionEncounterGroup{{"sq_m3_push_a_c", 6, 4, []int16{2, 1}}}},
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
				if squad == "sq_m3_thrall_a" {
					// Original sparse S05@8500 overrides a static area estimate.
					selector, attachment = 7, 5
				} else if squad == "sq_m3_push_b_b" {
					selector, attachment = 7, 5
				}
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

// Recover only an unavailable required F2 whose old observation proof was lost.
// The mission outbox owns this one intent; its normal restore keeps the new life.
// Zero-demand parents, healthy siblings and support cohorts are not restarted.
func worldsGraveRecoverActorCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	var selected *worldsGraveFixedActor
	for i := range worldsGraveFixedActors {
		actor := &worldsGraveFixedActors[i]
		if actor.ID == id && (actor.Squad == "sq_m3_thrall_a" || actor.Squad == "sq_m3_push_b_b") {
			selected = actor
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Grave required actor %q", id)
	}
	cleared, _ := snapshot["clearedActors"].(map[string]any)
	if snapshot["completed"] == true || cleared[id] == true {
		return nil, nil
	}
	if snapshot["interrupted"] == true {
		return nil, errStoryStreamPending
	}
	wave, _ := snapshot["defenseWave"].(float64)
	active := (wave == 1 && (id == "pool-thrall-a" || id == "pool-thrall-b" || id == "pool-thrall-c" || id == "pool-thrall-d")) || (wave == 3 && (id == "late-cleaver-1" || id == "late-cleaver-2"))
	if snapshot["scene"] != "grave" || snapshot["phase"] != "defend" || snapshot["ghostDeployed"] != true || !active {
		return nil, nil
	}
	batch, err := worldsGraveFixedCommands(11, selected.Squad, snapshot, false)
	if err != nil {
		return nil, err
	}
	var recovered []storySensorCommand
	for _, command := range batch {
		if command.Family == 2 && command.Name == selected.Name {
			command.Restart, command.ResumeAllocation = true, false
			recovered = append(recovered, command)
		}
	}
	if len(recovered) != 1 {
		return nil, fmt.Errorf("required actor recovery resolved %d F2 controllers", len(recovered))
	}
	return recovered, nil
}
