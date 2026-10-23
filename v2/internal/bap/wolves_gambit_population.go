package bap

import "fmt"

type wolvesGambitActorDefinition struct {
	ID, Squad, Name   string
	SquadIndex        int
	Member, Combatant uint32
}

// The source initializer requests base-AI fallback. The typed interface+4
// resolves6f91127a for spear and621daea9 for left/right; initializer+14 and
// the source candidate name are different roles. No individual left/right
// terminal ordering is assigned from their repeated tuple.
var wolvesGambitActors = []wolvesGambitActorDefinition{
	{"captain-left", "sq_cap_left", "sq_cap_left__cell_1", 8, 0x19c57e65, 0x621daea9},
	{"captain-right", "sq_cap_right", "sq_cap_right__cell_1", 11, 0x19c57e65, 0x621daea9},
	{"captain-spear", "sq_spear_cap", "sq_spear_cap__cell_1", 14, 0x19c57e65, 0x6f91127a},
}

type wolvesGambitOracleDefinition struct {
	ID, Name string
	Index    int
}

var wolvesGambitOracles = []wolvesGambitOracleDefinition{
	// Low/front then upper/right is inferred from the two recordings and
	// these installed placements; exact retail callback identities are absent.
	{"oracle-do", "vex_security_do._destruct", 48}, {"oracle-ti", "vex_security_ti._destruct", 44},
	{"oracle-fa", "vex_security_fa._destruct", 52}, {"oracle-re", "vex_security_re._destruct", 56},
	{"oracle-mi", "vex_security_mi._destruct", 60}, {"oracle-so", "vex_security_so._destruct", 64},
}

type wolvesGambitEncounter struct {
	Phase string
	missionEncounter
}

// One occurrence per source category is finite ordinary reconstruction. Intro
// uses its authored dynamic candidate and quota exhaustion; its F2 is never
// bound alongside that demand. Final captains use only their fixed F2 path.
var wolvesGambitEncounters = []wolvesGambitEncounter{
	{"opening", missionEncounter{16, wolvesVault, "main_objective", []missionEncounterGroup{
		{"sq_intro_cap", 1, 0, []int16{1}}, {"sq_intro_cap_a", 1, 0, []int16{1}},
	}}},
	{"opening", missionEncounter{16, wolvesVault, "enc_intro_wave._objective", []missionEncounterGroup{
		{"enc_intro_wave._squad[0]", 2, 0, []int16{1, 1}}, {"enc_intro_wave._squad[1]", 1, 1, []int16{1}},
		{"enc_intro_wave._squad[2]", 4, 2, []int16{1}}, {"enc_intro_wave._squad[3]", 3, 3, []int16{1}},
		{"enc_intro_wave._squad[4]", 6, 4, []int16{1}}, {"enc_intro_wave._squad[5]", 5, 5, []int16{1}},
	}}},
	{"opening", missionEncounter{16, wolvesVault, "enc_intro_snipe._objective", []missionEncounterGroup{
		{"enc_intro_snipe._squad[0]", 1, 0, []int16{1}}, {"enc_intro_snipe._squad[1]", 2, 1, []int16{1}},
	}}},
	{"oracles", missionEncounter{16, wolvesVault, "main_objective", []missionEncounterGroup{
		{"sq_or_1_guard_a", 1, 0, []int16{1}}, {"sq_or_1_guard_b", 1, 0, []int16{1}},
		{"sq_or_2_guard_a", 1, 0, []int16{1}}, {"sq_or_2_guard_b", 1, 0, []int16{1}},
		{"sq_or_3_guard_a", 1, 0, []int16{1}}, {"sq_or_3_guard_b", 1, 0, []int16{1}},
		{"sq_or_4_guard_a", 1, 0, []int16{1, 1}},
	}}},
	{"finale", missionEncounter{16, wolvesVault, "objective_finale", []missionEncounterGroup{
		{"sq_cap_add_1_a", 1, 0, []int16{1, 1}}, {"sq_cap_add_1_b", 1, 0, []int16{1, 1}},
		{"sq_cap_add_2_a", 1, 0, []int16{1, 1}}, {"sq_cap_add_2_b", 1, 0, []int16{1, 1}},
		{"sq_cap_add_3_a", 1, 0, []int16{1, 1}}, {"sq_cap_add_3_b", 1, 0, []int16{1, 1}},
		{"sq_cap_add_1_rush", 1, 0, []int16{1}}, {"sq_cap_add_2_rush", 1, 0, []int16{1}}, {"sq_cap_add_3_rush", 1, 0, []int16{1}},
	}}},
}

func wolvesGambitFixedActor(actor wolvesGambitActorDefinition, active bool) ([]storySensorCommand, error) {
	scene, err := destinationPackageScene("wolves-gambit", 128)
	if err != nil {
		return nil, err
	}
	members, err := missionSquadMembers("wolves-gambit", scene, wolvesVault, actor.Squad)
	if err != nil {
		return nil, err
	}
	return missionSquadCommands(scene, missionSquadDefinition{Registry: wolvesVault, Name: actor.Squad,
		Objective: "objective_finale", Selector: 1, Attachment: 0, Members: members,
		FixedActors: []missionFixedActorDefinition{{Name: actor.Name, SquadIndex: actor.SquadIndex,
			MemberNameHash: actor.Member, State: ActorSensorState{Enabled: active}}},
	}, make([]int16, len(members)), false)
}

