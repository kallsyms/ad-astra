package bap

import "fmt"

// Counts and route assignment reconstruct ordinary199; source tiers remain alternatives.
var risingTideCohorts = map[string]missionEncounter{
	"guards": {1, 0x61f2c2cd, "cloud_d_dropship_encounter._objective", []missionEncounterGroup{
		{"cloud_d_dropship_encounter._squad[0]", 2, 0, []int16{3, 1}},
	}},
	"south": {12, 0xf2d4113c, "obj_lobby_m06_s", []missionEncounterGroup{
		{"sq_s_cloud1_support1", 1, 3, []int16{2}},
		{"sq_s_cloud1_support2", 1, 3, []int16{2}},
		{"sq_s_cloud2_support1", 3, 0, []int16{2}},
		{"sq_s_cloud2_support2", 3, 0, []int16{2}},
		{"sq_s_back_support1", 6, 6, []int16{2}},
		{"sq_s_back_support2", 6, 6, []int16{2}},
		{"sq_s_back_support3", 6, 6, []int16{2}},
		{"sq_s_cloud3_support1", 9, 8, []int16{2}},
	}},
	"north": {12, 0xf2d4113c, "obj_lobby_m06_n", []missionEncounterGroup{
		{"sq_n_plat_support1", 1, 0, []int16{2}},
		{"sq_n_mezz_support1", 2, 1, []int16{2}},
		{"sq_n_cloud1_support1", 5, 2, []int16{2}},
		{"sq_n_cloud1_support2", 5, 2, []int16{2}},
		{"sq_n_cloud1_support3", 5, 2, []int16{2}},
		{"sq_n_cloud2_support1", 8, 10, []int16{1}},
		{"sq_n_cloud2_support2", 8, 10, []int16{1}},
		{"sq_n_cloud2_support3", 8, 10, []int16{1}},
		{"sq_n_cloud2_support4", 8, 10, []int16{1}},
		{"sq_n_pit_turret_support1", 12, 12, []int16{2}},
	}},
	"platform": {22, 0xc38f3243, "obj_subway_m06_plat_wide", []missionEncounterGroup{
		{"sq_plat_wide_support1", 1, 0, []int16{2}},
		{"sq_plat_wide_support2", 2, 1, []int16{2}},
		{"sq_plat_wide_support3", 3, 2, []int16{2}},
		{"sq_plat_wide_support4", 4, 3, []int16{2}},
	}},
	"thin": {22, 0xc38f3243, "obj_subway_m06_plat_thin", []missionEncounterGroup{
		{"sq_plat_thin_support1", 1, 0, []int16{2}},
		{"sq_plat_thin_support2", 2, 1, []int16{2}},
	}},
	"gate-support": {22, 0xc38f3243, "obj_subway_m06_maint", []missionEncounterGroup{
		{"sq_warpgate1_support1", 1, 0, []int16{2}},
		{"sq_warpgate1_support2", 2, 1, []int16{2}},
		{"sq_warpgate1_support3", 3, 2, []int16{2}},
		{"sq_warpgate1_support4", 4, 3, []int16{2}},
		{"sq_warpgate2_support1", 5, 4, []int16{2}},
		{"sq_warpgate2_support2", 6, 5, []int16{2}},
		{"sq_warpgate2_support3", 7, 6, []int16{2}},
		{"sq_warpgate2_support4", 8, 7, []int16{2}},
		{"sq_warpgate3_anchor1", 9, 8, []int16{1}},
		{"sq_warpgate3_support1", 9, 8, []int16{2}},
		{"sq_warpgate3_support2", 9, 8, []int16{2}},
		{"sq_warpgate4_major_anchor1", 10, 9, []int16{1}},
		{"sq_warpgate4_support1", 10, 9, []int16{2}},
		{"sq_warpgate4_support2", 10, 9, []int16{2}},
		{"sq_warpgate5_anchor1", 11, 11, []int16{1}},
		{"sq_warpgate5_support1", 11, 11, []int16{2}},
		{"sq_warpgate5_support2", 11, 11, []int16{2}},
	}},
}

var risingTideCohortOrder = []string{"guards", "south", "north", "platform", "thin", "gate-support"}

type risingTideFixedActor struct {
	ID, Name, Squad             string
	Registry, Member, Combatant uint32
	Map                         int32
	SquadIndex                  int
}

