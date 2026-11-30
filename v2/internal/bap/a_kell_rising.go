package bap

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	aKellRisingMission      uint32 = 0x77151182
	aKellRisingCoves        uint32 = 0x6d57825c
	aKellRisingDock         uint32 = 0x53a9d3d7
	aKellRisingDen          uint32 = 0xa4930efa
	aKellRisingInitialSpawn uint32 = 0x7d89a6cd
)

var aKellRisingSelection = DirectorSelection{ActivityHash: 0xaec1f80e, ActivityType: directorActivityTypeStory}

var aKellRisingPhases = [...]uint32{0x65f53ec3, 0x56a79740, 0x44712d89, 0xdd142d39, 0x23685e15}

func aKellRisingLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	if phase >= 0 && int(phase) < len(aKellRisingPhases) {
		life.PhaseHash = aKellRisingPhases[phase]
	}
	life.MapBubble = 1
	if phase == 1 {
		life.MapBubble = 6
	} else if phase >= 2 {
		life.MapBubble = 23
	}
	return life
}

func aKellRisingDefinition() activityDefinition {
	spec := aKellRisingSpec()
	adapter := spec.adapter()
	adapter.Input = aKellRisingWalkerTerminalInput(adapter.Input)
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: aKellRisingMission,
		ObjectiveName:     "phase_baby_dock_main.pike_trigger_volume_objective._player_objective",
		Playable:          WorldLoadReference{Unknown00: 1, Index: 8, Hash: aKellRisingInitialSpawn},
		InitialPhaseHash:  aKellRisingPhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: aKellRisingPhases[0],
	}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: aKellRisingRespawnRestriction},
		Kind:               "a-kell-rising", Catalog: "a-kell-rising", WorldCatalog: "venus_world", Destination: "venus",
		MissionLevel: 16, Adapter: adapter, StoryProtocol: true, Completes: true, RewardItems: []uint16{},
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 211, ActivityIdentifier: "mission_pursuit", BubbleCount: 29, DisabledBubbles: []int{14, 19},
			PrimaryChecksum: 0x894f8cef, WorldChecksum: 0xe24950ec,
			// The source-named primary insertion near Pikes is reconstructed.
			// Actual Current, Ready and Started still admit every scene.
			InitialInsertion: 8, InitialSpawnHash: aKellRisingInitialSpawn, InitialVariables: missionObjectiveVariables(),
		},
	}
	// The final cave is the guide-supported restricted encounter. Earlier
	// Walker and pursuit scenes retain their ordinary respawn behavior.
	definition.Checkpoints = spec.checkpointPolicy(aKellRisingSelection, map[string]checkpointEncounter{
		"den": {Scene: checkpointScenePolicy{Index: 184, Registry: storyCommonRegistry, EntryPhaseIndex: 2},
			Phases: []string{"den-approach", "den-intro", "den-captains", "defense-1", "defense-2", "defense-3"}},
	}, 4*time.Second, aKellRisingLifetime)
	return definition
}

type aKellRisingTrigger struct {
	ID, Name string
	Map      int32
	Registry uint32
}

var aKellRisingTriggers = []aKellRisingTrigger{
	{"pikes", "phase_baby_dock_main.pike_trigger_volume_objective._player_trigger", 1, aKellRisingMission},
	{"pool", "phase_baby_dock_main.pool_trigger_volume_objective._player_trigger", 1, aKellRisingMission},
	{"skolas-approach", "phase_dock_main.skolas_trigger_volume_objective._player_trigger", 6, aKellRisingMission},
	{"summit", "phase_dock_main.summit_trigger_volume_objective._player_trigger", 6, aKellRisingMission},
	{"ledge", "phase_thieves_den_main.ledge_trigger_volume_objective._player_trigger", 23, aKellRisingMission},
	{"den-flee", "skolas_flee_player_trigger", 23, aKellRisingDen},
}

func aKellRisingSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "a-kell-rising", Definition: game.AKellRisingDefinition,
		ResultsPhaseIndex: 4, Initialize: aKellRisingInitial, Effects: aKellRisingEffects}
	for _, mapBubble := range []int32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28} {
		id := fmt.Sprintf("route-%d", mapBubble)
		switch mapBubble {
		case 1:
			id = "coves"
		case 6:
			id = "dock"
		case 23:
			id = "den"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, trigger := range aKellRisingTriggers {
			if trigger.Map == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID, Registry: trigger.Registry, Name: trigger.Name, Family: 29})
			}
		}
		for _, encounter := range aKellRisingEncounters {
			if encounter.MapBubble != mapBubble {
				continue
			}
			for _, group := range encounter.Groups {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		if mapBubble == 1 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "walker", Registry: aKellRisingCoves,
				Name: "pool_spider_tank_squad__spider_tank", Family: 2, CombatantHash: 0xd7b4adea, RequireDeathWitness: true})
		} else if mapBubble == 6 || mapBubble == 23 {
			registry := aKellRisingDock
			if mapBubble == 23 {
				registry = aKellRisingDen
			}
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "skolas", Registry: registry,
				Name: "skolas_squad__skolas", Family: 2, CombatantHash: 0x48aaa134})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func aKellRisingInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := aKellRisingLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, aKellRisingMission, aKellRisingCoves, aKellRisingDock, aKellRisingDen},
		Lifetime:   life, EnableTriggers: false,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, sensor := range scene.Sensors {
		key, err := sensor.sensorKey()
		if err != nil {
			return nil, nil, err
		}
		if key.Key != aKellRisingCoves && key.Key != aKellRisingDock && key.Key != aKellRisingDen && key.Key != aKellRisingMission {
			continue
		}
		var state missionSensorState
		switch sensor.Variant {
		case 2:
			state = ActorSensorState{}
		case 4:
			// The laserweb/pushers are Basic entities, not DeviceGroup motion
			// consumers. Only the exact fallen door receives channel2 later.
			state = ObjectInitialState{Enabled: true}
		case 40:
			state = PerformanceSensorState{Command: &PerformanceCommand{Task: EmptyDefinitionHash, State: EmptyDefinitionHash},
				Arguments: resourcePointer([]PerformanceArgument{})}
		}
		if state != nil {
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: sensor.Name, Family: sensor.Variant, State: state})
		}
	}
	return annotations, commands, nil
}

type aKellRisingObjective struct {
	ID, Name string
	Phase    int32
	Map      int32
	Target   SensorReference
}

var aKellRisingObjectives = []aKellRisingObjective{
	{"pikes", "phase_baby_dock_main.pike_trigger_volume_objective._player_objective", 0, 1, SensorReference{aKellRisingMission, 29, 50}},
	{"pool", "phase_baby_dock_main.pool_trigger_volume_objective._player_objective", 0, 1, SensorReference{aKellRisingMission, 29, 51}},
	{"walker", "phase_baby_dock_main.kill_tank_generic_objective._player_objective", 0, 1, SensorReference{aKellRisingCoves, 2, 4}},
	{"skolas", "phase_dock_main.skolas_trigger_volume_objective._player_objective", 1, 6, SensorReference{aKellRisingMission, 29, 52}},
	{"damage", "phase_dock_main.damage_skolas_generic_objective._player_objective", 1, 6, SensorReference{aKellRisingDock, 2, 11}},
	{"summit", "phase_dock_main.summit_trigger_volume_objective._player_objective", 1, 6, SensorReference{aKellRisingMission, 29, 53}},
	{"summit-clear", "phase_dock_main.kill_summit_generic_objective._player_objective", 1, 6, SensorReference{aKellRisingDock, 1, 30}},
	{"ledge", "phase_thieves_den_main.ledge_trigger_volume_objective._player_objective", 2, 23, SensorReference{aKellRisingMission, 29, 54}},
	{"pit", "phase_thieves_den_boss.kill_pit_generic_objective._player_objective", 3, 23, SensorReference{aKellRisingDen, 1, 6}},
	{"mesa", "phase_thieves_den_boss.kill_mesa_generic_objective._player_objective", 3, 23, SensorReference{aKellRisingDen, 1, 26}},
}

