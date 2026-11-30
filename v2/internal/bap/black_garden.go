package bap

import (
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	blackGardenMission   uint32 = 0xf937a69b
	blackGardenNarrative uint32 = 0xe44359c7
	blackGardenValley    uint32 = 0x866b68df
	blackGardenCatacombs uint32 = 0xc1c8a8ac
	blackGardenUpper     uint32 = 0x975aff36
	blackGardenLower     uint32 = 0x369a44dd
	// Start816ce0b4 and destination809c43a8 each have a non-inverted
	// 808026a0 identifier filter. Native F12 apply copies ObjectTokens
	// into the same actor list checked at both ends by00508edc.
	blackGardenPortalToken            uint32 = 0xe80a9810
	blackGardenPortalDestinationToken uint32 = 0x530db6cc
)

var marsBlackGardenActivity = DirectorSelection{ActivityHash: 0x53ad8482, ActivityType: directorActivityTypeStory}

// Literal scenario80d000a4+3c order. Encounter scheduling remains reconstruction.
var blackGardenPhases = [...]string{
	"phase_plains", "phase_valley", "phase_catacombs", "phase_uppergarden",
	"phase_lowergarden", "phase_lowergarden_cinematic", "phase_lowergarden_hopdown",
	"phase_lowergarden_darkness", "phase_lowergarden_climax", "phase_lowergarden_final",
}

func blackGardenLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(blackGardenPhases) {
		life.PhaseHash = authoredNameHash(blackGardenPhases[index])
	}
	life.MapBubble = 18
	if index == 1 {
		life.MapBubble = 26
	} else if index == 2 {
		life.MapBubble = 4
	} else if index == 3 {
		life.MapBubble = 25
	} else if index >= 4 {
		life.MapBubble = 13
	}
	return life
}

func blackGardenDefinition() activityDefinition {
	spec := blackGardenSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: blackGardenMission, ObjectiveName: "phase_valley.sp_objective_goto._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 144, Hash: EmptyDefinitionHash},
		InitialPhaseHash: authoredNameHash(blackGardenPhases[0]), PlayablePhaseIndex: 0,
		PlayablePhaseHash: authoredNameHash(blackGardenPhases[0]),
	}
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "heart", Registry: blackGardenMission,
		SensorName: "phase_lowergarden_cinematic.sp_cinematic_bookend._cinematic",
		Scene:      WorldLoadReference{Unknown00: 1, Index: 105, Hash: EmptyDefinitionHash},
		// The map13 movie state is authored. Ordinary return/default spawn is
		// reconstruction and still requires actual fresh admission.
		Return:       resourcePointer(WorldLoadReference{Unknown00: 1, Index: 104, Hash: EmptyDefinitionHash}),
		RetiredEvent: "black-garden.heart.retired", PhaseIndex: 5, PhaseHash: authoredNameHash(blackGardenPhases[5]),
	}}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: blackGardenRespawnRestriction},
		Kind:               "black-garden", Catalog: "black-garden", Destination: "mars", WorldCatalog: "mars_world", MissionLevel: 18,
		Adapter: adapter, StoryProtocol: true, Completes: true, RewardItems: []uint16{},
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 201, ActivityIdentifier: "act_mars_m07_lowergarden", BubbleCount: 29,
			InitialInsertion: 144, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x1208cc7b, WorldChecksum: 0x325c4bed, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(marsBlackGardenActivity, map[string]checkpointEncounter{
		"upper": {Scene: checkpointScenePolicy{Index: 200, Registry: storyCommonRegistry, EntryPhaseIndex: 3},
			Phases: []string{"upper", "cyclops", "reach-pit", "hydra", "reach-lower"}},
		"lower": {Scene: checkpointScenePolicy{Index: 104, Registry: storyCommonRegistry, EntryPhaseIndex: 4},
			Phases: []string{"clusters", "conflux", "heart", "heart-cinematic", "worshippers", "reach-boss", "progeny-a", "progeny-b", "progeny-c"}},
	}, 4*time.Second, blackGardenLifetime)
	return definition
}

type blackGardenTrigger struct {
	ID, Name string
	Map      int32
	Reporter int
}

var blackGardenTriggers = []blackGardenTrigger{
	{"valley", "phase_valley.sp_objective_goto._player_trigger", 26, 2},
	{"gate", "phase_valley.sp_objective_gate._player_trigger", 26, 2},
	{"catacombs", "phase_catacombs.sp_objective_goto._player_trigger", 4, 0},
	{"upper", "phase_uppergarden.pt_start", 25, 0},
	{"pit", "phase_uppergarden.sp_objective_pit._player_trigger", 25, 0},
	{"lower", "phase_lowergarden.sp_objective_goto._player_trigger", 13, 0},
	{"heart", "phase_lowergarden.sp_objective_heart_goto._player_trigger", 13, 0},
	{"boss", "phase_lowergarden_darkness.pt_boss", 13, 0},
}

