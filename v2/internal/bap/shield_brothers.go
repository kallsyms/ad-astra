package bap

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	shieldMission      uint32 = 0xdb5602f1
	shieldHold         uint32 = 0xeff1b0c8
	shieldDeck         uint32 = 0xce021118
	shieldNarthex      uint32 = 0xfe74a4d7
	shieldHoldDoors    uint32 = 0x02a9932b
	shieldDeckDoors    uint32 = 0xf5e6b957
	shieldNarthexDoors uint32 = 0x74c2d39e
	// Fixed terminal identity is resolved AI initializer+10 (C12 actor+04).
	shieldTankCombatant   uint32 = 0x6d125842
	shieldMeleeCombatant  uint32 = 0x61668c75
	shieldMortarCombatant uint32 = 0x61668c74
)

func shieldBrothersDefinition() activityDefinition {
	return shieldBrothersOrdinaryDefinition(291, 36)
}

func shieldBrothersLevel40Definition() activityDefinition {
	return shieldBrothersOrdinaryDefinition(293, 40)
}

func shieldBrothersOrdinaryDefinition(node int16, level uint8) activityDefinition {
	return shieldBrothersActivityDefinition(node, level, false)
}

func shieldBrothersShotgunQuestDefinition() activityDefinition {
	return shieldBrothersActivityDefinition(292, 42, true)
}

func shieldBrothersActivityDefinition(node int16, level uint8, shotgunQuest bool) activityDefinition {
	spec := shieldBrothersVariantSpec(shotgunQuest)
	if node == 291 {
		spec = shieldBrothersSpec()
	}
	return activityDefinition{
		Kind: "shield-brothers", Catalog: "shield-brothers", WorldCatalog: "dreadnaught_world", Destination: "dreadnaught",
		RespawnRestriction: shieldBrothersRespawnRestrictionPolicy(),
		MissionLevel:       level, StoryProtocol: true, PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Completes: true, Mission: spec.adapter(),
		Global: ActivityGlobalDefinition{ActivityIdentifier: "strike_overlord", BubbleCount: 20, DisabledBubbles: []int{7},
			InitialInsertion: 19 * 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x2e6a6c60, WorldChecksum: 0x3608a83b, InitialVariables: missionObjectiveVariables()},
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"deck": {Scene: checkpointScenePolicy{Index: 88, Registry: strikeCommonRegistry, EntryPhaseIndex: 3}, Phases: []string{"travel"}},
			"hold": {Scene: checkpointScenePolicy{Index: 12 * 8, Registry: strikeCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"tank", "travel"}},
			"narthex": {Scene: checkpointScenePolicy{Index: 10 * 8, Registry: strikeCommonRegistry, EntryPhaseIndex: 5},
				Phases: []string{"arena", "scan", "melee", "intermission_1", "mortar", "intermission_2", "joint"}},
		}, 4*time.Second, shieldBrothersLifetime),
	}
}

func shieldBrothersSpec() authoredStrikeSpec {
	spec := shieldBrothersVariantSpec(false)
	spec.Definition = game.ShieldBrothersDirectorMusicDefinition
	spec.Initialize = shieldBrothersMusicInitialize
	spec.Effects = shieldBrothersMusicEffects
	spec.SceneGlobals = shieldBrothersMusicSceneGlobals
	return spec
}

const shieldBrothersMusicRegistry uint32 = 0xd1edbe7a

var shieldBrothersMusicGlobals = sync.OnceValues(func() (map[StorySensorKey]SensorInitialDefinition, error) {
	scenes, err := loadPackageSceneCatalog("shield-brothers")
	if err != nil {
		return nil, err
	}
	return globalSensorDefinitions(scenes)
})

func shieldBrothersMusicSceneGlobals(scene packageSceneDefinition) (packageSceneDefinition, error) {
	globals, err := shieldBrothersMusicGlobals()
	if err != nil {
		return scene, err
	}
	return sceneWithGlobalDefinitions(scene, globals)
}

func shieldBrothersMusicInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := shieldBrothersInitialize(scene)
	if err != nil {
		return nil, nil, err
	}
	music, err := stoppedMusicInitialCommands(scene, shieldBrothersMusicRegistry, "ms_overlord")
	if err != nil {
		return nil, nil, err
	}
	return annotations, append(commands, music...), nil
}

func shieldBrothersMusicEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "music/") {
		return shieldBrothersEffects(command, state)
	}
	stage := strings.TrimPrefix(command.Objective, "music/")
	stage = strings.TrimPrefix(stage, "restore-")
	// These are individual authored allowed-choice bits, not ordinal phases.
	// Every row has a null native predicate and the same descriptor8127781f;
	// updating its Switch retains the native playing handle. Trigger anchors
	// are reconstructed from footage and earned encounter progression.
	var mask uint32
	switch stage {
	case "intro":
		mask = 1
	case "hold":
		mask = 4
	case "tank":
		mask = 16
	case "tank-defeated":
		mask = 32
	case "arena":
		mask = 256
	case "melee":
		mask = 128
	case "mortar":
		mask = 512
	case "joint":
		mask = 2048
	case "complete":
		mask = 4096
	case "silent":
		mask = 0
	default:
		return nil, fmt.Errorf("unsupported Shield Brothers music stage %s", stage)
	}
	selected, err := primaryMusicCommand(shieldBrothersMusicRegistry, "ms_overlord", mask)
	if err != nil {
		return nil, err
	}
	return []storySensorCommand{selected}, nil
}

