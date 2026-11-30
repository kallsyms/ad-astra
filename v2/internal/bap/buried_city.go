package bap

import (
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	buriedCityMission   uint32 = 0xd3b45b3e
	buriedCityShared    uint32 = 0xc588d132
	buriedCityHollows   uint32 = 0x4b13d95c
	buriedCityAtrium    uint32 = 0x338ed9cb
	buriedCityPenthouse uint32 = 0xc473ae50
)

var marsBuriedCityActivity = DirectorSelection{ActivityHash: 0x53ad8486, ActivityType: directorActivityTypeStory}

// Literal scenario80d00031+3c order. Population and encounter timing are
// reconstructed separately; this table supplies neither demand nor readiness.
var buriedCityPhases = [...]string{
	"phase_m03_downtown_goto", "phase_m03_downtown", "phase_m03_atrium_goto", "phase_m03_atrium",
	"phase_m03_penthouse_goto", "phase_m03_penthouse", "phase_m03_penthouse_darkness", "phase_m03_penthouse_close",
}

func buriedCityLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(buriedCityPhases) {
		life.PhaseHash = authoredNameHash(buriedCityPhases[index])
	}
	life.MapBubble = 6
	if index == 2 || index == 3 {
		life.MapBubble = 0
	} else if index >= 4 {
		life.MapBubble = 17
	}
	return life
}

func buriedCityDefinition() activityDefinition {
	spec := buriedCitySpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry:  buriedCityMission,
		ObjectiveName:      "phase_m03_downtown_goto.pf_objective_downtown_goto._player_objective",
		Playable:           WorldLoadReference{Unknown00: 1, Index: 144, Hash: EmptyDefinitionHash},
		InitialPhaseHash:   authoredNameHash(buriedCityPhases[0]),
		PlayablePhaseIndex: 0, PlayablePhaseHash: authoredNameHash(buriedCityPhases[0]),
	}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: buriedCityRespawnRestriction},
		Kind:               "buried-city", Catalog: "buried-city", Destination: "mars", WorldCatalog: "mars_world",
		MissionLevel: 17, Adapter: adapter, StoryProtocol: true, Completes: true, RewardItems: []uint16{},
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 195, ActivityIdentifier: "act_mars_m03_penthouse", BubbleCount: 29,
			// Retail starts in the Barrens, map18 in destination80d24002.
			// Ordinary scene0 has no opening cinematic in this scenario.
			InitialInsertion: 144, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x8caab562, WorldChecksum: 0x325c4bed, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(marsBuriedCityActivity, map[string]checkpointEncounter{
		"atrium": {Scene: checkpointScenePolicy{Index: 0, Registry: storyCommonRegistry, EntryPhaseIndex: 3},
			Phases: []string{"enter-atrium", "office", "atrium", "reach-overwatch"}},
		"penthouse": {Scene: checkpointScenePolicy{Index: 136, Registry: storyCommonRegistry, EntryPhaseIndex: 6},
			Phases: []string{"reach-overwatch", "recon", "room-1", "reach-room-2", "room-2", "reach-room-3", "wave-1", "wave-2", "wave-3", "await-major", "machine"}},
	}, 4*time.Second, buriedCityLifetime)
	return definition
}

type buriedCityTrigger struct {
	ID, Name string
	Registry uint32
	Map      int32
	Reporter int
}

var buriedCityTriggers = []buriedCityTrigger{
	{"city", "phase_m03_downtown_goto.pf_objective_downtown_goto._player_trigger", buriedCityMission, 6, 2},
	{"signal", "phase_m03_downtown.pf_objective_downtown_trigger._player_trigger", buriedCityMission, 6, 2},
	{"downtown-overlook", "phase_m03_downtown.pt_downtown_overlook", buriedCityMission, 6, 2},
	{"atrium-entry", "phase_m03_atrium_goto.pf_objective_atrium_goto._player_trigger", buriedCityMission, 0, 0},
	{"atrium-exit", "phase_m03_atrium.pf_objective_atrium_trigger._player_trigger", buriedCityMission, 0, 0},
	{"overwatch", "phase_m03_penthouse_goto.pf_objective_penthouse_goto._player_trigger", buriedCityMission, 17, 0},
	{"recon", "phase_m03_penthouse.pf_objective_penthouse_trigger._player_trigger", buriedCityMission, 17, 0},
	{"major-entry", "phase_m03_penthouse_darkness.pt_penthouse_major_spawn", buriedCityMission, 17, 0},
	{"room-2", "pt_room2and3", buriedCityPenthouse, 17, 0},
	{"room-3", "pt_room3_whole", buriedCityPenthouse, 17, 0},
}

type buriedCityInteraction struct {
	ID, Name, Filter string
	Registry, Token  uint32
	Map              int32
	Role, FilterSlot int
}

var buriedCityInteractions = []buriedCityInteraction{
	{"feed", "pf_placement_m03_button._object", "pf_placement_m03_button._object_filter", buriedCityHollows, 0x092e8c15, 6, 2, 44},
	{"machine", "phase_m03_penthouse_close.pf_placement_penthouse_interact._object", "phase_m03_penthouse_close.pf_placement_penthouse_interact._object_filter", buriedCityMission, 0x77ac10e6, 17, 1, 42},
}

func buriedCitySpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "buried-city", Definition: game.BuriedCityDefinition,
		ResultsPhaseIndex: 7, Initialize: buriedCityInitialize, Effects: buriedCityEffects}
	for mapBubble := int32(0); mapBubble < 29; mapBubble++ {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 0:
			id = "atrium"
		case 6:
			id = "hollows"
		case 18:
			id = "barrens"
		case 17:
			id = "penthouse"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, trigger := range buriedCityTriggers {
			if trigger.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID, Registry: trigger.Registry,
					Name: trigger.Name, Family: 29, ReportRole: trigger.Reporter})
			}
		}
		for _, interaction := range buriedCityInteractions {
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
		for _, cohortID := range buriedCityCohortOrder {
			cohort := buriedCityCohorts[cohortID]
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
		for _, actor := range buriedCityFixedActors {
			if actor.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Name, Family: 2, CombatantHash: actor.Combatant, RequireDeathWitness: true})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func buriedCityInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	registries := []uint32{storyCommonRegistry, buriedCityMission, buriedCityShared}
	if scene.MapBubble == 0 {
		registries = append(registries, buriedCityAtrium)
	} else if scene.MapBubble == 17 {
		registries = append(registries, buriedCityPenthouse)
	}
	lifetime := buriedCityLifetime(0)
	// Initial is the constructor's declared scene, even when the Playing
	// objective later asks for a different bubble.
	lifetime.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: registries, Lifetime: lifetime,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, actor := range buriedCityFixedActors {
		if actor.Map == scene.MapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: actor.Registry,
				Name: actor.Name, Family: 2, State: ActorSensorState{}})
		}
	}
	if scene.MapBubble == 17 {
		interactions, err := buriedCityInteractionCommands(17, "", false)
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, interactions...)
	}
	for _, name := range []string{"seq_m_intro_s01", "seq_m_climax_s01"} {
		stopped, err := stoppedSequenceInitialCommands(scene, buriedCityShared, name)
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, stopped...)
	}
	physical, err := buriedCityPhysicalCommands(scene.MapBubble, nil, true)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, physical...)
	return annotations, commands, nil
}

func buriedCityInteractionCommands(mapBubble int32, enabledID string, consumed bool) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, interaction := range buriedCityInteractions {
		if interaction.Map != mapBubble {
			continue
		}
		object := initialFilteredInteraction(StorySensorKey{interaction.Registry, 33, interaction.FilterSlot})
		object.Enabled = interaction.ID == enabledID
		if consumed {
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

func buriedCityPlayerTokens(id string) storySensorCommand {
	tokens := []uint32{}
	for _, interaction := range buriedCityInteractions {
		if interaction.ID == id {
			tokens = append(tokens, interaction.Token)
		}
	}
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

type buriedCityObjective struct {
	ID, Name string
	Phase    int32
	Point    int16
	Map      int32
	Position [3]float32
}

// Paired808003e0/808005da points in80d00546 supply HUD targets, never floors.
var buriedCityObjectives = []buriedCityObjective{
	{"city", "phase_m03_downtown_goto.pf_objective_downtown_goto._player_objective", 0, 57, 6, [3]float32{652.5, -837.5, -75.5}},
	{"signal", "phase_m03_downtown.pf_objective_downtown_trigger._player_objective", 1, 61, 6, [3]float32{608.25, -910.75, -79.5}},
	{"feed", "phase_m03_downtown.pf_objective_downtown_interact._player_objective", 1, 69, 6, [3]float32{608.25, -910.75, -79.5}},
	{"skyscraper", "phase_m03_atrium_goto.pf_objective_atrium_goto._player_objective", 2, 53, 0, [3]float32{635, -1132, -106}},
	{"ascend", "phase_m03_atrium.pf_objective_atrium_trigger._player_objective", 3, 64, 0, [3]float32{670.25, -1099.5, -72.5}},
	{"overwatch", "phase_m03_penthouse_goto.pf_objective_penthouse_goto._player_objective", 4, 74, 17, [3]float32{635, -1060, -67}},
	{"recon", "phase_m03_penthouse.pf_objective_penthouse_trigger._player_objective", 5, 44, 17, [3]float32{635, -996.5, -63}},
	{"cabal", "phase_m03_penthouse_darkness.pf_objective_penthouse_generic._player_objective", 6, 47, 17, [3]float32{635, -991.600037, -63.25}},
	{"machine", "phase_m03_penthouse_close.pf_objective_penthouse_interact._player_objective", 7, 59, 17, [3]float32{635, -993.5, -63}},
}

func buriedCityObjectiveCommands(id string) ([]storySensorCommand, error) {
	var selected *buriedCityObjective
	for index := range buriedCityObjectives {
		if buriedCityObjectives[index].ID == id {
			selected = &buriedCityObjectives[index]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Buried City objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: buriedCityLifetime(selected.Phase)}}
	for _, objective := range buriedCityObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{buriedCityMission, 44, objective.Point}, MapBubble: objective.Map, Position: objective.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: buriedCityMission,
			Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func buriedCityEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := buriedCityPresentationCommands(command, snapshot); handled {
		return commands, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0xc588d132, command); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return buriedCityObjectiveCommands(command.Objective)
	case "encounter.activate":
		id, retry := strings.CutPrefix(command.Objective, "retry/")
		commands, err := buriedCityPopulation(id, snapshot)
		if retry {
			// A committed retry is a fresh lifetime for unsatisfied members.
			// Observer restoration instead retains the same allocation. The
			// existing durable clear policy continues to zero earned groups.
			for index := range commands {
				if commands[index].ResumeAllocation {
					commands[index].ResumeAllocation = false
					commands[index].Restart = true
				}
			}
		}
		return commands, err
	default:
		return nil, nil
	}
}
