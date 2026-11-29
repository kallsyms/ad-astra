package bap

import (
	"context"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const saberCombatant uint32 = 0xc88d08d7

// The measured hatch leaf retracts at endpoint0; endpoint1 obstructs the center.
const saberShoreHatchRetractedTarget = 0

func fallenSaberDefinition() activityDefinition {
	return fallenSaberDefinitionFor(285, 36)
}

func fallenSaberDefinitionFor(node int16, level uint8) activityDefinition {
	return fallenSaberActivityDefinition(node, level, false)
}

func fallenSaberSleeperQuestDefinition() activityDefinition {
	return fallenSaberActivityDefinition(286, 42, true)
}

func fallenSaberActivityDefinition(node int16, level uint8, sleeperQuest bool) activityDefinition {
	spec := fallenSaberSpec()
	if sleeperQuest {
		spec.Definition = game.FallenSaberSleeperQuestDefinition
		spec.Effects = fallenSaberGameplayEffects
		spec.Initialize = func(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
			return fallenSaberInitialFor(scene, false)
		}
	}
	return activityDefinition{
		Kind: "fallen-saber", Catalog: "fallen-saber", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		RespawnRestriction: fallenSaberRespawnRestrictionPolicy(),
		MissionLevel:       level, Mission: spec.adapter(), StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"warsat": {Scene: checkpointScenePolicy{Index: 120, Registry: saberWarsat, EntryPhaseIndex: 1},
				Phases: []string{"warsat_await_ghost", "warsat", "shore_scan", "reach_bunker"}},
			"bunker": {Scene: checkpointScenePolicy{Index: 128, Registry: saberBunker, EntryPhaseIndex: 3},
				Phases: []string{"bunker_defense", "coolant", "carry", "reach_arena"}},
			"arena": {Scene: checkpointScenePolicy{Index: 40, Registry: saberArena, EntryPhaseIndex: 4},
				Phases: []string{"arena_guards", "boss"}},
		}, 4*time.Second, fallenSaberLifetime),
		Global: ActivityGlobalDefinition{BubbleCount: 22, InitialVariables: missionObjectiveVariables(),
			InitialInsertion: 88, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x3cfb03d3, WorldChecksum: 0xe354f1ea},
	}
}

// These indices order the reconstructed ordinary route. The hashes are the
// installed phase identities; numerical retail ordering is not yet recovered.
func fallenSaberLifetime(phase int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	state.PhaseIndex = phase
	state.MapBubble = 11
	switch phase {
	case 0:
		state.PhaseHash = 0x23b7453b // goto_drysea_phase
	case 1:
		state.MapBubble, state.PhaseHash = 15, 0xbe51e47f // warsat_hiveshore_phase
	case 2:
		state.MapBubble, state.PhaseHash = 15, 0x0281a2e7 // goto_hiveshore_phase_reliquary
	case 3:
		state.MapBubble, state.PhaseHash = 16, 0xe7c4c433 // access_minda_phase
	case 4:
		state.MapBubble, state.PhaseHash = 5, 0xb3cb42c8 // fodder_crypt_phase
	case 5:
		state.MapBubble, state.PhaseHash = 5, 0x18f23a6c // kill_crypt_phase
	default:
		state.MapBubble = 5
	}
	return state
}

