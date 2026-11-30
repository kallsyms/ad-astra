package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	siegeWarmindMission uint32 = 0xa303830e
	siegeWarmindVendor  uint32 = 0xbc9a36c7
	siegeWarmindHall    uint32 = 0x698062d6
	siegeWarmindBoss    uint32 = 0x60aa1f18
)

var siegeOfTheWarmindSelection = DirectorSelection{ActivityHash: 0xb9fccac5, ActivityType: directorActivityTypeStory}

func siegeOfTheWarmindLifetime(index int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	state.PhaseIndex = index
	// Installed phase rows, in source order. This is not a retained startup.
	phases := []uint32{0x1dc9b88e, 0xdf5c4376, 0xcdb343db, 0xc45781d8}
	if index >= 0 && int(index) < len(phases) {
		state.PhaseHash = phases[index]
	}
	state.MapBubble = 18
	if index > 0 {
		state.MapBubble = 17
	}
	return state
}

func siegeOfTheWarmindDefinition() activityDefinition {
	spec := siegeOfTheWarmindSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: siegeWarmindMission, ObjectiveName: "phase_rasputin_vendor_main.sp_objective_goto._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 56, Hash: 0x2ea8fb98},
		InitialPhaseHash: 0x1dc9b88e, PlayablePhaseIndex: 0, PlayablePhaseHash: 0x1dc9b88e,
	}
	definition := activityDefinition{
		RespawnRestriction: earthMoonRespawnRestriction("siege-warmind"),
		Kind:               "siege-warmind", Catalog: "siege-warmind", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		MissionLevel: 12, StoryProtocol: true, Completes: true, Adapter: adapter,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true, RewardItems: []uint16{},
		Global: ActivityGlobalDefinition{
			ActivityIndex: 206, ActivityIdentifier: "act_cosmo_m6_rasputin", BubbleCount: 22,
			PrimaryChecksum: 0x1b9d23ef, WorldChecksum: 0xe354f1ea,
			// Reuse the qualified Steppes56 default approach before the guide's
			// Mothyards48 route; no original206 startup capture is retained.
			InitialInsertion: 56, InitialSpawnHash: 0x2ea8fb98, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(siegeOfTheWarmindSelection, map[string]checkpointEncounter{
		"vault": {Scene: checkpointScenePolicy{Index: 136, Registry: storyCommonRegistry, EntryPhaseIndex: 1},
			Phases: []string{"hall", "control", "console", "intro", "wave-1", "wave-2", "wave-3", "boss"}},
	}, 4*time.Second, siegeOfTheWarmindLifetime)
	return definition
}

func siegeOfTheWarmindSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "siege-warmind", Definition: game.SiegeOfTheWarmindDefinition,
		ResultsPhaseIndex: 3, Initialize: siegeOfTheWarmindInitialize, Effects: siegeOfTheWarmindEffects}
	for mapBubble := int32(0); mapBubble < 22; mapBubble++ {
		id := fmt.Sprintf("route-%d", mapBubble)
		if mapBubble == 18 {
			id = "bunker"
		} else if mapBubble == 17 {
			id = "vault"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		if mapBubble == 18 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "bunker_approach", Registry: siegeWarmindMission,
				Name: "phase_rasputin_vendor_main.sp_objective_goto._player_trigger", Family: 29})
		}
		if mapBubble == 17 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "console_approach", Registry: siegeWarmindMission,
					Name: "phase_rasputin_intro.sp_objective_goto_terminal._player_trigger", Family: 29},
				authoredStrikeBinding{ID: "omnigul", Registry: siegeWarmindBoss, Name: "sq_omnigul__wizard", Family: 2, CombatantHash: 0xe8282cdf},
				authoredStrikeBinding{ID: "might", Registry: siegeWarmindBoss, Name: "sq_boss__ultra_ogre", Family: 2, CombatantHash: 0xcf6ffc25})
			seen := map[string]bool{}
			for _, encounter := range siegeOfTheWarmindEncounters {
				for _, group := range encounter.Groups {
					if !seen[group.Name] {
						seen[group.Name] = true
						scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name,
							Registry: encounter.Registry, Name: group.Name, Family: 1})
					}
				}
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func siegeOfTheWarmindTrigger(id string, enabled bool) storySensorCommand {
	name := "phase_rasputin_vendor_main.sp_objective_goto._player_trigger"
	if id == "console" {
		name = "phase_rasputin_intro.sp_objective_goto_terminal._player_trigger"
	}
	return storySensorCommand{Role: 1, Registry: siegeWarmindMission, Name: name, Family: 29,
		State: TriggerInitialState{Enabled: enabled}}
}