func wolvesGambitPopulation(state map[string]any, reset bool) ([]storySensorCommand, error) {
	effect := "current"
	if reset {
		effect = "oracle-reset"
	}
	return wolvesGambitPopulationEffect(state, effect)
}

func wolvesGambitPopulationEffect(state map[string]any, effect string) ([]storySensorCommand, error) {
	reset := effect == "oracle-reset"
	current := wolvesGambitCurrent(state)
	phase, _ := state["phase"].(string)
	completed := state["completed"] == true
	var commands []storySensorCommand
	for _, trigger := range wolvesGambitTriggers {
		if trigger.Current == current {
			active := phase == trigger.Phase || trigger.ID == "oracle-arrival" && phase == "oracle-approach"
			commands = append(commands, wolvesGambitTrigger(trigger, !completed && active))
		}
	}
	if current == 16 {
		for _, name := range wolvesGambitRuinsDoors {
			// Enabled physical authority remains present while motion changes.
			// Source channel2 endpoint1 is an explicit native aperture candidate.
			commands = append(commands, storySensorCommand{Role: 1, Registry: wolvesRuins, Name: name, Family: 4,
				DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
		}
	}
	if current != 128 {
		return commands, nil
	}
	squads, _ := state["squads"].(map[string]any)
	for _, encounter := range wolvesGambitEncounters {
		for _, group := range encounter.Groups {
			observed, _ := squads[group.Name].(map[string]any)
			selected := encounter.missionEncounter
			selected.Groups = []missionEncounterGroup{group}
			retire := completed || encounter.Phase != phase || observed["cleared"] == true
			batch, err := missionEncounterCommands("wolves-gambit", selected, retire)
			if err != nil {
				return nil, err
			}
			for i := range batch {
				batch[i].Restart = reset && encounter.Phase == "oracles"
			}
			commands = append(commands, batch...)
		}
	}
	deadOracles, _ := state["oracleDead"].(map[string]any)
	activeOracle := ""
	if !completed && phase == "oracles" {
		for _, oracle := range wolvesGambitOracles {
			if deadOracles[oracle.ID] != true {
				activeOracle = oracle.ID
				break
			}
		}
	}
	for _, oracle := range wolvesGambitOracles {
		active := oracle.ID == activeOracle
		// Each advance allocates only its newly earned appearance. A failed
		// round explicitly retires managed objects by advancing even disabled
		// keys; disabling alone can retain an existing native entity.
		restart := reset || active && effect == "oracle-advance"
		commands = append(commands, wolvesGambitOracle(oracle.Name, active, restart))
	}
	for _, actor := range wolvesGambitActors {
		dead := state["captainsCleared"] == true
		if actor.ID == "captain-spear" {
			dead = state["spearCleared"] == true
		}
		batch, err := wolvesGambitFixedActor(actor, !completed && phase == "finale" && !dead)
		if err != nil {
			return nil, err
		}
		if effect == "finale-restore" && actor.ID != "captain-spear" && !dead && !completed && phase == "finale" {
			// Ambiguous pair terminal receipts are invalidated by recovery.
			// Regenerate the whole unearned pair, never fabricate which died.
			for i := range batch {
				batch[i].Restart = true
			}
		}
		commands = append(commands, batch...)
	}
	return commands, nil
}

// Cold cohort identity precedes demand. Allocate it through the shared command
// path once, while quotas are zero and the fixed actors are disabled. Ordinary
// projections keep that identity. Explicit Oracle attempts and scoped unearned
// actor recovery allocate new lives without replaying earned clears.
func initializeWolvesGambitColdCohorts(core *selectedAccountCore, scene packageSceneDefinition) error {
	if scene.MapBubble != 16 {
		return nil
	}
	var commands []storySensorCommand
	for _, encounter := range wolvesGambitEncounters {
		batch, err := missionEncounterCommands("wolves-gambit", encounter.missionEncounter, true)
		if err != nil {
			return err
		}
		commands = append(commands, batch...)
	}
	for _, actor := range wolvesGambitActors {
		batch, err := wolvesGambitFixedActor(actor, false)
		if err != nil {
			return err
		}
		commands = append(commands, batch...)
	}
	prepared := core.prepareMissionCommands()
	for _, command := range commands {
		definition, err := scene.sensorNamed(fmt.Sprintf("%08x", command.Registry), command.Name, command.Family)
		if err != nil {
			return err
		}
		if !core.ownsSensorResource(definition) {
			return fmt.Errorf("wolves' gambit cold cohort belongs to another service: %s", command.Name)
		}
		key, err := definition.sensorKey()
		if err != nil {
			return err
		}
		switch retained := prepared.core.MissionAuthority[key].(type) {
		case SquadSensorState:
			if retained.Generation != nil && *retained.Generation > 0 {
				continue
			}
			if retained.DesiredMemberCounts != nil {
				for _, count := range *retained.DesiredMemberCounts {
					if count != 0 {
						return fmt.Errorf("wolves' gambit cold cohort already has live demand: %s", command.Name)
					}
				}
			}
		case ActorSensorState:
			if retained.Generation != nil && *retained.Generation > 0 {
				continue
			}
			if retained.Enabled {
				return fmt.Errorf("wolves' gambit cold actor is already enabled: %s", command.Name)
			}
		case nil:
		default:
			return fmt.Errorf("wolves' gambit cold cohort has unexpected authority: %s", command.Name)
		}
		if _, err := prepared.apply(key, command.State, true, core.MissionClock); err != nil {
			return err
		}
	}
	prepared.commit(core)
	return nil
}