type blackGardenInteraction struct {
	ID, Name, Filter   string
	Token              uint32
	Index, FilterIndex int
}

var blackGardenInteractions = []blackGardenInteraction{
	{"west", "sp_placement_glyphs._objects[0]", "sp_placement_glyphs._object_filters[0]", 0x2d8f17df, 63, 87},
	{"east", "sp_placement_glyphs._objects[1]", "sp_placement_glyphs._object_filters[1]", 0xf348e09a, 64, 88},
	{"conflux", "sp_placement_kiosk._object", "sp_placement_kiosk._object_filter", 0xe2e80144, 65, 91},
}

func blackGardenSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "black-garden", Definition: game.BlackGardenDefinition,
		ResultsPhaseIndex: 9, Initialize: blackGardenInitialize, Effects: blackGardenEffects}
	for mapBubble := int32(0); mapBubble < 29; mapBubble++ {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 18:
			id = "barrens"
		case 26:
			id = "valley"
		case 4:
			id = "catacombs"
		case 25:
			id = "upper"
		case 13:
			id = "lower"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		for _, trigger := range blackGardenTriggers {
			if trigger.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID, Registry: blackGardenMission,
					Name: trigger.Name, Family: 29, ReportRole: trigger.Reporter})
			}
		}
		if mapBubble == 13 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "narrative-spire", Registry: blackGardenLower,
				Name: "pt_center", Family: 29})
			for _, interaction := range blackGardenInteractions {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: interaction.ID, Registry: blackGardenLower,
					Name: interaction.Name, Family: 4, Role: 1, InteractionToken: interaction.Token})
			}
		}
		for _, cohortID := range blackGardenCohortOrder {
			cohort := blackGardenCohorts[cohortID]
			if cohort.MapBubble != mapBubble {
				continue
			}
			for _, group := range cohort.Groups {
				binding := authoredStrikeBinding{ID: group.Name, Registry: cohort.Registry, Name: group.Name, Family: 1}
				if mapBubble == 26 {
					binding.Role, binding.Catalog = 2, "mars_world"
				}
				scene.Bindings = append(scene.Bindings, binding)
			}
		}
		for _, actor := range blackGardenFixedActors {
			if actor.Map == mapBubble && actor.Required {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Name, Family: 2, CombatantHash: actor.Combatant, RequireDeathWitness: true})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	// Keep the separately declared movie constructor and all future scenes.
	spec.Scenes = append(spec.Scenes, authoredStrikeScene{ID: "heart-movie", Index: 105,
		Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}})
	return spec
}

func blackGardenInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	registries := []uint32{storyCommonRegistry, blackGardenMission, blackGardenNarrative}
	switch scene.MapBubble {
	case 4:
		registries = append(registries, blackGardenCatacombs)
	case 25:
		registries = append(registries, blackGardenUpper)
	case 13:
		registries = append(registries, blackGardenLower)
	}
	life := blackGardenLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{Registries: registries, Lifetime: life})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 13 && scene.StateIndex == 0 {
		batch, err := blackGardenInteractionCommands(nil)
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, batch...)
	}
	physical, err := blackGardenPhysicalCommands(scene.MapBubble, scene.StateIndex, nil)
	return annotations, append(commands, physical...), err
}

func blackGardenInteractionCommands(snapshot map[string]any) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, interaction := range blackGardenInteractions {
		armed := snapshot["lowerReached"] == true && snapshot["confluxScanned"] != true
		if interaction.ID == "conflux" {
			armed = armed && snapshot["westScanned"] == true && snapshot["eastScanned"] == true
		}
		consumed := snapshot[interaction.ID+"Scanned"] == true
		object := initialFilteredInteraction(StorySensorKey{blackGardenLower, 33, interaction.FilterIndex})
		object.Enabled = armed && !consumed
		if consumed {
			// Keep the physical DeviceGroup after consuming only its token/channel.
			object.Enabled = true
			var err error
			object, err = object.withDeviceChannelTargets([]DeviceChannelTarget{{Channel: 0, Target: 0}, {Channel: objectDeviceMotionChannel, Target: 1}})
			if err != nil {
				return nil, err
			}
		}
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: blackGardenLower, Name: interaction.Filter, Family: 33, State: interactionTokenFilter(interaction.Token)},
			storySensorCommand{Role: 1, Registry: blackGardenLower, Name: interaction.Name, Family: 4, State: object})
	}
	return commands, nil
}

