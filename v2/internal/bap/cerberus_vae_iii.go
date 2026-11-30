package bap

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	cerberusMission     uint32 = 0x3637bb69
	cerberusIronLine    uint32 = 0x8f0e5f60
	cerberusTrenchworks uint32 = 0x70def2b4
	cerberusLandTank    uint32 = 0xa27c9787
	cerberusMesaWorld   uint32 = 0x77e0c26a
	cerberusGarageToken uint32 = 0x8d170e76
)

func cerberusVaeIIIDefinition() activityDefinition {
	return cerberusVaeIIIDefinitionFor(302, 20)
}

func cerberusVaeIIIDefinitionFor(node int16, level uint8) activityDefinition {
	spec := cerberusSpec()
	return activityDefinition{
		Kind: "cerberus-vae-iii", Catalog: "cerberus-vae-iii", Destination: "mars", WorldCatalog: "mars_world",
		RespawnRestriction: cerberusRespawnRestrictionPolicy(false),
		MissionLevel:       level, Adapter: spec.adapter(), StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"trenchworks": {Scene: checkpointScenePolicy{Index: 80, Registry: cerberusTrenchworks, EntryPhaseIndex: 2}, Phases: []string{"guards", "goliath", "travel"}},
			"land-tank":   {Scene: checkpointScenePolicy{Index: 184, Registry: cerberusLandTank, EntryPhaseIndex: 5}, Phases: []string{"clear-arena", "valus"}},
		}, 4*time.Second, cerberusLifetime),
		Global: ActivityGlobalDefinition{BubbleCount: 29, InitialVariables: missionObjectiveVariables(),
			InitialInsertion: 112, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xaacbb696, WorldChecksum: 0x325c4bed},
	}
}

var cerberusPhaseNames = []string{
	"phase00_mesa_garage", "phase01_gatehouse_outer_goto", "phase02_gatehouse_outer_outpost",
	"phase03_gatehouse_outer_tank", "phase04_tank_goto", "phase05_tank_commander", "phase06_postgame_wrapup",
}

func cerberusLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	if phase >= 0 && int(phase) < len(cerberusPhaseNames) {
		life.PhaseHash = authoredNameHash(cerberusPhaseNames[phase])
	}
	life.MapBubble = 14
	if phase >= 4 {
		life.MapBubble = 23
	} else if phase >= 1 {
		life.MapBubble = 10
	}
	return life
}

func cerberusSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "cerberus-vae-iii", Definition: game.CerberusVaeIIIDefinition,
		ResultsPhaseIndex: 6, Initialize: cerberusInitial, Effects: cerberusEffects,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("cerberus-vae-iii", instance, character, class, level)
		},
	}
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
			// This object belongs to the independently admitted current world.
			// The primary scene and character still own strike progression.
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "garage", Role: 2, Catalog: "mars_world",
				Registry: cerberusMesaWorld, Name: "pf_obj_mesa_garage_placement._object", Family: 4, InteractionToken: cerberusGarageToken})
		}
		seen := map[string]bool{}
		for _, encounterName := range slices.Sorted(maps.Keys(cerberusEncounters)) {
			encounter := cerberusEncounters[encounterName]
			if encounter.MapBubble != mapBubble {
				continue
			}
			for _, group := range encounter.Groups {
				if seen[group.Name] {
					continue
				}
				seen[group.Name] = true
				id := "optional:" + group.Name
				if group.Name == "sq_outpost_platform_anchor" {
					id = "guard-1"
				} else if group.Name == "sq_repair_resident_anchor1" {
					id = group.Name
				}
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: id, Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		for _, actor := range cerberusFixedActors {
			if actor.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Actor, Family: 2, CombatantHash: actor.Combatant, RequireDeathWitness: true})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func cerberusInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, cerberusMission, cerberusIronLine, cerberusTrenchworks, cerberusLandTank},
		Lifetime:   cerberusLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial("cerberus-vae-iii", scene, commands)
	if err != nil {
		return nil, nil, err
	}
	music, err := stoppedSequenceInitialCommands(scene, 0x83f52850, "cue1")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	// Both doors use authored device channels. A later target update preserves
	// the actor allocation, unlike disabling the door object to remove geometry.
	if scene.MapBubble == 9 {
		commands = append(commands, cerberusDoor(cerberusIronLine, "o_mesa_gatehouse_door"))
	}
	if scene.MapBubble == 23 {
		commands = append(commands, cerberusDoor(cerberusLandTank, "o_tank_door"))
	}
	return annotations, commands, nil
}

func cerberusDoor(registry uint32, name string) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
		State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
			Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1,
		}}}}}
}

func cerberusGarage(enabled bool) []storySensorCommand {
	state := ObjectInitialState{Enabled: false}
	tokens := []uint32{}
	if enabled {
		state = initialFilteredInteraction(StorySensorKey{cerberusMesaWorld, 33, 75})
		tokens = append(tokens, cerberusGarageToken)
	}
	return []storySensorCommand{
		{Role: 2, Registry: cerberusMesaWorld, Name: "pf_obj_mesa_garage_placement._object_filter", Family: 33, State: interactionTokenFilter(cerberusGarageToken)},
		{Role: 2, Registry: cerberusMesaWorld, Name: "pf_obj_mesa_garage_placement._object", Family: 4, State: state},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens},
	}
}

func cerberusEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands("cerberus-vae-iii", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	if command.Type == "encounter.activate" {
		switch command.Objective {
		case "music/valus":
			// Retain the bounded allowed set. Both rows share one authored
			// predicate, so native highest-eligible priority selects bit 8 when
			// that predicate holds; allowing both does not mix the playlists.
			return []storySensorCommand{primarySequenceCommand(0x83f52850, "cue1", 0, 4|8)}, nil
		case "music/stop":
			// Secondary ca97bf8f switches to the authored release branch,
			// then owns its delayed stop/state reset. Preserve those tails.
			return []storySensorCommand{stopSequenceCommand(0x83f52850, "cue1")}, nil
		}
	}
	if command.Type == "objective.activate" {
		return cerberusObjective(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Cerberus command %s", command.Type)
	}
	name := command.Objective
	if name == "garage" || name == "garage-finished" {
		return cerberusGarage(name == "garage"), nil
	}
	if name == "valus-finished" {
		return cerberusRetire(23)
	}
	if name == "restore-guards" {
		var commands []storySensorCommand
		dead, _ := snapshot["guardsDead"].(map[string]any)
		for _, actor := range cerberusFixedActors[:2] {
			batch, err := cerberusFixedCommands(actor, dead[actor.ID] != true, dead[actor.ID] != true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		return commands, nil
	}
	commands, err := cerberusPopulation(name)
	if err != nil {
		return nil, err
	}
	switch name {
	case "iron-line":
		commands = append(commands, storySensorCommand{Role: 1, Registry: cerberusIronLine, Name: "o_mesa_gatehouse_door", Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
	case "remaining-guards":
		for _, actor := range cerberusFixedActors[:2] {
			batch, err := cerberusFixedCommands(actor, true, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
	case "goliath", "valus":
		index := 2
		if name == "valus" {
			index = 3
			commands = append(commands, storySensorCommand{Role: 1, Registry: cerberusLandTank, Name: "o_tank_door", Family: 4,
				DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
		}
		batch, err := cerberusFixedCommands(cerberusFixedActors[index], true, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
	case "land-tank":
		retired, err := cerberusRetire(23)
		if err != nil {
			return nil, err
		}
		residents, err := cerberusPopulation("arena-residents")
		if err != nil {
			return nil, err
		}
		commands = append(retired, commands...)
		commands = append(commands, residents...)
	}
	return commands, nil
}

type cerberusPresentation struct {
	Phase    int32
	Name     string
	Map      int32
	Point    int16
	Position [3]float32
}

// These family44 transforms are decoded from authored config80d0be16. They
// identify HUD targets, and are never used as unverified player landing points.
var cerberusObjectives = map[string]cerberusPresentation{
	"garage":    {0, "phase00_mesa_garage.pf_obj_mesa_garage._player_objective", 14, 49, [3]float32{257.20782, -98.65198, 32.64047}},
	"outpost":   {1, "phase01_gatehouse_outer_goto.pf_obj_gatehouse_outer_goto._player_objective", 10, 50, [3]float32{-265, -155, 41.5}},
	"guards":    {2, "phase02_gatehouse_outer_outpost.pf_obj_gatehouse_outer_kill_squad._player_objective", 10, 55, [3]float32{-242.6126, -179.08965, 35.884216}},
	"goliath":   {3, "phase03_gatehouse_outer_tank.pf_obj_gatehouse_outer_kill._player_objective", 10, 72, [3]float32{-357, -82.25, 15.75}},
	"land-tank": {4, "phase04_tank_goto.pf_obj_tank_goto._player_objective", 23, 43, [3]float32{-777.6348, 51.02047, -41.47627}},
	"valus":     {5, "phase05_tank_commander.pf_obj_kill_commander._player_objective", 23, 46, [3]float32{-808.109, 70.05472, -39.00417}},
}

func cerberusObjective(id string) ([]storySensorCommand, error) {
	active, ok := cerberusObjectives[id]
	if !ok {
		return nil, fmt.Errorf("unknown Cerberus objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: cerberusLifetime(active.Phase)}}
	for _, name := range slices.Sorted(maps.Keys(cerberusObjectives)) {
		candidate := cerberusObjectives[name]
		state := initialPlayerObjectiveState()
		if candidate.Name == active.Name {
			state.Phase = 3
			kind := int8(1)
			if strings.EqualFold(id, "garage") {
				kind = 8
			}
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: kind, Source: nullSensorReference(),
				MapBubble: active.Map, Target: SensorReference{cerberusMission, 44, active.Point}, Position: active.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: cerberusMission, Name: candidate.Name, Family: 32, State: state})
	}
	return commands, nil
}