func aKellRisingObjectiveCommands(id string) ([]storySensorCommand, error) {
	var selected *aKellRisingObjective
	for i := range aKellRisingObjectives {
		if aKellRisingObjectives[i].ID == id {
			selected = &aKellRisingObjectives[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown A Kell Rising objective %q", id)
	}
	commands := []storySensorCommand{
		{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: aKellRisingLifetime(selected.Phase)},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: resourcePointer([]uint32{})},
	}
	for _, objective := range aKellRisingObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(), MapBubble: selected.Map, Target: selected.Target})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: aKellRisingMission, Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func aKellRisingTriggerCommands(active ...string) []storySensorCommand {
	var commands []storySensorCommand
	for _, trigger := range aKellRisingTriggers {
		enabled := false
		for _, name := range active {
			enabled = enabled || name == trigger.ID
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: trigger.Registry, Name: trigger.Name, Family: 29, State: TriggerInitialState{Enabled: enabled}})
	}
	return commands
}

func aKellRisingEscape(registry uint32, snapshot map[string]any) ([]storySensorCommand, error) {
	// The typed interface names captain_rifle_ultra_escape.sequence.tft and
	// admits taskd5b8056c under the existing performance categoryafb11a12.
	// Command state9a5f60c9 is the shared established performance-start value;
	// it is not a client acknowledgement or an authored escape duration.
	epoch, present := snapshot["sceneEpoch"].(float64)
	if !present || epoch < 1 || epoch > math.MaxInt32 || math.Trunc(epoch) != epoch {
		return nil, fmt.Errorf("escape has no bounded A Kell Rising scene generation")
	}
	generation := int32(epoch)
	return []storySensorCommand{{Role: 1, Registry: registry, Name: "skolas_flee_performance", Family: 40,
		State: PerformanceSensorState{Command: &PerformanceCommand{Task: 0xd5b8056c, State: 0x9a5f60c9, Generation: generation},
			Arguments: resourcePointer([]PerformanceArgument{})}}}, nil
}

func aKellRisingEarnedDoor(snapshot map[string]any) []storySensorCommand {
	if snapshot["scene"] != "dock" || snapshot["deckCleared"] != true {
		return nil
	}
	return []storySensorCommand{{Role: 1, Registry: aKellRisingMission, Name: "phase_dock_main.fallen_door_object", Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}}}
}

func aKellRisingEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := aKellRisingMusicCommands(command, snapshot); handled {
		return commands, err
	}
	if command.Type == "encounter.activate" && strings.HasSuffix(command.Objective, "-restore") {
		id := strings.TrimSuffix(command.Objective, "-restore")
		commands, err := aKellRisingCohort(id, snapshot, true)
		if err != nil {
			return nil, err
		}
		return append(commands, aKellRisingEarnedDoor(snapshot)...), nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0x77151182, command); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		return aKellRisingObjectiveCommands(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, nil
	}
	var commands []storySensorCommand
	var err error
	switch command.Objective {
	case "coves-approach":
		commands = aKellRisingTriggerCommands("pikes", "pool")
	case "walker", "walker-retired":
		commands, err = aKellRisingFixed("walker", command.Objective == "walker-retired")
	case "deck", "summit-clear", "den-captains", "defense-1", "defense-2", "defense-3":
		commands, err = aKellRisingCohort(command.Objective, snapshot)
	case "dock-approach":
		commands = aKellRisingTriggerCommands("skolas-approach")
	case "skolas":
		commands, err = aKellRisingFixed("dock-skolas", false)
	case "dock-flee":
		commands, err = aKellRisingEscape(aKellRisingDock, snapshot)
		commands = append(commands, aKellRisingTriggerCommands("summit")...)
	case "pursuit":
		commands, err = aKellRisingCohort("pursuit", snapshot)
		commands = append(commands, aKellRisingTriggerCommands("summit")...)
	case "den-approach":
		commands = aKellRisingTriggerCommands("ledge")
	case "den-intro":
		commands, err = aKellRisingFixed("den-skolas", false)
		commands = append(commands, aKellRisingTriggerCommands("den-flee")...)
	case "den-flee":
		commands, err = aKellRisingEscape(aKellRisingDen, snapshot)
	default:
		return nil, fmt.Errorf("unknown A Kell Rising encounter %q", command.Objective)
	}
	if err != nil {
		return nil, err
	}
	return append(commands, aKellRisingEarnedDoor(snapshot)...), nil
}