func shieldBrothersVariantSpec(shotgunQuest bool) authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "shield-brothers", Definition: game.ShieldBrothersDefinition,
		ResultsPhaseIndex: 6, Initialize: shieldBrothersInitialize, Effects: shieldBrothersEffects,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("shield-brothers", instance, character, class, level)
		},
	}
	if shotgunQuest {
		spec.Definition = game.ShieldBrothersShotgunQuestDefinition
	}
	var effects []string
	for id := range shieldBrothersEncounters {
		effects = append(effects, id)
	}
	sort.Strings(effects)
	for _, route := range []struct {
		id    string
		index int32
	}{{"mausoleum", 152}, {"hold", 96}, {"deck", 88}, {"narthex", 80}} {
		scene := authoredStrikeScene{ID: route.id, Index: route.index, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: strikeCommonRegistry, Name: "players[0]", Family: 12},
		}}
		seen := map[string]bool{}
		for _, effect := range effects {
			encounter := shieldBrothersEncounters[effect]
			if encounter.MapBubble*8 != route.index {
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
		if route.id == "hold" {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "tank", Registry: shieldHold,
					Name: "sq_tank__tank", Family: 2, CombatantHash: shieldTankCombatant},
				authoredStrikeBinding{ID: "hold-entry", Registry: shieldMission,
					Name: "overlord_hold_goto_phase.pf_enter_hold._player_trigger", Family: 29},
				authoredStrikeBinding{ID: "tank-reveal", Registry: shieldMission,
					Name: "overlord_hold_tank_phase.pt_tank", Family: 29})
		} else if route.id == "deck" {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "bridge-entry", Registry: shieldMission,
					Name: "overlord_deck_goto_phase.pf_enter_deck._player_trigger", Family: 29},
				authoredStrikeBinding{ID: "core-approach", Registry: shieldDeck,
					Name: "pt_enter_crux", Family: 29})
		} else if route.id == "narthex" {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "core-entry", Registry: shieldMission,
					Name: "overlord_crux_goto_phase.pf_enter_crux._player_trigger", Family: 29},
				authoredStrikeBinding{ID: "scan", Registry: shieldMission,
					Name: "overlord_crux_boss_phase.pf_interact_boss_placement._object", Family: 4},
				authoredStrikeBinding{ID: "melee", Registry: shieldNarthex,
					Name: "sq_boss_melee__boss_melee", Family: 2, CombatantHash: shieldMeleeCombatant},
				authoredStrikeBinding{ID: "mortar", Registry: shieldNarthex,
					Name: "sq_boss_mortar__boss_mortar", Family: 2, CombatantHash: shieldMortarCombatant})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func shieldBrothersLifetime(phase int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	state.PhaseIndex = phase
	phases := []struct {
		name   string
		bubble int32
	}{{"overlord_hold_goto_phase", 12}, {"overlord_hold_door_phase", 12},
		{"overlord_hold_tank_phase", 12}, {"overlord_deck_goto_phase", 11},
		{"overlord_crux_goto_phase", 10}, {"overlord_crux_boss_phase", 10},
		{"overlord_crux_post_boss_phase", 10}}
	if phase >= 0 && int(phase) < len(phases) {
		state.PhaseHash = authoredPhaseHash(phases[phase].name)
		state.MapBubble = phases[phase].bubble
	}
	return state
}

func shieldBrothersScan(enabled bool) storySensorCommand {
	state := initialFilteredInteraction(StorySensorKey{shieldMission, 33, 32})
	state.Enabled = enabled
	state.Arguments[0].Filter.Field2 = 1
	command := primarySensorCommand(shieldMission, "overlord_crux_boss_phase.pf_interact_boss_placement._object", 4, state)
	command.Restart = true
	return command
}

func shieldBrothersInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{strikeCommonRegistry, shieldMission, shieldHold, shieldDeck, shieldNarthex,
			shieldHoldDoors, shieldDeckDoors, shieldNarthexDoors},
		Lifetime: shieldBrothersLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial("shield-brothers", scene, commands)
	if err != nil {
		return nil, nil, err
	}
	device := func(registry uint32, name string, open bool) {
		target := float32(0)
		if open {
			target = 1
		}
		commands = append(commands, primarySensorCommand(registry, name, 22, DeviceControllerState{Channels: [3]DeviceControllerChannel{
			{Target: target, Revision: 1}, {Target: 1, Revision: 1}, {},
		}}))
	}
	switch scene.MapBubble {
	case 12:
		device(shieldHoldDoors, "bay1_door_device", true)
		device(shieldHoldDoors, "deck_door_device", false)
	case 11:
		device(shieldDeckDoors, "hull_door_device", true)
		device(shieldDeckDoors, "crux_door_device", true)
	case 10:
		device(shieldNarthexDoors, "arena1_door_device", true)
		device(shieldNarthexDoors, "boss1_door_device", true)
		commands = append(commands, shieldBrothersScan(false),
			primarySensorCommand(shieldMission, "overlord_crux_boss_phase.pf_interact_boss_placement._object_filter", 33,
				ObjectFilterState{Predicates: []ObjectFilterPredicate{PlayerFilterPredicate{}}}))
		for _, brother := range []struct {
			name  string
			actor int16
		}{{"melee", 14}, {"mortar", 12}} {
			commands = append(commands,
				primarySensorCommand(shieldNarthex, "sq_boss_"+brother.name+"__boss_"+brother.name, 2, ActorSensorState{}),
				primarySensorCommand(shieldNarthex, "of_"+brother.name+"_safeguard", 33,
					ObjectFilterState{Predicates: []ObjectFilterPredicate{ActorFilterPredicate{Actor: SensorReference{shieldNarthex, 2, brother.actor}}}}),
				primarySensorCommand(shieldNarthex, "ho_"+brother.name+"_safeguard", 24, HolderSensorState{Filter: nullSensorReference()}))
		}
		commands = append(commands,
			primarySensorCommand(shieldNarthex, "of_ultra_health", 33, ObjectFilterState{Predicates: []ObjectFilterPredicate{
				ActorFilterPredicate{Actor: SensorReference{shieldNarthex, 2, 14}},
				ActorFilterPredicate{Actor: SensorReference{shieldNarthex, 2, 12}},
			}}),
			shieldBrothersUltraHealth(false))
	}
	return annotations, commands, nil
}

func shieldBrothersEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands("shield-brothers", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return shieldBrothersObjectiveState(command.Objective, state)
	case "encounter.activate":
		return shieldBrothersPopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Shield Brothers projection %s/%s", command.Type, command.Objective)
	}
}

func shieldBrothersObjective(id string) ([]storySensorCommand, error) {
	return shieldBrothersObjectiveState(id, nil)
}

func shieldBrothersObjectiveState(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	objectives := []struct {
		id, name string
		phase    int32
		point    int16
		bubble   int32
		position [3]float32
	}{
		{"approach", "overlord_hold_goto_phase.pf_enter_hold._player_objective", 0, 54, 12, [3]float32{34.86347, 154.78024, 14.339304}},
		{"hold", "overlord_hold_door_phase.pf_hold_door._player_objective", 1, 60, 12, [3]float32{-7.569473, 10.680721, 18.021105}},
		{"tank", "overlord_hold_tank_phase.pf_destroy_tank._player_objective", 2, 39, 12, [3]float32{-8.193384, 9.790437, 18.165499}},
		{"deck", "overlord_deck_goto_phase.pf_enter_deck._player_objective", 3, 55, 12, [3]float32{86.931625, 88.04994, 33.258575}},
		{"arena", "overlord_crux_goto_phase.pf_enter_crux._player_objective", 4, 66, 11, [3]float32{-279.6622, 232.14926, 19.884249}},
		{"scan", "overlord_crux_boss_phase.pf_interact_boss_objective._player_objective", 5, 38, 10, [3]float32{-261.25052, 239.96709, 21.543955}},
		{"brothers", "overlord_crux_boss_phase.pf_kill_bosses._player_objective", 5, 35, 10, [3]float32{-283.86258, 246.43631, 22.227829}},
	}
	var commands []storySensorCommand
	found := false
	for _, objective := range objectives {
		state := initialPlayerObjectiveState()
		if id == objective.id {
			found = true
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1,
				Source: nullSensorReference(), Target: SensorReference{shieldMission, 44, objective.point},
				MapBubble: objective.bubble, Position: objective.position})
			life := shieldBrothersLifetime(objective.phase)
			// The retail shield skull persists after the tank through both
			// ship travel slices. Keep the owned map while each next objective
			// retains its original waypoint and all independent spawn fields.
			if id == "deck" && snapshot["scene"] == "hold" && snapshot["tankComplete"] == true {
				life.MapBubble = 12
			} else if id == "arena" && snapshot["scene"] == "deck" && snapshot["tankComplete"] == true {
				life.MapBubble = 11
			}
			commands = append(commands, primarySensorCommand(strikeCommonRegistry, "lifetime", 16, life))
		}
		commands = append(commands, primarySensorCommand(shieldMission, objective.name, 32, state))
	}
	if !found {
		return nil, fmt.Errorf("unknown Shield Brothers objective %q", id)
	}
	return commands, nil
}
