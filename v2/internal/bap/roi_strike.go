package bap

import (
	"fmt"
	"sort"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	roiStrikeCatalog        = "orbis56578_roi_wretched-eye"
	roiStrikeMission uint32 = 0xf58ad78e
	roiStrikeCommon  uint32 = 0x4786c0e0
	roiStrikeBridge  uint32 = 0xf5babc9e
	roiStrikeBunker  uint32 = 0xf71dac2a
	roiStrikeSilos   uint32 = 0xfa12681a
	roiStrikeChest   uint32 = 0x527cbe00
)

var roiWretchedEyeSelection = DirectorSelection{ActivityHash: 3101766066, ActivityType: 4110605575}

// The ordinary node is reconstructed from installed controllers and retail
// guides; its physical Orbis validation is pending. It is independent of the
// remastered strikes and higher-rank aliases. This policy does not grant a
// character the expansion entitlement or its prerequisite quest completion.
func roiStrikeActivityDefinitions() map[DirectorSelection]activityDefinition {
	return map[DirectorSelection]activityDefinition{roiWretchedEyeSelection: roiWretchedEyeDefinition()}
}

// Ordinary Wretched Eye requires the same current account permission published
// in the native investment profile. World sockets use their owning main session.
func (s *Session) activityPermission(selection DirectorSelection) bool {
	if selection != roiWretchedEyeSelection {
		return true
	}
	main := s.associatedMain()
	if main == nil || main.authenticatedAccountID == "" {
		return false
	}
	allowed := main.privateMultiplayerValue(time.Now())
	return allowed != nil && *allowed
}

func roiStrikeMatchmakingAllowed(selection DirectorSelection, definition activityDefinition) bool {
	// Installed80a63a73 ordinary node426, descriptor0x260b0, is the
	// source-qualified strike_oath entry. Other difficulty/quest rows retain
	// their own launch policies and are not admitted by the shared PS3 table.
	return selection == roiWretchedEyeSelection && definition.Build == bapwire.ClientBuildOrbis56578 &&
		definition.Global.ActivityIndex == 426 && definition.Scenario == "strike_oath" &&
		definition.EntryUnknown48 == 0xb9d966e7
}

func roiWretchedEyeDefinition() activityDefinition {
	spec := roiStrikeSpec()
	return activityDefinition{
		Build: bapwire.ClientBuildOrbis56578, Scenario: "strike_oath",
		Kind: "wretched-eye", Catalog: roiStrikeCatalog, Destination: "plaguelands",
		StoryProtocol: true, Completes: true, MissionLevel: 38,
		// Installed80a63a73 node426 descriptor0x260b0+0xa4. Independent
		// story/social/cinematic/patrol rows qualify this native field alignment.
		EntryUnknown48:             0xb9d966e7,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Adapter: roiStrikeAdapter(spec),
		Global: ActivityGlobalDefinition{
			ActivityIndex: 426, ActivityIdentifier: "strike_oath", BubbleCount: 25,
			InitialInsertion: 3 * 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x3c49f5d2, WorldChecksum: 0x6f6109d6,
			InitialVariables: missionObjectiveVariables(),
		},
		Checkpoints: spec.checkpointPolicy(roiWretchedEyeSelection, map[string]checkpointEncounter{
			"bridge": {Scene: checkpointScenePolicy{Index: 24, Registry: roiStrikeCommon, EntryPhaseIndex: 0}, Phases: []string{"approach"}},
			"bunker": {Scene: checkpointScenePolicy{Index: 32, Registry: roiStrikeCommon, EntryPhaseIndex: 1}, Phases: []string{"bunker-nodes", "midboss", "travel-silos"}},
			"silos":  {Scene: checkpointScenePolicy{Index: 128, Registry: roiStrikeCommon, EntryPhaseIndex: 4}, Phases: []string{"silo-nodes", "boss-room", "scan", "kovik"}},
		}, 4*time.Second, roiStrikeLifetime),
		RespawnRestriction: strikeRespawnRestrictionPolicy(func(view missionRespawnRestrictionContext) (int32, bool) {
			return 128, view.SceneIndex == 128 && strikeRestrictionPhase(view.State, "kovik")
		}),
	}
}

func roiStrikeSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: roiStrikeCatalog, Definition: game.WretchedEyeDefinition,
		ResultsPhaseIndex: 7, Initialize: roiStrikeInitialize, Effects: roiStrikeEffects,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			// Disclosed shared world-gear preservation fallback. Skeleton Key
			// consumption and the Hoard's exclusive pool are separate policy.
			return investment.OrdinaryStrikeRewards("wretched-eye", instance, character, class, level)
		},
	}
	for _, route := range []struct {
		name  string
		index int32
	}{{"bridge", 24}, {"bunker", 32}, {"silos", 128}} {
		scene := authoredStrikeScene{ID: route.name, Index: route.index,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: roiStrikeCommon, Name: "players[0]", Family: 12}}}
		seen := map[string]bool{}
		var names []string
		for name := range roiStrikeEncounters {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			encounter := roiStrikeEncounters[name]
			if encounter.MapBubble*8 != route.index {
				continue
			}
			for _, group := range encounter.Groups {
				if !seen[group.Name] {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name,
						Registry: encounter.Registry, Name: group.Name, Family: 1})
					seen[group.Name] = true
				}
			}
		}
		for _, node := range roiStrikeNodes {
			if node.Scene == route.name {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "node-" + node.Letter,
					Registry: node.Registry, Name: node.Name, Family: 4})
			}
		}
		if route.name == "bunker" {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "midboss", Registry: roiStrikeBunker,
				Name: "sq_oath_midboss__captain", Family: 2, CombatantHash: 0x387b8c7d})
		} else if route.name == "silos" {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "boss-room", Registry: roiStrikeMission, Name: "phase_gotoboss.pm_bossroom", Family: 28},
				authoredStrikeBinding{ID: "ogre-scan", Registry: roiStrikeSilos, Name: "o_scanogre", Family: 4},
				authoredStrikeBinding{ID: "kovik", Registry: roiStrikeSilos, Name: "sq_oath_boss__korvik", Family: 2, CombatantHash: 0xc3cffdaf},
				authoredStrikeBinding{ID: "ogre", Registry: roiStrikeSilos, Name: "sq_oath_boss_1__blind_ogre", Family: 2, CombatantHash: 0xe65598e4})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func roiStrikeLifetime(phase int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	state.PhaseIndex = phase
	phases := []struct {
		name     string
		mapIndex int32
	}{
		{"phase_gotobunker", 3}, {"phase_hubbunker", 4}, {"phase_midboss", 4},
		{"phase_gotosilo", 4}, {"phase_hubsilo", 16}, {"phase_gotoboss", 16},
		{"phase_boss", 16}, {"phase_outro", 16},
	}
	if phase >= 0 && int(phase) < len(phases) {
		state.MapBubble = phases[phase].mapIndex
		state.PhaseHash = authoredPhaseHash(phases[phase].name)
	}
	return state
}

func roiStrikeInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{roiStrikeMission, roiStrikeCommon, roiStrikeBridge, roiStrikeBunker, roiStrikeSilos, roiStrikeChest},
		Lifetime:   roiStrikeLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, sensor := range scene.Sensors {
		key, err := sensor.sensorKey()
		if err != nil {
			return nil, nil, err
		}
		switch key.Key {
		case roiStrikeBunker:
			if sensor.Variant == 22 {
				commands = append(commands, primarySensorCommand(key.Key, sensor.Name, 22, roiStrikeInitialDoor()))
			}
		case roiStrikeSilos:
			switch sensor.Variant {
			case 22:
				commands = append(commands, primarySensorCommand(key.Key, sensor.Name, 22, roiStrikeInitialDoor()))
			case 24:
				commands = append(commands, primarySensorCommand(key.Key, sensor.Name, 24, HolderSensorState{Filter: nullSensorReference()}))
			case 37:
				commands = append(commands, primarySensorCommand(key.Key, sensor.Name, 37, PassengerSensorState{Actor: nullSensorReference()}))
			}
		}
	}
	return annotations, commands, nil
}

func roiStrikeEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "objective.activate" {
		return roiStrikeObjective(command.Objective, state)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Wretched Eye effect %s/%s", command.Type, command.Objective)
	}
	if encounter, found := roiStrikeEncounters[command.Objective]; found {
		return roiStrikeEncounterCommands(encounter, state, false)
	}
	switch command.Objective {
	case "rearm-bunker-nodes":
		return roiStrikeRearmNodes("bunker", state), nil
	case "rearm-silo-nodes":
		return roiStrikeRearmNodes("silos", state), nil
	case "restore-bunker":
		return roiStrikeRestoreBunker(state)
	case "bunker-inside":
		commands, err := roiStrikeRestoreBunker(state)
		if err != nil {
			return nil, err
		}
		for _, name := range []string{"bunker-inside-population", "bunker-left", "bunker-right"} {
			inside, err := roiStrikeEncounterCommands(roiStrikeEncounters[name], state, false)
			if err != nil {
				return nil, err
			}
			commands = append(commands, inside...)
		}
		return commands, nil
	case "midboss":
		commands, err := roiStrikeFixedActor(roiStrikeCaptain, true, true)
		if err != nil {
			return nil, err
		}
		adds, err := roiStrikeEncounterCommands(roiStrikeEncounters["midboss-support"], state, false)
		return append(commands, adds...), err
	case "restore-silos":
		return roiStrikeRestoreSilos(state)
	case "arm-scan":
		commands, err := roiStrikeFixedActor(roiStrikeOgre, true, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, roiStrikeOgreInvulnerability(true)...)
		commands = append(commands,
			primarySensorCommand(roiStrikeSilos, "o_chains", 4, ObjectInitialState{Enabled: true}),
			primarySensorCommand(roiStrikeSilos, "phogoth_chains_seat", 37, PassengerSensorState{Actor: SensorReference{roiStrikeSilos, 2, 74}}),
			primarySensorCommand(roiStrikeSilos, "o_scanogre", 4, initialIntrinsicInteraction(true)))
		return commands, nil
	case "boss":
		commands, err := roiStrikeFixedActor(roiStrikeKovik, true, true)
		commands = append(commands,
			primarySensorCommand(roiStrikeSilos, "o_scanogre", 4, initialIntrinsicInteraction(false)),
			primarySensorCommand(roiStrikeSilos, "phogoth_chains_seat", 37, PassengerSensorState{Actor: nullSensorReference()}),
			primarySensorCommand(roiStrikeSilos, "o_chains", 4, ObjectInitialState{}))
		return commands, err
	case "boss-route-2", "boss-route-3", "boss-route-4":
		row := int32(command.Objective[len(command.Objective)-1] - '1')
		return roiStrikeActorRoute(roiStrikeKovik, row+1, row), nil
	case "ogre-enrage":
		// Both native Ogre selectors retain the boss melee area. Speed and
		// animation changes still require a native comparison of these rows.
		return roiStrikeActorRoute(roiStrikeOgre, 10, 9), nil
	case "finished":
		var commands []storySensorCommand
		for _, name := range []string{"boss-wave-1", "boss-wave-2", "boss-wave-3", "boss-guards"} {
			batch, err := roiStrikeEncounterCommands(roiStrikeEncounters[name], state, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		commands = append(commands, primarySensorCommand(roiStrikeSilos, "sq_oath_boss_1__blind_ogre", 2, ActorSensorState{}))
		commands = append(commands, roiStrikeOgreInvulnerability(false)...)
		return commands, nil
	case "hoard":
		return []storySensorCommand{primarySensorCommand(roiStrikeChest, "o_boss_chest", 4,
			ObjectInitialState{Enabled: state["completed"] == true && state["hoardCollected"] != true})}, nil
	default:
		return nil, fmt.Errorf("unsupported Wretched Eye encounter %s", command.Objective)
	}
}