// Cloud/passenger actors stay inactive. The five gates repeat one exact wire
// identity; the finite cohort proves the set without assigning an incident.
var risingTideFixedActors = []risingTideFixedActor{
	{"gate-1", "pf_warp_gate1._squad__gate", "pf_warp_gate1._squad", 0xc38f3243, 0x42df2f68, 0x3dd6a2d6, 22, 35},
	{"gate-2", "pf_warp_gate2._squad__gate", "pf_warp_gate2._squad", 0xc38f3243, 0x42df2f68, 0x3dd6a2d6, 22, 37},
	{"gate-3", "pf_warp_gate3._squad__gate", "pf_warp_gate3._squad", 0xc38f3243, 0x42df2f68, 0x3dd6a2d6, 22, 39},
	{"gate-4", "pf_warp_gate4._squad__gate", "pf_warp_gate4._squad", 0xc38f3243, 0x42df2f68, 0x3dd6a2d6, 22, 41},
	{"gate-5", "pf_warp_gate5._squad__gate", "pf_warp_gate5._squad", 0xc38f3243, 0x42df2f68, 0x3dd6a2d6, 22, 43},
	{"cyclops", "sq_n_pit_turret__cyclops", "sq_n_pit_turret", 0xf2d4113c, 0xbffbe674, 0x4a7bc317, 12, 29},
}

func risingTideCohortCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	cohort, ok := risingTideCohorts[id]
	if !ok {
		return nil, fmt.Errorf("unknown Rising Tide cohort %q", id)
	}
	scene, err := destinationPackageScene("rising-tide", cohort.MapBubble*8)
	if err != nil {
		return nil, err
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range cohort.Groups {
		members, err := missionSquadMembers("rising-tide", scene, cohort.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		counts := append([]int16(nil), group.Counts...)
		if cleared[group.Name] == true || !risingTideGroupEnabled(group.Name, snapshot) {
			counts = make([]int16, len(counts))
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{Registry: cohort.Registry, Name: group.Name,
			Objective: cohort.Objective, Selector: group.Selector, Attachment: group.Attachment, Members: members}, counts, cohort.MapBubble == 1)
		if err != nil {
			return nil, err
		}
		for index := range batch {
			if batch[index].Family == 1 && cohort.MapBubble != 1 {
				batch[index].ResumeAllocation = cleared[group.Name] != true && risingTideGroupEnabled(group.Name, snapshot)
			}
		}
		if cohort.MapBubble == 1 {
			for index := range batch {
				batch[index].Role = 2
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func risingTideFixedCommands(actor risingTideFixedActor, snapshot map[string]any) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("rising-tide", actor.Map*8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("rising-tide", scene, actor.Registry, actor.Squad)
	if err != nil {
		return nil, err
	}
	if len(members) != 1 {
		return nil, fmt.Errorf("fixed Rising Tide member %s is ambiguous", actor.ID)
	}
	objective := SensorReference{risingTideSubway, 3, 3}
	selector, attachment := int32(1), int32(0)
	enabled := snapshot["subwayReached"] == true && snapshot["gatesCleared"] != true
	// All five source-placed gates share one ambiguous terminal tuple. The
	// finite collector must have all five enabled, same-life baselines before
	// the first early gate can die. Preserve the previously accepted authority
	// policy; later volumes stage support squads, not gate eligibility.

	if actor.ID == "cyclops" {
		objective = SensorReference{risingTideLobby, 3, 1}
		selector, attachment = 12, 12
		enabled = snapshot["northReached"] == true && snapshot["cyclopsDefeated"] != true
		if _, staged := snapshot["earnedStages"]; staged {
			enabled = risingTideStageEarned(snapshot, "north-pit") && snapshot["cyclopsDefeated"] != true
		}
	}
	state := missionRoutedSquadState(objective, selector, attachment, []int16{0})
	state.MemberSelection = &SquadMemberSelection{CandidateSet: 0}
	return []storySensorCommand{
		{Role: 1, Registry: actor.Registry, Name: actor.Squad, Family: 1, ResumeAllocation: enabled, State: state},
		{Role: 1, Registry: actor.Registry, Name: actor.Name, Family: 2, ResumeAllocation: enabled, State: ActorSensorState{Enabled: enabled}},
	}, nil
}

func risingTideSceneMap(snapshot map[string]any) int32 {
	switch snapshot["scene"] {
	case "barrens":
		return 18
	case "battleground":
		return 1
	case "lobby":
		return 12
	case "subway":
		return 22
	default:
		return -1
	}
}

func risingTidePopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	mapBubble := risingTideSceneMap(snapshot)
	if id == "cyclops-refight" {
		if mapBubble != 12 || snapshot["completed"] == true || snapshot["cyclopsDefeated"] == true {
			return nil, fmt.Errorf("unearned Rising Tide Cyclops recovery")
		}
		for _, actor := range risingTideFixedActors {
			if actor.ID != "cyclops" {
				continue
			}
			batch, err := risingTideFixedCommands(actor, snapshot)
			if err != nil {
				return nil, err
			}
			for _, command := range batch {
				state, fixed := command.State.(ActorSensorState)
				if command.Family == 2 && fixed && state.Enabled {
					command.Restart, command.ResumeAllocation = true, false
					return []storySensorCommand{command}, nil
				}
			}
		}
		return nil, fmt.Errorf("rising tide Cyclops recovery lacks earned source allocation")
	}
	enabled := ""
	if id == "scan" && mapBubble == 1 {
		enabled = "scan"
	}
	if id == "claim" && mapBubble == 22 {
		enabled = "claim"
	}
	commands, err := risingTideInteractionCommands(mapBubble, enabled, snapshot)
	if err != nil {
		return nil, err
	}
	commands = append(commands, risingTidePlayerTokens(enabled))
	for _, trigger := range risingTideTriggers {
		if trigger.Map != mapBubble {
			continue
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: risingTideMission, Name: trigger.Name, Family: 29,
			State: TriggerInitialState{Enabled: risingTideTriggerEnabled(trigger.ID, snapshot)}})
	}
	physical, err := risingTidePhysicalCommands(mapBubble, snapshot)
	if err != nil {
		return nil, err
	}
	commands = append(commands, physical...)
	appendCohort := func(cohortID string) error {
		batch, err := risingTideCohortCommands(cohortID, snapshot)
		if err != nil {
			return err
		}
		commands = append(commands, batch...)
		return nil
	}
	switch id {
	case "guards", "south", "north", "subway", "population", "retry-population", "gate-refight", "travel", "refresh", "battleground", "scan", "lobby", "claim", "finished":
	default:
		return nil, fmt.Errorf("unknown Rising Tide encounter %q", id)
	}
	// Source volume stages retain earned survivors across observers. Even
	// zero-demand cleared cohorts are projected, so a replacement cannot revive
	// a completed group. Explicit retry renews only the remaining lifetimes.
	for _, cohortID := range risingTideCohortOrder {
		if risingTideCohorts[cohortID].MapBubble != mapBubble {
			continue
		}
		if cohortID == "guards" && (snapshot["battlegroundReached"] != true || id != "guards") {
			continue
		}
		if err := appendCohort(cohortID); err != nil {
			return nil, err
		}
	}
	for _, actor := range risingTideFixedActors {
		if actor.Map != mapBubble {
			continue
		}
		batch, err := risingTideFixedCommands(actor, snapshot)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	for _, trigger := range risingTideAVTriggers {
		if trigger.Map != mapBubble {
			continue
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: trigger.Registry,
			Name: trigger.Name, Family: 29, State: TriggerInitialState{Enabled: risingTideAVTriggerEnabled(trigger.ID, snapshot)}})
	}
	if id == "gate-refight" {
		for index := range commands {
			command := &commands[index]
			actor, fixed := command.State.(ActorSensorState)
			if command.Family == 2 && command.Registry == risingTideSubway && fixed && actor.Enabled {
				command.Restart = true
				command.ResumeAllocation = false
			}
		}
	}
	if id == "retry-population" {
		for index := range commands {
			command := &commands[index]
			switch state := command.State.(type) {
			case SquadSensorState:
				positive := false
				if state.DesiredMemberCounts != nil {
					for _, count := range *state.DesiredMemberCounts {
						if count > 0 {
							positive = true
						}
					}
				}
				if positive {
					command.Restart = true
					command.ResumeAllocation = false
				}
			case ActorSensorState:
				if state.Enabled {
					command.Restart = true
					command.ResumeAllocation = false
				}
			}
		}
	}
	return commands, nil
}
