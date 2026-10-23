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
	shadowMission uint32 = 0xc33d6bb8
	shadowLaunch  uint32 = 0xd733da5c
	shadowWarrens uint32 = 0xb4046ff3
	shadowKetch   uint32 = 0x9f24395b
	// Placed AI initializer 80801333 overrides the candidate's display hash.
	// Every combat incarnation shares this native identity, but each has a
	// distinct actor controller and therefore a distinct terminal witness.
	shadowTaniksCombatant uint32 = 0x9c15d790
	shadowWalkerCombatant uint32 = 0x9c15d791
)

func shadowThiefDefinition() activityDefinition {
	return shadowThiefDefinitionFor(305, 20)
}

func shadowThiefDefinitionFor(node int16, level uint8) activityDefinition {
	spec := shadowThiefSpec()
	return activityDefinition{
		Kind: "shadow-thief", Catalog: "shadow-thief", Destination: "moon", WorldCatalog: "moon_world",
		RespawnRestriction: shadowThiefRespawnRestrictionPolicy(),
		MissionLevel:       level, Mission: shadowThiefRecoveryAdapter(spec.adapter()), StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{BubbleCount: 15, DisabledBubbles: []int{0, 4},
			InitialInsertion: 24, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xf24238fa, WorldChecksum: 0x4776b394,
			InitialVariables: missionObjectiveVariables()},
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"launch-tubes": {Scene: checkpointScenePolicy{Index: 24, Registry: strikeCommonRegistry, EntryPhaseIndex: 0}, Phases: []string{"approach"}},
			"warrens":      {Scene: checkpointScenePolicy{Index: 64, Registry: strikeCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"warrens", "warrens-taniks", "board"}},
			"ketch":        {Scene: checkpointScenePolicy{Index: 56, Registry: strikeCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"eye", "walker", "chase", "final"}},
		}, 4*time.Second, shadowThiefLifetime),
	}
}

var shadowPhaseNames = []string{
	"phase_launchtubes_main", "phase_moonthrone_main", "phase_moonbay_eye",
	"phase_moonbay_pretank", "phase_moonbay_tank", "phase_moonbay_chase",
	"phase_moonbay_boss", "phase_moonbay_end",
}

func shadowThiefLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	if phase >= 0 && int(phase) < len(shadowPhaseNames) {
		life.PhaseHash = authoredNameHash(shadowPhaseNames[phase])
	}
	life.MapBubble = 3
	if phase == 1 {
		life.MapBubble = 8
	} else if phase >= 2 {
		life.MapBubble = 7
	}
	return life
}

func shadowThiefSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "shadow-thief", Definition: game.ShadowThiefDefinition,
		ResultsPhaseIndex: 7, Initialize: shadowThiefInitial, Effects: shadowThiefEffects,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("shadow-thief", instance, character, class, level)
		},
	}
	for _, mapBubble := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		id := fmt.Sprintf("route-%d", mapBubble)
		if mapBubble == 3 {
			id = "launch-tubes"
		} else if mapBubble == 8 {
			id = "warrens"
		} else if mapBubble == 7 {
			id = "ketch"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: strikeCommonRegistry, Name: "players[0]", Family: 12}}}
		seen := map[string]bool{}
		for _, name := range slices.Sorted(maps.Keys(shadowEncounters)) {
			encounter := shadowEncounters[name]
			if encounter.MapBubble != mapBubble {
				continue
			}
			for _, group := range encounter.Groups {
				if seen[group.Name] {
					continue
				}
				seen[group.Name] = true
				bindingID := "optional:" + group.Name
				if name == "warrens" || name == "eye" {
					bindingID = group.Name
				}
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: bindingID,
					Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		for _, actor := range shadowFixedActors {
			if actor.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Actor, Family: 2, CombatantHash: actor.Combatant, RequireDeathWitness: true, TrackActorAvailability: true})
			}
		}
		if mapBubble == 3 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "narrative-lift-exit", Registry: shadowLaunch,
				Name: "pt_exit_launchtubes", Family: 29})
		} else if mapBubble == 8 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "narrative-upper-lift", Registry: shadowWarrens,
				Name: "pt_player_advanced", Family: 29})
		} else if mapBubble == 7 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "walker-room", Registry: shadowMission,
					Name: "phase_moonbay_pretank.bay_trigger_volume_objective._player_trigger", Family: 29},
				authoredStrikeBinding{ID: "final-room", Registry: shadowKetch, Name: "pt_boss_trigger", Family: 29})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

