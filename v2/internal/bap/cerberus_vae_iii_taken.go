package bap

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	cerberusTakenCatalog             = "cerberus-vae-iii-taken"
	cerberusTakenMission      uint32 = 0x081b2662
	cerberusTakenIronLine     uint32 = 0xe27c54a3
	cerberusTakenTrenchworks  uint32 = 0x0d4148af
	cerberusTakenLandTank     uint32 = 0x5abf636c
	cerberusTakenOutpostToken uint32 = 0xe088288d
)

func cerberusVaeIIITakenDefinition(node int16, level uint8) activityDefinition {
	spec := cerberusTakenSpec()
	return activityDefinition{
		Kind: cerberusTakenCatalog, Catalog: cerberusTakenCatalog, Destination: "mars", WorldCatalog: "mars_world",
		RespawnRestriction: cerberusRespawnRestrictionPolicy(true),
		MissionLevel:       level, Adapter: spec.adapter(), StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"trenchworks": {Scene: checkpointScenePolicy{Index: 80, Registry: cerberusTakenTrenchworks, EntryPhaseIndex: 2},
				Phases: []string{"outpost-wave-1", "outpost-wave-2", "outpost-console", "arena-lure-1", "arena-wave-1", "arena-lure-2", "arena-wave-2", "arena-lure-3", "arena-wave-3", "gate-lord", "travel"}},
			"land-tank": {Scene: checkpointScenePolicy{Index: 184, Registry: cerberusTakenLandTank, EntryPhaseIndex: 5},
				Phases: []string{"taken-corridor", "clear-arena", "valus"}},
		}, 4*time.Second, cerberusTakenLifetime),
		Global: ActivityGlobalDefinition{BubbleCount: 29, InitialVariables: missionObjectiveVariables(),
			InitialInsertion: 112, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x8f6ce4fd, WorldChecksum: 0x325c4bed},
	}
}

func cerberusTakenLifetime(phase int32) ActivityLifetimeState {
	life := cerberusLifetime(phase)
	if phase >= 0 && int(phase) < len(cerberusPhaseNames) {
		life.PhaseHash = authoredNameHash(cerberusPhaseNames[phase] + "_com01")
	}
	return life
}

func cerberusTakenSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: cerberusTakenCatalog, Definition: game.CerberusVaeIIITakenDefinition,
		ResultsPhaseIndex: 6, Initialize: cerberusTakenInitial, Effects: cerberusTakenEffects,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("cerberus-vae-iii", instance, character, class, level)
		},
	}
	populations := cerberusTakenPopulations()
	for mapBubble := int32(0); mapBubble < 29; mapBubble++ {
		name := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 9:
			name = "iron-line"
		case 10:
			name = "trenchworks"
		case 14:
			name = "mesa"
		case 23:
			name = "land-tank"
		}
		scene := authoredStrikeScene{ID: name, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		if mapBubble == 14 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "garage", Role: 2, Catalog: "mars_world",
				Registry: cerberusMesaWorld, Name: "pf_obj_mesa_garage_placement._object", Family: 4, InteractionToken: cerberusGarageToken})
		}
		if mapBubble == 10 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "outpost-console", Registry: cerberusTakenTrenchworks,
				Name: "pf_obj_gatehouse_outer_outpost_placement._object", Family: 4, InteractionToken: cerberusTakenOutpostToken})
			for number := 1; number <= 3; number++ {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: fmt.Sprintf("arena-lure-%d", number),
					Registry: cerberusTakenTrenchworks, Name: fmt.Sprintf("pt_lure_gatehouse_arena_%d", number), Family: 29})
			}
		}
		seen := map[string]bool{}
		for _, encounterName := range slices.Sorted(maps.Keys(populations)) {
			for _, encounter := range populations[encounterName] {
				if encounter.MapBubble != mapBubble {
					continue
				}
				for _, group := range encounter.Groups {
					if seen[group.Name] {
						continue
					}
					seen[group.Name] = true
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name,
						Registry: encounter.Registry, Name: group.Name, Family: 1})
				}
			}
		}
		for _, actor := range cerberusTakenFixedActors {
			if actor.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Actor, Family: 2, CombatantHash: actor.Combatant, RequireDeathWitness: true})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func cerberusTakenInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, cerberusTakenMission, cerberusTakenIronLine, cerberusTakenTrenchworks, cerberusTakenLandTank},
		Lifetime:   cerberusTakenLifetime(0),
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 9 {
		commands = append(commands, cerberusDoor(cerberusTakenIronLine, "o_mesa_gatehouse_door"))
	} else if scene.MapBubble == 23 {
		commands = append(commands, cerberusDoor(cerberusTakenLandTank, "o_tank_door"))
	}
	return annotations, commands, nil
}

