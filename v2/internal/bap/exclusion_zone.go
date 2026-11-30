package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	exclusionZoneMission    uint32 = 0xc1799e02
	exclusionZoneBunker     uint32 = 0x420903e4
	exclusionZoneCheckpoint uint32 = 0x20e6676d
	exclusionZoneValley     uint32 = 0x866b68df
	exclusionZoneKeyToken   uint32 = 0x0cd4d5f7
)

// Exact scenario80d0000b+3c phase order. Population and passage demand are
// reconstructed separately; the phase table supplies neither readiness nor kills.
var exclusionZonePhases = [...]string{
	"phase_plains_cinematic", "phase_plains_intro", "phase_plains_base",
	"phase_checkpoint", "phase_checkpoint_boss", "phase_valley",
}

func exclusionZoneLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(exclusionZonePhases) {
		life.PhaseHash = authoredNameHash(exclusionZonePhases[index])
	}
	life.MapBubble = 18
	if index == 3 || index == 4 {
		life.MapBubble = 3
	} else if index == 5 {
		life.MapBubble = 26
	}
	return life
}

func exclusionZoneDefinition() activityDefinition {
	spec := exclusionZoneSpec()
	adapter := spec.adapter()
	adapter.Input = exclusionZoneTransportInput(adapter.Input)
	adapter.PassengerSquads = []missionPassengerSquadBinding{
		{Scene: 144, Pilot: StorySensorKey{exclusionZoneBunker, 2, 6}, Squads: []StorySensorKey{{exclusionZoneBunker, 1, 9}, {exclusionZoneBunker, 1, 10}, {exclusionZoneBunker, 1, 11}, {exclusionZoneBunker, 1, 12}, {exclusionZoneBunker, 1, 13}, {exclusionZoneBunker, 1, 14}}, Source: "exclusion-zone-av-original.json.gz connection20 cold38018; attachment38701/38718/38738 and native ACK38703/38720/38740"},
		{Scene: 144, Pilot: StorySensorKey{exclusionZoneBunker, 2, 8}, Squads: []StorySensorKey{{exclusionZoneBunker, 1, 15}, {exclusionZoneBunker, 1, 16}, {exclusionZoneBunker, 1, 17}, {exclusionZoneBunker, 1, 19}}, Source: "exclusion-zone-av-original.json.gz connection20 attachment39278/39301; native ACK39285/39303"},
		{Scene: 24, Pilot: StorySensorKey{exclusionZoneCheckpoint, 2, 25}, Squads: []StorySensorKey{{exclusionZoneCheckpoint, 1, 16}, {exclusionZoneCheckpoint, 1, 17}, {exclusionZoneCheckpoint, 1, 18}, {exclusionZoneCheckpoint, 1, 19}, {exclusionZoneCheckpoint, 1, 20}, {exclusionZoneCheckpoint, 1, 21}}, Source: "exclusion-zone-av-original.json.gz connection20 attachment42648/42726; native ACK42655/42728"},
	}
	adapter.StartupPresentation = &missionStartupPresentationPolicy{
		AfterPlayingTicks: 25,
		InitialCommands: []storySensorCommand{
			primarySequenceCommand(exclusionZoneNarrative, "seq_music_intro", 0),
			primarySequenceCommand(exclusionZoneNarrative, "seq_music_cabal_intro", 0, 1),
			primarySequenceCommand(exclusionZoneNarrative, "seq_dialog_plains_tunnel", 0),
		},
		Commands: []storySensorCommand{primarySequenceCommand(exclusionZoneNarrative, "seq_dialog_plains_intro", 0)},
	}
	adapter.Startup = &destinationStartupDefinition{
		CinematicRegistry:  exclusionZoneMission,
		CinematicName:      "phase_plains_cinematic.sp_cinematic_bookend._cinematic",
		ObjectiveRegistry:  exclusionZoneMission,
		ObjectiveName:      "phase_plains_intro.sp_objective_vent._player_objective",
		Playable:           WorldLoadReference{Unknown00: 1, Index: 144, Hash: 0x4398aad3},
		InitialPhaseHash:   authoredNameHash(exclusionZonePhases[0]),
		PlayablePhaseIndex: 1,
		PlayablePhaseHash:  authoredNameHash(exclusionZonePhases[1]),
	}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: exclusionZoneRespawnRestriction},
		Kind:               "exclusion-zone", Catalog: "exclusion-zone", WorldCatalog: "mars_world", Destination: "mars",
		MissionLevel: 15, StoryProtocol: true, Completes: true, Adapter: adapter, RewardItems: []uint16{},
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 193, ActivityIdentifier: "act_mars_m01_valley", BubbleCount: 29,
			InitialLoad: InitialActivityLoadCinematic, InitialInsertion: 145, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xfaed265c, WorldChecksum: 0x325c4bed, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(marsExclusionZoneActivity, map[string]checkpointEncounter{
		"bunker":     {Scene: checkpointScenePolicy{Index: 144, Registry: storyCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"vent", "control", "assault", "reach-checkpoint"}},
		"checkpoint": {Scene: checkpointScenePolicy{Index: 24, Registry: storyCommonRegistry, EntryPhaseIndex: 4}, Phases: []string{"console", "bracus", "reach-valley"}},
	}, 4*time.Second, exclusionZoneLifetime)
	return definition
}

func exclusionZoneSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "exclusion-zone", Definition: game.ExclusionZoneDefinition,
		ResultsPhaseIndex: 5, Initialize: venusMarsPresentationInitializer(0x11b7a83e, exclusionZoneInitialize), Effects: exclusionZoneEffects}
	for mapBubble := int32(0); mapBubble < 29; mapBubble++ {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 18:
			id = "bunker"
		case 3:
			id = "checkpoint"
		case 26:
			id = "valley"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, interaction := range exclusionZoneInteractions {
			if interaction.Map != mapBubble {
				continue
			}
			binding := authoredStrikeBinding{ID: interaction.ID, Registry: interaction.Registry, Name: interaction.Name,
				Family: 4, Role: interaction.Role, InteractionToken: interaction.Token}
			if interaction.Role == 2 {
				binding.Catalog = "mars_world"
			}
			scene.Bindings = append(scene.Bindings, binding)
		}
		for _, trigger := range exclusionZoneTriggers {
			if trigger.Map < 0 || trigger.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID, Registry: trigger.Registry, Name: trigger.Name, Family: 29})
			}
		}
		seen := map[string]bool{}
		for _, cohort := range exclusionZoneCohorts {
			if cohort.MapBubble != mapBubble {
				continue
			}
			for _, group := range cohort.Groups {
				if seen[group.Name] {
					continue
				}
				seen[group.Name] = true
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: cohort.Registry, Name: group.Name, Family: 1})
			}
		}
		if mapBubble == 3 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "road-legionary-a", Registry: exclusionZoneCheckpoint, Name: "sq_road_front_legionary__legionary_a", Family: 2, CombatantHash: 0x06508b47, RequireDeathWitness: true},
				authoredStrikeBinding{ID: "road-legionary-b", Registry: exclusionZoneCheckpoint, Name: "sq_road_front_legionary__legionary_b", Family: 2, CombatantHash: 0x06508b47, RequireDeathWitness: true},
				authoredStrikeBinding{ID: "road-legionary-c", Registry: exclusionZoneCheckpoint, Name: "sq_road_front_legionary__legionary_c", Family: 2, CombatantHash: 0x06508b47, RequireDeathWitness: true},
				authoredStrikeBinding{ID: "bracus", Registry: exclusionZoneCheckpoint, Name: "sq_boss__boss", Family: 2, CombatantHash: 0x4bec41ac, RequireDeathWitness: true},
				authoredStrikeBinding{ID: "key", Registry: exclusionZoneMission, Name: "phase_checkpoint_boss.sp_objective_loot._loot",
					Family: 35, ReportRole: 1, PickupToken: exclusionZoneKeyToken})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	// The installed bookend is the second state of map18, with its own roster.
	// It must remain a cold constructor even though its next demand is playable144.
	spec.Scenes = append(spec.Scenes, authoredStrikeScene{ID: "intro", Index: 145,
		Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}})
	return spec
}

