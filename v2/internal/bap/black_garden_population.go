package bap

import (
	"fmt"
	"strings"
)

// Source routing/member categories and reconstructed finite counts remain distinct.
var blackGardenCohorts = map[string]missionEncounter{
	"gate": {26, 0x866b68df, "scp_vexcloud_gate._objective", []missionEncounterGroup{
		{"scp_vexcloud_gate._squad[0]", 1, 0, []int16{1}},
		{"scp_vexcloud_gate._squad[1]", 2, 1, []int16{2}},
		{"scp_vexcloud_gate._squad[2]", 3, 2, []int16{1}},
		{"scp_vexcloud_gate._squad[3]", 3, 2, []int16{1}},
		{"scp_vexcloud_gate._squad[4]", 3, 2, []int16{1}},
		{"scp_vexcloud_gate._squad[5]", 3, 2, []int16{1}},
	}},
	"catacombs": {4, 0xc1c8a8ac, "obj_catacombs_m07", []missionEncounterGroup{
		{"sq_hall_goblin_a", 2, 0, []int16{0, 0}},
		{"sq_hall_goblin_b", 2, 0, []int16{0, 0}},
		{"sq_hall_goblin_c", 3, 1, []int16{2}},
		{"sq_hall_anchor_minotaur", 4, 2, []int16{1}},
		{"sq_hall_anchor_harpy", 4, 2, []int16{2}},
		{"sq_pit_minotaur_a", 7, 4, []int16{1}},
		{"sq_pit_harpy_a", 6, 3, []int16{2}},
		{"sq_pit_harpy_b", 6, 3, []int16{2}},
		{"sq_pit_harpy_c", 7, 4, []int16{2}},
		{"sq_foyer_hobgoblin", 10, 6, []int16{1, 1}},
		{"sq_foyer_minotaur_a", 9, 5, []int16{0}},
		{"sq_foyer_goblin_a", 10, 6, []int16{2}},
		{"sq_foyer_goblin_b", 12, 7, []int16{2}},
	}},
	"upper": {25, 0x975aff36, "obj_uppergarden_m07", []missionEncounterGroup{
		{"sq_overlook_hobgoblin", 2, 0, []int16{1, 1}},
		{"sq_overlook_goblin", 2, 0, []int16{2}},
		{"sq_landing_harpy_a", 3, 1, []int16{2}},
		{"sq_landing_harpy_b", 3, 1, []int16{2}},
		{"sq_landing_harpy_c", 3, 1, []int16{2}},
		{"sq_gulch_minotaur", 5, 3, []int16{1}},
		{"sq_gulch_goblin_a_a", 4, 2, []int16{2}},
		{"sq_gulch_goblin_a_b", 4, 2, []int16{2}},
		{"sq_gulch_goblin_b_a", 5, 3, []int16{2}},
		{"sq_pit_hobgoblin_a", 8, 5, []int16{1}},
		{"sq_pit_hobgoblin_b", 8, 5, []int16{1}},
		{"sq_pit_goblin_a", 9, 6, []int16{2}},
		{"sq_pit_goblin_b", 9, 6, []int16{2}},
		{"sq_pit_goblin_c", 9, 6, []int16{2}},
		{"sq_stair_goblin", 12, 8, []int16{2}},
		{"sq_stair_hobgoblin_a", 11, 7, []int16{1}},
		{"sq_stair_hobgoblin_b", 11, 7, []int16{1}},
		{"sq_bottom_minotaur", 14, 9, []int16{1}},
		{"sq_bottom_harpy_a", 15, 10, []int16{2}},
		{"sq_bottom_harpy_b", 15, 10, []int16{2}},
	}},
	"clusters": {13, 0x369a44dd, "obj_lowergarden_m07", []missionEncounterGroup{
		{"sq_foyer_goblin_a", 1, 0, []int16{2}},
		{"sq_foyer_goblin_b", 1, 0, []int16{2}},
		{"sq_foyer_hobgoblin", 3, 1, []int16{2}},
		{"sq_center_hydra", 4, 2, []int16{1}},
		{"sq_glyph_a_hobgoblin", 6, 3, []int16{2}},
		{"sq_glyph_a_goblin_a", 7, 4, []int16{2}},
		{"sq_glyph_a_goblin_b", 7, 4, []int16{2}},
		{"sq_glyph_a_anchor", 9, 5, []int16{0, 2}},
		{"sq_glyph_b_harpy_a", 10, 6, []int16{2}},
		{"sq_glyph_b_harpy_b", 10, 6, []int16{2}},
		{"sq_glyph_b_harpy_c", 10, 6, []int16{2}},
		{"sq_glyph_b_harpy_d", 10, 6, []int16{2}},
		{"sq_glyph_b_anchor", 13, 7, []int16{0, 2}},
		{"sq_nexus_a", 14, 8, []int16{2}},
		{"sq_nexus_b", 14, 8, []int16{2}},
	}},
	"worshippers": {13, 0x369a44dd, "obj_lowergarden_m07", []missionEncounterGroup{
		{"sq_minions_init_goblin_a", 15, 9, []int16{1}},
		{"sq_minions_init_goblin_b", 15, 9, []int16{1}},
		{"sq_minions_init_goblin_c", 15, 9, []int16{1}},
		{"sq_minions_init_goblin_d", 15, 9, []int16{1}},
		{"sq_minions_init_goblin_e", 15, 9, []int16{1}},
		{"sq_minions_init_goblin_f", 15, 9, []int16{1}},
		{"sq_minions_init_goblin_g", 15, 9, []int16{1}},
		{"sq_minions_init_goblin_h", 15, 9, []int16{1}},
		{"sq_minions_init_goblin_i", 15, 9, []int16{1}},
		{"sq_minions_init_hobgoblin_a", 16, 10, []int16{1}},
		{"sq_minions_init_hobgoblin_b", 16, 10, []int16{1}},
		{"sq_minions_init_hobgoblin_c", 16, 10, []int16{1}},
	}},
	"progeny-a": {13, 0x369a44dd, "obj_lowergarden_m07", []missionEncounterGroup{
		{"sq_minions_a_harpy_a", 19, 13, []int16{1}},
		{"sq_minions_a_harpy_b", 19, 13, []int16{1}},
		{"sq_minions_a_harpy_c", 19, 13, []int16{1}},
		{"sq_minions_a_harpy_d", 19, 13, []int16{1}},
		{"sq_minions_a_harpy_e", 19, 13, []int16{1}},
		{"sq_minions_a_harpy_f", 19, 13, []int16{1}},
	}},
	"progeny-b": {13, 0x369a44dd, "obj_lowergarden_m07", []missionEncounterGroup{
		{"sq_minions_b_hobgoblin_a", 20, 14, []int16{1}},
		{"sq_minions_b_hobgoblin_b", 20, 14, []int16{1}},
		{"sq_minions_b_goblin_a", 21, 15, []int16{2}},
		{"sq_minions_b_goblin_b", 21, 15, []int16{2}},
	}},
	"progeny-c": {13, 0x369a44dd, "obj_lowergarden_m07", []missionEncounterGroup{
		{"sq_minions_c_minotaur_a", 23, 17, []int16{1}},
		{"sq_minions_c_minotaur_b", 23, 17, []int16{1}},
		{"sq_minions_c_goblin_a", 24, 18, []int16{2}},
		{"sq_minions_c_goblin_b", 24, 18, []int16{2}},
	}},
}

