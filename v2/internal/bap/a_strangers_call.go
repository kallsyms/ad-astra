package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	strangerMission uint32 = 0x7b7ae5f8
	strangerCoast   uint32 = 0x22859cf8
	strangerAcademy uint32 = 0x288128f1
)

func aStrangersCallDefinitionFor(node int16, level uint8) activityDefinition {
	spec := aStrangersCallSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		CinematicRegistry: strangerMission, CinematicName: "phase_shattered_coast_intro.pf_112_vnr._cinematic",
		ObjectiveRegistry: strangerMission, ObjectiveName: "phase_shattered_coast_sensors.pf_sensor01._player_objective",
		Playable:           WorldLoadReference{Unknown00: 1, Index: 160, Hash: EmptyDefinitionHash},
		InitialPhaseHash:   authoredNameHash("phase_shattered_coast_intro"),
		PlayablePhaseIndex: 1, PlayablePhaseHash: authoredNameHash("phase_shattered_coast_sensors"),
	}
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "outro", Registry: strangerMission, SensorName: "phase_engineering_outro.pf_113_str._cinematic",
		Scene:        WorldLoadReference{Unknown00: 1, Index: 65, Hash: EmptyDefinitionHash},
		RetiredEvent: "stranger.outro.retired", PhaseIndex: 5, PhaseHash: authoredNameHash("phase_engineering_outro"),
	}}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: aStrangersCallRespawnRestriction},
		Kind:               "a-strangers-call", Catalog: "a-strangers-call", WorldCatalog: "venus_world", Destination: "venus",
		MissionLevel: level, StoryProtocol: true, PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Completes: true, Adapter: adapter,
		Global: ActivityGlobalDefinition{
			ActivityIndex: node, ActivityIdentifier: "act_venus_m01_engineering", BubbleCount: 29,
			DisabledBubbles: []int{14, 19}, InitialLoad: InitialActivityLoadCinematic,
			// Both cinematic scene names are authored. The intro insertion and
			// default native spawn are explicit reconstruction, not Ishtar184's
			// insertion80/named spawn or a decoded scenario-header field.
			InitialInsertion: 161, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x9104dd61, WorldChecksum: 0xe24950ec,
			InitialVariables: append(missionObjectiveVariables(), activityReal(0x2d5bb36e, 0)),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(DirectorSelection{ActivityHash: 0xcaa57e48, ActivityType: directorActivityTypeStory},
		map[string]checkpointEncounter{
			"academy": {Scene: checkpointScenePolicy{Index: 64, Registry: storyCommonRegistry, EntryPhaseIndex: 3},
				Phases: []string{"defense"}},
		}, 4*time.Second, aStrangersCallLifetime)
	return definition
}

type strangerInteraction struct {
	ID, Name, Filter string
	Role             int
	Registry         uint32
	FilterIndex      int
	Token            uint32
}

var aStrangersCallInteractions = []strangerInteraction{
	{"sensor_1", "pf_sensor01._object", "pf_sensor01._object_filter", 2, strangerCoast, 39, 0x6c824792},
	{"sensor_2", "pf_sensor02._object", "pf_sensor02._object_filter", 2, strangerCoast, 40, 0x6c824791},
	{"conflux", "pf_vex_block._object", "pf_vex_block._object_filter", 1, strangerAcademy, 71, 0x8c8d186c},
}

func aStrangersCallSpec() authoredStrikeSpec {
	player := authoredStrikeBinding{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}
	coast := authoredStrikeScene{ID: "coast", Index: 160, Bindings: []authoredStrikeBinding{player,
		{ID: "sensor-approach", ReportRole: 2, Registry: strangerNarrative, Name: "pt_vn01_010_70", Family: 29},
		{ID: "music-approach", ReportRole: 2, Registry: strangerNarrative, Name: "pt_venus_m01_cue1_start", Family: 29},
	}}
	academy := authoredStrikeScene{ID: "academy", Index: 64, Bindings: []authoredStrikeBinding{player,
		{ID: "academy-tunnel", Registry: strangerNarrative, Name: "pt_vn01_020_30", Family: 29},
	}}
	for _, interaction := range aStrangersCallInteractions {
		binding := authoredStrikeBinding{ID: interaction.ID, Registry: interaction.Registry, Name: interaction.Name,
			Family: 4, InteractionToken: interaction.Token, Role: interaction.Role}
		if interaction.Role == 2 {
			binding.Catalog = "venus_world"
			coast.Bindings = append(coast.Bindings, binding)
		} else {
			academy.Bindings = append(academy.Bindings, binding)
		}
	}
	coast.Bindings = append(coast.Bindings, authoredStrikeBinding{ID: "optional:outpost", Role: 2, Catalog: "venus_world",
		Registry: strangerCoast, Name: "simple_outpost._squad[0]", Family: 1})
	// Keep deterministic ordering and one binding per actual controller even
	// when a future effect reuses a group on the same Academy scene.
	seen := map[string]bool{}
	for _, id := range []string{"wave_1", "wave_2", "wave_3"} {
		for _, group := range aStrangersCallEncounters[id].Groups {
			if !seen[group.Name] {
				seen[group.Name] = true
				academy.Bindings = append(academy.Bindings, authoredStrikeBinding{ID: group.Name,
					Registry: strangerAcademy, Name: group.Name, Family: 1})
			}
		}
	}
	return authoredStrikeSpec{
		Catalog: "a-strangers-call", Definition: game.AStrangersCallDefinition, ResultsPhaseIndex: 6,
		Scenes: []authoredStrikeScene{{ID: "intro", Index: 161, Bindings: []authoredStrikeBinding{player}}, coast, academy,
			{ID: "outro", Index: 65, Bindings: []authoredStrikeBinding{player}}},
		Initialize:     venusMarsPresentationInitializer(0x529d4bdc, aStrangersCallInitialize),
		InitializeCore: aStrangersCallRetireLegacyEntryAuthority, Effects: aStrangersCallEffects,
	}
}