func cerberusTakenConsole(enabled bool) []storySensorCommand {
	state := ObjectInitialState{Enabled: false}
	tokens := []uint32{}
	if enabled {
		state = initialFilteredInteraction(StorySensorKey{cerberusTakenTrenchworks, 33, 197})
		tokens = append(tokens, cerberusTakenOutpostToken)
	}
	return []storySensorCommand{
		{Role: 1, Registry: cerberusTakenTrenchworks, Name: "pf_obj_gatehouse_outer_outpost_placement._object_filter", Family: 33,
			State: interactionTokenFilter(cerberusTakenOutpostToken)},
		{Role: 1, Registry: cerberusTakenTrenchworks, Name: "pf_obj_gatehouse_outer_outpost_placement._object", Family: 4, State: state},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens},
	}
}

func cerberusTakenLures(active int) []storySensorCommand {
	var commands []storySensorCommand
	for number := 1; number <= 3; number++ {
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: cerberusTakenTrenchworks,
				Name: fmt.Sprintf("o_lure_gatehouse_arena_%d", number), Family: 4, State: ObjectInitialState{Enabled: number == active}},
			storySensorCommand{Role: 1, Registry: cerberusTakenTrenchworks,
				Name: fmt.Sprintf("pt_lure_gatehouse_arena_%d", number), Family: 29, State: TriggerInitialState{Enabled: number == active}})
	}
	return commands
}

func cerberusTakenEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if command.Type == "objective.activate" {
		return cerberusTakenObjective(command.Objective, snapshot)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Taken Cerberus command %s", command.Type)
	}
	name := command.Objective
	switch name {
	case "garage", "garage-finished":
		return cerberusGarage(name == "garage"), nil
	case "outpost-console", "outpost-console-finished":
		return cerberusTakenConsole(name == "outpost-console"), nil
	case "arena-lure-1", "arena-lure-2", "arena-lure-3":
		return cerberusTakenLures(int(name[len(name)-1] - '0')), nil
	case "gate-lord-finished":
		return cerberusTakenRetire(10)
	case "valus-finished":
		return cerberusTakenRetire(23)
	}
	var commands []storySensorCommand
	if name == "outpost-wave-1" || name == "outpost-wave-2" || name == "arena-wave-1" ||
		name == "arena-wave-2" || name == "arena-wave-3" || name == "gate-lord" {
		batch, err := cerberusTakenRetire(10)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
		commands = append(commands, cerberusTakenLures(0)...)
	} else if name == "land-tank" || name == "clear-arena" || name == "valus" {
		batch, err := cerberusTakenRetire(23)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	}
	batch, err := cerberusTakenPopulation(name)
	if err != nil {
		return nil, err
	}
	commands = append(commands, batch...)
	if name == "iron-line" {
		commands = append(commands, cerberusTakenEnvironment(9, true)...)
		commands = append(commands, storySensorCommand{Role: 1, Registry: cerberusTakenIronLine, Name: "o_mesa_gatehouse_door", Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
	} else if name == "outpost-wave-1" {
		commands = append(commands, cerberusTakenEnvironment(10, true)...)
	} else if name == "land-tank" {
		commands = append(commands, cerberusTakenEnvironment(23, true)...)
	} else if name == "gate-lord" || name == "valus" {
		for _, actor := range cerberusTakenFixedActors {
			if actor.ID != name {
				continue
			}
			batch, err := cerberusTakenFixedCommands(actor)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		if name == "valus" {
			commands = append(commands, storySensorCommand{Role: 1, Registry: cerberusTakenLandTank, Name: "o_tank_door", Family: 4,
				DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
		}
	}
	return commands, nil
}

// Scoped points from config80d0aa8e join the com01 objectives independently of
// the original point table. They are presentation targets, not safe landings.
var cerberusTakenObjectives = map[string]cerberusPresentation{
	"garage":          {0, "phase00_mesa_garage_com01.pf_obj_mesa_garage._player_objective", 14, 45, [3]float32{257.20782, -98.65198, 32.64047}},
	"outpost":         {1, "phase01_gatehouse_outer_goto_com01.pf_obj_gatehouse_outer_goto._player_objective", 10, 46, [3]float32{-265, -155, 41.5}},
	"outpost-majors":  {2, "phase02_gatehouse_outer_outpost_com01.pf_obj_taken_outpost_kill_majors._player_objective", 10, 64, [3]float32{-259.1667, -158.72581, 36.667183}},
	"outpost-console": {2, "phase02_gatehouse_outer_outpost_com01.pf_obj_gatehouse_outer_outpost_interact._player_objective", 10, 65, [3]float32{-265.41226, -154.43329, 42.63268}},
	"arena-scan":      {3, "phase03_gatehouse_outer_tank_com01.pf_obj_gatehouse_arena_scan._player_objective", 10, 73, [3]float32{-347, -85.5, 18.5}},
	"gate-lord":       {3, "phase03_gatehouse_outer_tank_com01.pf_obj_gatehouse_arena_boss._player_objective", 10, 82, [3]float32{-357, -82.25, 15.75}},
	"land-tank":       {4, "phase04_tank_goto_com01.pf_obj_tank_goto._player_objective", 23, 57, [3]float32{-777.6348, 51.02047, -41.47627}},
	"valus":           {5, "phase05_tank_commander_com01.pf_obj_kill_commander._player_objective", 23, 60, [3]float32{-808.109, 70.05472, -39.00417}},
}

func cerberusTakenObjective(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	active, ok := cerberusTakenObjectives[id]
	if !ok {
		return nil, fmt.Errorf("unknown Taken Cerberus objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: cerberusTakenLifetime(active.Phase)}}
	for _, name := range slices.Sorted(maps.Keys(cerberusTakenObjectives)) {
		candidate := cerberusTakenObjectives[name]
		state := initialPlayerObjectiveState()
		if candidate.Name == active.Name {
			state.Phase = 3
			kind := int8(1)
			if id == "garage" || id == "outpost-console" {
				kind = 8
			}
			target := SensorReference{cerberusTakenMission, 44, active.Point}
			position := active.Position
			if id == "arena-scan" {
				if stage, ok := snapshot["arenaStage"].(float64); ok && stage >= 1 && stage <= 3 && stage == float64(int(stage)) {
					position = cerberusTakenLurePositions[int(stage)-1]
					// Only the first lure has a scoped family44 point. Later lures
					// use their measured authored transforms with an explicit
					// position waypoint, rather than pointing back at lure one.
					target = nullSensorReference()
				}
			}
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: kind, Source: nullSensorReference(),
				MapBubble: active.Map, Target: target, Position: position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: cerberusTakenMission, Name: candidate.Name, Family: 32, State: state})
	}
	return commands, nil
}

var cerberusTakenLurePositions = [3][3]float32{
	{-347.0967, -85.598145, 15.972117},
	{-352.29, -41.862106, 15.475524},
	{-378.69003, -114.26311, 13.788482},
}

// These authored environmental entities retain their native damage/effect
// templates. Their appearance is encounter policy, not a destruction witness
// or a synthetic mission-completion input.
func cerberusTakenEnvironment(mapBubble int32, enabled bool) []storySensorCommand {
	registry := cerberusTakenIronLine
	names := []string{"o_taken_area_fx_cave", "pf_blight_cave_center.blight", "pf_blight_cave_platform.blight",
		"pf_blight_cave_back_left.blight", "pf_blight_cave_back_right.blight",
		"pf_polyp_cave_center.o_blight", "pf_polyp_cave_center.o_polyp", "pf_polyp_cave_platform.o_blight",
		"pf_polyp_cave_platform.o_polyp", "pf_polyp_cave_exit.o_blight", "pf_polyp_cave_exit.o_polyp"}
	if mapBubble == 10 {
		registry = cerberusTakenTrenchworks
		names = []string{"o_taken_area_fx_outpost", "pf_blight_outpost_cave_right.blight", "pf_blight_outpost_platform_side.blight",
			"pf_blight_outpost_tower_behind.blight", "pf_blight_outpost_tree.blight", "pf_blight_outpost_garage_front.blight",
			"pf_polyp_outpost_garage.o_blight", "pf_polyp_outpost_garage.o_polyp", "pf_polyp_outpost_fork_right.o_blight",
			"pf_polyp_outpost_fork_right.o_polyp", "pf_polyp_outpost_fork_left.o_blight", "pf_polyp_outpost_fork_left.o_polyp",
			"pf_polyp_outpost_center.o_blight", "pf_polyp_outpost_center.o_polyp"}
	} else if mapBubble == 23 {
		registry = cerberusTakenLandTank
		names = []string{"o_taken_fx_tank", "pf_tank_polyp_middle_right.o_blight", "pf_tank_polyp_middle_right.o_polyp",
			"pf_tank_polyp_middle_exit.o_blight", "pf_tank_polyp_middle_exit.o_polyp", "pf_tank_polyp_middle_center.o_blight",
			"pf_tank_polyp_middle_center.o_polyp"}
	}
	commands := make([]storySensorCommand, 0, len(names))
	for _, name := range names {
		commands = append(commands, storySensorCommand{Role: 1, Registry: registry,
			Name: name, Family: 4, State: ObjectInitialState{Enabled: enabled}})
	}
	return commands
}