var blackGardenCohortOrder = []string{"gate", "catacombs", "upper", "clusters", "worshippers", "progeny-a", "progeny-b", "progeny-c"}

type blackGardenFixedActor struct {
	ID, Name, Squad             string
	Registry, Member, Combatant uint32
	Map                         int32
	SquadIndex                  int
	Required                    bool
}

// Cinematic replicas and transport pilots are not duplicate combat actors.
var blackGardenFixedActors = []blackGardenFixedActor{
	{"optional-c1c8a8ac-2", "sq_hall_goblin_a__goblin_a", "sq_hall_goblin_a", 0xc1c8a8ac, 0x71f25f64, 0x0e99eecc, 4, 1, false},
	{"optional-c1c8a8ac-3", "sq_hall_goblin_a__goblin_b", "sq_hall_goblin_a", 0xc1c8a8ac, 0x71f25f67, 0x0e99eecc, 4, 1, false},
	{"optional-c1c8a8ac-5", "sq_hall_goblin_b__goblin_a", "sq_hall_goblin_b", 0xc1c8a8ac, 0x71f25f64, 0x0e99eecc, 4, 4, false},
	{"optional-c1c8a8ac-6", "sq_hall_goblin_b__goblin_b", "sq_hall_goblin_b", 0xc1c8a8ac, 0x71f25f67, 0x0e99eecc, 4, 4, false},
	{"optional-c1c8a8ac-18", "sq_foyer_minotaur_a__minotaur", "sq_foyer_minotaur_a", 0xc1c8a8ac, 0xa21827b6, 0x424e0f82, 4, 17, false},
	{"optional-369a44dd-25", "sq_glyph_a_anchor__minotaur", "sq_glyph_a_anchor", 0x369a44dd, 0xa21827b6, 0x424e0f82, 13, 24, false},
	{"optional-369a44dd-31", "sq_glyph_b_anchor__minotaur", "sq_glyph_b_anchor", 0x369a44dd, 0xa21827b6, 0x424e0f82, 13, 30, false},
	{"progeny-a", "sp_specops_heart.sq_bg_mino_a__ultra_mino_a", "sp_specops_heart.sq_bg_mino_a", 0x369a44dd, 0x3c3b310b, 0xcfd3d575, 13, 81, true},
	{"progeny-b", "sp_specops_heart.sq_bg_mino_b__ultra_mino_b", "sp_specops_heart.sq_bg_mino_b", 0x369a44dd, 0x3c3b3108, 0xcfd3d577, 13, 83, true},
	{"progeny-c", "sp_specops_heart.sq_bg_mino_c__ultra_mino_c", "sp_specops_heart.sq_bg_mino_c", 0x369a44dd, 0x3c3b3109, 0xcfd3d574, 13, 85, true},
	{"cyclops", "sq_gulch_cyclops__cyclops", "sq_gulch_cyclops", 0x975aff36, 0xbffbe674, 0x4a7bc317, 25, 8, true},
	{"hydra", "sq_boss__hydra_major", "sq_boss", 0x975aff36, 0x6491b9a9, 0xdb7fa142, 25, 16, true},
}

