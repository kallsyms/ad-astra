package bap

import "fmt"

type wakeningFixedActor struct {
	ID, Squad, Name      string
	SquadIndex           int
	Member, Combatant    uint32
	Objective            string
	Selector, Attachment int32
}

// Each fixed controller's parent and member are installed source. The four
// Wakers deliberately retain their shared tuple; their terminals cannot be
// assigned individually from order or player statistics.
var theWakeningFixedActors = []wakeningFixedActor{
	{"ogre", "sq_deck_ogre", "sq_deck_ogre__ogre", 32, 0xce573cc0, 0x2f11592a, "obj_selection_m7", 11, 10},
	{"waker-a", "sq_arena_a_wizard_a", "sq_arena_a_wizard_a__major_wizard", 36, 0xf1f5294a, 0xd0c26567, "obj_selection_m7_boss", 6, 4},
	{"waker-b", "sq_arena_a_wizard_b", "sq_arena_a_wizard_b__major_wizard", 38, 0xf1f5294a, 0xd0c26567, "obj_selection_m7_boss", 7, 5},
	{"waker-c", "sq_arena_a_wizard_c", "sq_arena_a_wizard_c__major_wizard", 40, 0xf1f5294a, 0xd0c26567, "obj_selection_m7_boss", 8, 6},
	{"waker-d", "sq_arena_a_wizard_d", "sq_arena_a_wizard_d__major_wizard", 42, 0xf1f5294a, 0xd0c26567, "obj_selection_m7_boss", 9, 7},
	{"soul", "sp_specops_oversoul.sq_oversoul", "sp_specops_oversoul.sq_oversoul__soul", 111, 0x14f87720, 0x1ac2fd43, "obj_selection_m7_boss", 5, 8},
}

