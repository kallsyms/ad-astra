package bap

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	summoningPitsScenario uint32 = 0x3e3c20e0
	summoningPitsGate     uint32 = 0xc592553b
	summoningPitsArena    uint32 = 0x7ae7a451
	summoningPitsScan     uint32 = 0x80296306
	summoningPitsDialogue uint32 = 0x62b032e4
	// Candidate80801348 in squad80d5684b supplies this combatant name at+84.
	// It is distinct from the fixed member's FNV1("ogre") ce573cc0.
	phogothCombatant uint32 = 0xfaccfdb1
)

func summoningPitsDefinition() activityDefinition {
	return summoningPitsDefinitionFor(304, 10)
}

func summoningPitsDefinitionFor(node int16, level uint8) activityDefinition {
	spec := summoningPitsSpec()
	return activityDefinition{
		Kind: "summoning-pits", Catalog: "summoning-pits", Destination: "moon", WorldCatalog: "moon_world",
		RespawnRestriction: summoningPitsRespawnRestrictionPolicy(),
		// The level is the exact manifest activityLevel for the selected node.
		MissionLevel: level, Adapter: spec.adapter(), StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"gatehouse": {Scene: checkpointScenePolicy{Index: 96, Registry: summoningPitsGate, EntryPhaseIndex: 0}, Phases: []string{"deploy-ghost", "gate-defense", "reach-phogoth"}},
			"route-5":   {Scene: checkpointScenePolicy{Index: 40, Registry: storyCommonRegistry, EntryPhaseIndex: 3}, Phases: []string{"reach-phogoth"}},
			"pits":      {Scene: checkpointScenePolicy{Index: 112, Registry: summoningPitsArena, EntryPhaseIndex: 4}, Phases: []string{"phogoth-chained", "phogoth"}},
		}, 4*time.Second, summoningPitsLifetime),
		Global: ActivityGlobalDefinition{
			BubbleCount: 15, DisabledBubbles: []int{0, 4},
			InitialVariables: missionObjectiveVariables(),
			// The retail route begins outside the Hellmouth. Moon map2 is the
			// shared Hellmouth slice; native fitness chooses its default point.
			InitialInsertion: 16, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xc5eccdec, WorldChecksum: 0x4776b394,
		},
	}
}

func summoningPitsLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	// Authored scenario80d4c07f+3c orders phase00 through phase05.
	life.PhaseIndex, life.PhaseHash = phase, authoredNameHash(fmt.Sprintf("phase%02d", phase))
	life.MapBubble = 2
	if phase == 1 || phase == 2 {
		life.MapBubble = 12
	} else if phase == 3 {
		life.MapBubble = 5
	} else if phase >= 4 {
		life.MapBubble = 14
	}
	return life
}

func summoningPitsSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "summoning-pits", Definition: game.SummoningPitsDefinition,
		ResultsPhaseIndex: 5, Initialize: summoningPitsInitial, Effects: summoningPitsEffects,
		Schedule: func(ctx context.Context, activity *activityInstance) { activity.scheduleSummoningPitsDeadline(ctx) },
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("summoning-pits", instance, character, class, level)
		},
	}
	for _, mapIndex := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		name := fmt.Sprintf("route-%d", mapIndex)
		if mapIndex == 12 {
			name = "gatehouse"
		} else if mapIndex == 14 {
			name = "pits"
		}
		scene := authoredStrikeScene{ID: name, Index: mapIndex << 3,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		scene.Bindings = append(scene.Bindings, summoningPitsNarrativeTriggers()...)
		if mapIndex == 12 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "gate-ghost", Registry: summoningPitsGate,
				Name: "pf_i_door_placement._object", Family: 4, InteractionToken: summoningPitsScan})
			for _, group := range summoningPitsGateWaves {
				for _, squad := range group {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: squad.Name, Registry: summoningPitsGate, Name: squad.Name, Family: 1})
				}
			}
			for _, squad := range summoningPitsLowerHall {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: squad.Name, Registry: summoningPitsGate, Name: squad.Name, Family: 1})
			}
		} else if mapIndex == 14 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "phogoth", Registry: summoningPitsArena,
				Name: "sq_bossbattle_boss01__ogre", Family: 2, CombatantHash: phogothCombatant})
			for _, suffix := range []string{"1st", "2nd", "3rd", "4th"} {
				for group := 1; group <= 3; group++ {
					name := fmt.Sprintf("sq_bossbattle_reinf%02d_%s", group, suffix)
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: name, Registry: summoningPitsArena, Name: name, Family: 1})
				}
			}
			for _, squad := range summoningPitsAntiCamp {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: squad.Name, Registry: summoningPitsArena, Name: squad.Name, Family: 1})
			}
			for _, name := range []string{"pm_anti_camp", "pm_anti_camp_upper"} {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: name, Registry: summoningPitsArena, Name: name, Family: 28})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func summoningPitsNarrativeTriggers() []authoredStrikeBinding {
	// Four distinct config808007e8 sources refer to authored volumes34,48,31,30
	// in80d4d901. The global placement is declared in every selected scene.
	return []authoredStrikeBinding{
		{ID: "narrative-landing", Registry: summoningPitsDialogue, Name: "mns01_010_020_trigger._player_trigger", Family: 29},
		{ID: "narrative-descent", Registry: summoningPitsDialogue, Name: "mns01_010_030_trigger._player_trigger", Family: 29},
		{ID: "narrative-gate", Registry: summoningPitsDialogue, Name: "mns01_020_010_trigger._player_trigger", Family: 29},
		{ID: "narrative-closer", Registry: summoningPitsDialogue, Name: "mns01_030_010_trigger._player_trigger", Family: 29},
	}
}

func summoningPitsInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, summoningPitsScenario, summoningPitsGate, summoningPitsArena},
		Lifetime:   summoningPitsLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial("summoning-pits", scene, commands)
	if err != nil {
		return nil, nil, err
	}
	music, err := stoppedSequenceInitialCommands(scene, summoningPitsDialogue, "cue1", "cue2")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	for _, trigger := range summoningPitsNarrativeTriggers() {
		commands = append(commands, storySensorCommand{Role: 1, Registry: trigger.Registry,
			Name: trigger.Name, Family: 29, State: TriggerInitialState{Enabled: true}})
	}
	if scene.MapBubble == 12 {
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: summoningPitsGate, Name: "pf_i_door_placement._object_filter", Family: 33, State: interactionTokenFilter(summoningPitsScan)},
			storySensorCommand{Role: 1, Registry: summoningPitsGate, Name: "pf_i_door_placement._object", Family: 4,
				State: initialFilteredInteraction(StorySensorKey{summoningPitsGate, 33, 38})})
		for _, name := range []string{"o_gate_lock01", "o_gate_lock02", "o_gate_lock03"} {
			commands = append(commands, summoningPitsObject(summoningPitsGate, name, true))
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: summoningPitsGate, Name: "o_door_dummy", Family: 4,
			State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
				Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1,
			}}}}})
	} else if scene.MapBubble == 14 {
		retired, err := summoningPitsRetireAntiCamp()
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, retired...)
		for _, name := range []string{"pm_anti_camp", "pm_anti_camp_upper"} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: summoningPitsArena, Name: name, Family: 28,
				State: PlayerMonitorState{Filter: nullSensorReference()}})
		}
	}
	return annotations, commands, nil
}

func summoningPitsObject(registry uint32, name string, enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4, State: ObjectInitialState{Enabled: enabled}}
}

func summoningPitsEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands("summoning-pits", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		return summoningPitsObjective(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Summoning Pits command %s/%s", command.Type, command.Objective)
	}
	switch command.Objective {
	case "pits_music_gate":
		return []storySensorCommand{primarySequenceCommand(summoningPitsDialogue, "cue1", 0, 2)}, nil
	case "pits_music_boss":
		return []storySensorCommand{primarySequenceCommand(summoningPitsDialogue, "cue2", 0, 2)}, nil
	case "pits_music_gate_stop":
		return []storySensorCommand{stopSequenceCommand(summoningPitsDialogue, "cue1")}, nil
	case "pits_music_boss_stop":
		// Both banks author their ending Switch and delayed Stop. Keep their
		// lifecycle native rather than scheduling a server ending timer.
		return []storySensorCommand{stopSequenceCommand(summoningPitsDialogue, "cue2")}, nil
	case "gate-restore-1", "gate-restore-2", "gate-restore-3":
		return summoningPitsRestoreGate(int(command.Objective[len(command.Objective)-1]-'1'), snapshot)
	case "gate-approach":
		return summoningPitsPopulation(96, summoningPitsGate, []summoningPitsSquad{
			{Name: "sq_overlook_hive01a", Objective: "obj_uppercitadel_trash", Selector: 3, Attachment: 1, Counts: []int16{3, 1}},
			{Name: "sq_overlook_hive01b", Objective: "obj_uppercitadel_trash", Selector: 4, Attachment: 2, Counts: []int16{3}},
			{Name: "sq_upperhall_fodder01", Objective: "obj_upperhall_guards", Selector: 1, Attachment: 0, Counts: []int16{4}},
		})
	case "gate-wave-1", "gate-wave-2", "gate-wave-3":
		wave := int(command.Objective[len(command.Objective)-1] - '1')
		commands, err := summoningPitsPopulation(96, summoningPitsGate, summoningPitsGateWaves[wave])
		if err != nil {
			return nil, err
		}
		commands = append(commands, summoningPitsObject(summoningPitsGate, "pf_i_door_placement._object", false))
		if wave > 0 {
			commands = append(commands, summoningPitsObject(summoningPitsGate, fmt.Sprintf("o_gate_lock%02d", wave), false))
		}
		return commands, nil
	case "gate-open":
		commands := []storySensorCommand{summoningPitsObject(summoningPitsGate, "pf_i_door_placement._object", false)}
		for _, name := range []string{"o_gate_lock01", "o_gate_lock02", "o_gate_lock03"} {
			commands = append(commands, summoningPitsObject(summoningPitsGate, name, false))
		}
		// Placement808028fa binds dg_uppercitadel_door. Native005ba408 and
		// 005bb07c apply/interpolate channel2 through physical005e4840/005e4868;
		// channel0 does not drive motion. Closed native initial position is0.
		commands = append(commands, storySensorCommand{Role: 1, Registry: summoningPitsGate, Name: "o_door_dummy", Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
		lowerHall, err := summoningPitsLowerHallCommands(snapshot)
		return append(commands, lowerHall...), err
	case "phogoth-anti-camp":
		return summoningPitsPopulation(112, summoningPitsArena, summoningPitsAntiCamp[:1])
	case "phogoth-anti-camp-2":
		return summoningPitsPopulation(112, summoningPitsArena, summoningPitsAntiCamp[1:2])
	case "phogoth-anti-camp-upper":
		return summoningPitsPopulation(112, summoningPitsArena, summoningPitsAntiCamp[2:])
	case "phogoth-anti-camp-retire":
		return summoningPitsRetireAntiCamp()
	case "phogoth-chained":
		commands, err := summoningPitsBoss()
		if err != nil {
			return nil, err
		}
		retired, err := summoningPitsRetireAntiCamp()
		if err != nil {
			return nil, err
		}
		commands = append(commands, retired...)
		commands = append(commands, summoningPitsObject(summoningPitsArena, "o_chains", true),
			storySensorCommand{Role: 1, Registry: summoningPitsArena, Name: "phogoth_chains_seat", Family: 37,
				State: PassengerSensorState{Actor: SensorReference{summoningPitsArena, 2, 5}}})
		guards, err := summoningPitsPopulation(112, summoningPitsArena, summoningPitsBossGuards)
		return append(commands, guards...), err
	case "phogoth-release":
		return []storySensorCommand{
			{Role: 1, Registry: summoningPitsArena, Name: "phogoth_chains_seat", Family: 37, State: PassengerSensorState{Actor: nullSensorReference()}},
			summoningPitsObject(summoningPitsArena, "o_chains", false),
		}, nil
	case "phogoth-reinforcements-1", "phogoth-reinforcements-2", "phogoth-reinforcements-3", "phogoth-reinforcements-4":
		round := int(command.Objective[len(command.Objective)-1] - '1')
		suffix := []string{"1st", "2nd", "3rd", "4th"}[round]
		groups := []summoningPitsSquad{
			{Name: "sq_bossbattle_reinf01_" + suffix, Objective: "obj_bossbattle_hive", Selector: 10, Attachment: 8, Counts: []int16{4, 1}},
			{Name: "sq_bossbattle_reinf02_" + suffix, Objective: "obj_bossbattle_hive", Selector: 11, Attachment: 9, Counts: []int16{3, 1}},
			{Name: "sq_bossbattle_reinf03_" + suffix, Objective: "obj_bossbattle_hive", Selector: 13, Attachment: 10, Counts: []int16{2, 1}},
		}
		return summoningPitsPopulation(112, summoningPitsArena, groups)
	case "phogoth-cleanup":
		scene, err := destinationPackageScene("summoning-pits", 112)
		if err != nil {
			return nil, err
		}
		var commands []storySensorCommand
		for _, controller := range scene.Sensors {
			if controller.Key != "7ae7a451" {
				continue
			}
			if controller.Variant == 1 {
				members, err := missionSquadMembers("summoning-pits", scene, summoningPitsArena, controller.Name)
				if err != nil {
					return nil, err
				}
				commands = append(commands, storySensorCommand{Role: 1, Registry: summoningPitsArena, Name: controller.Name, Family: 1,
					Restart: true, State: SquadSensorState{DesiredMemberCounts: resourcePointer(make([]int16, len(members)))}})
			} else if controller.Variant == 2 {
				commands = append(commands, storySensorCommand{Role: 1, Registry: summoningPitsArena, Name: controller.Name, Family: 2, State: ActorSensorState{Enabled: false}})
			}
		}
		commands = append(commands, summoningPitsObject(summoningPitsArena, "o_chains", false))
		return commands, nil
	}
	return nil, fmt.Errorf("unsupported Summoning Pits encounter %q", command.Objective)
}

func summoningPitsObjective(name string) ([]storySensorCommand, error) {
	phase := int32(0)
	objective := "phase00.pf_tv_uppercitadel_entrance._player_objective"
	switch name {
	case "reach-gate":
	case "deploy-ghost":
		objective = "phase00.pf_i_door._player_objective"
	case "defend-gate":
		phase, objective = 1, "phase01.po_kill_reinforcements"
	case "reach-phogoth":
		phase, objective = 2, "phase02.pf_tv_lowercitadel_entrance._player_objective"
	case "reach-pits":
		phase, objective = 3, "phase03.pf_tv_wormway_entrance._player_objective"
	case "phogoth":
		phase, objective = 4, "phase04.pf_go_ogre._player_objective"
	default:
		return nil, fmt.Errorf("unknown Summoning Pits objective %q", name)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: summoningPitsLifetime(phase)}}
	if name == "deploy-ghost" || name == "defend-gate" {
		tokens := []uint32{}
		if name == "deploy-ghost" {
			tokens = append(tokens, summoningPitsScan)
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens})
	}
	for _, candidate := range []string{"phase00.pf_tv_uppercitadel_entrance._player_objective", "phase00.pf_i_door._player_objective", "phase01.po_kill_reinforcements", "phase02.pf_tv_lowercitadel_entrance._player_objective", "phase03.pf_tv_wormway_entrance._player_objective", "phase04.pf_go_ogre._player_objective"} {
		state := initialPlayerObjectiveState()
		if candidate == objective {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(summoningPitsWaypoint(name))
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: summoningPitsScenario, Name: candidate, Family: 32, State: state})
	}
	return commands, nil
}

// These transforms come from the paired scoped-resource and activity-point
// arrays in config80d568d0. They are navigation targets, not player landings.
func summoningPitsWaypoint(objective string) ObjectiveWaypoint {
	point := ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(), MapBubble: 12,
		Target:   SensorReference{summoningPitsScenario, 44, 102},
		Position: [3]float32{-86.98288, -11.992087, -18.160912}}
	switch objective {
	case "deploy-ghost":
		point.Kind, point.Target.Index = 8, 75
		point.Position = [3]float32{-3.4987354, -125.54215, -23.78499}
	case "defend-gate":
		point.Kind, point.Target.Index = 8, 90
		point.Position = [3]float32{-1.7510128, -98.95562, -22.194384}
	case "reach-phogoth":
		point.Target.Index = 106
		point.Position = [3]float32{-0.101875305, -126.079666, -51.865757}
	case "reach-pits":
		point.MapBubble, point.Target.Index = 5, 66
		point.Position = [3]float32{-46.520557, 45.42061, -54.062782}
	case "phogoth":
		point.Kind, point.MapBubble, point.Target.Index = 8, 14, 72
		point.Position = [3]float32{0.25312603, 116.043724, -60.96233}
	}
	return point
}
