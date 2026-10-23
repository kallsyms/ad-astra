package bap

import (
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	shrineOryxMission    uint32 = 0x32f2a74a
	shrineOryxGatehouse  uint32 = 0x502ef694
	shrineOryxWisdom     uint32 = 0xfea07b4b
	shrineOryxReactor    uint32 = 0x879f48fa
	shrineOryxGhostToken uint32 = 0xf29c2820
)

var shrineOryxSelection = DirectorSelection{ActivityHash: 0xdd37b123, ActivityType: directorActivityTypeStory}

var shrineOryxPhases = [...]uint32{0x513d2819, 0xc5ca99b5, 0x55d13ca4, 0x18910745, 0x7a32fa9d, 0xab89c1d8}

func shrineOryxLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(shrineOryxPhases) {
		life.PhaseHash = shrineOryxPhases[index]
	}
	life.MapBubble = 2
	switch index {
	case 1:
		life.MapBubble = 12
	case 2:
		life.MapBubble = 13
	case 3, 4, 5:
		life.MapBubble = 9
	}
	return life
}

func shrineOryxDefinition() activityDefinition {
	spec := shrineOryxSpec()
	adapter := shrineOryxCoreObservationAdapter(spec.adapter())
	adapter.Input = shrineOryxCoreTerminalInput(adapter.Input)
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: shrineOryxMission, ObjectiveName: "phase_uppercitadel.sp_objective_goto._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 8, Hash: EmptyDefinitionHash},
		InitialPhaseHash: shrineOryxPhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: shrineOryxPhases[0],
	}
	return activityDefinition{
		RespawnRestriction: earthMoonRespawnRestriction("shrine-oryx"),
		Checkpoints: spec.checkpointPolicy(shrineOryxSelection, map[string]checkpointEncounter{
			"wisdom": {Scene: checkpointScenePolicy{Index: 104, Registry: storyCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"find-shrine"}},
			"shrine": {Scene: checkpointScenePolicy{Index: 72, Registry: storyCommonRegistry, EntryPhaseIndex: 3}, Phases: []string{"find-shrine", "take-out-hive", "weaken-shrine", "kill-sardok", "destroy-shrine"}},
		}, 4*time.Second, shrineOryxLifetime),
		Kind: "shrine-oryx", Catalog: "shrine-oryx", WorldCatalog: "moon_world", Destination: "moon",
		MissionLevel: 9, Mission: adapter, StoryProtocol: true,
		// The source half-health death response is corroborated by the actual
		// bare-object terminal and a newer current-core bound report.
		Completes: true, RewardItems: []uint16{},
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 179, ActivityIdentifier: "act_moon_m6_reactor", BubbleCount: 15, DisabledBubbles: []int{0, 4},
			PrimaryChecksum: 0x170aa185, WorldChecksum: 0x4776b394,
			// Archer/default insertion is an explicit reconstruction. Scene
			// constructors use their own declared map before publication.
			InitialInsertion: 8, InitialSpawnHash: EmptyDefinitionHash, InitialVariables: missionObjectiveVariables(),
		},
	}
}

func shrineOryxSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "shrine-oryx", Definition: game.ShrineOryxDefinition,
		ResultsPhaseIndex: 5, Initialize: shrineOryxInitial, Effects: shrineOryxEffects}
	for _, index := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		id := fmt.Sprintf("route-%d", index)
		switch index {
		case 2:
			id = "hellmouth"
		case 9:
			id = "shrine"
		case 12:
			id = "gatehouse"
		case 13:
			id = "wisdom"
		}
		scene := authoredStrikeScene{ID: id, Index: index * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		if index == 12 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "frigoris", Registry: shrineOryxGatehouse,
				Name: "sq_hall_captain__captain_major", Family: 2, CombatantHash: 0x7dbd1475})
		} else if index == 9 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "shrine-approach", Registry: shrineOryxMission, Name: "phase_reactor.sp_objective_goto._player_trigger", Family: 29},
				authoredStrikeBinding{ID: "ghost", Registry: shrineOryxReactor, Name: "sp_placement_button._object", Family: 4, InteractionToken: shrineOryxGhostToken},
				authoredStrikeBinding{ID: "sardok", Registry: shrineOryxReactor, Name: "sq_boss__knight_ultra", Family: 2, CombatantHash: 0x56f0f92a},
				authoredStrikeBinding{ID: "core", Registry: shrineOryxReactor, Name: "sp_specops_reactor.o_reactor_core", Family: 4})
			for _, name := range []string{"sq_chamber_trooper_a", "sq_chamber_trooper_b",
				"sq_minions_a_trooper_a", "sq_minions_a_thrall_a", "sq_minions_b_trooper_a", "sq_minions_b_wizard_a", "sq_minions_c_trooper_a", "sq_minions_c_knight_a"} {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: name, Registry: shrineOryxReactor, Name: name, Family: 1})
			}
		}
		for _, route := range shrineOryxRoutes {
			if route.MapBubble == index {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: route.ID, Registry: route.Registry, Name: route.Name, Family: 29})
			}
		}
		for _, stage := range shrineOryxApproachOrder {
			encounter := shrineOryxApproaches[stage]
			if encounter.MapBubble != index {
				continue
			}
			for _, group := range encounter.Groups {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
			if actorID := shrineOryxApproachActors[stage]; actorID != "" {
				actor := shrineOryxFixedActors[actorID]
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actorID, Registry: actor.Registry, Name: actor.Actor, Family: 2, CombatantHash: shrineOryxApproachCombatants[actorID]})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func shrineOryxObject(registry uint32, name string, enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4, State: ObjectInitialState{Enabled: enabled}}
}