// Category widths and valid selector/attachment pairs are installed source.
// One occurrence per category and the finite releases below are reconstructed
// guide policy, not original native counts or per-player kill requirements.
var theWakeningEncounters = map[string]missionEncounter{
	"temple-bowl": {3, wakeningTemple, "obj_launchtubes_m7", []missionEncounterGroup{
		{"sq_bowl_wizard_a", 2, 1, []int16{1}},
		{"sq_bowl_wizard_b", 2, 1, []int16{1}},
		{"sq_bowl_knight", 2, 1, []int16{1}},
		{"sq_bowl_trooper_a", 2, 1, []int16{1}},
		{"sq_bowl_trooper_b", 2, 1, []int16{1}},
		{"sq_bowl_trooper_c", 2, 1, []int16{1}},
	}},
	"temple-tube": {3, wakeningTemple, "obj_launchtubes_m7", []missionEncounterGroup{
		{"sq_tube_knight_a", 4, 3, []int16{1}},
		{"sq_tube_knight_b", 4, 3, []int16{1}},
		{"sq_tube_ogre", 4, 3, []int16{1}},
		{"sq_tube_trooper_a", 4, 3, []int16{1}},
		{"sq_tube_trooper_b", 4, 3, []int16{1}},
		{"sq_tube_trooper_c", 4, 3, []int16{1}},
	}},
	"temple-floor": {3, wakeningTemple, "obj_launchtubes_m7", []missionEncounterGroup{
		{"sq_floor_knight_a", 8, 6, []int16{1}},
		{"sq_floor_knight_b", 8, 6, []int16{1}},
		{"sq_floor_knight_cleaver_a", 8, 6, []int16{1}},
		{"sq_floor_knight_cleaver_b", 8, 6, []int16{1}},
		{"sq_floor_trooper_a", 8, 6, []int16{1}},
		{"sq_floor_trooper_b", 8, 6, []int16{1}},
		{"sq_floor_trooper_c", 8, 6, []int16{1}},
		{"sq_floor_trooper_d", 8, 6, []int16{1}},
		{"sq_floor_wizard", 8, 6, []int16{1}},
		{"sq_floor_thrall_a", 8, 6, []int16{1, 1}},
		{"sq_floor_thrall_b", 8, 6, []int16{1, 1}},
		{"sq_floor_thrall_c", 8, 6, []int16{1, 1}},
	}},
	"grave": {11, wakeningGrave, "obj_strength_m7", []missionEncounterGroup{
		{"sq_m7_exploder1", 1, 0, []int16{1, 1, 1, 1}},
		{"sq_m7_exploder2", 1, 0, []int16{1}},
		{"sq_m7_exploder3", 1, 0, []int16{1, 1}},
		{"sq_m7_exploder4", 1, 0, []int16{1, 1, 1, 1}},
		{"sq_m7_exploder5", 1, 0, []int16{1, 1}},
		{"sq_m7_exploder6", 1, 0, []int16{1, 1}},
		{"sq_m7_shrieker1", 1, 0, []int16{1}},
		{"sq_m7_shrieker2", 1, 0, []int16{1}},
		{"sq_m7_shrieker3", 1, 0, []int16{1}},
	}},
	"twist": {10, wakeningSelection, "obj_selection_m7", []missionEncounterGroup{
		{"sq_twist_left_trooper", 1, 0, []int16{1}},
		{"sq_twist_right_trooper", 1, 0, []int16{1}},
		{"sq_twist_trooper_a", 1, 0, []int16{1, 1}},
		{"sq_twist_trooper_b", 1, 0, []int16{1, 1}},
		{"sq_twist_trooper_c", 1, 0, []int16{1}},
		{"sq_twist_trooper_d", 1, 0, []int16{1}},
		{"sq_twist_trooper_e", 1, 0, []int16{1}},
		{"sq_twist_knight_a", 1, 0, []int16{1}},
		{"sq_twist_knight_b", 1, 0, []int16{1}},
	}},
	"cave": {10, wakeningSelection, "obj_selection_m7", []missionEncounterGroup{
		{"sq_cave_trooper_a", 5, 4, []int16{1}},
		{"sq_cave_trooper_b", 5, 4, []int16{1}},
		{"sq_cave_trooper_c", 5, 4, []int16{1}},
		{"sq_cave_thrall_a", 5, 4, []int16{1, 1}},
		{"sq_cave_thrall_b", 5, 4, []int16{1, 1}},
		{"sq_cave_thrall_c", 5, 4, []int16{1, 1}},
		{"sq_cave_wizard", 5, 4, []int16{1}},
	}},
	"hall": {10, wakeningSelection, "obj_selection_m7", []missionEncounterGroup{
		{"sq_hall_trooper_a", 8, 7, []int16{1}},
		{"sq_hall_trooper_b", 8, 7, []int16{1}},
		{"sq_hall_knight", 8, 7, []int16{1}},
		{"sq_hall_knight_cleaver", 8, 7, []int16{1}},
	}},
	"ogre-adds": {10, wakeningSelection, "obj_selection_m7", []missionEncounterGroup{
		{"sq_deck_thrall_a", 11, 10, []int16{1}},
		{"sq_deck_thrall_b", 11, 10, []int16{1}},
	}},
	"arena-adds": {10, wakeningSelection, "obj_selection_m7_boss", []missionEncounterGroup{
		{"sq_arena_a_knight_a", 3, 2, []int16{1}},
		{"sq_arena_a_knight_b", 3, 2, []int16{1}},
		{"sq_arena_a_knight_c", 3, 2, []int16{1}},
		{"sq_arena_a_knight_d", 3, 2, []int16{1}},
		{"sq_arena_a_thrall_a", 3, 2, []int16{1}},
		{"sq_arena_a_thrall_b", 3, 2, []int16{1}},
		{"sq_arena_a_thrall_c", 3, 2, []int16{1}},
		{"sq_arena_a_thrall_d", 3, 2, []int16{1}},
		{"sq_arena_a_trooper_a", 3, 2, []int16{1}},
		{"sq_arena_a_trooper_b", 3, 2, []int16{1}},
		{"sq_arena_a_trooper_c", 3, 2, []int16{1}},
		{"sq_arena_a_trooper_d", 3, 2, []int16{1}},
	}},
	"soul-adds": {10, wakeningSelection, "obj_selection_m7_boss", []missionEncounterGroup{
		{"sq_arena_minion_trooper_a", 3, 2, []int16{1}},
		{"sq_arena_minion_trooper_b", 3, 2, []int16{1}},
	}},
}