func blackGardenSceneMap(snapshot map[string]any) int32 {
	switch snapshot["scene"] {
	case "barrens":
		return 18
	case "valley":
		return 26
	case "catacombs":
		return 4
	case "upper":
		return 25
	case "lower", "heart-movie":
		return 13
	default:
		return -1
	}
}

func blackGardenCohortCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	cohort, ok := blackGardenCohorts[id]
	if !ok {
		return nil, fmt.Errorf("unknown Black Garden cohort %q", id)
	}
	catalog := "black-garden"

	scene, err := destinationPackageScene(catalog, cohort.MapBubble*8)
	if err != nil {
		return nil, err
	}
	cleared, _ := snapshot["clearedGroups"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range cohort.Groups {
		members, err := missionSquadMembers(catalog, scene, cohort.Registry, group.Name)
		if err != nil {
			return nil, err
		}
		counts := append([]int16(nil), group.Counts...)
		if cleared[group.Name] == true {
			counts = make([]int16, len(counts))
		}
		definition := missionSquadDefinition{Registry: cohort.Registry, Name: group.Name, Objective: cohort.Objective,
			Selector: group.Selector, Attachment: group.Attachment, Members: members}
		for _, actor := range blackGardenFixedActors {
			if actor.Registry == cohort.Registry && actor.Squad == group.Name {
				definition.FixedActors = append(definition.FixedActors, missionFixedActorDefinition{Name: actor.Name,
					SquadIndex: actor.SquadIndex, MemberNameHash: actor.Member, State: ActorSensorState{Enabled: true}})
			}
		}
		batch, err := missionSquadCommands(scene, definition, counts, true)
		if err != nil {
			return nil, err
		}
		if cohort.MapBubble == 26 {
			for index := range batch {
				batch[index].Role = 2
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func blackGardenRequiredActorCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	var actor *blackGardenFixedActor
	for index := range blackGardenFixedActors {
		if blackGardenFixedActors[index].ID == id && blackGardenFixedActors[index].Required {
			actor = &blackGardenFixedActors[index]
		}
	}
	if actor == nil {
		return nil, fmt.Errorf("unknown Black Garden required actor %q", id)
	}
	scene, err := destinationPackageScene("black-garden", actor.Map*8)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("black-garden", scene, actor.Registry, actor.Squad)
	if err != nil {
		return nil, err
	}
	objective, selector, attachment := "obj_uppergarden_m07", int32(7), int32(4)
	if id == "hydra" {
		selector, attachment = 8, 5
	}
	if actor.Map == 13 {
		objective = "obj_lowergarden_m07"
		switch id {
		case "progeny-a":
			selector, attachment = 26, 19
		case "progeny-b":
			selector, attachment = 27, 20
		case "progeny-c":
			selector, attachment = 28, 21
		}
	}
	return missionSquadCommands(scene, missionSquadDefinition{Registry: actor.Registry, Name: actor.Squad,
		Objective: objective, Selector: selector, Attachment: attachment, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor.Name, SquadIndex: actor.SquadIndex,
			MemberNameHash: actor.Member, State: ActorSensorState{Enabled: true}}}}, make([]int16, len(members)), true)
}

// Restore only an unearned, explicitly retired required actor after its old
// observation proof was invalidated. Its zero-demand F1 parent and live support
// allocations are independent and keep their existing published lifetimes.
func blackGardenRecoverActorCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	cleared, _ := snapshot["clearedActors"].(map[string]any)
	if snapshot["completed"] == true || snapshot["phase"] != id || cleared[id] == true {
		return nil, fmt.Errorf("black garden actor recovery is outside its unearned phase %q", id)
	}
	for _, actor := range blackGardenFixedActors {
		if actor.ID != id || !actor.Required || actor.Map != blackGardenSceneMap(snapshot) {
			continue
		}
		commands, err := blackGardenRequiredActorCommands(id, snapshot)
		if err != nil {
			return nil, err
		}
		for _, command := range commands {
			if command.Family == 2 && command.Name == actor.Name {
				return []storySensorCommand{command}, nil
			}
		}
	}
	return nil, fmt.Errorf("black garden actor recovery has no owned actor %q", id)
}