// Ordinary native validation remains pending. The shared carry contract
// restricts the socket to the reported parent player.
func fallenSaberSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "fallen-saber", Definition: game.FallenSaberDefinition,
		ResultsPhaseIndex: 6, Initialize: fallenSaberInitial, Effects: fallenSaberEffects,
		SceneGlobals: fallenSaberSceneGlobals,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("fallen-saber", instance, character, class, level)
		},
		Schedule: func(ctx context.Context, inst *activityInstance) {
			inst.scheduleFallenSaberDownload(ctx)
		},
	}
	spec.Carries = []authoredStrikeCarryBinding{{
		ID: "seraph_carry", Scene: "bunker", Registry: saberBunker,
		Object: "specops_carry_seraph.carry_object", HolderFilter: "specops_carry_seraph.carry_holder_filter",
		Interaction: "specops_carry_seraph.interact_object",
		Active:      func(state map[string]any) bool { return state["phase"] == "carry" },
	}}
	var populationNames []string
	for name := range fallenSaberPopulations {
		populationNames = append(populationNames, name)
	}
	sort.Strings(populationNames)
	for mapIndex := int32(0); mapIndex < 22; mapIndex++ {
		id := fmt.Sprintf("route-%d", mapIndex)
		switch mapIndex {
		case 15:
			id = "warsat"
		case 16:
			id = "bunker"
		case 5:
			id = "arena"
		}
		scene := authoredStrikeScene{ID: id, Index: mapIndex * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: strikeCommonRegistry, Name: "players[0]", Family: 12}}}
		seen := map[string]bool{}
		for _, name := range populationNames {
			for _, squad := range fallenSaberPopulations[name] {
				if squad.MapBubble != mapIndex || seen[squad.Name] {
					continue
				}
				seen[squad.Name] = true
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
					ID: squad.Name, Registry: squad.Registry, Name: squad.Name, Family: 1})
			}
		}
		switch mapIndex {
		case 15:
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "warsat_ring", Registry: saberWarsat,
					Name: "pf_private_countdown_hive_shore.pm_event_countdown_sudden_death", Family: 28},
				authoredStrikeBinding{ID: "warsat_ghost", Registry: saberWarsat,
					Name: "pf_private_countdown_hive_shore.o_event_countdown_object_spawner", Family: 4,
					CaptureFilter: &StorySensorKey{saberWarsat, 33, 152}},
				authoredStrikeBinding{ID: "shore_ghost", Registry: saberScenario,
					Name: "goto_hiveshore_phase_reliquary.gl_hive_door_r", Family: 63})
		case 16:
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "coolant", Registry: saberBunker, Name: "destructible_placement_mind_a._object", Family: 4, ObjectDestructionReport: true},
				authoredStrikeBinding{ID: "seraph_carry", Registry: saberBunker, Name: "specops_carry_seraph.carry_object", Family: 4},
				authoredStrikeBinding{ID: "deposit", Registry: saberBunker, Name: "specops_carry_seraph.interact_object", Family: 4})
		case 5:
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "saber", Registry: saberArena,
				Name: "test_squad_anchor__ultra", Family: 2, CombatantHash: saberCombatant, RequireDeathWitness: true})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

var fallenSaberGlobals = sync.OnceValues(func() (map[StorySensorKey]SensorInitialDefinition, error) {
	scenes, err := loadPackageSceneCatalog("fallen-saber")
	if err != nil {
		return nil, err
	}
	return globalSensorDefinitions(scenes)
})

func fallenSaberSceneGlobals(scene packageSceneDefinition) (packageSceneDefinition, error) {
	globals, err := fallenSaberGlobals()
	if err != nil {
		return scene, err
	}
	return sceneWithGlobalDefinitions(scene, globals)
}

func fallenSaberInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	return fallenSaberInitialFor(scene, true)
}

