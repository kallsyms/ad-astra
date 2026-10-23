package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	gardensSpireMission   uint32 = 0x33ccb0f0
	gardensSpireNarrative uint32 = 0x3d68033c
	gardensSpireMesa      uint32 = 0x77e0c26a
	gardensSpireGatehouse uint32 = 0xdb9e22b4
	gardensSpireWarbase   uint32 = 0xf305afe6
)

var marsGardensSpireActivity = DirectorSelection{ActivityHash: 0x53ad8480, ActivityType: directorActivityTypeStory}

// Literal scenario80d00058+3c order; demand and timing are separate policy.
var gardensSpirePhases = [...]string{
	"phase_1_rubicon_goto", "phase_3_mesa_goto", "phase_4_mesa", "phase_5_gatehouse_goto",
	"phase_6_gatehouse", "phase_7_warbase_goto", "phase_7_5_warbase", "phase_8_warbase", "phase_warbase_complete",
}

func gardensSpireLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(gardensSpirePhases) {
		life.PhaseHash = authoredNameHash(gardensSpirePhases[index])
	}
	life.MapBubble = 20
	if index == 1 || index == 2 {
		life.MapBubble = 14
	} else if index == 3 || index == 4 {
		life.MapBubble = 9
	} else if index >= 5 {
		life.MapBubble = 28
	}
	return life
}

func gardensSpireDefinition() activityDefinition {
	spec := gardensSpireSpec()
	adapter := spec.adapter()
	// Original Playing tick316 arms intro/locate; landing starts341. The
	// owning S02 is100ms/tick. Reuse the durable startup lifecycle instead of
	// turning later audible subtitle visibility into another trigger/timer.
	adapter.StartupPresentation = &missionStartupPresentationPolicy{
		AfterPlayingTicks: 25,
		InitialCommands: []storySensorCommand{
			primarySequenceCommand(gardensSpireNarrative, "seq_music_intro", 0),
			primarySequenceCommand(gardensSpireNarrative, "seq_d_o1_s03", 0),
		},
		Commands: []storySensorCommand{primarySequenceCommand(gardensSpireNarrative, "seq_d_o1_s01", 0)},
	}
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry:  gardensSpireMission,
		ObjectiveName:      "phase_1_rubicon_goto.pf_objective_goto._player_objective",
		Playable:           WorldLoadReference{Unknown00: 1, Index: 144, Hash: EmptyDefinitionHash},
		InitialPhaseHash:   authoredNameHash(gardensSpirePhases[0]),
		PlayablePhaseIndex: 0, PlayablePhaseHash: authoredNameHash(gardensSpirePhases[0]),
	}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: gardensSpireRespawnRestriction},
		Kind:               "gardens-spire", Catalog: "gardens-spire", Destination: "mars", WorldCatalog: "mars_world",
		MissionLevel: 16, Mission: adapter, StoryProtocol: true, Completes: true, RewardItems: []uint16{},
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 197, ActivityIdentifier: "act_mars_m05_warbase", BubbleCount: 29,
			// Barrens map18 is authored; ordinary insertion/default spawn
			// follows the retail opening and remains reconstruction policy.
			InitialInsertion: 144, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x128fc262, WorldChecksum: 0x325c4bed, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(marsGardensSpireActivity, map[string]checkpointEncounter{
		"gatehouse": {Scene: checkpointScenePolicy{Index: 72, Registry: storyCommonRegistry, EntryPhaseIndex: 4},
			Phases: []string{"gatehouse", "wall", "ambush-1", "ambush-2", "ambush-3", "gate", "reach-warbase", "travel"}},
		"warbase": {Scene: checkpointScenePolicy{Index: 224, Registry: storyCommonRegistry, EntryPhaseIndex: 6},
			Phases: []string{"warbase", "preboss", "ascend", "wake", "primus", "claim"}},
	}, 4*time.Second, gardensSpireLifetime)
	return definition
}