func blackGardenPlayerTokens(snapshot map[string]any) storySensorCommand {
	tokens := []uint32{}
	if snapshot["scene"] == "valley" && snapshot["phase"] == "gate" &&
		snapshot["gateGuardsCleared"] == true && snapshot["gateEntered"] != true && snapshot["completed"] != true {
		tokens = append(tokens, blackGardenPortalToken, blackGardenPortalDestinationToken)
	}
	if snapshot["scene"] == "lower" && snapshot["lowerReached"] == true && snapshot["confluxScanned"] != true {
		for _, interaction := range blackGardenInteractions {
			if interaction.ID == "conflux" {
				if snapshot["westScanned"] == true && snapshot["eastScanned"] == true {
					tokens = append(tokens, interaction.Token)
				}
			} else if snapshot[interaction.ID+"Scanned"] != true {
				tokens = append(tokens, interaction.Token)
			}
		}
	}
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

type blackGardenObjective struct {
	ID, Name string
	Phase    int32
	Point    int16
	Map      int32
	Position [3]float32
}

// HUD points are independently pinned source positions, never standing floors.
var blackGardenObjectives = []blackGardenObjective{
	{"valley", "phase_valley.sp_objective_goto._player_objective", 1, 91, 26, [3]float32{-639.8280029296875, -411.29888916015625, -67.00133514404297}},
	{"gate-guards", "phase_valley.sp_objective_kill._player_objective", 1, 97, 26, [3]float32{-614.054443359375, -400.57806396484375, -70.63897705078125}},
	{"gate", "phase_valley.sp_objective_gate._player_objective", 1, 80, 26, [3]float32{-639.8341674804688, -411.3260803222656, -67.08341217041016}},
	{"catacombs", "phase_catacombs.sp_objective_goto._player_objective", 2, 99, 4, [3]float32{-280.5502624511719, -826.23974609375, -180.95941162109375}},
	{"upper", "phase_uppergarden.sp_objective_pit._player_objective", 3, 71, 25, [3]float32{-375.62890625, -841.8924560546875, -185.94247436523438}},
	{"hydra", "phase_uppergarden.sp_objective_kill._player_objective", 3, 107, 25, [3]float32{-398.7810363769531, -831.114501953125, -188.5664825439453}},
	{"lower", "phase_lowergarden.sp_objective_goto._player_objective", 4, 84, 13, [3]float32{-785.1702880859375, -1215.1534423828125, -248.92724609375}},
	{"clusters", "phase_lowergarden.sp_objective_glyphs._player_objective", 4, 86, 13, [3]float32{-734.7036743164062, -1166.633544921875, -259.9988098144531}},
	{"conflux", "phase_lowergarden.sp_objective_kiosk._player_objective", 4, 96, 13, [3]float32{-785.169921875, -1215.160888671875, -248.9368438720703}},
	{"heart", "phase_lowergarden.sp_objective_heart_goto._player_objective", 4, 108, 13, [3]float32{-863.1909790039062, -1292.800048828125, -266.6032409667969}},
	{"worshippers", "phase_lowergarden_hopdown.sp_objective_kill._player_objective", 6, 108, 13, [3]float32{-863.1909790039062, -1292.800048828125, -266.6032409667969}},
	{"progeny-a", "phase_lowergarden_darkness.sp_objective_kill._player_objective", 7, 108, 13, [3]float32{-863.1909790039062, -1292.800048828125, -266.6032409667969}},
	{"progeny-b", "phase_lowergarden_climax.sp_objective_kill._player_objective", 8, 108, 13, [3]float32{-863.1909790039062, -1292.800048828125, -266.6032409667969}},
}

func blackGardenObjectiveCommands(id string) ([]storySensorCommand, error) {
	var selected *blackGardenObjective
	for index := range blackGardenObjectives {
		if blackGardenObjectives[index].ID == id {
			selected = &blackGardenObjectives[index]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Black Garden objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: blackGardenLifetime(selected.Phase)}}
	for _, objective := range blackGardenObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{blackGardenMission, 44, objective.Point}, MapBubble: objective.Map, Position: objective.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: blackGardenMission, Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func blackGardenEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := blackGardenAudioCommands(command); handled {
		return commands, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0xe44359c7, command); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return blackGardenObjectiveCommands(command.Objective)
	case "encounter.activate":
		if actor, found := strings.CutPrefix(command.Objective, "recover-actor/"); found {
			return blackGardenRecoverActorCommands(actor, snapshot)
		}
		return blackGardenPopulation(command.Objective, snapshot)
	default:
		return nil, nil
	}
}