func fallenSaberInitialFor(scene packageSceneDefinition, ordinaryMusic bool) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{strikeCommonRegistry, saberScenario, saberWarsat, saberBunker, saberArena},
		Lifetime:   fallenSaberLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	if ordinaryMusic {
		music, err := stoppedMusicInitialCommands(scene, 0x43d0e587, "music")
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, music...)
	}
	commands, err = ordinaryStrikePresentationInitial("fallen-saber", scene, commands)
	if err != nil {
		return nil, nil, err
	}
	switch scene.MapBubble {
	case 15:
		// The actual front remains closed under the old target1 command.
		// Preserve native authored motion until scan/open polarity is proved;
		// a zero revision never invokes the motion setter.
		commands = append(commands,
			primarySensorCommand(saberWarsat, "device_hive_shore_door", 22, DeviceControllerState{}),
			primarySensorCommand(saberScenario, "goto_hiveshore_phase_reliquary.gl_hive_door_r", 63, GhostLinkState{}))
		// The authored monitor resolves object121 and enumerates touching
		// entities. Null Filter retains that intrinsic occupancy constraint.
		commands = append(commands, primarySensorCommand(saberWarsat,
			"pf_private_countdown_hive_shore.pm_event_countdown_sudden_death", 28,
			PlayerMonitorState{Filter: nullSensorReference()}))
		for _, name := range []string{"pf_private_countdown_hive_shore.o_event_countdown_object_spawner", "pf_private_countdown_hive_shore.o_event_countdown_beacon"} {
			commands = append(commands, saberObject(saberWarsat, name, false))
		}
	case 16:
		commands = append(commands,
			saberCoolant(false),
			saberObject(saberBunker, "o_electric_arc_fence", false),
			saberDeviceInitial(saberBunker, "device_mind_a_mainroom_entrydoor", true),
			saberDeviceInitial(saberBunker, "device_mind_a_jeffriestubes_door", false),
			saberDeviceInitial(saberBunker, "device_mind_a_strike_door", false),
			saberDeviceInitial(saberBunker, "device_mind_a_story_door", false),
			saberDeviceInitial(saberBunker, "device_mind_a_exit_1", false),
			saberDeviceInitial(saberBunker, "device_mind_a_exit_2", false),
			saberCarry(false),
			saberCarryDeposit(),
			primarySensorCommand(saberBunker, "specops_carry_seraph.carry_holder_filter", 33, ObjectFilterState{}))
	case 5:
		commands = append(commands,
			primarySensorCommand(saberArena, "test_squad_anchor__ultra", 2, ActorSensorState{}),
			saberObjectDeviceInitial("o_crypt_entrance_door", true))
	}
	return annotations, commands, nil
}

func saberObject(registry uint32, name string, enabled bool) storySensorCommand {
	return primarySensorCommand(registry, name, 4, ObjectInitialState{Enabled: enabled})
}

func saberCoolant(enabled bool) storySensorCommand {
	return primarySensorCommand(saberBunker, "destructible_placement_mind_a._object", 4,
		ObjectInitialState{Enabled: enabled, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}})
}

func saberCarry(enabled bool) storySensorCommand {
	return primarySensorCommand(saberBunker, "specops_carry_seraph.carry_object", 4,
		ObjectInitialState{Enabled: enabled, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}})
}

func saberCarryDeposit() storySensorCommand {
	// Installed map16 contract: holder filter31978f1d:33:142.
	state := initialFilteredInteraction(StorySensorKey{saberBunker, 33, 142})
	state.Enabled = false
	state.Arguments[0].Filter.Field2 = 1
	return primarySensorCommand(saberBunker, "specops_carry_seraph.interact_object", 4, state)
}

// Native00c8ad34 maps family22 channel0 to the physical motion setter
// 005bca7c→005ba408. The ordinary route's closed/open targets are0/1;
// their visible polarity still requires a native strike trial.
func saberDeviceInitial(registry uint32, name string, open bool) storySensorCommand {
	state := DeviceControllerState{}
	state.Channels[deviceControllerMotionChannel].Revision = 1
	if open {
		state.Channels[deviceControllerMotionChannel].Target = 1
	}
	return primarySensorCommand(registry, name, 22, state)
}

func saberObjectDeviceInitial(name string, open bool) storySensorCommand {
	fields := &ObjectArgumentFields{Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1}
	if open {
		fields.Channel2Target = 1
	}
	return primarySensorCommand(saberArena, name, 4, ObjectInitialState{Enabled: true,
		Arguments: []ObjectInitialArgument{{Fields: fields}}})
}

func fallenSaberEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	// Narrative intents use the guarded F5-only publication path. Music is
	// retained authority and is refreshed by its own event or gameplay effects.
	if commands, handled, err := ordinaryStrikePresentationCommands("fallen-saber", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	commands, err := fallenSaberGameplayEffects(command, state)
	if err != nil {
		return nil, err
	}
	music, err := fallenSaberMusicState(state)
	if err != nil {
		return nil, err
	}
	return append(commands, music...), nil
}

