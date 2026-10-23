package bap

import (
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	darkBeyondMission          uint32 = 0x7029bd3d
	darkBeyondAccelerator      uint32 = 0x2495f541
	darkBeyondAnchor           uint32 = 0xc4e501ec
	darkBeyondTemple           uint32 = 0x43f9e8c0
	darkBeyondAcceleratorToken uint32 = 0x0f93e94c
	darkBeyondAnchorToken      uint32 = 0x8362596d
	darkBeyondGuardianToken    uint32 = 0xb5c2fdd1
	darkBeyondGhostToken       uint32 = 0x67fb6149
)

// Exact 8080073f phase order in scenario80d4c00b+3c. This is separate
// from the finite reconstructed encounter schedule and Director node number.
var darkBeyondPhases = [...]string{
	"phase_intro_cin", "phase_1_accelerator", "phase_moonbase", "phase_goto_launchtubes",
	"phase_3_launchtubes", "phase_4_launchtubes", "phase_door_launchtubes",
	"phase_5_launchtubes", "phase_launchtubes_complete",
}

func darkBeyondLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(darkBeyondPhases) {
		life.PhaseHash = authoredNameHash(darkBeyondPhases[index])
	}
	life.MapBubble = 1
	if index == 2 {
		life.MapBubble = 6
	} else if index >= 3 {
		life.MapBubble = 3
	}
	return life
}

func darkBeyondDefinition() activityDefinition {
	spec := darkBeyondSpec()
	adapter := spec.adapter()
	adapter.StartupPresentation = &missionStartupPresentationPolicy{AfterPlayingTicks: 25,
		InitialCommands: []storySensorCommand{
			primarySequenceCommand(0xd66ce681, "seq_music_intro", 0),
			primarySequenceCommand(0xd66ce681, "seq_music_accelerator", 0, 1),
		},
		Commands: []storySensorCommand{primarySequenceCommand(0xd66ce681, "seq_d_o1_s01", 0)}}
	adapter.Startup = &destinationStartupDefinition{
		CinematicRegistry: darkBeyondMission, CinematicName: "phase_intro_cin.pf_cine_109_mnr._cinematic",
		ObjectiveRegistry: darkBeyondMission, ObjectiveName: "phase_1_accelerator.pf_gen_obj_explore._player_objective",
		Playable:           WorldLoadReference{Unknown00: 1, Index: 8, Hash: 0x87875158},
		InitialPhaseHash:   authoredNameHash(darkBeyondPhases[0]),
		PlayablePhaseIndex: 1, PlayablePhaseHash: authoredNameHash(darkBeyondPhases[1]),
	}
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "dark-beyond-dead-guardian", Registry: darkBeyondMission,
		SensorName:   "phase_4_launchtubes.pf_cine_110_mst._cinematic",
		Scene:        WorldLoadReference{Unknown00: 1, Index: 25, Hash: EmptyDefinitionHash},
		Return:       resourcePointer(WorldLoadReference{Unknown00: 1, Index: 24, Hash: 0x80bdf2c3}),
		RetiredEvent: "dark-beyond.guardian-cinematic-retired", PhaseIndex: 5, PhaseHash: 0xe9c9f974,
	}}
	return activityDefinition{
		RespawnRestriction: earthMoonRespawnRestriction("dark-beyond"),
		Checkpoints: spec.checkpointPolicy(moonDarkBeyondActivity, map[string]checkpointEncounter{
			"temple": {Scene: checkpointScenePolicy{Index: 24, Registry: storyCommonRegistry, EntryPhaseIndex: 6}, Phases: []string{"temple-hive", "temple-court", "collect-ghost"}},
		}, 4*time.Second, darkBeyondLifetime),
		Kind: "dark-beyond", Catalog: "moon", WorldCatalog: "moon_world", Destination: "moon",
		MissionLevel: 7, Mission: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true, RewardItems: []uint16{},
		Global: ActivityGlobalDefinition{
			ActivityIndex: 171, ActivityIdentifier: "act_moon_m1_launchtubes", InitialLoad: InitialActivityLoadCinematic,
			BubbleCount: 15, DisabledBubbles: []int{0, 4}, InitialInsertion: 9, InitialSpawnHash: 0x87875158,
			PrimaryChecksum: 0xde8eb9b4, WorldChecksum: 0x4776b394, InitialVariables: missionObjectiveVariables(),
		},
	}
}

func darkBeyondSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "moon", Definition: game.DarkBeyondDefinition,
		ResultsPhaseIndex: 8, Initialize: darkBeyondInitial, Effects: darkBeyondEffects}
	for _, index := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		id := fmt.Sprintf("route-%d", index)
		if index == 1 {
			id = "accelerator"
		} else if index == 3 {
			id = "temple"
		} else if index == 6 {
			id = "anchor"
		}
		scene := authoredStrikeScene{ID: id, Index: index * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, actor := range darkBeyondFixedActors {
			if actor.Map == index {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Name, Family: 2, CombatantHash: actor.Combatant})
			}
		}
		if index == 1 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "accelerator-objective", Registry: darkBeyondAccelerator, Name: "pt_accel_obj", Family: 29},
				authoredStrikeBinding{ID: "accelerator-enter", Registry: darkBeyondAccelerator, Name: "pt_accel_enter", Family: 29},
				authoredStrikeBinding{ID: "accelerator-exit", Registry: darkBeyondAccelerator, Name: "pt_accel_exit", Family: 29},
				authoredStrikeBinding{ID: "accelerator-scan", Registry: darkBeyondMission, Name: "phase_1_accelerator.pf_placement_button_a._object", Family: 4, InteractionToken: darkBeyondAcceleratorToken},
				authoredStrikeBinding{ID: "sq_drop_initial", Registry: darkBeyondAccelerator, Name: "sq_drop_initial", Family: 1},
				authoredStrikeBinding{ID: "sq_drop_d", Registry: darkBeyondAccelerator, Name: "sq_drop_d", Family: 1})
		} else if index == 6 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "anchor-scan", Role: 2, Catalog: "moon_world", Registry: darkBeyondAnchor, Name: "pf_placement_m1_terminal._object", Family: 4, InteractionToken: darkBeyondAnchorToken})
		} else if index == 3 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "wizard-near", Registry: darkBeyondMission, Name: "phase_5_launchtubes.pt_wizard", Family: 29},
				authoredStrikeBinding{ID: "temple-approach", Registry: darkBeyondMission, Name: "phase_goto_launchtubes.pt_music_lt_start", Family: 29},
				authoredStrikeBinding{ID: "temple-objective", Registry: darkBeyondMission, Name: "phase_goto_launchtubes.pf_objective_goto._player_trigger", Family: 29},
				authoredStrikeBinding{ID: "guardian-down", Registry: darkBeyondMission, Name: "phase_3_launchtubes.pt_guardian_down", Family: 29},
				authoredStrikeBinding{ID: "dead-guardian", Registry: darkBeyondMission, Name: "phase_3_launchtubes.pf_placement_button_false._object", Family: 4, InteractionToken: darkBeyondGuardianToken},
				authoredStrikeBinding{ID: "final-ghost", Registry: darkBeyondMission, Name: "phase_launchtubes_complete.pf_placement_button_ghost._object", Family: 4, InteractionToken: darkBeyondGhostToken},
				authoredStrikeBinding{ID: "sq_court_low_b", Registry: darkBeyondTemple, Name: "sq_court_low_b", Family: 1})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func darkBeyondInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := darkBeyondLifetime(0)
	life.MapBubble = scene.MapBubble
	registries := []uint32{storyCommonRegistry, darkBeyondMission, darkBeyondAccelerator, darkBeyondTemple, 0xd66ce681}
	// Anchor's public resource group1 belongs to the current world service.
	// Private scene hosting remains separate from these authored resource groups.
	if scene.Public == nil || !*scene.Public {
		registries = append(registries, darkBeyondAnchor)
	}
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: registries,
		Lifetime:   life, EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	for index, command := range commands {
		if command.Registry == 0xd66ce681 && command.Family == 5 && command.Name == "seq_music_accelerator" {
			// Original535 constructs this controller stopped with choice0.
			// Established authority survives the ordinary initializer unchanged.
			commands[index] = primarySequenceCommand(0xd66ce681, command.Name, SequenceStoppedMarker, 0)
		}
	}
	// Initial construction creates no actors and grants no interaction token.
	// Phase effects supply explicit first admission after native player readiness.
	if scene.MapBubble == 3 && scene.StateIndex == 0 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: darkBeyondTemple,
			Name: "o_gate_intro", Family: 4, State: ObjectInitialState{Enabled: true,
				Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1}}}}})
		for _, name := range []string{"o_gate_lock01", "o_gate_lock02", "o_gate_lock03"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: darkBeyondTemple,
				Name: name, Family: 4, State: ObjectInitialState{Enabled: true}})
		}
	}
	return annotations, commands, nil
}

type darkBeyondObjective struct {
	ID, Name string
	Phase    int32
	Token    uint32
	Map      int32
	Position [3]float32
}