func siegeOfTheWarmindDoorInitial(registry uint32, name string) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
		State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
			Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1,
		}}}}}
}

func siegeOfTheWarmindInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := siegeOfTheWarmindLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, siegeWarmindMission, siegeWarmindVendor, siegeWarmindHall, siegeWarmindBoss, 0xef78ad7a},
		Lifetime:   life,
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 18 {
		commands = append(commands, siegeOfTheWarmindTrigger("bunker", false),
			siegeOfTheWarmindDoorInitial(siegeWarmindVendor, "o_door"))
	}
	if scene.MapBubble == 17 {
		commands = append(commands, siegeOfTheWarmindTrigger("console", false),
			siegeOfTheWarmindDoorInitial(siegeWarmindHall, "o_door_core"),
			storySensorCommand{Role: 1, Registry: siegeWarmindBoss, Name: "ho_invulnerable", Family: 24,
				State: HolderSensorState{Filter: nullSensorReference()}})
		for _, name := range []string{"o_core_lights", "o_rasputin_controls", "o_door_minions01", "o_door_minions02"} {
			commands = append(commands, siegeOfTheWarmindDoorInitial(siegeWarmindBoss, name))
		}
	}
	return annotations, commands, nil
}

func siegeOfTheWarmindObjective(id string) ([]storySensorCommand, error) {
	phase, active := int32(0), "phase_rasputin_vendor_main.sp_objective_goto._player_objective"
	point, bubble, position := int16(20), int32(18), [3]float32{-254.37529, -5.4903913, -11.880526}
	if id == "vault" || id == "console" {
		phase, active = 1, "phase_rasputin_intro.sp_objective_goto_terminal._player_objective"
		point, bubble, position = 35, 17, [3]float32{-63.05836, -24.281143, -25.414337}
	} else if id == "defend" || id == "might" {
		phase, active = 2, "phase_rasputin_boss.sp_objective_kill._player_objective"
		point, bubble, position = 18, 17, [3]float32{-81.80456, -42.16978, -26.890993}
	} else if id != "bunker" {
		return nil, fmt.Errorf("unknown Siege objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16,
		State: siegeOfTheWarmindLifetime(phase)}}
	for _, name := range []string{"phase_rasputin_vendor_main.sp_objective_goto._player_objective",
		"phase_rasputin_intro.sp_objective_goto_terminal._player_objective", "phase_rasputin_boss.sp_objective_kill._player_objective",
		"phase_rasputin_final.sp_objective_goto_terminal._player_objective"} {
		state := initialPlayerObjectiveState()
		if name == active {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{siegeWarmindMission, 44, point}, MapBubble: bubble, Position: position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: siegeWarmindMission, Name: name, Family: 32, State: state})
	}
	// Retail activates the controls by approach and ends on the Might's death.
	// Neither the placed console nor the final phase invents a Square token.
	tokens := []uint32{}
	return append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}), nil
}

func siegeOfTheWarmindEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" && (command.Objective == "recover-omnigul" || command.Objective == "recover-might") {
		return siegeOfTheWarmindRecoverActor(command.Objective[len("recover-"):], snapshot)
	}
	if command.Type == "encounter.activate" && (command.Objective == "music-state" || command.Objective == "music-stop") {
		return siegeOfTheWarmindMusicCommands(snapshot, command.Objective == "music-stop"), nil
	}
	if commands, handled := earthMoonPresentationCommands("siege-warmind", command); handled {
		return commands, nil
	}
	if command.Type == "objective.activate" {
		return siegeOfTheWarmindObjective(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Siege projection %s", command.Type)
	}
	return siegeOfTheWarmindPopulation(command.Objective, snapshot)
}