// The mission-owned Family11 controller replaces the provisional F5 music
// producers. These source-backed masks follow earned phase state; the native
// descriptor/Switch consumer owns playlist continuity and transition timing.
func fallenSaberMusicState(state map[string]any) ([]storySensorCommand, error) {
	scene, _ := state["scene"].(string)
	if scene == "" {
		return nil, nil
	}
	mask := uint32(0)
	if state["interrupted"] != true {
		phase, _ := state["phase"].(string)
		if state["completed"] == true {
			if scene == "arena" && state["musicVictoryEarned"] == true && (phase == "mission_complete" || phase == "postgame") {
				mask = 512
			}
		} else if state["musicIntroActive"] == true && (phase == "reach_warsat" || phase == "warsat_await_ghost") {
			mask = 1
		} else if scene == "warsat" && phase == "warsat" {
			mask = 4
		} else if scene == "bunker" && (phase == "bunker_defense" || phase == "coolant" || phase == "carry" || phase == "reach_arena") {
			mask = 32
		} else if scene == "arena" && phase == "boss" {
			mask = 128
			// The authored128→256 SameTime transition preserves the corresponding
			// intro/loop position. Its final-weapon-mode trigger is an inference.
			if phase, _ := state["bossPhase"].(float64); phase >= 2 {
				mask = 256
			}
		}
	}
	command, err := primaryMusicCommand(0x43d0e587, "music", mask)
	if err != nil {
		return nil, err
	}
	return []storySensorCommand{command}, nil
}

func fallenSaberGameplayEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands("fallen-saber", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return fallenSaberObjective(command.Objective, state)
	case "encounter.activate":
		if command.Objective == "music-state" {
			return nil, nil
		}
		if command.Objective == "warsat_retry" {
			var commands []storySensorCommand
			for wave := 1; wave <= 3; wave++ {
				for _, group := range fallenSaberPopulations[fmt.Sprintf("warsat_wave_%d", wave)] {
					command := primarySensorCommand(group.Registry, group.Name, 1,
						SquadSensorState{DesiredMemberCounts: resourcePointer(make([]int16, len(group.Counts)))})
					command.Restart = true
					commands = append(commands, command)
				}
			}
			return commands, nil
		}
		if command.Objective == "saber" {
			commands, err := fallenSaberPopulationCommands("saber")
			if err != nil {
				return nil, err
			}
			boss, err := fallenSaberBossCommands(0, true)
			return append(commands, boss...), err
		}
		commands, err := fallenSaberPopulationCommands(command.Objective)
		if err != nil {
			return nil, err
		}
		if command.Objective == "arc_hall" {
			cleared, _ := state["arcHallCleared"].(map[string]any)
			for i := range commands {
				// Pickup and ordinary bunker reentry share this finite cohort.
				// Allocate missing cold authority, but retain a published live
				// generation/seed and its consumed members on reentry. A true
				// checkpoint reset retires authority before a new pickup.
				commands[i].Restart = false
				commands[i].ResumeAllocation = cleared[commands[i].Name] != true
				if cleared[commands[i].Name] == true {
					population := commands[i].State.(SquadSensorState)
					population.DesiredMemberCounts = resourcePointer(make([]int16, len(*population.DesiredMemberCounts)))
					commands[i].State = population
				}
			}
		}
		phase := int32(0)
		if command.Objective == "boss_phase_1" {
			phase = 1
		} else if command.Objective == "boss_phase_2" {
			phase = 2
		}
		if phase != 0 {
			boss, err := fallenSaberBossCommands(phase, false)
			return append(commands, boss...), err
		}
		return commands, nil
	case "objective.complete":
		switch command.Objective {
		case "coolant":
			return []storySensorCommand{saberCoolant(false),
				deviceControllerMotion(saberBunker, "device_mind_a_strikeroom_grenade_blocker", true),
				deviceControllerMotion(saberBunker, "device_mind_a_jeffriestubes_door", true)}, nil
		case "saber":
			return []storySensorCommand{primarySensorCommand(saberArena, "test_squad_anchor__ultra", 2, ActorSensorState{})}, nil
		case "warsat":
			return []storySensorCommand{
				primarySensorCommand(saberWarsat, "pf_private_countdown_hive_shore.pf_preset.po_event_countdown",
					32, initialPlayerObjectiveState()),
				primarySensorCommand(saberScenario, "warsat_hiveshore_phase.generic_objective_hive_shore._player_objective",
					32, initialPlayerObjectiveState()),
			}, nil
		case "shore_scan":
			if state["shoreScanComplete"] != true {
				return nil, fmt.Errorf("shore hatch motion requires an earned Scan")
			}
			revision, err := fallenSaberShoreRevision(state)
			if err != nil {
				return nil, err
			}
			// Actual earned-Scan endpoint comparison and ordinary center passage
			// establish the retracted endpoint for this b71d2cb1/809a40a6 hatch.
			// The normal helper issues revision1 even from the default target0.
			return []storySensorCommand{
				primarySensorCommand(saberScenario, "goto_hiveshore_phase_reliquary.gl_hive_door_r", 63,
					GhostLinkState{RestartRevision: revision}),
				{Role: 1, Registry: saberWarsat, Name: "device_hive_shore_door", Family: 22,
					DeviceTargets: []DeviceChannelTarget{{Channel: deviceControllerMotionChannel, Target: saberShoreHatchRetractedTarget}}},
			}, nil
		case "bunker":
			return nil, nil
		case "carry":
			retireCarry := saberCarry(false)
			retireCarry.Restart = true
			commands := []storySensorCommand{
				retireCarry,
				saberCarryDeposit(),
				saberObject(saberBunker, "o_electric_arc_fence", false),
				deviceControllerMotion(saberBunker, "device_mind_a_strike_door", true),
				deviceControllerMotion(saberBunker, "device_mind_a_exit_1", true),
				deviceControllerMotion(saberBunker, "device_mind_a_exit_2", true),
			}
			for _, group := range fallenSaberPopulations["arc_hall"] {
				// The accepted deposit cancels future allocation without
				// removing any surviving native Exploders.
				commands = append(commands, primarySensorCommand(group.Registry, group.Name, 1,
					SquadSensorState{DesiredMemberCounts: resourcePointer(make([]int16, len(group.Counts)))}))
			}
			return commands, nil
		}
	}
	return nil, fmt.Errorf("unsupported Fallen SABER effect %s/%s", command.Type, command.Objective)
}

