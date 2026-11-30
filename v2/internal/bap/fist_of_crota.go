package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	fistCrotaMission      uint32 = 0x9b9740c7
	fistCrotaBlast        uint32 = 0xb94fb2d7
	fistCrotaRefinery     uint32 = 0x478ee338
	fistCrotaGrotto       uint32 = 0x02136f70
	fistCrotaPresentation uint32 = 0xda7309d3
)

var fistOfCrotaSelection = DirectorSelection{ActivityHash: 0xcf0e39ac, ActivityType: directorActivityTypeStory}

func fistOfCrotaLifetime(index int32) ActivityLifetimeState {
	lifetime := initialActivityLifetimeState(ActivityLifetimePlaying)
	lifetime.PhaseIndex = index
	lifetime.PhaseHash = 0x9dbc1a85 // Exact installed goto_bonzo_phase00 row.
	lifetime.MapBubble = 11
	if index == 1 {
		lifetime.PhaseHash = 0xd6756861 // Exact installed kill_bonzo_phase01 row.
		lifetime.MapBubble = 15
	}
	return lifetime
}

func fistOfCrotaDefinition() activityDefinition {
	spec := fistOfCrotaSpec()
	adapter := spec.adapter()
	adapter.Input = fistOfCrotaRitualInput(adapter.Input)
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: fistCrotaMission, ObjectiveName: "goto_bonzo_phase00.pf_goto_grotto._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 16, Hash: 0x2ea8fb98},
		InitialPhaseHash: 0x9dbc1a85, PlayablePhaseIndex: 0, PlayablePhaseHash: 0x9dbc1a85,
	}
	definition := activityDefinition{
		RespawnRestriction: earthMoonRespawnRestriction("fist-of-crota"),
		Kind:               "fist-of-crota", Catalog: "fist-of-crota", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		MissionLevel: 10, StoryProtocol: true, Completes: true, Adapter: adapter,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true, RewardItems: []uint16{},
		Global: ActivityGlobalDefinition{
			ActivityIndex: 204, ActivityIdentifier: "quest_bonzo_dlc01", BubbleCount: 22,
			PrimaryChecksum: 0x4db96993, WorldChecksum: 0xe354f1ea,
			// Guide entry is Blast. Its resident default player group is an
			// explicit reconstruction; no original204 startup capture is retained.
			InitialInsertion: 16, InitialSpawnHash: 0x2ea8fb98, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(fistOfCrotaSelection, map[string]checkpointEncounter{
		"grotto": {Scene: checkpointScenePolicy{Index: 120, Registry: storyCommonRegistry, EntryPhaseIndex: 1,
			SpawnGroupName: 0xc9ca884f}, Phases: []string{"approach", "boss"}},
	}, 4*time.Second, fistOfCrotaLifetime)
	return definition
}

func fistOfCrotaSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "fist-of-crota", Definition: game.FistOfCrotaDefinition,
		ResultsPhaseIndex: 1, Initialize: fistOfCrotaInitialize, Effects: fistOfCrotaEffects}
	for mapBubble := int32(0); mapBubble < 22; mapBubble++ {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 2:
			id = "blast"
		case 19:
			id = "refinery"
		case 15:
			id = "grotto"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		for _, actor := range fistOfCrotaFixedActors {
			if actor.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Name, Family: 2, CombatantHash: actor.Combatant})
			}
		}
		seen := map[string]bool{}
		for _, encounter := range fistOfCrotaEncounters {
			if encounter.MapBubble != mapBubble {
				continue
			}
			for _, group := range encounter.Groups {
				if !seen[group.Name] {
					seen[group.Name] = true
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name,
						Registry: encounter.Registry, Name: group.Name, Family: 1})
				}
			}
		}
		if mapBubble == 15 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "boss_approach", Registry: fistCrotaGrotto,
				Name: "pt_intro", Family: 29})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func fistOfCrotaTrigger(enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: fistCrotaGrotto, Name: "pt_intro", Family: 29,
		State: TriggerInitialState{Enabled: enabled}}
}

func fistOfCrotaGrounded(enabled bool) storySensorCommand {
	filter := nullSensorReference()
	if enabled {
		filter = SensorReference{fistCrotaGrotto, 33, 46}
	}
	return storySensorCommand{Role: 1, Registry: fistCrotaGrotto, Name: "ho_grounded", Family: 24,
		State: HolderSensorState{Filter: filter}}
}

func fistOfCrotaInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := fistOfCrotaLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, fistCrotaMission, fistCrotaBlast, fistCrotaRefinery, fistCrotaGrotto, 0xda7309d3},
		Lifetime:   life,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, actor := range fistOfCrotaFixedActors {
		if actor.Map == scene.MapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: actor.Registry, Name: actor.Name,
				Family: 2, State: ActorSensorState{}})
		}
	}
	if scene.MapBubble == 2 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: fistCrotaBlast, Name: "ho_invulnerable",
			Family: 24, State: HolderSensorState{Filter: nullSensorReference()}})
	} else if scene.MapBubble == 19 {
		commands = append(commands, storySensorCommand{Role: 1, Registry: fistCrotaRefinery,
			Name: "ritual_spawn_of_crota_prefab._player_monitor", Family: 28,
			State: PlayerMonitorState{Filter: nullSensorReference()}})
	} else if scene.MapBubble == 15 {
		commands = append(commands, fistOfCrotaGrounded(false), fistOfCrotaTrigger(false),
			storySensorCommand{Role: 1, Registry: fistCrotaGrotto, Name: "of_grounded", Family: 33,
				State: ObjectFilterState{Predicates: []ObjectFilterPredicate{PlayerFilterPredicate{}}}})
	}
	return annotations, commands, nil
}

func fistOfCrotaObjective(id string) ([]storySensorCommand, error) {
	phase, active := int32(0), "goto_bonzo_phase00.pf_goto_grotto._player_objective"
	point, bubble, position := int16(14), int32(11), [3]float32{-12.689697, -63.897827, -15.823289}
	if id == "approach" || id == "fight" {
		phase, point, bubble, position = 1, 18, 15, [3]float32{-12.771683, -65.569656, -12.616791}
		active = "kill_bonzo_phase01.po_approach"
		if id == "fight" {
			active = "kill_bonzo_phase01.po_fight"
		}
	} else if id != "grotto" {
		return nil, fmt.Errorf("unknown Fist objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: fistOfCrotaLifetime(phase)}}
	for _, name := range []string{"goto_bonzo_phase00.pf_goto_grotto._player_objective", "kill_bonzo_phase01.po_approach", "kill_bonzo_phase01.po_fight"} {
		state := initialPlayerObjectiveState()
		if name == active {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{fistCrotaMission, 44, point}, MapBubble: bubble, Position: position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: fistCrotaMission, Name: name, Family: 32, State: state})
	}
	// No server-owned interaction is required by the guide. The dropped sword
	// uses its native weapon pickup components, not a Ghost deployment token.
	tokens := []uint32{}
	return append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}), nil
}

func fistOfCrotaEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" {
		switch command.Objective {
		case "music/intro":
			return []storySensorCommand{primarySequenceCommand(fistCrotaPresentation, "seq_music_intro", 0, 1)}, nil
		case "music/intro-stop":
			return []storySensorCommand{stopSequenceCommand(fistCrotaPresentation, "seq_music_intro")}, nil
		case "music/approach":
			return []storySensorCommand{primarySequenceCommand(fistCrotaPresentation, "seq_music_bonzo", 0, 1)}, nil
		case "music/boss":
			// Base choice1 plus the authored conditional choice2. The native
			// predicate and playlist select audio; bit4 has no verified bank path.
			return []storySensorCommand{primarySequenceCommand(fistCrotaPresentation, "seq_music_bonzo", 0, 1|2)}, nil
		case "music/bonzo-stop":
			// Secondary d4e12908 chooses the ending branch and authors its own
			// 30-second Stop_E_O delay. No server clock reproduces that delay.
			return []storySensorCommand{stopSequenceCommand(fistCrotaPresentation, "seq_music_bonzo")}, nil
		}
	}
	if commands, handled := earthMoonPresentationCommands("fist-of-crota", command); handled {
		return commands, nil
	}
	if command.Type == "objective.activate" {
		return fistOfCrotaObjective(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Fist projection %s", command.Type)
	}
	return fistOfCrotaPopulation(command.Objective, snapshot)
}