func aStrangersCallLifetime(index int32) ActivityLifetimeState {
	lifetime := initialActivityLifetimeState(ActivityLifetimePlaying)
	lifetime.PhaseIndex = index
	phases := []string{"phase_shattered_coast_intro", "phase_shattered_coast_sensors", "phase_entrance_goto",
		"phase_entrance_vex_conflux", "phase_entrance_resist_vex", "phase_engineering_outro"}
	if index >= 0 && int(index) < len(phases) {
		lifetime.PhaseHash = authoredNameHash(phases[index])
		lifetime.MapBubble = 8
		if index < 2 {
			lifetime.MapBubble = 20
		}
	}
	return lifetime
}

func aStrangersCallInteraction(interaction strangerInteraction, enabled bool) []storySensorCommand {
	filter := StorySensorKey{interaction.Registry, 33, interaction.FilterIndex}
	object := initialFilteredInteraction(filter)
	object.Enabled = enabled
	return []storySensorCommand{
		{Role: interaction.Role, Registry: interaction.Registry, Name: interaction.Filter, Family: 33,
			State: interactionTokenFilter(interaction.Token)},
		{Role: interaction.Role, Registry: interaction.Registry, Name: interaction.Name, Family: 4, State: object},
	}
}

func aStrangersCallInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := aStrangersCallLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, strangerMission, strangerAcademy},
		Lifetime:   life, EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 8 && scene.StateIndex == 0 {
		commands = append(commands, aStrangersCallInteraction(aStrangersCallInteractions[2], false)...)
		commands = append(commands, storySensorCommand{Role: 1, Registry: strangerAcademy,
			Name: "o_vex_block_network_a", Family: 4, State: ObjectInitialState{Enabled: true}})
	}
	if scene.StateIndex == 0 {
		stopped, err := stoppedSequenceInitialCommands(scene, strangerNarrative, "venus_m01_intro_music", "venus_m01_music_cue1")
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, stopped...)
		commands = append(commands, aStrangersCallPresentationTriggers(nil)...)
	}
	return annotations, commands, nil
}

func aStrangersCallEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := venusMarsPresentationCommands(0x529d4bdc, command); handled {
		return commands, err
	}
	if commands, handled := aStrangersCallAudioCommands(command, state); handled {
		return commands, nil
	}
	switch command.Type {
	case "objective.activate":
		return aStrangersCallObjective(command.Objective)
	case "encounter.activate":
		return aStrangersCallPopulation(command.Objective)
	default:
		return nil, fmt.Errorf("unsupported Stranger projection %s/%s", command.Type, command.Objective)
	}
}

func aStrangersCallPlayerTokens(id string) storySensorCommand {
	tokens := []uint32{}
	for _, interaction := range aStrangersCallInteractions {
		if interaction.ID == id {
			tokens = append(tokens, interaction.Token)
			break
		}
	}
	// The object's filter is evaluated against the primary player's tokens,
	// including public Coast objects owned by the auxiliary stream. Update
	// only that authorization; retain the current player identity and state.
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry,
		Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

func aStrangersCallObjective(id string) ([]storySensorCommand, error) {
	type presentation struct {
		ID, Name string
		Phase    int32
		Point    int16
		Bubble   int32
		Position [3]float32
	}
	// HUD targets are package activity points, not player landing coordinates.
	objectives := []presentation{
		{"sensor_1", "phase_shattered_coast_sensors.pf_sensor01._player_objective", 1, 32, 20, [3]float32{-702.13678, -127.12219, 9.785315}},
		{"sensor_2", "phase_shattered_coast_sensors.pf_sensor02._player_objective", 1, 28, 20, [3]float32{-645.98206, -441.72415, 17.800003}},
		{"academy", "phase_entrance_goto.pf_enter_academy._player_objective", 2, 39, 8, [3]float32{-488.5, -343, 26.5}},
		{"entry_clear", "phase_entrance_vex_conflux.pf_kill_vex._player_objective", 3, 24, 8, [3]float32{-505.01062, -320.4162, 26.926254}},
		{"conflux", "phase_entrance_vex_conflux.pf_vex_block._player_objective", 3, 26, 8, [3]float32{-505.56802, -254.34903, 22.280098}},
		{"defense", "phase_entrance_resist_vex.pf_resist_vex._player_objective", 4, 36, 8, [3]float32{-504.04904, -314.3727, 26.66793}},
	}
	var commands []storySensorCommand
	found := false
	for _, objective := range objectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			found = true
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{strangerMission, 44, objective.Point}, MapBubble: objective.Bubble, Position: objective.Position})
			commands = append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry,
				Name: "lifetime", Family: 16, State: aStrangersCallLifetime(objective.Phase)})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: strangerMission,
			Name: objective.Name, Family: 32, State: state})
	}
	if !found {
		return nil, fmt.Errorf("unknown Stranger objective %q", id)
	}
	return append(commands, aStrangersCallPlayerTokens(id)), nil
}