var fallenSaberObjectives = []struct {
	ID, Name string
	Registry uint32
}{
	{"approach", "goto_drysea_phase.trigger_bubble_objective_hive_shore._player_objective", saberScenario},
	{"warsat", "pf_private_countdown_hive_shore.pf_preset.po_event_countdown", saberWarsat},
	{"shore_scan", "goto_hiveshore_phase_reliquary.interactable_objective_hive_shore._player_objective", saberScenario},
	{"reach_bunker", "goto_hiveshore_phase_reliquary.trigger_bubble_objective_mind_a._player_objective", saberScenario},
	{"bunker", "access_minda_phase.goto_mind_a._player_objective", saberScenario},
	{"coolant", "access_minda_phase.destructible_objective_mind_a._player_objective", saberScenario},
	{"carry", "access_minda_phase.goto_carry_mind_a._player_objective", saberScenario},
	{"arena", "fodder_crypt_phase.trigger_volume_objective_crypt._player_objective", saberScenario},
	{"saber", "kill_crypt_phase.generic_objective_crypt._player_objective", saberScenario},
}

func fallenSaberObjective(name string, snapshot map[string]any) ([]storySensorCommand, error) {
	deployGhost := name == "warsat_deploy"
	if deployGhost {
		name = "warsat"
	}
	phase := int32(0)
	switch name {
	case "warsat":
		phase = 1
	case "shore_scan", "reach_bunker":
		phase = 2
	case "bunker", "coolant", "carry":
		phase = 3
	case "arena":
		phase = 4
	case "saber":
		phase = 5
	}
	life := fallenSaberLifetime(phase)
	if name == "arena" && snapshot["scene"] == "bunker" && snapshot["bunkerComplete"] == true {
		// Retail retains the restriction skull after the accepted discharge
		// and Locate the Breach Site objective, inside the current Mine.
		// The waypoint still points into the crypt; spawn fields stay authored.
		life.MapBubble = 16
	}
	commands := []storySensorCommand{
		primarySensorCommand(strikeCommonRegistry, "lifetime", 16, life),
		// This scenario controller owns Decrypt Access Codes / Self-Destruct
		// Timer, not the private event's Defend the Warsat row. Retire it on
		// every projection, including a reload from the earlier selection.
		primarySensorCommand(saberScenario, "warsat_hiveshore_phase.generic_objective_hive_shore._player_objective",
			32, initialPlayerObjectiveState()),
	}
	known := false
	for _, objective := range fallenSaberObjectives {
		state := initialPlayerObjectiveState()
		deadline := int64(0)
		if objective.ID == name {
			known = true
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(fallenSaberWaypoint(name))
			if name == "warsat" {
				progress, _ := snapshot["downloadMilliseconds"].(float64)
				if math.IsNaN(progress) || math.IsInf(progress, 0) || progress < 0 || progress > game.FallenSaberDownloadDurationMillis {
					return nil, fmt.Errorf("invalid Fallen SABER download progress %v", progress)
				}
				state.Completed = resourcePointer(int32(progress))
				state.Required = resourcePointer(int32(game.FallenSaberDownloadDurationMillis))
				if !deployGhost {
					var err error
					state.Timer, deadline, err = fallenSaberDownloadTimer(snapshot, progress)
					if err != nil {
						return nil, err
					}
					state.ShowTimer = resourcePointer(true)
				}
			}
		}
		command := primarySensorCommand(objective.Registry, objective.Name, 32, state)
		command.ObjectiveTimerDeadlineUnixMilli = deadline
		commands = append(commands, command)
	}
	if !known {
		return nil, fmt.Errorf("unknown Fallen SABER objective %q", name)
	}
	switch name {
	case "shore_scan":
		revision, err := fallenSaberShoreRevision(snapshot)
		if err != nil {
			return nil, err
		}
		commands = append(commands, primarySensorCommand(saberScenario,
			"goto_hiveshore_phase_reliquary.gl_hive_door_r", 63,
			GhostLinkState{RestartRevision: revision, Enabled: true}))
	case "warsat":
		{
			revision, _ := snapshot["warsatRevision"].(float64)
			if revision < 1 || revision > 1073741823 || revision != float64(int32(revision)) {
				return nil, fmt.Errorf("invalid Fallen SABER Ghost interaction revision %v", revision)
			}
			// Native005755e0 makes Field0=1 require the referenced filter.
			// An empty reference denies interaction even when the entity's
			// intrinsic predicates are empty. Initialize the authored global
			// player filter before arming, and keep the native acknowledgement
			// inactive in this attempt's revision until the real Ghost input.
			filter := primarySensorCommand(saberWarsat, "pf_private_countdown_hive_shore._object_filter", 33,
				ObjectFilterState{Predicates: []ObjectFilterPredicate{
					PlayerFilterPredicate{Operation: ObjectFilterInclude},
				}})
			filterKey, err := filter.sensorKey("fallen-saber")
			if err != nil {
				return nil, err
			}
			resetRevision := int32(revision) * 2
			if !deployGhost {
				resetRevision++
			}
			spawner := primarySensorCommand(saberWarsat,
				"pf_private_countdown_hive_shore.o_event_countdown_object_spawner", 4,
				ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{
					{Filter: &ObjectFilterArgument{Field0: 1, Reference: &filterKey, Field2: int32(revision), Field3: !deployGhost}},
					{Capture: &ObjectCaptureArgument{Revision: int32(revision), ResetRevision: resetRevision,
						HoldReset: deployGhost, Filter: &filterKey}},
				}})
			// A fresh attempt also needs fresh native ownership. HoldReset
			// resets capture time/team, but does not clear a completed OwnerTeam.
			spawner.Restart = deployGhost
			commands = append(commands, filter, spawner)
		}
	case "coolant":
		// The measured retracted endpoint exposes the rear diamond for the
		// actual grenade interaction. Keep it retracted on earned reentry too.
		commands = append(commands, saberCoolant(true),
			deviceControllerMotion(saberBunker, "device_mind_a_strikeroom_grenade_blocker", true))
	case "carry":
		commands = append(commands, saberCarry(true), saberCarryDeposit(),
			primarySensorCommand(saberBunker, "specops_carry_seraph.carry_holder_filter", 33, ObjectFilterState{}))
	}
	return commands, nil
}

