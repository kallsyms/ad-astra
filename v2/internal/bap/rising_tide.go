package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	risingTideMission      uint32 = 0x0c4fdbf5
	risingTideNarrative    uint32 = 0x04e6ac69
	risingTideBattleground uint32 = 0x61f2c2cd
	risingTideLobby        uint32 = 0xf2d4113c
	risingTideSubway       uint32 = 0xc38f3243
)

var marsRisingTideActivity = DirectorSelection{ActivityHash: 0x53ad8483, ActivityType: directorActivityTypeStory}

// Literal scenario80d0007e+3c order, independently of reconstructed demand.
var risingTidePhases = [...]string{
	"phase_m06_battleground_goto", "phase_m06_battleground", "phase_m06_lobby_goto",
	"phase_m06_lobby_s", "phase_m06_lobby_n", "phase_m06_subway_goto",
	"phase_m06_subway", "phase_m06_subway_close",
}

func risingTideLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(risingTidePhases) {
		life.PhaseHash = authoredNameHash(risingTidePhases[index])
	}
	life.MapBubble = 1
	if index >= 2 && index <= 4 {
		life.MapBubble = 12
	} else if index >= 5 {
		life.MapBubble = 22
	}
	return life
}

func risingTideDefinition() activityDefinition {
	spec := risingTideSpec()
	adapter := spec.adapter()
	adapter.Input = risingTideMonitorInput(adapter.Input)
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: risingTideMission, ObjectiveName: "phase_m06_battleground_goto.pf_objective_battleground_goto._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 144, Hash: EmptyDefinitionHash},
		InitialPhaseHash: authoredNameHash(risingTidePhases[0]), PlayablePhaseIndex: 0, PlayablePhaseHash: authoredNameHash(risingTidePhases[0]),
	}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: risingTideRespawnRestriction},
		Kind:               "rising-tide", Catalog: "rising-tide", Destination: "mars", WorldCatalog: "mars_world", MissionLevel: 17,
		Mission: adapter, StoryProtocol: true, Completes: true, RewardItems: []uint16{},
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 199, ActivityIdentifier: "act_mars_m06_subway", BubbleCount: 29,
			// Barrens/default insertion follows the retail opening; its map identity
			// is source-backed and the insertion itself is reconstruction policy.
			InitialInsertion: 144, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0x744b1b35, WorldChecksum: 0x325c4bed, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(marsRisingTideActivity, map[string]checkpointEncounter{
		"lobby": {Scene: checkpointScenePolicy{Index: 96, Registry: storyCommonRegistry, EntryPhaseIndex: 3},
			Phases: []string{"lobby", "reach-south", "south", "north", "reach-subway"}},
		"subway": {Scene: checkpointScenePolicy{Index: 176, Registry: storyCommonRegistry, EntryPhaseIndex: 6},
			Phases: []string{"reach-subway", "subway", "clear-vex", "claim"}},
	}, 4*time.Second, risingTideLifetime)
	return definition
}

type risingTideTrigger struct {
	ID, Name string
	Map      int32
	Reporter int
}

var risingTideTriggers = []risingTideTrigger{
	{"battleground", "phase_m06_battleground_goto.pf_objective_battleground_goto._player_trigger", 1, 2},
	{"lobby", "phase_m06_lobby_goto.pf_objective_lobby_goto._player_trigger", 12, 0},
	{"south", "phase_m06_lobby_s.pf_objective_lobby_s_trigger._player_trigger", 12, 0},
	{"north", "phase_m06_lobby_n.pf_objective_lobby_n_trigger._player_trigger", 12, 0},
	{"subway", "phase_m06_subway_goto.pf_objective_subway_goto._player_trigger", 22, 0},
}

type risingTideInteraction struct {
	ID, Name, Filter string
	Registry, Token  uint32
	Map              int32
	Role, FilterSlot int
}

var risingTideInteractions = []risingTideInteraction{
	{"scan", "pf_placement_m06_interact._object", "pf_placement_m06_interact._object_filter", risingTideBattleground, 0x1a58bfcd, 1, 2, 68},
	{"claim", "phase_m06_subway_close.pf_placement_subway_interact._object", "phase_m06_subway_close.pf_placement_subway_interact._object_filter", risingTideMission, 0xb0327a81, 22, 1, 36},
}

func risingTideSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "rising-tide", Definition: game.RisingTideDefinition,
		ResultsPhaseIndex: 7, Initialize: risingTideInitialize, Effects: risingTideEffects}
	for mapBubble := int32(0); mapBubble < 29; mapBubble++ {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 18:
			id = "barrens"
		case 1:
			id = "battleground"
		case 12:
			id = "lobby"
		case 22:
			id = "subway"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, trigger := range risingTideTriggers {
			if trigger.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID,
					Registry: risingTideMission, Name: trigger.Name, Family: 29, ReportRole: trigger.Reporter})
			}
		}
		for _, trigger := range risingTideAVTriggers {
			if trigger.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID,
					Registry: trigger.Registry, Name: trigger.Name, Family: 29})
			}
		}
		for _, interaction := range risingTideInteractions {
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
		for _, cohortID := range risingTideCohortOrder {
			cohort := risingTideCohorts[cohortID]
			if cohort.MapBubble != mapBubble {
				continue
			}
			for _, group := range cohort.Groups {
				binding := authoredStrikeBinding{ID: group.Name, Registry: cohort.Registry, Name: group.Name, Family: 1}
				if mapBubble == 1 {
					binding.Role = 2
					binding.Catalog = "mars_world"
				}
				scene.Bindings = append(scene.Bindings, binding)
			}
		}
		for _, actor := range risingTideFixedActors {
			if actor.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID,
					Registry: actor.Registry, Name: actor.Name, Family: 2, CombatantHash: actor.Combatant, RequireDeathWitness: true})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	spec.ActorCohorts = []authoredStrikeActorCohort{{ID: "transfer-gates", Scene: "subway",
		Actors: []string{"gate-1", "gate-2", "gate-3", "gate-4", "gate-5"}, TerminalClass: authoredStrikeActorCohortGateObject, RecoverCancelledCheckpoint: true}}
	return spec
}

func risingTideInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	registries := []uint32{storyCommonRegistry, risingTideMission, risingTideNarrative}
	if scene.MapBubble == 12 {
		registries = append(registries, risingTideLobby)
	} else if scene.MapBubble == 22 {
		registries = append(registries, risingTideSubway)
	}
	lifetime := risingTideLifetime(0)
	lifetime.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{Registries: registries, Lifetime: lifetime})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 22 {
		batch, err := risingTideInteractionCommands(22, "", nil)
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, batch...)
	}
	physical, err := risingTidePhysicalCommands(scene.MapBubble, nil)
	if err != nil {
		return nil, nil, err
	}
	return annotations, append(commands, physical...), nil
}

func risingTideTriggerEnabled(id string, snapshot map[string]any) bool {
	switch id {
	case "battleground":
		return snapshot["battlegroundReached"] != true && snapshot["scanScanned"] != true
	case "lobby":
		return snapshot["scanScanned"] == true && snapshot["lobbyReached"] != true
	case "south":
		return snapshot["lobbyReached"] == true && snapshot["southReached"] != true
	case "north":
		return snapshot["southReached"] == true && snapshot["northReached"] != true
	case "subway":
		return snapshot["northReached"] == true && snapshot["subwayReached"] != true
	default:
		return false
	}
}

func risingTideInteractionCommands(mapBubble int32, enabledID string, snapshot map[string]any) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	for _, interaction := range risingTideInteractions {
		if interaction.Map != mapBubble {
			continue
		}
		object := initialFilteredInteraction(StorySensorKey{interaction.Registry, 33, interaction.FilterSlot})
		object.Enabled = interaction.ID == enabledID
		if snapshot[interaction.ID+"Scanned"] == true {
			// The wrapper still owns physical DeviceGroup motion after consumption.
			object.Enabled = true
			var err error
			object, err = object.withDeviceChannelTargets([]DeviceChannelTarget{{Channel: 0, Target: 0}, {Channel: objectDeviceMotionChannel, Target: 1}})
			if err != nil {
				return nil, err
			}
		}
		commands = append(commands,
			storySensorCommand{Role: interaction.Role, Registry: interaction.Registry, Name: interaction.Filter, Family: 33, State: interactionTokenFilter(interaction.Token)},
			storySensorCommand{Role: interaction.Role, Registry: interaction.Registry, Name: interaction.Name, Family: 4, State: object})
	}
	return commands, nil
}