var darkBeyondObjectives = []darkBeyondObjective{
	{"accelerator", "phase_1_accelerator.pf_gen_obj_explore._player_objective", 1, 0, 1, [3]float32{-418.855316, -172.931290, 5.545010}},
	{"scan-accelerator", "phase_1_accelerator.pf_objective_button_a._player_objective", 1, darkBeyondAcceleratorToken, 1, [3]float32{-418.855316, -172.931290, 5.545010}},
	{"defend", "phase_1_accelerator.pf_gen_obj_defend._player_objective", 1, 0, 1, [3]float32{-418.855316, -172.931290, 5.545010}},
	{"moonbase", "phase_moonbase.pf_obj_moonbase_m1_terminal._player_objective", 2, darkBeyondAnchorToken, 6, [3]float32{94.808518, -376.360138, 34.216118}},
	{"temple", "phase_goto_launchtubes.pf_objective_goto._player_objective", 3, 0, 3, [3]float32{270.308105, -241.028305, -1.475249}},
	{"guardian", "phase_3_launchtubes.pf_gen_obj_find_guardian._player_objective", 4, darkBeyondGuardianToken, 3, [3]float32{270.308105, -241.028305, -1.475249}},
	{"hive", "phase_door_launchtubes.pf_gen_obj_kill_all._player_objective", 6, 0, 3, [3]float32{269.9483, -228.1399, -2.54945}},
	// The recorded HUD keeps this travel objective between the exterior Hive
	// clear and the Wizard foyer. The existing Court allocation stays live.
	{"find-ghost", "phase_5_launchtubes.pf_trigger_ghost._player_objective", 7, 0, 3, [3]float32{272.219208, -164.532639, -1.459444}},
	{"wizard", "phase_5_launchtubes.pf_objective_kill._player_objective", 7, 0, 3, [3]float32{272.219208, -164.532639, -1.459444}},
	{"ghost", "phase_launchtubes_complete.pf_objective_button_ghost._player_objective", 8, darkBeyondGhostToken, 3, [3]float32{272.219208, -164.532639, -1.459444}},
}