func fallenSaberDownloadTimer(state map[string]any, progress float64) (*ActivityTimerState, int64, error) {
	const tickMillis = int64(sensorClockTick / time.Millisecond)
	remainingMillis := int64(math.Ceil(game.FallenSaberDownloadDurationMillis - progress))
	maxTicks := int32(game.FallenSaberDownloadDurationMillis / tickMillis)
	remainingTicks := int32((remainingMillis + tickMillis - 1) / tickMillis)
	timer := &ActivityTimerState{MaxElapsedTicks: maxTicks, ElapsedTicks: maxTicks - remainingTicks,
		RemainingTicks: remainingTicks, Rate: 1}
	if state["warsatOccupied"] != true || state["interrupted"] == true {
		return timer, 0, nil
	}
	sample, ok := state["downloadSample"].(float64)
	if !ok || math.IsNaN(sample) || math.IsInf(sample, 0) || sample <= 0 ||
		math.Trunc(sample) != sample || sample > 9007199254740991-float64(remainingMillis) {
		return nil, 0, fmt.Errorf("invalid Fallen SABER occupied download sample %v", state["downloadSample"])
	}
	timer.Running = true
	return timer, int64(sample) + remainingMillis, nil
}

func fallenSaberWaypoint(name string) ObjectiveWaypoint {
	point := ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(), MapBubble: 16,
		Target: SensorReference{saberScenario, 44, 82}, Position: [3]float32{121.37291, -170.82837, -31.537548}}
	switch name {
	case "approach":
		point.Kind, point.MapBubble, point.Target.Index = 1, 15, 51
		point.Position = [3]float32{-17.273804, 49.621128, -6.993511}
	case "warsat":
		point.MapBubble, point.Target.Index = 15, 62
		point.Position = [3]float32{70.43548, 68.60003, 10.594602}
	case "shore_scan":
		// Exact hatch placement is a HUD locator, never a player landing.
		point.MapBubble, point.Target = 15, nullSensorReference()
		point.Position = [3]float32{50.966415, 99.17368, -4.903112}
	case "coolant":
		point.Target.Index = 87
		point.Position = [3]float32{139.83966, -97.468155, -34.08335}
	case "carry":
		point.Target.Index = 57
		point.Position = [3]float32{60.933186, -156.56194, -37.875477}
	case "arena", "saber":
		point.MapBubble, point.Target.Index = 5, 66
		point.Position = [3]float32{7.2940884, -231.71284, -41.71276}
	}
	return point
}