func theWakeningCohorts(id string, snapshot map[string]any, retire bool) ([]storySensorCommand, error) {
	encounter, ok := theWakeningEncounters[id]
	if !ok {
		return nil, fmt.Errorf("unknown Wakening cohorts %q", id)
	}
	squads, _ := snapshot["squads"].(map[string]any)
	clears, _ := snapshot["populationClears"].(map[string]any)
	var commands []storySensorCommand
	for _, group := range encounter.Groups {
		state, _ := squads[group.Name].(map[string]any)
		current := encounter
		current.Groups = []missionEncounterGroup{group}
		batch, err := missionEncounterCommands("the-wakening", current, retire || state["cleared"] == true || clears[group.Name] == true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

func theWakeningFixed(id string, retire bool) ([]storySensorCommand, error) {
	for _, actor := range theWakeningFixedActors {
		if actor.ID != id {
			continue
		}
		scene, err := destinationPackageScene("the-wakening", 80)
		if err != nil {
			return nil, err
		}
		members, err := missionSquadMembers("the-wakening", scene, wakeningSelection, actor.Squad)
		if err != nil {
			return nil, err
		}
		return missionSquadCommands(scene, missionSquadDefinition{
			Registry: wakeningSelection, Name: actor.Squad, Objective: actor.Objective,
			Selector: actor.Selector, Attachment: actor.Attachment, Members: members,
			FixedActors: []missionFixedActorDefinition{{Name: actor.Name, SquadIndex: actor.SquadIndex,
				MemberNameHash: actor.Member, State: ActorSensorState{Enabled: !retire}}},
		}, make([]int16, len(members)), true)
	}
	return nil, fmt.Errorf("unknown Wakening fixed actor %q", id)
}

func theWakeningApproachCommands(active string) []storySensorCommand {
	var commands []storySensorCommand
	for _, approach := range theWakeningApproaches {
		commands = append(commands, theWakeningTrigger(wakeningSelection, approach.Name, approach.ID == active))
	}
	return commands
}

func theWakeningPopulation(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	appendCohorts := func(name string, retire bool) error {
		batch, err := theWakeningCohorts(name, snapshot, retire)
		commands = append(commands, batch...)
		return err
	}
	appendFixed := func(name string, retire bool) error {
		batch, err := theWakeningFixed(name, retire)
		commands = append(commands, batch...)
		return err
	}
	if id == "temple" || id == "temple-open" {
		stages, modern := snapshot["templeStages"].(map[string]any)
		for _, name := range []string{"temple-bowl", "temple-tube", "temple-floor"} {
			if modern && stages[name] != true {
				continue
			}
			if err := appendCohorts(name, false); err != nil {
				return nil, err
			}
		}
		return append(commands,
			objectDeviceMotion(wakeningTemple, "o_gate_intro", true),
			objectDeviceMotion(wakeningTemple, "o_gate_blocker", true),
			objectDeviceMotion(wakeningTemple, "o_gate_exit", id == "temple-open"),
			theWakeningTrigger(wakeningPhase, "moon_m7_phase_launchtubes.sp_objective_goto._player_trigger", id == "temple")), nil
	}
	if id == "grave" || id == "grave-open" {
		if err := appendCohorts("grave", id == "grave-open"); err != nil {
			return nil, err
		}
		for _, name := range []string{"o_gate_intro", "o_gate_rush", "o_gate_selection", "o_gate_selection_b"} {
			open := name == "o_gate_intro" || name == "o_gate_rush" || id == "grave-open"
			commands = append(commands, objectDeviceMotion(wakeningGrave, name, open))
		}
		return commands, nil
	}
	stages := []string{"twist", "cave", "hall", "ogre", "wakers", "soul", "finished"}
	stage := -1
	for index, name := range stages {
		if name == id {
			stage = index
		}
	}
	if stage < 0 {
		return nil, fmt.Errorf("unknown Wakening encounter %q", id)
	}
	// Source-owned approach volumes are disabled until their corresponding
	// phase, then enabled once. An old early occurrence earns no later phase.
	active := ""
	if stage == 0 {
		active = "cave_approach"
	} else if stage == 1 {
		active = "hall_approach"
	} else if stage == 2 {
		active = "deck_approach"
	}
	commands = append(commands, theWakeningApproachCommands(active)...)
	for index, name := range []string{"twist", "cave", "hall"} {
		if index <= stage {
			if err := appendCohorts(name, index < stage); err != nil {
				return nil, err
			}
		}
	}
	if stage >= 3 {
		if err := appendFixed("ogre", stage > 3); err != nil {
			return nil, err
		}
		if err := appendCohorts("ogre-adds", stage > 3); err != nil {
			return nil, err
		}
	}
	if stage >= 4 {
		// Activate only the declared entity group. Native poison attachment and
		// effects remain a separate observation; no component fields are guessed.
		commands = append(commands, storySensorCommand{Role: 1, Registry: wakeningSelection, Name: "o_dumpling_control", Family: 4, State: ObjectInitialState{Enabled: stage == 4 || stage == 5}})
		for _, name := range []string{"waker-a", "waker-b", "waker-c", "waker-d"} {
			if err := appendFixed(name, stage > 4); err != nil {
				return nil, err
			}
		}
		if err := appendCohorts("arena-adds", stage > 5); err != nil {
			return nil, err
		}
	}
	if stage >= 5 {
		if err := appendFixed("soul", stage > 5); err != nil {
			return nil, err
		}
		if err := appendCohorts("soul-adds", stage > 5); err != nil {
			return nil, err
		}
		// Ordinary entity-group activation only. No guessed motion channel,
		// poison attachment or threshold cadence is written to these wrappers.
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: wakeningSelection, Name: "sp_specops_oversoul.o_crystal", Family: 4, State: ObjectInitialState{Enabled: stage == 5}},
			storySensorCommand{Role: 1, Registry: wakeningSelection, Name: "sp_specops_oversoul.o_darkness", Family: 4, State: ObjectInitialState{Enabled: stage == 5}})
	}
	return commands, nil
}