type gardensSpireTrigger struct {
	ID, Name string
	Registry uint32
	Map      int32
	Reporter int
}

var gardensSpireTriggers = []gardensSpireTrigger{
	{"rubicon", "phase_1_rubicon_goto.pf_objective_goto._player_trigger", gardensSpireMission, 20, 0},
	{"mesa", "phase_3_mesa_goto.pf_objective_goto._player_trigger", gardensSpireMission, 14, 2},
	{"gatehouse", "phase_5_gatehouse_goto.pf_objective_goto._player_trigger", gardensSpireMission, 9, 0},
	{"wall", "phase_6_gatehouse.pf_trigger_wall._player_trigger", gardensSpireMission, 9, 0},
	{"warbase", "phase_7_warbase_goto.pf_objective_goto._player_trigger", gardensSpireMission, 28, 0},
	{"ascend", "phase_7_5_warbase.pf_trigger_ascend._player_trigger", gardensSpireMission, 28, 0},
	{"bridge-close", "pt_bridge_spawn_close", gardensSpireWarbase, 28, 0},
	{"bridge-spawn", "pt_bridge_spawn", gardensSpireWarbase, 28, 0},
	{"bridge-second", "pt_legionary_sq2", gardensSpireWarbase, 28, 0},
	{"preboss", "pt_preboss", gardensSpireWarbase, 28, 0},
}

type gardensSpireInteraction struct {
	ID, Name, Filter string
	Registry, Token  uint32
	Map              int32
	Role, FilterSlot int
}

var gardensSpireInteractions = []gardensSpireInteraction{
	{"tower", "pf_placement_button._object", "pf_placement_button._object_filter", gardensSpireMesa, 0x481977e3, 14, 2, 76},
	{"gate", "phase_6_gatehouse.pf_placement_button_door._object", "phase_6_gatehouse.pf_placement_button_door._object_filter", gardensSpireMission, 0x5b54c09c, 9, 1, 48},
	{"wake", "phase_8_warbase.pf_placement_button_b._object", "phase_8_warbase.pf_placement_button_b._object_filter", gardensSpireMission, 0x0882b95d, 28, 1, 53},
	{"claim", "phase_8_warbase.pf_placement_button_c._object", "phase_8_warbase.pf_placement_button_c._object_filter", gardensSpireMission, 0x0882b95c, 28, 1, 54},
}

func gardensSpireSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "gardens-spire", Definition: game.GardensSpireDefinition,
		ResultsPhaseIndex: 8, Initialize: gardensSpireInitialize, Effects: gardensSpireEffects}
	for mapBubble := int32(0); mapBubble < 29; mapBubble++ {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 18:
			id = "barrens"
		case 20:
			id = "rubicon"
		case 14:
			id = "mesa"
		case 9:
			id = "gatehouse"
		case 28:
			id = "warbase"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, trigger := range gardensSpireTriggers {
			if trigger.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID, Registry: trigger.Registry,
					Name: trigger.Name, Family: 29, ReportRole: trigger.Reporter})
			}
		}
		for _, interaction := range gardensSpireInteractions {
			if interaction.Map != mapBubble {
				continue
			}
			binding := authoredStrikeBinding{ID: interaction.ID, Registry: interaction.Registry,
				Name: interaction.Name, Family: 4, Role: interaction.Role, InteractionToken: interaction.Token}
			if interaction.Role == 2 {
				binding.Catalog = "mars_world"
			}
			scene.Bindings = append(scene.Bindings, binding)
		}
		seen := map[string]bool{}
		for _, cohortID := range gardensSpireCohortOrder {
			cohort := gardensSpireCohorts[cohortID]
			if cohort.MapBubble != mapBubble {
				continue
			}
			for _, group := range cohort.Groups {
				if !seen[group.Name] {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name,
						Registry: cohort.Registry, Name: group.Name, Family: 1})
					seen[group.Name] = true
				}
			}
		}
		for _, actor := range gardensSpireFixedActors {
			if actor.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Name, Family: 2, CombatantHash: actor.Combatant, RequireDeathWitness: true})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	// Each leg name repeats in the two bridge squads. The finite pair proof
	// accepts ordinary sequential/full-health kills without assigning them.
	for _, member := range []string{"leg1", "leg2", "leg3", "leg4"} {
		spec.ActorCohorts = append(spec.ActorCohorts, authoredStrikeActorCohort{ID: "bridge-" + member,
			Scene: "warbase", Actors: []string{"bridge-a-" + member, "bridge-b-" + member}})
	}
	return spec
}

func gardensSpireInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	registries := []uint32{storyCommonRegistry, gardensSpireMission, gardensSpireNarrative}
	if scene.MapBubble == 9 {
		registries = append(registries, gardensSpireGatehouse)
	} else if scene.MapBubble == 28 {
		registries = append(registries, gardensSpireWarbase)
	}
	lifetime := gardensSpireLifetime(0)
	lifetime.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: registries, Lifetime: lifetime,
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.StateIndex == 0 {
		names := append([]string{"seq_music_intro", "seq_music_warbase"}, gardensSpireAdditionalNarrative...)
		stopped, err := stoppedSequenceInitialCommands(scene, gardensSpireNarrative, names...)
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, stopped...)
		if scene.MapBubble == 9 {
			stopped, err := stoppedSequenceInitialCommands(scene, gardensSpireGatehouse,
				"seq_alarm", "seq_wave_announce1", "seq_wave_announce2", "seq_wave_announce3")
			if err != nil {
				return nil, nil, err
			}
			commands = append(commands, stopped...)
		} else if scene.MapBubble == 28 {
			stopped, err := stoppedSequenceInitialCommands(scene, gardensSpireWarbase, gardensSpireWarbaseAnnouncements...)
			if err != nil {
				return nil, nil, err
			}
			commands = append(commands, stopped...)
		}
	}
	for _, actor := range gardensSpireFixedActors {
		if actor.Map == scene.MapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: actor.Registry,
				Name: actor.Name, Family: 2, State: ActorSensorState{}})
		}
	}
	if scene.MapBubble == 9 || scene.MapBubble == 28 {
		interactions, err := gardensSpireInteractionCommands(scene.MapBubble, "", nil)
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, interactions...)
	}
	physical, err := gardensSpirePhysicalCommands(scene.MapBubble, nil, true)
	if err != nil {
		return nil, nil, err
	}
	return annotations, append(commands, physical...), nil
}

func gardensSpireInteractionCommands(mapBubble int32, enabledID string, snapshot map[string]any) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, interaction := range gardensSpireInteractions {
		if interaction.Map != mapBubble {
			continue
		}
		object := initialFilteredInteraction(StorySensorKey{interaction.Registry, 33, interaction.FilterSlot})
		object.Enabled = interaction.ID == enabledID
		if snapshot[interaction.ID+"Scanned"] == true {
			// The public feed shares authority with its physical DeviceGroup.
			// Consume only interaction channel0/token; retain motion authority.
			object.Enabled = true
			var err error
			object, err = object.withDeviceChannelTargets([]DeviceChannelTarget{{Channel: 0, Target: 0}})
			if err != nil {
				return nil, err
			}
		}
		commands = append(commands,
			storySensorCommand{Role: interaction.Role, Registry: interaction.Registry, Name: interaction.Filter,
				Family: 33, State: interactionTokenFilter(interaction.Token)},
			storySensorCommand{Role: interaction.Role, Registry: interaction.Registry, Name: interaction.Name,
				Family: 4, State: object})
	}
	return commands, nil
}