func fallenSaberShoreRevision(snapshot map[string]any) (int32, error) {
	revision, ok := snapshot["shoreScanRevision"].(float64)
	if !ok || revision < 1 || revision > 2147483647 || revision != float64(int32(revision)) {
		return 0, fmt.Errorf("invalid Fallen SABER shore scan revision %v", snapshot["shoreScanRevision"])
	}
	return int32(revision), nil
}

func (a *activityInstance) scheduleFallenSaberDownload(ctx context.Context) {
	if a.game == nil {
		return
	}
	state := a.game.Snapshot().State
	at, pending := state["downloadDeadline"].(float64)
	if !pending || state["phase"] != "warsat" || state["warsatOccupied"] != true || state["interrupted"] == true || state["completed"] == true {
		a.scheduleMissionDeadline(ctx, nil, a.scheduleFallenSaberDownload)
		return
	}
	deadline := int64(at)
	a.scheduleMissionDeadline(ctx, &missionDeadline{At: deadline, RequiredStreams: []int{0},
		Event: game.Event{ID: fmt.Sprintf("saber/download/%v/%v/%d", state["sceneEpoch"], state["observationEpoch"], deadline),
			Type: "strike.download.elapsed", Data: map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
				"observationEpoch": state["observationEpoch"], "deadline": at}},
	}, a.scheduleFallenSaberDownload)
}
