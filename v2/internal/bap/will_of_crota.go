package bap

import (
	"fmt"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	willScenario    uint32 = 0x7edbc161
	willTerrestrial uint32 = 0x5485bb38
	willJovian      uint32 = 0x74d68dd5
	willGhostToken  uint32 = 0xaf65bc8d
	// Both fixed incarnations use entity80cc0797's specialized80801333 name.
	willOmnigulCombatant uint32 = 0xf0d8471a
)

func willOfCrotaDefinition() activityDefinition {
	return willOfCrotaDefinitionFor(300, 16)
}

func willOfCrotaDefinitionFor(node int16, level uint8) activityDefinition {
	spec := willOfCrotaSpec()
	return activityDefinition{
		Kind: "will-of-crota", Catalog: "will-of-crota", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		RespawnRestriction: willOfCrotaRespawnRestrictionPolicy(),
		MissionLevel:       level, Adapter: willOfCrotaRecoveryAdapter(spec.adapter()), StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Checkpoints: spec.checkpointPolicy(installedStrikeActivities[node].Selection, map[string]checkpointEncounter{
			"terrestrial": {Scene: checkpointScenePolicy{Index: 72, Registry: willTerrestrial, EntryPhaseIndex: 1}, Phases: []string{"indoor", "outdoor", "reach_jovian"}},
			"jovian":      {Scene: checkpointScenePolicy{Index: 80, Registry: willJovian, EntryPhaseIndex: 3}, Phases: []string{"jovian_door", "pursuit", "omnigul"}},
		}, 4*time.Second, willOfCrotaLifetime),
		Global: ActivityGlobalDefinition{
			BubbleCount: 22, InitialInsertion: 88, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x4c435710, WorldChecksum: 0xe354f1ea, InitialVariables: missionObjectiveVariables(),
		},
	}
}

func willOfCrotaLifetime(phase int32) ActivityLifetimeState {
	state := initialActivityLifetimeState(ActivityLifetimePlaying)
	state.PhaseIndex, state.PhaseHash = phase, authoredNameHash(fmt.Sprintf("phase%02d", phase))
	state.MapBubble = 11
	if phase == 1 || phase == 2 {
		state.MapBubble = 9
	} else if phase >= 3 {
		state.MapBubble = 10
	}
	return state
}

var willOfCrotaGlobals = sync.OnceValues(func() (map[StorySensorKey]SensorInitialDefinition, error) {
	scenes, err := loadPackageSceneCatalog("will-of-crota")
	if err != nil {
		return nil, err
	}
	return globalSensorDefinitions(scenes)
})

func willOfCrotaSceneGlobals(scene packageSceneDefinition) (packageSceneDefinition, error) {
	globals, err := willOfCrotaGlobals()
	if err != nil {
		return scene, err
	}
	return sceneWithGlobalDefinitions(scene, globals)
}

func willOfCrotaSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "will-of-crota", Definition: game.WillOfCrotaDefinition,
		ResultsPhaseIndex: 7, Effects: willOfCrotaEffects, Initialize: willOfCrotaInitial, SceneGlobals: willOfCrotaSceneGlobals,
		CompletionRewards: func(instance, character, class string, level int) ([]uint16, error) {
			return investment.OrdinaryStrikeRewards("will-of-crota", instance, character, class, level)
		},
	}
	for mapIndex := int32(0); mapIndex < 22; mapIndex++ {
		id := fmt.Sprintf("route-%d", mapIndex)
		if mapIndex == 9 {
			id = "terrestrial"
		} else if mapIndex == 10 {
			id = "jovian"
		}
		scene := authoredStrikeScene{ID: id, Index: mapIndex * 8, Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		seen := map[string]bool{}
		for _, encounter := range willOfCrotaPopulations {
			for _, squad := range encounter {
				if squad.MapBubble != mapIndex || seen[squad.Name] {
					continue
				}
				seen[squad.Name] = true
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: squad.Name, Registry: squad.Registry, Name: squad.Name, Family: 1})
			}
		}
		if mapIndex == 10 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "jovian_ghost", Registry: willJovian, Name: "pf_strike_ghost02._object", Family: 4, InteractionToken: willGhostToken},
				authoredStrikeBinding{ID: "omnigul_reveal", Registry: willJovian, Name: "pt_spawn_boss_init", Family: 29},
				authoredStrikeBinding{ID: "hillside", Registry: willJovian, Name: "pt_hill01", Family: 29},
				authoredStrikeBinding{ID: "final_hillside", Registry: willJovian, Name: "pt_final_hillside", Family: 29},
				authoredStrikeBinding{ID: "final_chamber", Registry: willJovian, Name: "pt_boss_fight", Family: 29},
				authoredStrikeBinding{ID: "omnigul_intro", Registry: willJovian, Name: "sq_bossbattle_boss01__wizard01", Family: 2, CombatantHash: willOmnigulCombatant, RequireDeathWitness: true},
				authoredStrikeBinding{ID: "omnigul_final", Registry: willJovian, Name: "sq_finalboss__boss", Family: 2, CombatantHash: willOmnigulCombatant, RequireDeathWitness: true, TrackActorAvailability: true},
			)
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func willOfCrotaInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, willScenario, willTerrestrial, willJovian},
		Lifetime:   willOfCrotaLifetime(0), EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	commands, err = ordinaryStrikePresentationInitial("will-of-crota", scene, commands)
	if err != nil {
		return nil, nil, err
	}
	music, err := stoppedSequenceInitialCommands(scene, 0x63a7c9c8, "music_cue1", "music_cue2", "music_cue3")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	if scene.MapBubble == 9 {
		commands = append(commands, willOfCrotaDoorInitial(willTerrestrial, "o_basement_door01", false), willOfCrotaDoorInitial(willScenario, "phase02.o_auto_door02", false))
		for _, name := range []string{"o_fallen_laser01", "o_fallen_laser02", "o_fallen_laser03", "o_fallen_blockinggrid01", "o_fallen_blockinggrid02"} {
			commands = append(commands, willObject(willTerrestrial, name, true))
		}
	} else if scene.MapBubble == 10 {
		filter, err := scene.sensorNamed(fmt.Sprintf("%08x", willJovian), "pf_strike_ghost02._object_filter", 33)
		if err != nil {
			return nil, nil, err
		}
		key, err := filter.sensorKey()
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: willJovian, Name: filter.Name, Family: 33, State: interactionTokenFilter(willGhostToken)},
			storySensorCommand{Role: 1, Registry: willJovian, Name: "pf_strike_ghost02._object", Family: 4, State: initialFilteredInteraction(key)},
			willOfCrotaDoorInitial(willScenario, "o_dome_hive_gate01", false),
		)
		for _, name := range []string{"o_arena_door01", "o_arena_door02"} {
			commands = append(commands, willOfCrotaDoorInitial(willScenario, name, true))
		}
	}
	return annotations, commands, nil
}

func willObject(registry uint32, name string, enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4, State: ObjectInitialState{Enabled: enabled}}
}

func willOfCrotaDoorInitial(registry uint32, name string, open bool) storySensorCommand {
	fields := &ObjectArgumentFields{Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1}
	if open {
		fields.Channel2Target = 1
	}
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
		State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: fields}}}}
}

// All five selected door placements instantiate80ccb1dc. Channel2 target
// follows its shared device family; visible motion is a native trial gate.
// Retained revisions advance on reversals, including checkpoint retries.
func willOfCrotaDoor(registry uint32, name string, open bool) storySensorCommand {
	return objectDeviceMotion(registry, name, open)
}

func willOfCrotaEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" && command.Objective == "music-stop" {
		return willOfCrotaMusicStops(), nil
	}
	if command.Type == "encounter.activate" && command.Objective == "recover-final" {
		return []storySensorCommand{willOmnigulActor(true, true)}, nil
	}
	commands, err := willOfCrotaGameplayEffects(command, state)
	if err != nil {
		return nil, err
	}
	return append(commands, willOfCrotaMusicState(state)...), nil
}

// These authored playing bits are event reconstructions from the full-source
// review. Native playlists, transition rules and release delays stay client-owned.
func willOfCrotaMusicState(state map[string]any) []storySensorCommand {
	scene, _ := state["scene"].(string)
	if scene == "" {
		return nil
	}
	active := ""
	mask := uint32(2)
	interrupted := state["interrupted"] == true
	if interrupted {
		index := int32(-1)
		if scene == "terrestrial" {
			index = 72
		} else if scene == "jovian" {
			index = 80
		}
		// A current cancellable proposal still owns its playing occurrence,
		// including old commands first projected after that proposal arrived.
		interrupted = !authoredStrikePendingCohortCheckpoint(state, resolvedStrikeScene{
			authoredStrikeScene: authoredStrikeScene{ID: scene, Index: index},
		})
	}
	if state["completed"] != true && !interrupted {
		if scene == "terrestrial" {
			switch state["phase"] {
			case "indoor":
				active = "music_cue3"
			case "outdoor":
				active = "music_cue1"
			}
		} else if scene == "jovian" && state["phase"] == "omnigul" {
			active, mask = "music_cue2", 4
		}
	}
	var commands []storySensorCommand
	// Stop inactive controllers first: their secondary events also update the
	// shared music-active State. Cue3's secondary sets it active, so cleanup
	// orders the other source-backed resets after cue3.
	for _, name := range []string{"music_cue3", "music_cue1", "music_cue2"} {
		if name != active {
			commands = append(commands, stopSequenceCommand(0x63a7c9c8, name))
		}
	}
	if active != "" {
		commands = append(commands, primarySequenceCommand(0x63a7c9c8, active, 0, mask))
	}
	return commands
}

