package bap

import "fmt"

type scourgeFixedActor struct {
	ID, Squad, Name   string
	Registry          uint32
	Map, SquadIndex   int32
	Member, Combatant uint32
}

var scourgeActors = []scourgeFixedActor{
	{"guard-rifle", "sq_major_vandals_rifle", "sq_major_vandals_rifle__vandal_rifle", scourgeLair, 23, 8, 0x73c6f53c, 0x328a1c34},
	{"guard-blade-1", "sq_major_vandals_blade", "sq_major_vandals_blade__vandal_blades01", scourgeLair, 23, 10, 0x56ece29e, 0x328a1c35},
	{"guard-blade-2", "sq_major_vandals_blade", "sq_major_vandals_blade__vandal_blades02", scourgeLair, 23, 10, 0x56ece29d, 0x328a1c35},
	{"draksis", "sq_throne_captain", "sq_throne_captain__captain", scourgeKetch, 11, 15, 0x4dc4aacb, 0x0bbf93ea},
}

// Categories and selector/attachment pairs are exact installed facts. Their
// assignment, one dynamic actor per category, and finite grouping reconstruct
// the retail route. Fixed members have independent F2 authority and zero demand.
var scourgeCohorts = map[string]missionEncounter{
	// The authored lower-room trigger stages this finite optional support.
	// Categories and available AI routes are installed facts; assigning these
	// two squads to those routes and one actor each is reconstruction. Their
	// deaths never replace or extend the three required Kell's Guard deaths.
	"lair-support": {23, scourgeLair, "obj_thieves_den_m06", []missionEncounterGroup{
		{"sq_den_ledge01", 6, 4, []int16{1}},
		{"sq_ledge_sniper01", 9, 6, []int16{1}},
	}},
	"kell-guard": {23, scourgeLair, "obj_thieves_den_m06", []missionEncounterGroup{
		{"sq_den_bottom01", 2, 1, []int16{1, 1}},
		{"sq_den_bottom02", 4, 2, []int16{1}},
		{"sq_den_bottom03", 5, 3, []int16{1, 1}},
		{"sq_major_vandals_rifle", 10, 7, []int16{0}},
		{"sq_major_vandals_blade", 11, 8, []int16{0, 0}},
	}},
	"dock": {6, scourgeDock, "obj_fallen_dock_m06", []missionEncounterGroup{
		{"sq_den_entrance", 1, 0, []int16{1, 1}},
		{"sq_dock01", 2, 1, []int16{1, 1}},
		{"sq_dock_anchor", 6, 5, []int16{1, 1}},
	}},
	"boarding": {6, scourgeDock, "obj_fallen_dock_m06", []missionEncounterGroup{
		{"sq_bridge01", 7, 6, []int16{1}},
		{"sq_bridge02", 11, 9, []int16{1, 1}},
		{"sq_bay01", 12, 10, []int16{1}},
		{"sq_bay_captain", 9, 7, []int16{1}},
		{"sq_bay_vandals", 10, 8, []int16{1}},
	}},
	"interior": {11, scourgeKetch, "obj_ketch_m06", []missionEncounterGroup{
		{"sq_equipment01", 2, 0, []int16{1, 1}},
		{"sq_hall_dregs", 6, 3, []int16{1}},
		{"sq_hall_vandals", 7, 4, []int16{1}},
		{"sq_control_anchor", 8, 5, []int16{1}},
		{"sq_control_servitor", 13, 9, []int16{1}},
	}},
	"draksis": {11, scourgeKetch, "obj_ketch_m06", []missionEncounterGroup{
		{"sq_throne_front", 12, 8, []int16{1}},
		{"sq_throne_back", 13, 9, []int16{1}},
		{"sq_throne_captain", 14, 10, []int16{0}},
		{"sq_captain_dreg01", 16, 11, []int16{1}},
		{"sq_captain_shanks01", 19, 13, []int16{1}},
	}},
}

func scourgeCohortCommands(id string, state map[string]any, finished bool) ([]storySensorCommand, error) {
	cohort, ok := scourgeCohorts[id]
	if !ok {
		return nil, fmt.Errorf("unknown Scourge cohort %q", id)
	}
	scene, err := destinationPackageScene("scourge-of-winter", cohort.MapBubble*8)
	if err != nil {
		return nil, err
	}
	clearedGroups, _ := state["clearedGroups"].(map[string]any)
	clearedActors, _ := state["clearedActors"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range cohort.Groups {
		members, err := missionSquadMembers("scourge-of-winter", scene, cohort.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		counts := append([]int16(nil), group.Counts...)
		if finished || clearedGroups[group.Name] == true {
			counts = make([]int16, len(counts))
		}
		definition := missionSquadDefinition{Registry: cohort.Registry, Name: group.Name, Objective: cohort.Objective,
			Selector: group.Selector, Attachment: group.Attachment, Members: members}
		for _, actor := range scourgeActors {
			if actor.Map == cohort.MapBubble && actor.Squad == group.Name {
				definition.FixedActors = append(definition.FixedActors, missionFixedActorDefinition{Name: actor.Name,
					SquadIndex: int(actor.SquadIndex), MemberNameHash: actor.Member,
					State: ActorSensorState{Enabled: !finished && clearedActors[actor.ID] != true}})
			}
		}
		batch, err := missionSquadCommands(scene, definition, counts, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func scourgePopulation(id string, state map[string]any) ([]storySensorCommand, error) {
	mapBubble := scourgeSceneMap(state)
	active := map[string]bool{}
	if mapBubble == 23 && state["phase"] == "kell-guard" && state["guardsCleared"] != true && state["lairSupportActive"] != true {
		active["lair-bottom"] = true
	}
	if mapBubble == 6 && state["guardsCleared"] == true && state["dockReached"] != true {
		active["dock"] = true
	}
	if mapBubble == 11 && state["boardingCleared"] == true && state["completed"] != true {
		active["ketch-entry"] = state["ketchEntered"] != true
		active["throne"] = state["ketchEntered"] == true && state["throneReached"] != true
	}
	commands := append(scourgeTriggerCommands(mapBubble, active), scourgePlayerTokens())
	if mapBubble == 6 || mapBubble == 11 {
		target := float32(0)
		if state["boardingCleared"] == true && (mapBubble == 6 || state["phase"] != "kill-draksis") {
			target = 1
		}
		commands = append(commands, scourgeDoor(mapBubble, target))
	}
	if cohort, ok := scourgeCohorts[id]; ok {
		if cohort.MapBubble != mapBubble {
			return nil, fmt.Errorf("scourge cohort %s is outside current scene", id)
		}
		if id == "lair-support" && (state["phase"] != "kell-guard" || state["lairSupportActive"] != true || state["guardsCleared"] == true || state["completed"] == true) {
			return commands, nil
		}
		batch, err := scourgeCohortCommands(id, state, false)
		return append(commands, batch...), err
	}
	if id == "finished" {
		// Retire retained local demand on earned progression/completion;
		// no distant allocations or cohort credit are synthesized here.
		for _, cohortID := range []string{"lair-support", "kell-guard", "dock", "boarding", "interior", "draksis"} {
			if scourgeCohorts[cohortID].MapBubble == mapBubble {
				batch, err := scourgeCohortCommands(cohortID, state, true)
				if err != nil {
					return nil, err
				}
				commands = append(commands, batch...)
			}
		}
		return commands, nil
	}
	switch id {
	case "travel", "ketch-entry", "throne":
		return commands, nil
	default:
		return nil, fmt.Errorf("unknown Scourge encounter %q", id)
	}
}