func gardensSpirePlayerTokens(id string) storySensorCommand {
	tokens := []uint32{}
	for _, interaction := range gardensSpireInteractions {
		if interaction.ID == id {
			tokens = append(tokens, interaction.Token)
		}
	}
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

type gardensSpireObjective struct {
	ID, Name string
	Phase    int32
	Point    int16
	Map      int32
	Position [3]float32
}

// Independent80d0bb84 points supply HUD targets, never standing floors.
var gardensSpireObjectives = []gardensSpireObjective{
	{"rubicon", "phase_1_rubicon_goto.pf_objective_goto._player_objective", 0, 83, 20, [3]float32{367.6246643066406, -343.06591796875, 30.225616455078125}},
	{"mesa", "phase_3_mesa_goto.pf_objective_goto._player_objective", 1, 88, 14, [3]float32{409.0627746582031, -144.7551727294922, 51.451873779296875}},
	{"tower", "phase_4_mesa.pf_objective_button._player_objective", 2, 61, 14, [3]float32{406.5346374511719, -144.99526977539062, 51.343563079833984}},
	{"gatehouse", "phase_5_gatehouse_goto.pf_objective_goto._player_objective", 3, 95, 9, [3]float32{41.27949905395508, -91.4761962890625, 61.93465042114258}},
	{"wall", "phase_6_gatehouse.pf_trigger_wall._player_objective", 4, 69, 9, [3]float32{41.285430908203125, -91.4568099975586, 61.93062973022461}},
	{"ambush", "phase_6_gatehouse.pf_gen_obj_ambush._player_objective", 4, 110, 9, [3]float32{41.2685432434082, -91.46857452392578, 61.91290283203125}},
	{"gate", "phase_6_gatehouse.pf_objective_button_door._player_objective", 4, 78, 9, [3]float32{41.45670700073242, -91.73904418945312, 61.92119598388672}},
	{"warbase", "phase_7_warbase_goto.pf_objective_goto._player_objective", 5, 100, 28, [3]float32{35.560646057128906, -47.62578582763672, 97.6499252319336}},
	{"preboss", "phase_7_5_warbase.pf_gen_obj_clear._player_objective", 6, 103, 28, [3]float32{-18.541627883911133, 126.13624572753906, 117.7091064453125}},
	{"ascend", "phase_7_5_warbase.pf_trigger_ascend._player_objective", 6, 62, 28, [3]float32{-2.8148860931396484, 115.15152740478516, 117.83849334716797}},
	{"wake", "phase_8_warbase.pf_objective_button_b._player_objective", 7, 68, 28, [3]float32{-33.9607048034668, 114.9898910522461, 121.85638427734375}},
	{"primus", "phase_8_warbase.pf_kill_boss._player_objective", 7, 75, 28, [3]float32{37.9208984375, 143.71868896484375, 120.46705627441406}},
	{"claim", "phase_8_warbase.pf_objective_button_c._player_objective", 7, 80, 28, [3]float32{-33.9607048034668, 114.9898910522461, 121.85638427734375}},
}

func gardensSpireObjectiveCommands(id string) ([]storySensorCommand, error) {
	var selected *gardensSpireObjective
	for index := range gardensSpireObjectives {
		if gardensSpireObjectives[index].ID == id {
			selected = &gardensSpireObjectives[index]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Garden's Spire objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: gardensSpireLifetime(selected.Phase)}}
	for _, objective := range gardensSpireObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{gardensSpireMission, 44, objective.Point}, MapBubble: objective.Map, Position: objective.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: gardensSpireMission,
			Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func gardensSpireEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := gardensSpirePresentationCommands(command); handled {
		return commands, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0x3d68033c, command); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return gardensSpireObjectiveCommands(command.Objective)
	case "encounter.activate":
		if command.Objective == "music" {
			return gardensSpireMusicCommands(snapshot), nil
		}
		if command.Objective == "music-stop" {
			return gardensSpireStoppedMusicCommands(snapshot), nil
		}
		commands, err := gardensSpirePopulation(command.Objective, snapshot)
		if err != nil {
			return nil, err
		}
		return append(gardensSpireMusicCommands(snapshot), commands...), nil
	default:
		return nil, nil
	}
}
