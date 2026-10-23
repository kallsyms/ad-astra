package bap

import (
	"fmt"
	"strconv"
	"strings"
)

type gateLordFixedActor struct {
	ID, Squad, Name   string
	Registry          uint32
	Map, SquadIndex   int32
	Member, Combatant uint32
}

var gateLordActors = []gateLordFixedActor{
	{"gate-pocket", "vex_warp_gate_pocket._squad", "vex_warp_gate_pocket._squad__gate", gateLordCampus, 21, 26, 0x42df2f68, 0x3dd6a2d6},
	{"gate-01", "vex_warp_gate01._squad", "vex_warp_gate01._squad__gate", gateLordCampus, 21, 28, 0x42df2f68, 0x3dd6a2d6},
	{"gate-02", "vex_warp_gate02._squad", "vex_warp_gate02._squad__gate", gateLordCampus, 21, 30, 0x42df2f68, 0x3dd6a2d6},
	{"gate-03", "vex_warp_gate03._squad", "vex_warp_gate03._squad__gate", gateLordCampus, 21, 32, 0x42df2f68, 0x3dd6a2d6},
	{"gate-05", "vex_warp_gate05._squad", "vex_warp_gate05._squad__gate", gateLordCampus, 21, 34, 0x42df2f68, 0x3dd6a2d6},
	{"gate-06", "vex_warp_gate06._squad", "vex_warp_gate06._squad__gate", gateLordCampus, 21, 36, 0x42df2f68, 0x3dd6a2d6},
	{"zydron", "sq_boss", "sq_boss__ultra_minotaur", gateLordSteps, 13, 2, 0x6463cfcf, 0xecc50ef9},
}

// Selector/attachment and category order are installed facts. Counts and
// supporting group selection reconstruct a finite encounter. The minotaur
// categories total three; no category's retail major/normal count is inferred.
var gateLordCohorts = map[string]missionEncounter{
	"citadel": {4, gateLordCitadel, "simple_south_minotaurs._objective", []missionEncounterGroup{
		{"simple_south_minotaurs._squad[0]", 1, 0, []int16{1, 2}},
	}},
	"campus": {21, gateLordCampus, "obj_south_tides_m07", []missionEncounterGroup{
		{"sq_north_tides_hydra", 1, 0, []int16{1}},
		{"sq_gate01_goblins", 11, 9, []int16{1}},
		{"sq_gate03_goblins", 17, 15, []int16{1}},
		{"sq_gate05_anchor", 18, 16, []int16{1, 1}},
	}},
	"steps": {13, gateLordSteps, "obj_north_tides_m07", []missionEncounterGroup{
		{"sq_btm_hill", 17, 12, []int16{1, 1}},
		{"sq_top_hill_snipers", 25, 18, []int16{1, 0, 0, 0, 0}},
	}},
	// The guide describes enemies appearing ahead during the ascent. These
	// source-owned optional cohorts are staged by the two local stair volumes.
	// Available routes/categories are authored; assignment and finite counts
	// are reconstruction. Each overlapping volume earns its own cohort.
	"steps-mid": {13, gateLordSteps, "obj_north_tides_m07", []missionEncounterGroup{
		{"sq_mid_hill_snipers", 21, 15, []int16{1}},
	}},
	"steps-top": {13, gateLordSteps, "obj_north_tides_m07", []missionEncounterGroup{
		{"sq_top_hill01", 23, 16, []int16{1}},
	}},
	"boss": {13, gateLordSteps, "obj_north_tides_m07", []missionEncounterGroup{
		{"sq_boss_goblins01", 6, 3, []int16{1}},
		{"sq_boss_harpies01", 9, 5, []int16{1}},
	}},
}

func gateLordApproachActive(state map[string]any) bool {
	return state["scene"] == "steps" && state["campusCleared"] == true && state["summoned"] != true && state["completed"] != true &&
		(state["phase"] == "ascend-steps" || state["phase"] == "summon")
}