func risingTidePlayerTokens(id string) storySensorCommand {
	tokens := []uint32{}
	for _, interaction := range risingTideInteractions {
		if interaction.ID == id {
			tokens = append(tokens, interaction.Token)
		}
	}
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

// Motion demand and its ordinary polarity are reconstruction policy; the
// physical wrappers remain enabled independently of consumed interactions.
func risingTidePhysicalCommands(mapBubble int32, snapshot map[string]any) ([]storySensorCommand, error) {
	var commands []storySensorCommand
	var registry uint32
	names := []string{}
	opened := false
	role := 1
	if mapBubble == 1 {
		registry = risingTideBattleground
		names = []string{"o_m06_norender_scan", "o_vex_block_network_a"}
		opened = snapshot["scanScanned"] == true
		role = 2
	}
	if mapBubble == 22 {
		registry = risingTideMission
		names = []string{"o_m06_subway_vexblock_a"}
		opened = snapshot["gatesCleared"] == true
	}
	target := float32(0)
	if opened {
		target = 1
	}
	for _, name := range names {
		if role == 2 && snapshot == nil {
			continue
		}
		state, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets([]DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}})
		if err != nil {
			return nil, err
		}
		commands = append(commands, storySensorCommand{Role: role, Registry: registry, Name: name, Family: 4, State: state})
	}
	return commands, nil
}

type risingTideObjective struct {
	ID, Name string
	Phase    int32
	Point    int16
	Map      int32
	Position [3]float32
}

// Authored HUD points are not safe standing floors.
var risingTideObjectives = []risingTideObjective{
	{"battleground", "phase_m06_battleground_goto.pf_objective_battleground_goto._player_objective", 0, 52, 1, [3]float32{122, -543, -4.176265239715576}},
	{"scan", "phase_m06_battleground.pf_objective_battleground_interact._player_objective", 1, 37, 1, [3]float32{-12.399703979492188, -596.4846801757812, -6.7666497230529785}},
	{"lobby", "phase_m06_lobby_goto.pf_objective_lobby_goto._player_objective", 2, 38, 12, [3]float32{224.5, -770, -144}},
	{"south", "phase_m06_lobby_s.pf_objective_lobby_s_trigger._player_objective", 3, 54, 12, [3]float32{120.5, -800, -145}},
	{"north", "phase_m06_lobby_n.pf_objective_lobby_n_trigger._player_objective", 4, 67, 12, [3]float32{120.5, -800, -145}},
	{"subway", "phase_m06_subway_goto.pf_objective_subway_goto._player_objective", 5, 39, 22, [3]float32{23.5, -758.5, -149.5}},
	{"gates", "phase_m06_subway.pf_objective_kill_warp_gates._player_objective", 6, 45, 22, [3]float32{-72.5, -607, -159}},
	{"vex", "phase_m06_subway.pf_objective_generic_clear._player_objective", 6, 43, 22, [3]float32{-61, -637.75, -156.75}},
	{"claim", "phase_m06_subway_close.pf_objective_subway_interact._player_objective", 7, 56, 22, [3]float32{-62.155208587646484, -638.0492553710938, -159.31166076660156}},
}

func risingTideObjectiveCommands(id string) ([]storySensorCommand, error) {
	var selected *risingTideObjective
	for index := range risingTideObjectives {
		if risingTideObjectives[index].ID == id {
			selected = &risingTideObjectives[index]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Rising Tide objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: risingTideLifetime(selected.Phase)}}
	for _, objective := range risingTideObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{risingTideMission, 44, objective.Point}, MapBubble: objective.Map, Position: objective.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: risingTideMission, Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func risingTideEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := risingTidePresentationCommands(command, snapshot); handled {
		return commands, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0x04e6ac69, command); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		commands, err := risingTideObjectiveCommands(command.Objective)
		if err != nil {
			return nil, err
		}
		if snapshot["scene"] == "lobby" && snapshot["phase"] == "reach-subway" && command.Objective == "subway" {
			// The retail exit tunnel remains restricted while the next
			// objective points into Tharsis Junction. Preserve that F32
			// destination and every lifetime field except its current map.
			for index := range commands {
				life, ok := commands[index].State.(ActivityLifetimeState)
				if commands[index].Family == 16 && ok && life.Phase == ActivityLifetimePlaying {
					life.MapBubble = 12
					commands[index].State = life
				}
			}
		}
		return commands, nil
	case "encounter.activate":
		return risingTidePopulation(command.Objective, snapshot)
	default:
		return nil, nil
	}
}