// These wrappers bind existing map devices through placement 808028fa. Their
// constructor keeps channel0 enabled and channel2 closed; later changes retain
// allocation and advance only the motion channel's revision.
func shadowThiefDoorInitial(name string) storySensorCommand {
	if !shadowDoorInitiallyEnabled(name) {
		return primarySensorCommand(shadowMission, name, 4, ObjectInitialState{})
	}
	return primarySensorCommand(shadowMission, name, 4, ObjectInitialState{Enabled: true,
		Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
			Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1,
		}}}})
}

func shadowThiefDoor(name string, open bool) storySensorCommand {
	return objectDeviceMotion(shadowMission, shadowPhysicalGateController(name), open)
}

var shadowThiefDoors = []string{
	"phase_launchtubes_main.o_gate_intro", "phase_launchtubes_main.o_gate_exit",
	"phase_launchtubes_main.o_gate_exit_ketch", "phase_launchtubes_main.o_gate_blocker",
	"phase_launchtubes_main.o_gate_exit_screen", "phase_moonbay_pretank.bay_exit_door_object",
	"phase_moonbay_pretank.depot_entrance_door_object", "phase_moonbay_pretank.bay_entrance_door_object",
	"phase_moonbay_tank.bay_exit_door_object", "phase_moonbay_tank.bay_entrance_door_object",
	"phase_moonbay_chase.depot_entrance_door_object", "phase_moonbay_boss.depot_entrance_door_object",
}

func shadowThiefInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{strikeCommonRegistry, shadowMission, shadowLaunch, shadowWarrens, shadowKetch},
		Lifetime:   shadowThiefLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial("shadow-thief", scene, commands)
	if err != nil {
		return nil, nil, err
	}
	for _, name := range shadowThiefDoors {
		for _, controller := range scene.Sensors {
			if controller.Key == "c33d6bb8" && controller.Variant == 4 && controller.Name == name {
				commands = append(commands, shadowThiefDoorInitial(name))
				break
			}
		}
	}
	if scene.MapBubble == 7 {
		for _, name := range []string{"ho_invulnerable", "ho_invincibility", "ho_boss_damage_spider_tank", "ho_boss_damage_chase", "ho_boss_damage_final"} {
			commands = append(commands, primarySensorCommand(shadowKetch, name, 24, HolderSensorState{Filter: nullSensorReference()}))
		}
	} else if scene.MapBubble == 8 {
		commands = append(commands, primarySensorCommand(shadowWarrens, "ho_invincibility", 24, HolderSensorState{Filter: nullSensorReference()}))
	}
	return annotations, commands, nil
}

func shadowThiefObjective(name string) ([]storySensorCommand, error) {
	phase := int32(0)
	objective := "phase_launchtubes_main.kill_bowl_generic_objective._player_objective"
	switch name {
	case "approach":
	case "warrens", "board":
		phase, objective = 1, "phase_moonthrone_main.ketch_trigger_volume_objective._player_objective"
	case "eye":
		phase, objective = 2, "phase_moonbay_eye.eye_trigger_volume_objective._player_objective"
	case "pretank":
		phase, objective = 3, "phase_moonbay_pretank.bay_trigger_volume_objective._player_objective"
	case "walker":
		phase, objective = 4, "phase_moonbay_tank.kill_tank_generic_objective._player_objective"
	case "chase":
		phase, objective = 5, "phase_moonbay_chase.depot_trigger_volume_objective._player_objective"
	case "taniks":
		phase, objective = 6, "phase_moonbay_boss.kill_bay_generic_objective._player_objective"
	default:
		return nil, fmt.Errorf("unsupported Shadow Thief objective %q", name)
	}
	return []storySensorCommand{
		primarySensorCommand(strikeCommonRegistry, "lifetime", 16, shadowThiefLifetime(phase)),
		primarySensorCommand(shadowMission, objective, 32, PlayerObjectiveState{Phase: 1}),
	}, nil
}

func shadowThiefEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands("shadow-thief", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		return shadowThiefObjective(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Shadow Thief command %s/%s", command.Type, command.Objective)
	}
	name := command.Objective
	if strings.HasPrefix(name, "recover/") {
		return shadowThiefRecoveryCommands(strings.TrimPrefix(name, "recover/"))
	}
	// Source bank81656079 chooses the highest eligible allowed bit. Keep
	// route/transition fallbacks and let its native F58 volumes select locally.
	switch name {
	case "music/intro":
		return []storySensorCommand{primarySequenceCommand(shadowMission, "music_intro", 0)}, nil
	case "music/intro-stop":
		return []storySensorCommand{primarySequenceCommand(shadowMission, "music_intro", SequenceStoppedMarker)}, nil
	case "music/warrens":
		return []storySensorCommand{primarySequenceCommand(shadowMission, "music_cue1", 0, 1|2)}, nil
	case "music/first-taniks":
		return []storySensorCommand{primarySequenceCommand(shadowMission, "music_cue1", 0, 1|4)}, nil
	case "music/ketch":
		return []storySensorCommand{primarySequenceCommand(shadowMission, "music_cue1", 0, 8|32)}, nil
	case "music/final":
		return []storySensorCommand{primarySequenceCommand(shadowMission, "music_cue1", 0, 8|1024)}, nil
	case "music/stop":
		// Inherit the last allowed mask. The secondary event owns the exit
		// Switch and45s delayed Stop, and retains its authored active State.
		return []storySensorCommand{primarySequenceCommand(shadowMission, "music_cue1", SequenceStoppedMarker)}, nil
	}
	if encounter, exists := shadowEncounters[name]; exists {
		commands, err := missionEncounterCommands("shadow-thief", encounter, false)
		if err != nil {
			return nil, err
		}
		for i := range commands {
			if commands[i].Name != "sq_front_right_captain" || snapshot["walkerSupportCleared"] != true {
				continue
			}
			state := commands[i].State.(SquadSensorState)
			state.DesiredMemberCounts = resourcePointer(make([]int16, len(*state.DesiredMemberCounts)))
			commands[i].State = state
		}
		for _, actor := range shadowFixedActors {
			if actor.Encounter != name {
				continue
			}
			fixed, err := shadowThiefFixed(actor, true, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, fixed...)
			commands = append(commands, shadowThiefContinuity(actor, true)...)
		}
		if name == "launch-tubes" {
			for _, door := range shadowThiefDoors[:5] {
				commands = append(commands, shadowThiefDoor(door, true))
			}
		} else if name == "walker" {
			commands = append(commands, shadowThiefDoor("phase_moonbay_pretank.bay_entrance_door_object", true))
		} else if name == "chase" {
			commands = append(commands, shadowThiefDoor("phase_moonbay_tank.bay_exit_door_object", true))
		} else if name == "final" {
			commands = append(commands, shadowThiefDoor("phase_moonbay_chase.depot_entrance_door_object", true))
		}
		return commands, nil
	}
	if name == "warrens-boss" {
		return shadowThiefFixed(shadowFixedActors[0], true, true)
	}
	if name == "lift-open" {
		var commands []storySensorCommand
		for _, object := range []string{"o_teleporter_destination", "o_teleporter_phantom", "o_teleporter_gravlift", "o_teleporter_destination_1", "o_teleporter_destination_2", "o_teleporter_illum"} {
			commands = append(commands, primarySensorCommand(shadowWarrens, object, 4, ObjectInitialState{Enabled: true}))
		}
		return commands, nil
	}
	if strings.HasSuffix(name, "-retreat") || name == "walker-cleared" {
		id := strings.TrimSuffix(name, "-retreat") + "-taniks"
		if name == "walker-cleared" {
			id = "walker"
		}
		for _, actor := range shadowFixedActors {
			if actor.ID == id {
				commands, err := shadowThiefFixed(actor, false, false)
				if err != nil {
					return nil, err
				}
				commands = append(commands, shadowThiefContinuity(actor, false)...)
				if name == "walker-cleared" {
					// Cancel future support allocation after the actual Walker
					// terminal. Retain any surviving Captain's current lifetime.
					commands = append(commands, shadowThiefWalkerSupportRetirement())
				}
				if name == "chase-retreat" {
					// The earned retreat opens the approach door. The distinct
					// boss-room trigger still owns the final actor's summon.
					commands = append(commands, shadowThiefDoor("phase_moonbay_chase.depot_entrance_door_object", true))
				}
				return commands, nil
			}
		}
	}
	if name == "finished" {
		// Retire the terminal actor/continuity and cancel outstanding Walker
		// support demand. Surviving adds keep their current native lifetime.
		actor := shadowFixedActors[len(shadowFixedActors)-1]
		commands, err := shadowThiefFixed(actor, false, false)
		commands = append(commands, shadowThiefContinuity(actor, false)...)
		return append(commands, shadowThiefWalkerSupportRetirement()), err
	}
	return nil, fmt.Errorf("unsupported Shadow Thief encounter %q", name)
}

func shadowThiefWalkerSupportRetirement() storySensorCommand {
	return primarySensorCommand(shadowKetch, "sq_front_right_captain", 1,
		SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0})})
}