func willOfCrotaMusicStops() []storySensorCommand {
	var commands []storySensorCommand
	// Cue3's secondary sets the shared State active; the other two reset it.
	for _, name := range []string{"music_cue3", "music_cue1", "music_cue2"} {
		commands = append(commands, stopSequenceCommand(0x63a7c9c8, name))
	}
	return commands
}

func willOfCrotaGameplayEffects(command game.Command, _ map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := ordinaryStrikePresentationCommands("will-of-crota", command.Type+"/"+command.Objective); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		return willOfCrotaObjective(command.Objective)
	}
	if command.Type == "encounter.activate" {
		if command.Objective == "music-state" {
			return nil, nil
		}
		return willOfCrotaEncounter(command.Objective)
	}
	if command.Type != "objective.complete" {
		return nil, fmt.Errorf("unsupported Will of Crota effect %s/%s", command.Type, command.Objective)
	}
	var commands []storySensorCommand
	switch command.Objective {
	case "terrestrial":
		for _, name := range []string{"o_fallen_laser01", "o_fallen_laser02", "o_fallen_laser03", "o_fallen_blockinggrid01", "o_fallen_blockinggrid02"} {
			commands = append(commands, willObject(willTerrestrial, name, false))
		}
	case "fallen":
		commands = append(commands, willOfCrotaDoor(willScenario, "phase02.o_auto_door02", true), willOfCrotaDoor(willTerrestrial, "o_basement_door01", true))
	case "jovian":
		commands = append(commands, willOfCrotaDoor(willScenario, "o_dome_hive_gate01", true), willObject(willJovian, "pf_strike_ghost02._object", false))
	case "pursuit":
		commands = append(commands, willOmnigulActor(false, false))
		thralls, err := willHillsideThrallCommands(false)
		if err != nil {
			return nil, err
		}
		commands = append(commands, thralls...)
	case "pursuit_thralls":
		return willHillsideThrallCommands(false)
	case "omnigul":
		commands = append(commands, willOmnigulActor(true, false))
	default:
		return nil, fmt.Errorf("unknown Will of Crota completion %q", command.Objective)
	}
	return commands, nil
}

func willOfCrotaObjective(name string) ([]storySensorCommand, error) {
	type objectiveDefinition struct {
		phase int32
		name  string
	}
	objectives := map[string]objectiveDefinition{
		"track":       {0, "phase00.obj_r1_s2_strike2_phase00_m1._player_objective"},
		"terrestrial": {1, "phase01.obj_r1_s2_strike2_phase01_m1._player_objective"},
		"fallen":      {2, "phase02.obj_r1_s2_strike2_phase02_m1._player_objective"},
		"jovian":      {3, "phase03.obj_r1_s2_strike2_phase03_m1._player_objective"},
		"pursuit":     {4, "phase04.obj_r1_s2_strike2_phase04_m1._player_objective"},
		"omnigul":     {6, "phase06.obj_r1_s2_strike2_phase05_m2._player_objective"},
	}
	selected, ok := objectives[name]
	if !ok {
		return nil, fmt.Errorf("unknown Will of Crota objective %q", name)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: willOfCrotaLifetime(selected.phase)}}
	if name == "jovian" || name == "pursuit" {
		tokens := []uint32{}
		if name == "jovian" {
			tokens = append(tokens, willGhostToken)
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens})
	}
	// Stable authored order keeps command publication deterministic.
	for _, id := range []string{"track", "terrestrial", "fallen", "jovian", "pursuit", "omnigul"} {
		state := initialPlayerObjectiveState()
		if id == name {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(willOfCrotaWaypoint(id))
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: willScenario, Name: objectives[id].name, Family: 32, State: state})
	}
	return commands, nil
}

// The paired scoped-resource/activity-point arrays in config80cc3d31 supply
// these references and transforms. They are HUD targets, not safe landings.
func willOfCrotaWaypoint(objective string) ObjectiveWaypoint {
	point := ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(), MapBubble: 10,
		Target: SensorReference{willScenario, 44, 70}, Position: [3]float32{-798, -411.99997, 75.700005}}
	switch objective {
	case "track":
		point.Kind, point.MapBubble, point.Target.Index = 1, 11, 53
		point.Position = [3]float32{-644, -121.4, 44.9}
	case "terrestrial":
		point.MapBubble, point.Target.Index = 9, 82
		point.Position = [3]float32{-632.9759, -336.0402, 82.79998}
	case "fallen":
		point.MapBubble, point.Target.Index = 9, 64
		point.Position = [3]float32{-655.6547, -352.5389, 79.72332}
	case "jovian":
		point.Target.Index = 52
		point.Position = [3]float32{-798.7884, -395.31653, 61.47635}
	case "pursuit":
		point.Kind, point.Target.Index = 1, 47
		point.Position = [3]float32{-708.64343, -433.9137, 69.35283}
	}
	return point
}