func blackGardenTriggerEnabled(id string, snapshot map[string]any) bool {
	switch id {
	case "valley":
		return snapshot["valleyReached"] != true && snapshot["gateEntered"] != true
	case "gate":
		return snapshot["gateGuardsCleared"] == true && snapshot["gateEntered"] != true
	case "catacombs":
		return snapshot["gateEntered"] == true && snapshot["catacombsReached"] != true
	case "upper":
		return snapshot["catacombsReached"] == true && snapshot["upperReached"] != true
	case "pit":
		return snapshot["cyclopsDefeated"] == true && snapshot["pitReached"] != true
	case "lower":
		return snapshot["hydraDefeated"] == true && snapshot["lowerReached"] != true
	case "heart":
		return snapshot["confluxScanned"] == true && snapshot["movieRequested"] != true
	case "boss":
		return snapshot["movieRetired"] == true && snapshot["worshippersCleared"] == true && snapshot["bossReached"] != true
	default:
		return false
	}
}

func blackGardenPhysicalCommands(mapBubble, stateIndex int32, snapshot map[string]any) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	door := func(registry uint32, name string, open bool) error {
		target := float32(0)
		if open {
			target = 1
		}
		state, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets([]DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}})
		if err != nil {
			return err
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4, State: state})
		return nil
	}
	if mapBubble == 26 && snapshot != nil {
		guardsCleared := snapshot["gateGuardsCleared"] == true
		// The authored native portal entity remains separate from the actual gate
		// trigger. Enabling its source template does not award a scene crossing.
		commands = append(commands, storySensorCommand{Role: 2, Registry: blackGardenValley,
			Name: "o_gate_teleport_large_start", Family: 4, State: ObjectInitialState{Enabled: guardsCleared}})
		// The separate physical gate owns device_position. Its authored event
		// enters [0.01,1] when motion advances; the large-start template has no
		// device component. Keep allocation while cold and activate only after
		// earned guard clears. The actual transfer/arrival remains native input.
		gate, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets([]DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 0}})
		if err != nil {
			return nil, err
		}
		if guardsCleared {
			// The earned clear is monotone. Rebuild its two targets through the
			// existing helper so cold revision1 advances to stable open revision2.
			gate, err = gate.withDeviceChannelTargets([]DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}})
			if err != nil {
				return nil, err
			}
		}
		commands = append(commands, storySensorCommand{Role: 2, Registry: blackGardenValley,
			Name: "scp_specops_gate.o_sunken_warpgate", Family: 4, State: gate})
	}
	if mapBubble == 25 {
		if err := door(blackGardenUpper, "o_door_lowergarden", snapshot["hydraDefeated"] == true); err != nil {
			return nil, err
		}
	}
	if mapBubble == 13 && stateIndex == 0 {
		if err := door(blackGardenLower, "sp_specops_door.o_door", snapshot["confluxScanned"] == true); err != nil {
			return nil, err
		}
		for _, name := range []string{"sp_specops_door.o_tower", "sp_specops_door.o_scaffolding", "sp_specops_door.o_tower_eye", "sp_specops_door.o_key_lasers", "sp_specops_door.o_key", "sp_specops_heart.o_spectacle", "sp_specops_heart.o_heart", "sp_specops_heart.o_collar_illum"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: blackGardenLower, Name: name, Family: 4, State: ObjectInitialState{Enabled: snapshot["completed"] != true}})
		}
		for _, letter := range []string{"a", "b", "c"} {
			cleared, _ := snapshot["clearedActors"].(map[string]any)
			enabled := snapshot["completed"] != true && cleared["progeny-"+letter] != true && snapshot["phase"] != "progeny-"+letter
			commands = append(commands, storySensorCommand{Role: 1, Registry: blackGardenLower,
				Name: "sp_specops_heart.o_statue_" + letter, Family: 4, State: ObjectInitialState{Enabled: enabled}})
		}
	}
	return commands, nil
}

func blackGardenPopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	resume := strings.HasPrefix(id, "resume/") || id == "refresh"
	id = strings.TrimPrefix(strings.TrimPrefix(id, "resume/"), "restart/")
	mapBubble := blackGardenSceneMap(snapshot)
	stateIndex := int32(0)
	if snapshot["scene"] == "heart-movie" {
		stateIndex = 1
	}
	commands, err := blackGardenPhysicalCommands(mapBubble, stateIndex, snapshot)
	if err != nil {
		return nil, err
	}
	if mapBubble == 13 && stateIndex == 0 {
		interaction, err := blackGardenInteractionCommands(snapshot)
		if err != nil {
			return nil, err
		}
		commands = append(commands, interaction...)
	}
	commands = append(commands, blackGardenPlayerTokens(snapshot))
	if mapBubble == 13 && stateIndex == 0 {
		commands = append(commands, blackGardenSpireTrigger(snapshot))
	}
	for _, trigger := range blackGardenTriggers {
		if trigger.Map == mapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: blackGardenMission,
				Name: trigger.Name, Family: 29, State: TriggerInitialState{Enabled: snapshot["completed"] != true && blackGardenTriggerEnabled(trigger.ID, snapshot)}})
		}
	}
	// Reconstruct earned optional demand on replacement as well as ordinary
	// progression. ResumeAllocation retains partial deaths/generation in the
	// existing world; a committed retry explicitly starts a new attempt.
	active := map[string]bool{id: true}
	clearedActors, _ := snapshot["clearedActors"].(map[string]any)
	if mapBubble == 25 && snapshot["catacombsReached"] == true {
		active["upper"] = true
	}
	if mapBubble == 13 && stateIndex == 0 {
		active["clusters"] = snapshot["lowerReached"] == true && snapshot["movieRequested"] != true
		active["worshippers"] = snapshot["movieRetired"] == true && snapshot["worshippersCleared"] != true
		active["progeny-a"] = snapshot["bossReached"] == true && clearedActors["progeny-a"] != true
		active["progeny-b"] = clearedActors["progeny-a"] == true && clearedActors["progeny-b"] != true
		active["progeny-c"] = clearedActors["progeny-b"] == true && clearedActors["progeny-c"] != true
	}
	for _, cohortID := range blackGardenCohortOrder {
		cohort := blackGardenCohorts[cohortID]
		if cohort.MapBubble != mapBubble || stateIndex != 0 {
			continue
		}
		retire := mapBubble == 13 && snapshot["movieRequested"] == true && cohortID == "clusters"
		retire = retire || cohortID == "worshippers" && snapshot["worshippersCleared"] == true ||
			strings.HasPrefix(cohortID, "progeny-") && clearedActors[cohortID] == true
		if !active[cohortID] && !retire {
			continue
		}
		batch, err := blackGardenCohortCommands(cohortID, snapshot)
		if err != nil {
			return nil, err
		}
		if retire {
			for i := range batch {
				batch[i].Restart = false
				switch value := batch[i].State.(type) {
				case SquadSensorState:
					counts := make([]int16, len(*value.DesiredMemberCounts))
					value.DesiredMemberCounts = &counts
					batch[i].State = value
				case ActorSensorState:
					value.Enabled = false
					batch[i].State = value
				}
			}
		}
		commands = append(commands, batch...)
	}
	for _, actorID := range []string{"cyclops", "hydra", "progeny-a", "progeny-b", "progeny-c"} {
		if id == actorID {
			batch, err := blackGardenRequiredActorCommands(actorID, snapshot)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	}
	if resume {
		activeParents := map[string]bool{}
		for _, actor := range blackGardenFixedActors {
			for _, command := range commands {
				if command.Family == 2 && command.Name == actor.Name && command.State.(ActorSensorState).Enabled {
					activeParents[actor.Squad] = true
				}
			}
		}
		for i := range commands {
			if commands[i].Role == 2 && commands[i].Family == 1 {
				commands[i].Restart = false
				commands[i].RetainWorld = true
				continue
			}
			if commands[i].Role != 1 {
				continue
			}
			switch value := commands[i].State.(type) {
			case SquadSensorState:
				active := activeParents[commands[i].Name]
				if value.DesiredMemberCounts != nil {
					for _, count := range *value.DesiredMemberCounts {
						active = active || count > 0
					}
				}
				commands[i].Restart, commands[i].ResumeAllocation = false, active
			case ActorSensorState:
				commands[i].Restart, commands[i].ResumeAllocation = false, value.Enabled
			}
		}
	}
	return commands, nil
}