func gateLordCohortCommands(id string, state map[string]any, finished bool) ([]storySensorCommand, error) {
	cohort, ok := gateLordCohorts[id]
	if !ok {
		return nil, fmt.Errorf("unknown Gate Lord cohort %q", id)
	}
	scene, err := destinationPackageScene("eye-of-a-gate-lord", cohort.MapBubble*8)
	if err != nil {
		return nil, err
	}
	cleared, _ := state["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range cohort.Groups {
		members, err := missionSquadMembers("eye-of-a-gate-lord", scene, cohort.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		counts := append([]int16(nil), group.Counts...)
		id := group.Name
		if cohort.MapBubble == 4 {
			id = "conflux-guards"
		} else if group.Name == "sq_north_tides_hydra" {
			id = "hydra"
		}
		if finished || cleared[id] == true {
			counts = make([]int16, len(counts))
		}
		batch, err := missionSquadCommands(scene, missionSquadDefinition{Registry: cohort.Registry, Name: group.Name,
			Objective: cohort.Objective, Selector: group.Selector, Attachment: group.Attachment, Members: members}, counts, true)
		if err != nil {
			return nil, err
		}
		if cohort.MapBubble == 4 {
			for i := range batch {
				batch[i].Role = 2
				batch[i].RetainWorld = true
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func gateLordFixedCommands(actor gateLordFixedActor, state map[string]any, finished bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("eye-of-a-gate-lord", actor.Map*8)
	if err != nil {
		return nil, err
	}
	registry := fmt.Sprintf("%08x", actor.Registry)
	squad, err := scene.sensorNamed(registry, actor.Squad, 1)
	if err != nil {
		return nil, err
	}
	if int32(squad.Index) != actor.SquadIndex {
		return nil, fmt.Errorf("gate lord actor %s has foreign squad", actor.ID)
	}
	if _, err := scene.sensorNamed(registry, actor.Name, 2); err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("eye-of-a-gate-lord", scene, actor.Registry, actor.Squad)
	if err != nil {
		return nil, err
	}
	if len(members) != 1 || len(members[0].Alternatives) == 0 || len(members[0].Alternatives[0]) != 1 {
		return nil, fmt.Errorf("gate lord fixed actor %s has ambiguous member", actor.ID)
	}
	member, err := strconv.ParseUint(members[0].NameHash, 16, 32)
	if err != nil || uint32(member) != actor.Member {
		return nil, fmt.Errorf("gate lord fixed actor %s member differs", actor.ID)
	}
	objective := SensorReference{gateLordCampus, 3, 0}
	if actor.ID == "zydron" {
		// The installed boss-pillar AI belongs to the mission registry,
		// independently of the actor/squad registry. Preserve that exact join.
		objective = SensorReference{gateLordMission, 3, 16}
	}
	// Gate actors are fixed zero-demand members. Their routing through the
	// existing Campus row1/0 is reconstruction, not a recovered gate AI task.
	squadState := missionRoutedSquadState(objective, 1, 0, []int16{0})
	squadState.MemberSelection = &SquadMemberSelection{CandidateSet: 0}
	cleared, _ := state["clearedActors"].(map[string]any)
	return []storySensorCommand{
		{Role: 1, Registry: actor.Registry, Name: actor.Squad, Family: 1, Restart: true, State: squadState},
		{Role: 1, Registry: actor.Registry, Name: actor.Name, Family: 2, Restart: true,
			State: ActorSensorState{Enabled: !finished && cleared[actor.ID] != true && (actor.Map != 21 || state["gatesCleared"] != true)}},
	}, nil
}

func gateLordPopulation(id string, state map[string]any) ([]storySensorCommand, error) {
	if id == "recover-zydron" {
		cleared, _ := state["clearedActors"].(map[string]any)
		if state["scene"] != "steps" || state["phase"] != "kill-gate-lord" || state["summoned"] != true ||
			state["completed"] == true || cleared["zydron"] == true {
			return nil, nil
		}
		for _, actor := range gateLordActors {
			if actor.ID != "zydron" {
				continue
			}
			commands, err := gateLordFixedCommands(actor, state, false)
			if err != nil {
				return nil, err
			}
			for _, command := range commands {
				if command.Family == 2 {
					command.Restart, command.ResumeAllocation = true, false
					return []storySensorCommand{command}, nil
				}
			}
		}
		return nil, fmt.Errorf("gate lord recovery lost its exact fixed Zydron")
	}

	resume := strings.HasPrefix(id, "resume/")
	id = strings.TrimPrefix(strings.TrimPrefix(id, "resume/"), "restart/")
	mapBubble := gateLordSceneMap(state)
	refightGates := id == "campus-gate-recovery" && mapBubble == 21 && state["scanned"] == true &&
		state["gatesCleared"] != true && state["campusCleared"] != true
	if id == "campus-gate-recovery" {
		id = "campus"
	}
	commands := []storySensorCommand{gateLordPlayerTokens(state)}
	if mapBubble == 4 {
		commands = append(commands, gateLordScanCommands(gateLordScanEnabled(state))...)
	}
	if mapBubble == 13 {
		approach := gateLordApproachActive(state)
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: gateLordMission, Name: "phase_northern_tides_ascend_steps.pt_top_stairs", Family: 29,
				// Optional entry effects share this projector. Their effect name
				// cannot disarm the independently required summit trigger.
				State: TriggerInitialState{Enabled: approach && state["topReached"] != true}},
			storySensorCommand{Role: 1, Registry: gateLordMission, Name: "phase_northern_tides_boss.pf_boss_pillar.pm_volume", Family: 28,
				State: PlayerMonitorState{Filter: nullSensorReference()}})
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: gateLordSteps, Name: "pt_mid_stairs", Family: 29,
				State: TriggerInitialState{Enabled: approach && state["stepsMidReached"] != true}},
			storySensorCommand{Role: 1, Registry: gateLordSteps, Name: "pt_top_hill", Family: 29,
				State: TriggerInitialState{Enabled: approach && state["stepsTopReached"] != true}})
	}
	cohortID := id
	if id == "summon" {
		cohortID = "steps"
	}
	if cohort, ok := gateLordCohorts[cohortID]; ok {
		if cohort.MapBubble != mapBubble {
			return nil, fmt.Errorf("gate lord %s is outside current scene", id)
		}
		retire := false
		if cohortID == "steps-mid" || cohortID == "steps-top" {
			flag := "stepsMidReached"
			if cohortID == "steps-top" {
				flag = "stepsTopReached"
			}
			retire = !gateLordApproachActive(state) || state[flag] != true
		}
		batch, err := gateLordCohortCommands(cohortID, state, retire)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	if mapBubble == 13 && id == "boss" {
		// Summit arrival only changes the objective. The optional ascent
		// demand ends at the later actual pillar summon, not at top-stairs.
		for _, cohortID := range []string{"steps-mid", "steps-top"} {
			batch, err := gateLordCohortCommands(cohortID, state, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	}
	for _, actor := range gateLordActors {
		if actor.Map != mapBubble {
			continue
		}
		enabled := (mapBubble == 21 && id == "campus") || (actor.ID == "zydron" && id == "boss" && state["summoned"] == true)
		batch, err := gateLordFixedCommands(actor, state, !enabled)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	if id == "finished" {
		for cohortID, cohort := range gateLordCohorts {
			if cohort.MapBubble == mapBubble {
				batch, err := gateLordCohortCommands(cohortID, state, true)
				if err != nil {
					return nil, err
				}
				commands = append(commands, batch...)
			}
		}
	}
	switch id {
	case "travel", "citadel", "campus", "steps", "steps-mid", "steps-top", "summon", "boss", "finished":
		commands = append(commands, gateLordPresentationTriggerCommands(state)...)
		if resume || id == "finished" {
			activeParents := map[string]bool{}
			for _, actor := range gateLordActors {
				for _, command := range commands {
					if command.Family == 2 && command.Name == actor.Name && command.State.(ActorSensorState).Enabled {
						activeParents[actor.Squad] = true
					}
				}
			}
			for index := range commands {
				if commands[index].Role != 1 {
					if commands[index].Role == 2 && commands[index].RetainWorld {
						commands[index].Restart = false
					}
					continue
				}
				switch value := commands[index].State.(type) {
				case SquadSensorState:
					active := activeParents[commands[index].Name]
					if value.DesiredMemberCounts != nil {
						for _, count := range *value.DesiredMemberCounts {
							active = active || count > 0
						}
					}
					commands[index].Restart = false
					commands[index].ResumeAllocation = resume && active
				case ActorSensorState:
					commands[index].Restart = false
					commands[index].ResumeAllocation = resume && value.Enabled
				}
				if refightGates {
					for _, gate := range gateLordActors {
						if gate.Map != 21 || gate.Registry != gateLordCampus {
							continue
						}
						switch gate.ID {
						case "gate-pocket", "gate-01", "gate-02", "gate-03", "gate-05", "gate-06":
						default:
							continue
						}
						if commands[index].Registry == gate.Registry &&
							(commands[index].Family == 1 && commands[index].Name == gate.Squad ||
								commands[index].Family == 2 && commands[index].Name == gate.Name) {
							commands[index].Restart, commands[index].ResumeAllocation = true, false
						}
					}
				}
			}
		}
		return commands, nil
	default:
		return nil, fmt.Errorf("unknown Gate Lord encounter %q", id)
	}
}