func darkBeyondObjectiveCommands(id string) ([]storySensorCommand, error) {
	var selected *darkBeyondObjective
	for i := range darkBeyondObjectives {
		if darkBeyondObjectives[i].ID == id {
			selected = &darkBeyondObjectives[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Dark Beyond objective %s", id)
	}
	tokens := []uint32{}
	if selected.Token != 0 {
		tokens = append(tokens, selected.Token)
	}
	commands := []storySensorCommand{
		{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: darkBeyondLifetime(selected.Phase)},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens},
	}
	// The positions describe presentation targets at exact authored objects,
	// never floor coordinates or teleport destinations.
	for _, objective := range darkBeyondObjectives {
		state := initialPlayerObjectiveState()
		if objective.Name == selected.Name {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				MapBubble: selected.Map, Position: selected.Position, Target: nullSensorReference()})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: darkBeyondMission, Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func darkBeyondInteraction(role int, registry uint32, name string, filter int16, token uint32) []storySensorCommand {
	return []storySensorCommand{
		{Role: role, Registry: registry, Name: name + "_filter", Family: 33, State: interactionTokenFilter(token)},
		{Role: role, Registry: registry, Name: name, Family: 4, State: initialFilteredInteraction(StorySensorKey{registry, 33, int(filter)})},
	}
}

func darkBeyondTempleGateCommands(snapshot map[string]any, phase string) []storySensorCommand {
	if snapshot["scene"] != "temple" || snapshot["guardianMovieRetired"] != true || snapshot["phase"] != phase {
		return nil
	}
	// Cold Temple construction closes this gate. Every admitted post-movie
	// phase must restore its earned motion target and all three lock states.
	commands := []storySensorCommand{{Role: 1, Registry: darkBeyondTemple, Name: "o_gate_intro", Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}}}
	for _, name := range []string{"o_gate_lock01", "o_gate_lock02", "o_gate_lock03"} {
		commands = append(commands, storySensorCommand{Role: 1, Registry: darkBeyondTemple,
			Name: name, Family: 4, State: ObjectInitialState{Enabled: false}})
	}
	return commands
}

func darkBeyondEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := earthMoonPresentationCommands("dark-beyond", command); handled {
		return commands, nil
	}
	if command.Type == "objective.activate" {
		return darkBeyondObjectiveCommands(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Dark Beyond command %s/%s", command.Type, command.Objective)
	}
	restoring := strings.HasPrefix(command.Objective, "restore-")
	id := strings.TrimPrefix(command.Objective, "restore-")
	if encounter, ok := darkBeyondDynamicEncounters[id]; ok {
		cleared, _ := snapshot["clearedGroups"].(map[string]any)
		unfinished := encounter
		unfinished.Groups = nil
		for _, group := range encounter.Groups {
			if cleared[group.Name] != true {
				unfinished.Groups = append(unfinished.Groups, group)
			}
		}
		commands, err := missionEncounterCommands("moon", unfinished, false)
		if err != nil {
			return nil, err
		}
		if id == "temple-court" {
			fixed, err := darkBeyondFixedCommands(3, "sq_court_high_b", snapshot, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, fixed...)
			commands = append(commands, darkBeyondTempleGateCommands(snapshot, "temple-court")...)
		}
		if restoring {
			darkBeyondResumeCommands(commands)
		}
		return commands, nil
	}
	var commands []storySensorCommand
	switch id {
	case "music/accelerator/2":
		return []storySensorCommand{primarySequenceCommand(0xd66ce681, "seq_music_accelerator", 0, 2)}, nil
	case "music/temple/2", "music/temple/8", "music/temple/64":
		mask := uint32(2)
		if id == "music/temple/8" {
			mask = 8
		} else if id == "music/temple/64" {
			mask = 64
		}
		return []storySensorCommand{primarySequenceCommand(0xd66ce681, "seq_music_launchtubes", 0, mask)}, nil
	case "music/accelerator/stop":
		return []storySensorCommand{stopSequenceCommand(0xd66ce681, "seq_music_accelerator")}, nil
	case "music/temple/stop":
		// Own b2f27d32 selects ending2f056c5d, native Stop20s and
		// the music-active State reset. Keep that timeline in the bank.
		return []storySensorCommand{stopSequenceCommand(0xd66ce681, "seq_music_launchtubes")}, nil
	case "accelerator-terminal":
		commands = darkBeyondInteraction(1, darkBeyondMission, "phase_1_accelerator.pf_placement_button_a._object", 40, darkBeyondAcceleratorToken)
	case "accelerator-residents":
		for _, name := range []string{"sq_interior_back", "sq_interior_melee", "sq_interior_front"} {
			batch, err := darkBeyondFixedCommands(1, name, snapshot, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	case "accelerator-finished":
		commands = append(commands, storySensorCommand{Role: 1, Registry: darkBeyondMission,
			Name: "phase_1_accelerator.pf_placement_button_a._object", Family: 4, State: ObjectInitialState{Enabled: false}})
	case "anchor-terminal":
		commands = darkBeyondInteraction(2, darkBeyondAnchor, "pf_placement_m1_terminal._object", 57, darkBeyondAnchorToken)
	case "dead-guardian":
		commands = darkBeyondInteraction(1, darkBeyondMission, "phase_3_launchtubes.pf_placement_button_false._object", 44, darkBeyondGuardianToken)
	case "temple-hive":
		commands = append(commands, darkBeyondTempleGateCommands(snapshot, "temple-hive")...)
		for _, name := range []string{"sq_gate_knights", "sq_gate_thrall_intro"} {
			batch, err := darkBeyondFixedCommands(3, name, snapshot, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	case "final-ghost":
		commands = darkBeyondInteraction(1, darkBeyondMission, "phase_launchtubes_complete.pf_placement_button_ghost._object", 51, darkBeyondGhostToken)
		commands = append(commands, darkBeyondTempleGateCommands(snapshot, "collect-ghost")...)
	case "cleanup":
		for _, binding := range []struct {
			registry uint32
			name     string
		}{
			{darkBeyondMission, "phase_3_launchtubes.pf_placement_button_false._object"},
			{darkBeyondMission, "phase_launchtubes_complete.pf_placement_button_ghost._object"},
		} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: binding.registry, Name: binding.name, Family: 4, State: ObjectInitialState{Enabled: false}})
		}
		tokens := []uint32{}
		commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens})
	default:
		return nil, fmt.Errorf("unknown Dark Beyond encounter %s", command.Objective)
	}
	if restoring {
		darkBeyondResumeCommands(commands)
	}
	return commands, nil
}

// Restore only earned F1/F2 allocations through the published-baseline policy.
// A fixed actor parent has zero dynamic demand but still owns its live members.
func darkBeyondResumeCommands(commands []storySensorCommand) {
	for i := range commands {
		command := &commands[i]
		switch state := command.State.(type) {
		case ActorSensorState:
			command.Restart = false
			command.ResumeAllocation = state.Enabled
		case SquadSensorState:
			command.Restart = false
			live := false
			if state.DesiredMemberCounts != nil {
				for _, count := range *state.DesiredMemberCounts {
					if count > 0 {
						live = true
					}
				}
			}
			for _, actor := range commands {
				if enabled, ok := actor.State.(ActorSensorState); ok && enabled.Enabled && actor.Registry == command.Registry && strings.HasPrefix(actor.Name, command.Name+"__") {
					live = true
				}
			}
			command.ResumeAllocation = live
		}
	}
}