func shrineOryxGhost(enabled bool) []storySensorCommand {
	state := initialFilteredInteraction(StorySensorKey{shrineOryxReactor, 33, 47})
	state.Enabled = enabled
	return []storySensorCommand{
		{Role: 1, Registry: shrineOryxReactor, Name: "sp_placement_button._object_filter", Family: 33, State: interactionTokenFilter(shrineOryxGhostToken)},
		{Role: 1, Registry: shrineOryxReactor, Name: "sp_placement_button._object", Family: 4, State: state},
	}
}

func shrineOryxApproach(enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: shrineOryxMission,
		Name: "phase_reactor.sp_objective_goto._player_trigger", Family: 29, State: TriggerInitialState{Enabled: enabled}}
}

func shrineOryxInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := shrineOryxLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, shrineOryxMission, shrineOryxGatehouse, shrineOryxWisdom, shrineOryxReactor, 0x917e8c7e},
		Lifetime:   life, EnableTriggers: false,
	})
	if err != nil {
		return nil, nil, err
	}
	// Initialize the selected constructor in place; later duplicate entries
	// cannot override an earlier disabled baseline.
	for i := range commands {
		for _, route := range shrineOryxRoutes {
			if commands[i].Family == 29 && commands[i].Registry == route.Registry && commands[i].Name == route.Name {
				commands[i].State = TriggerInitialState{Enabled: true}
			}
		}
	}
	for _, sensor := range scene.Sensors {
		if sensor.Variant == 4 && sensor.Name == "o_door" &&
			(sensor.Key == "502ef694" || sensor.Key == "fea07b4b" || sensor.Key == "879f48fa") {
			key, err := sensor.sensorKey()
			if err != nil {
				return nil, nil, err
			}
			commands = append(commands, shrineOryxObject(key.Key, sensor.Name, true))
		}
	}
	if scene.MapBubble == 9 {
		commands = append(commands, shrineOryxGhost(false)...)
		commands = append(commands, shrineOryxObject(shrineOryxReactor, "sp_specops_reactor.o_reactor_machine", true))
		core := shrineOryxObject(shrineOryxReactor, "sp_specops_reactor.o_reactor_core", true)
		core.State = ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
		commands = append(commands, core)
	}
	return annotations, commands, nil
}

func shrineOryxEarnedDoors(snapshot map[string]any) []storySensorCommand {
	if snapshot["frigorisDefeated"] != true {
		return nil
	}
	var registry uint32
	switch snapshot["scene"] {
	case "gatehouse":
		registry = shrineOryxGatehouse
	case "wisdom":
		registry = shrineOryxWisdom
	case "shrine":
		registry = shrineOryxReactor
	default:
		return nil
	}
	// These exact doors use DeviceGroup component0. Capacitors and reactor
	// objects are not promoted to passage gates by their names.
	return []storySensorCommand{{Role: 1, Registry: registry, Name: "o_door", Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}}}
}

type shrineOryxObjective struct {
	ID, Name string
	Phase    int32
	Map      int32
	Target   SensorReference
}

var shrineOryxObjectives = []shrineOryxObjective{
	{"hellmouth", "phase_uppercitadel.sp_objective_goto._player_objective", 0, 12, SensorReference{shrineOryxMission, 29, 28}},
	{"baron", "phase_uppercitadel.sp_objective_kill._player_objective", 1, 12, SensorReference{shrineOryxGatehouse, 2, 27}},
	{"wisdom", "phase_wisdom.sp_objective_goto._player_objective", 2, 13, SensorReference{shrineOryxMission, 29, 32}},
	{"shrine", "phase_reactor.sp_objective_goto._player_objective", 3, 9, SensorReference{shrineOryxMission, 29, 34}},
	{"hive", "phase_reactor.sp_objective_kill._player_objective", 3, 9, SensorReference{shrineOryxReactor, 29, 52}},
	{"ghost", "phase_reactor.sp_objective_button._player_objective", 3, 9, SensorReference{shrineOryxReactor, 4, 42}},
	{"sardok", "phase_reactor_darkness.sp_objective_boss._player_objective", 4, 9, SensorReference{shrineOryxReactor, 2, 27}},
	{"core", "phase_reactor_final.sp_objective_destroy._player_objective", 5, 9, SensorReference{shrineOryxReactor, 4, 44}},
}

