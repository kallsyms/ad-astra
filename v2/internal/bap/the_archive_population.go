package bap

import (
	"fmt"
	"strings"
)

type theArchiveFixedActor struct {
	ID, Squad, Name   string
	Registry          uint32
	Map, SquadIndex   int32
	Member, Combatant uint32
}

var theArchiveFixedActors = []theArchiveFixedActor{
	{"hall-captain", "sq_anchor_vault01", "sq_anchor_vault01__captain_major", theArchiveHall, 0, 5, 0x3f823af5, 0xa1825ea5},
	{"vault-servitor", "sq_wave4_f1", "sq_wave4_f1__servitor_major", theArchiveVault, 26, 18, 0x81ec6f87, 0xa1825ea4},
	{"vault-vandal-1", "sq_int2_f5", "sq_int2_f5__vandal1", theArchiveVault, 26, 34, 0xb2184bc0, 0xf0b819f4},
	{"vault-vandal-2", "sq_int2_f5", "sq_int2_f5__vandal2", theArchiveVault, 26, 34, 0xb2184bc3, 0xf0b819f4},
}

// Selector/attachment pairs and categories are installed facts. Assignment,
// one actor per dynamic category and these finite cohorts are reconstruction.
// Fixed categories have independent authority and zero dynamic demand.
var theArchiveCohorts = map[string]missionEncounter{
	"hall": {0, theArchiveHall, "obj_archive_amb1", []missionEncounterGroup{
		{"sq_downstairs_shanks", 1, 0, []int16{1}},
		{"sq_downstairs01", 2, 1, []int16{1, 1}},
		{"sq_downstairs02", 4, 2, []int16{1, 1}},
		{"sq_back_mc", 5, 3, []int16{1}},
		{"sq_anchor_vault01", 3, 4, []int16{0, 1}},
		{"sq_anchor_vault02", 7, 5, []int16{1}},
		{"sq_upper_sniper", 6, 6, []int16{1}},
	}},
	"defense-1": {26, theArchiveVault, "obj_vault_m05", []missionEncounterGroup{
		{"sq_wave0_f1", 1, 0, []int16{1}},
		{"sq_wave0_f2", 3, 1, []int16{1}},
		{"sq_wave1_f1", 4, 2, []int16{1}},
		{"sq_wave1_f2", 2, 3, []int16{1}},
		{"sq_wave1_f3", 6, 4, []int16{1}},
		{"sq_wave1_f4", 5, 5, []int16{1}},
	}},
	"defense-2": {26, theArchiveVault, "obj_vault_m05", []missionEncounterGroup{
		{"sq_wave2_f1", 1, 0, []int16{1, 1}},
		{"sq_wave2_f2", 3, 1, []int16{1}},
		{"sq_wave2_f3", 4, 2, []int16{1, 1}},
		{"sq_wave2_f4", 2, 3, []int16{1, 1}},
		{"sq_int1_f1", 6, 4, []int16{1}},
		{"sq_int1_f2", 5, 5, []int16{1}},
		{"sq_int1_f3", 8, 6, []int16{1}},
		{"sq_int1_f4", 9, 7, []int16{1}},
		{"sq_int1_f5", 7, 8, []int16{1}},
	}},
	"defense-3": {26, theArchiveVault, "obj_vault_m05", []missionEncounterGroup{
		{"sq_wave3_f1", 1, 0, []int16{1}},
		{"sq_wave3_f2", 3, 1, []int16{1}},
		{"sq_wave3_f3", 4, 2, []int16{1}},
		{"sq_wave3_f4", 2, 3, []int16{1}},
		{"sq_wave3_f5", 6, 4, []int16{1}},
		{"sq_int2_f1", 5, 5, []int16{1}},
		{"sq_int2_f2", 8, 6, []int16{1}},
		{"sq_int2_f3", 9, 7, []int16{1}},
		{"sq_int2_f4", 7, 8, []int16{1}},
		{"sq_int2_f5", 11, 9, []int16{0, 0}},
		{"sq_int2_f6", 10, 10, []int16{1}},
	}},
	"defense-4": {26, theArchiveVault, "obj_vault_m05", []missionEncounterGroup{
		{"sq_wave4_f1", 1, 0, []int16{0, 1, 1}},
		{"sq_wave4_f2", 3, 1, []int16{1, 1}},
		{"sq_wave4_f3", 4, 2, []int16{1}},
		{"sq_wave4_f4", 2, 3, []int16{1, 1}},
		{"sq_wave4_f5", 6, 4, []int16{1}},
		{"sq_wave4_f6", 5, 5, []int16{1}},
	}},
	// Both recordings show these interruption attackers while the repair
	// objective is active. The same source groups survive into the following
	// defense; this changes their admission, not their reconstructed quantities.
	"repair-1": {26, theArchiveVault, "obj_vault_m05", []missionEncounterGroup{
		{"sq_int1_f1", 6, 4, []int16{1}},
		{"sq_int1_f2", 5, 5, []int16{1}},
		{"sq_int1_f3", 8, 6, []int16{1}},
		{"sq_int1_f4", 9, 7, []int16{1}},
		{"sq_int1_f5", 7, 8, []int16{1}},
	}},
	"repair-2": {26, theArchiveVault, "obj_vault_m05", []missionEncounterGroup{
		{"sq_int2_f1", 5, 5, []int16{1}},
		{"sq_int2_f2", 8, 6, []int16{1}},
		{"sq_int2_f3", 9, 7, []int16{1}},
		{"sq_int2_f4", 7, 8, []int16{1}},
		{"sq_int2_f5", 11, 9, []int16{0, 0}},
		{"sq_int2_f6", 10, 10, []int16{1}},
	}},
}

func theArchiveCohortCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	return theArchiveCohortCommandsWithPolicy(id, snapshot, false, false)
}

func theArchiveCohortCommandsWithPolicy(id string, snapshot map[string]any, resume, restart bool) ([]storySensorCommand, error) {
	cohort, ok := theArchiveCohorts[id]
	if !ok {
		return nil, fmt.Errorf("unknown Archive cohort %q", id)
	}
	scene, err := destinationPackageScene("the-archive", cohort.MapBubble*8)
	if err != nil {
		return nil, err
	}
	clearedGroups, _ := snapshot["clearedGroups"].(map[string]any)
	clearedActors, _ := snapshot["clearedActors"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range cohort.Groups {
		members, err := missionSquadMembers("the-archive", scene, cohort.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		counts := append([]int16(nil), group.Counts...)
		if clearedGroups[group.Name] == true {
			counts = make([]int16, len(counts))
		}
		definition := missionSquadDefinition{Registry: cohort.Registry, Name: group.Name, Objective: cohort.Objective, Selector: group.Selector, Attachment: group.Attachment, Members: members}
		activeFixedActor := false
		for _, actor := range theArchiveFixedActors {
			if actor.Map == cohort.MapBubble && actor.Squad == group.Name {
				activeFixedActor = activeFixedActor || clearedActors[actor.ID] != true
				definition.FixedActors = append(definition.FixedActors, missionFixedActorDefinition{Name: actor.Name, SquadIndex: int(actor.SquadIndex), MemberNameHash: actor.Member, State: ActorSensorState{Enabled: clearedActors[actor.ID] != true}})
			}
		}
		batch, err := missionSquadCommands(scene, definition, counts, true)
		if err != nil {
			return nil, err
		}
		carriedInterruption := id == "defense-2" && strings.HasPrefix(group.Name, "sq_int1_") ||
			id == "defense-3" && strings.HasPrefix(group.Name, "sq_int2_")
		retain := !restart && (resume || carriedInterruption)
		for index := range batch {
			switch state := batch[index].State.(type) {
			case SquadSensorState:
				if clearedGroups[group.Name] == true && !activeFixedActor {
					batch[index].Restart = false
				} else if retain {
					batch[index].Restart = false
					batch[index].ResumeAllocation = true
				}
			case ActorSensorState:
				if !state.Enabled {
					batch[index].Restart = false
				} else if retain {
					batch[index].Restart = false
					batch[index].ResumeAllocation = true
				}
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func theArchivePopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	if actor, recovery := strings.CutPrefix(id, "recover-actor/"); recovery {
		return theArchiveRecoverActorCommands(actor, snapshot)
	}
	resume := strings.HasPrefix(id, "resume/")
	restart := strings.HasPrefix(id, "restart/")
	id = strings.TrimPrefix(strings.TrimPrefix(id, "resume/"), "restart/")
	mapBubble := int32(-1)
	if snapshot["scene"] == "hall" {
		mapBubble = 0
	} else if snapshot["scene"] == "vault" {
		mapBubble = 26
	}
	interaction := ""
	for _, binding := range theArchiveInteractions {
		if binding.ID == id {
			interaction = id
		}
	}
	commands := theArchiveInteractionCommands(mapBubble, interaction)
	commands = append(commands, theArchivePlayerTokens(interaction))
	if mapBubble == 0 && snapshot["accessOpened"] == true {
		commands = append(commands, theArchiveDoor(1))
	}
	if _, ok := theArchiveCohorts[id]; ok {
		batch, err := theArchiveCohortCommandsWithPolicy(id, snapshot, resume, restart)
		if err != nil {
			return nil, err
		}
		return append(commands, batch...), nil
	}
	switch id {
	case "access", "vault", "core", "repair-1", "repair-2", "extract", "finished":
		return commands, nil
	default:
		return nil, fmt.Errorf("unknown Archive encounter %q", id)
	}
}

func theArchiveRecoverActorCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	cleared, _ := snapshot["clearedActors"].(map[string]any)
	for _, actor := range theArchiveFixedActors {
		if actor.ID != id {
			continue
		}
		allowed := actor.Map == 0 && snapshot["scene"] == "hall" && snapshot["phase"] == "clear-hall"
		if actor.Map == 26 && snapshot["scene"] == "vault" {
			wave, _ := snapshot["defenseWave"].(float64)
			allowed = actor.ID == "vault-servitor" && snapshot["phase"] == "defend" && wave == 4 ||
				actor.ID != "vault-servitor" && (snapshot["phase"] == "repair-2" || snapshot["phase"] == "defend" && wave == 3)
		}
		if !allowed || cleared[id] == true || snapshot["completed"] == true {
			return nil, fmt.Errorf("unearned Archive actor recovery %q", id)
		}
		// F2 owns this unique fixed member's native lifetime. Its independent
		// parent routing and surviving dynamic members retain their authority.
		return []storySensorCommand{{Role: 1, Registry: actor.Registry, Name: actor.Name, Family: 2,
			Restart: true, State: ActorSensorState{Enabled: true}}}, nil
	}
	return nil, fmt.Errorf("unknown Archive actor recovery %q", id)
}