type exclusionZoneInteraction struct {
	ID, Name, Filter  string
	Registry, Token   uint32
	Map               int32
	Role, FilterIndex int
}

var exclusionZoneInteractions = []exclusionZoneInteraction{
	{"vent", "sp_placement_vent._object", "sp_placement_vent._object_filter", exclusionZoneBunker, 0x5f62cc37, 18, 1, 26},
	{"control", "sp_placement_control._object", "sp_placement_control._object_filter", exclusionZoneBunker, 0x8ed9f019, 18, 1, 27},
	{"console", "sp_placement_console._object", "sp_placement_console._object_filter", exclusionZoneCheckpoint, 0x47dce9b0, 3, 1, 38},
	{"monitor", "scp_placement_monitor._object", "scp_placement_monitor._object_filter", exclusionZoneValley, 0xbd366786, 26, 2, 47},
}

func exclusionZoneInteractionCommands(mapBubble int32, enabledID string, ventOpened bool) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, interaction := range exclusionZoneInteractions {
		if interaction.Map != mapBubble {
			continue
		}
		object := initialFilteredInteraction(StorySensorKey{interaction.Registry, 33, interaction.FilterIndex})
		object.Enabled = interaction.ID == enabledID
		if interaction.ID == "vent" && ventOpened {
			// The consumed interaction and physical vent share one object.
			// Retain its authority for the following motion command, while
			// disabling interaction channel0 and removing its player token.
			object.Enabled = true
			var err error
			object, err = object.withDeviceChannelTargets([]DeviceChannelTarget{{Channel: 0, Target: 0}})
			if err != nil {
				return nil, err
			}
		}
		commands = append(commands,
			storySensorCommand{Role: int(interaction.Role), Registry: interaction.Registry, Name: interaction.Filter,
				Family: 33, State: interactionTokenFilter(interaction.Token)},
			storySensorCommand{Role: int(interaction.Role), Registry: interaction.Registry, Name: interaction.Name, Family: 4, State: object})
	}
	return commands, nil
}

func exclusionZonePlayerTokens(id string) storySensorCommand {
	tokens := []uint32{}
	for _, interaction := range exclusionZoneInteractions {
		if interaction.ID == id {
			tokens = append(tokens, interaction.Token)
		}
	}
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

func exclusionZoneLoot(enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: exclusionZoneMission, Name: "phase_checkpoint_boss.sp_objective_loot._loot",
		Family: 35, State: LootSensorState{Enabled: enabled, Source: nullSensorReference()}}
}

func exclusionZoneInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	registries := []uint32{storyCommonRegistry, exclusionZoneMission}
	if scene.MapBubble == 18 && scene.StateIndex == 0 {
		registries = append(registries, exclusionZoneBunker)
	} else if scene.MapBubble == 3 {
		registries = append(registries, exclusionZoneCheckpoint)
	}
	lifetime := exclusionZoneLifetime(0)
	lifetime.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: registries, Lifetime: lifetime,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, name := range append(append([]string{}, exclusionZoneAdditionalNarrative...), "seq_music_intro", "seq_music_cabal_intro", "seq_music_checkpoint", "seq_music_valley", "seq_dialog_plains_intro", "seq_dialog_plains_tunnel") {
		// The movie state145 has a distinct roster and no narrative registry.
		if _, err := scene.sensorNamed("11b7a83e", name, 5); err != nil {
			continue
		}
		batch, err := stoppedSequenceInitialCommands(scene, exclusionZoneNarrative, name)
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, batch...)
	}
	// No token-only command is applied to a cold player authority.
	// Public monitor authority belongs to the separately admitted world stream.
	if scene.MapBubble == 18 && scene.StateIndex == 0 || scene.MapBubble == 3 {
		interactions, err := exclusionZoneInteractionCommands(scene.MapBubble, "", false)
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, interactions...)
	}
	if scene.MapBubble == 18 && scene.StateIndex == 0 {
		state, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets(
			[]DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 0}})
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: exclusionZoneBunker, Name: "o_door", Family: 4, State: state})
	}
	if scene.MapBubble == 18 && scene.StateIndex == 0 || scene.MapBubble == 3 {
		seen := map[string]bool{}
		for _, cohort := range exclusionZoneCohorts {
			if cohort.MapBubble != scene.MapBubble {
				continue
			}
			for _, group := range cohort.Groups {
				if seen[group.Name] {
					continue
				}
				seen[group.Name] = true
				// Original full constructors publish generation0 and zero
				// demand before any pilot owns the attached cohort. Keeping
				// that typed identity lets a real cold C06 seed authenticate
				// later sparse passenger quota without borrowing a generation
				// from server demand or fabricating a ground allocation.
				commands = append(commands, primarySensorCommand(cohort.Registry, group.Name, 1, SquadSensorState{
					Generation: resourcePointer(uint32(0)), DesiredMemberCounts: resourcePointer(make([]int16, len(group.Counts)))}))
			}
		}
	}
	if scene.MapBubble == 3 {
		commands = append(commands, exclusionZoneLoot(true),
			storySensorCommand{Role: 1, Registry: exclusionZoneCheckpoint, Name: "sq_boss__boss", Family: 2, State: ActorSensorState{}})
	}
	return annotations, commands, nil
}

type exclusionZoneObjective struct {
	ID, Name string
	Phase    int32
	Point    int16
	Map      int32
	Position [3]float32
}

// Exact paired808003e0/808005da points in80d0ba9e. They supply HUD targets;
// they never authorize a player relocation or establish standing support.
var exclusionZoneObjectives = []exclusionZoneObjective{
	{"vent", "phase_plains_intro.sp_objective_vent._player_objective", 1, 57, 18, [3]float32{508.949982, -418.532745, -0.002170}},
	{"control", "phase_plains_intro.sp_objective_control._player_objective", 1, 36, 18, [3]float32{445.408356, -405.274506, 2.915626}},
	{"assault", "phase_plains_base.sp_objective_kill._player_objective", 2, 50, 18, [3]float32{477.819092, -426.060211, 1.947798}},
	{"checkpoint", "phase_checkpoint.sp_objective_goto._player_objective", 3, 32, 3, [3]float32{-275.646240, -563.328918, -20.704117}},
	{"console", "phase_checkpoint.sp_objective_console._player_objective", 3, 34, 3, [3]float32{-269.700775, -586.953369, -15.122381}},
	{"key", "phase_checkpoint_boss.sp_objective_loot._player_objective", 4, 45, 3, [3]float32{-247.596497, -558.387329, -24.825720}},
	{"monitor", "phase_valley.sp_objective_monitor._player_objective", 5, 49, 26, [3]float32{-560.423218, -277.945862, -46.497925}},
}

func exclusionZoneObjectiveCommands(id string) ([]storySensorCommand, error) {
	var selected *exclusionZoneObjective
	for index := range exclusionZoneObjectives {
		if exclusionZoneObjectives[index].ID == id {
			selected = &exclusionZoneObjectives[index]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Exclusion Zone objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: exclusionZoneLifetime(selected.Phase)}}
	for _, objective := range exclusionZoneObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{exclusionZoneMission, 44, objective.Point}, MapBubble: objective.Map, Position: objective.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: exclusionZoneMission, Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func exclusionZoneEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := exclusionZonePresentationCommands(command); handled {
		return commands, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0x11b7a83e, command); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return exclusionZoneObjectiveCommands(command.Objective)
	case "encounter.activate":
		if command.Objective == "music" || command.Objective == "music-stop" {
			return exclusionZoneMusicCommands(snapshot, command.Objective == "music-stop"), nil
		}
		return exclusionZonePopulation(command.Objective, snapshot)
	default:
		return nil, nil
	}
}