func shrineOryxObjectiveCommands(id string) ([]storySensorCommand, error) {
	var chosen *shrineOryxObjective
	for i := range shrineOryxObjectives {
		if shrineOryxObjectives[i].ID == id {
			chosen = &shrineOryxObjectives[i]
		}
	}
	if chosen == nil {
		return nil, fmt.Errorf("unknown Shrine of Oryx objective %q", id)
	}
	var tokens []uint32
	if id == "ghost" {
		tokens = append(tokens, shrineOryxGhostToken)
	}
	commands := []storySensorCommand{
		{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: shrineOryxLifetime(chosen.Phase)},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens},
	}
	for _, objective := range shrineOryxObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(), MapBubble: chosen.Map, Target: chosen.Target})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: shrineOryxMission, Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func shrineOryxEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := earthMoonPresentationCommands("shrine-oryx", command); handled {
		return commands, nil
	}
	if command.Type == "objective.activate" {
		return shrineOryxObjectiveCommands(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Shrine of Oryx command %s", command.Type)
	}
	if strings.HasPrefix(command.Objective, "recover-actor/") {
		return shrineOryxRecoverActorCommands(strings.TrimPrefix(command.Objective, "recover-actor/"), snapshot)
	}
	if commands, handled := shrineOryxMusicCommands(command.Objective, snapshot); handled {
		return commands, nil
	}
	restoring := strings.HasPrefix(command.Objective, "restore-")
	if restoring {
		command.Objective = strings.TrimPrefix(command.Objective, "restore-")
	}
	if strings.HasPrefix(command.Objective, "routes-") {
		return shrineOryxRouteCommands(strings.TrimPrefix(command.Objective, "routes-")), nil
	}
	if _, exists := shrineOryxApproaches[command.Objective]; exists {
		scene, err := shrineOryxApproachScene(command.Objective)
		if err != nil {
			return nil, err
		}
		earned, _ := snapshot["approachStages"].(map[string]any)
		if snapshot["scene"] != scene || snapshot["completed"] == true || snapshot["interrupted"] == true || earned[command.Objective] != true {
			return nil, nil
		}
		commands, err := shrineOryxApproachCommands(command.Objective, snapshot, false)
		if restoring {
			shrineOryxResumeCommands(commands)
		}
		return commands, err
	}
	if command.Objective == "checkpoint-reset" || command.Objective == "cleanup" {
		return shrineOryxRetirePopulations(snapshot, command.Objective == "checkpoint-reset")
	}
	var commands []storySensorCommand
	switch command.Objective {
	case "baron", "baron-retired":
		batch, err := shrineOryxFixed("frigoris", command.Objective == "baron-retired")
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	case "reinforcements-1", "reinforcements-2":
		stage, _ := snapshot["reinforcements"].(float64)
		if snapshot["scene"] != "shrine" || snapshot["phase"] != "kill-sardok" ||
			snapshot["ghostDeployed"] != true || snapshot["sardokDefeated"] == true ||
			stage < 1 || command.Objective == "reinforcements-2" && stage < 2 {
			return nil, nil
		}
		batch, err := shrineOryxCohort(command.Objective, snapshot)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	case "wisdom":
		batch, err := shrineOryxCohort("wisdom", snapshot)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	case "shrine-approach", "chamber", "ghost", "sardok", "core":
		commands = append(commands, shrineOryxApproach(command.Objective == "shrine-approach"))
		commands = append(commands, shrineOryxGhost(command.Objective == "ghost")...)
		if command.Objective == "chamber" {
			batch, err := shrineOryxCohort("chamber", snapshot)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		if command.Objective == "sardok" || command.Objective == "core" {
			boss, err := shrineOryxFixed("sardok", snapshot["sardokDefeated"] == true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, boss...)
			for index, id := range []string{"minions-initial", "reinforcements-1", "reinforcements-2"} {
				stage, _ := snapshot["reinforcements"].(float64)
				if command.Objective == "sardok" && index > int(stage) {
					continue
				}
				minions, err := shrineOryxCohortState(id, snapshot, command.Objective == "core")
				if err != nil {
					return nil, err
				}
				if command.Objective == "core" {
					for i := range minions {
						minions[i].Restart = false
					}
				}
				commands = append(commands, minions...)
			}
		}
	default:
		return nil, fmt.Errorf("unknown Shrine of Oryx encounter %q", command.Objective)
	}
	if restoring {
		shrineOryxResumeCommands(commands)
	}
	return append(commands, shrineOryxEarnedDoors(snapshot)...), nil
}
