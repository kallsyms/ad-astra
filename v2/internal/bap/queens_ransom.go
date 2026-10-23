package bap

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	queensRansomMission uint32 = 0x532e5a33
	queensRansomLower   uint32 = 0x253d3c66
	queensRansomTop     uint32 = 0x8a595800
)

var queensRansomSelection = DirectorSelection{ActivityHash: 0x60391bdf, ActivityType: directorActivityTypeStory}
var queensRansomPhases = [...]uint32{0xe26ffdae, 0xf9f3f793, 0x4e024355, 0xdc1776b2, 0x56698cef, 0xeb77b04c}

func queensRansomLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	if phase >= 0 && int(phase) < len(queensRansomPhases) {
		life.PhaseHash = queensRansomPhases[phase]
	}
	life.MapBubble = 12
	if phase >= 2 {
		life.MapBubble = 24
	}
	return life
}

func queensRansomDefinition() activityDefinition {
	spec := queensRansomSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: queensRansomMission,
		ObjectiveName:     "phase_lower_tower_main.pf_enter_lower_tower._player_objective",
		Playable:          WorldLoadReference{Unknown00: 1, Index: 224, Hash: EmptyDefinitionHash},
		InitialPhaseHash:  queensRansomPhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: queensRansomPhases[0],
	}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: queensRansomRespawnRestriction},
		Kind:               "queens-ransom", Catalog: "queens-ransom", WorldCatalog: "venus_world", Destination: "venus",
		MissionLevel: 24, Mission: adapter, StoryProtocol: true, Completes: true, RewardItems: []uint16{},
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 215, ActivityIdentifier: "mission_traitor", BubbleCount: 29, DisabledBubbles: []int{14, 19},
			PrimaryChecksum: 0xf51a71bc, WorldChecksum: 0xe24950ec,
			// Waking Ruins is the source-named opening. Empty spawn selection
			// is reconstruction; its actual native floor/admission is separate.
			InitialInsertion: 224, InitialSpawnHash: EmptyDefinitionHash, InitialVariables: missionObjectiveVariables(),
		},
	}
	// Restriction starts on the Citadel approach, independently of later
	// lower-tower combat or lift activation. Recovery preserves earned gates.
	definition.Checkpoints = spec.checkpointPolicy(queensRansomSelection, map[string]checkpointEncounter{
		"citadel": {Scene: checkpointScenePolicy{Index: 32, Registry: storyCommonRegistry, EntryPhaseIndex: 0},
			Phases: []string{"approach"}},
		"juncture": {Scene: checkpointScenePolicy{Index: 96, Registry: storyCommonRegistry, EntryPhaseIndex: 0},
			Phases: []string{"approach", "lower-clear", "lift", "ascend"}},
		"terminus": {Scene: checkpointScenePolicy{Index: 192, Registry: storyCommonRegistry, EntryPhaseIndex: 2},
			Phases: []string{"ascend", "chasm", "upper-clear", "boss-approach", "servitors", "damage-skolas", "capture"}},
	}, 4*time.Second, queensRansomLifetime)
	return definition
}

type queensRansomTrigger struct {
	ID, Name string
	Map      int32
}

var queensRansomTriggers = []queensRansomTrigger{
	{"lower", "phase_lower_tower_main.pf_enter_lower_tower._player_trigger", 12},
	{"ascend", "phase_tower_cross.pf_ascend_tower._player_trigger", 24},
	{"chasm", "phase_tower_cross.pf_cross_chasm._player_trigger", 24},
	{"boss", "phase_tower_find.pf_find_boss._player_trigger", 24},
}

func queensRansomSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "queens-ransom", Definition: game.QueensRansomDefinition,
		ResultsPhaseIndex: 5, Initialize: queensRansomInitial, Effects: queensRansomEffects}
	for _, m := range []int32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28} {
		id := fmt.Sprintf("route-%d", m)
		switch m {
		case 28:
			id = "ruins"
		case 4:
			id = "citadel"
		case 12:
			id = "juncture"
		case 24:
			id = "terminus"
		}
		scene := authoredStrikeScene{ID: id, Index: m * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		for _, trigger := range queensRansomTriggers {
			if trigger.Map == m {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID,
					Registry: queensRansomMission, Name: trigger.Name, Family: 29})
			}
		}
		for _, trigger := range queensRansomAVTriggers {
			if trigger.Map == m {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID,
					Registry: trigger.Registry, Name: trigger.Name, Family: 29})
			}
		}
		for _, encounter := range append(append([]queensRansomEncounter{}, queensRansomEncounters...), queensRansomOptionalEncounters...) {
			if encounter.MapBubble != m {
				continue
			}
			for _, group := range encounter.Groups {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name,
					Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		if m == 12 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "lift", Registry: queensRansomLower,
				Name: "pf_tower_elevator._object", Family: 4})
		} else if m == 24 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "skolas", Registry: queensRansomTop,
				Name: "sq_boss__ultra_captain", Family: 2, CombatantHash: 0x48aaa134})
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func queensRansomLift(enabled bool) storySensorCommand {
	state := initialFilteredInteraction(StorySensorKey{queensRansomLower, 33, 42})
	state.Enabled = enabled
	// Source80aad784 has mode0 and an empty intrinsic predicate. Require
	// the authored external player filter and an inactive revision1 ack.
	state.Arguments[0].Filter.Field2 = 1
	return storySensorCommand{Role: 1, Registry: queensRansomLower, Name: "pf_tower_elevator._object", Family: 4, State: state}
}

func queensRansomInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := queensRansomLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, queensRansomMission, queensRansomLower, queensRansomTop},
		Lifetime:   life, EnableTriggers: false,
	})
	if err != nil {
		return nil, nil, err
	}
	music, err := stoppedSequenceInitialCommands(scene, queensRansomMission, "music_intro", "music_cue1")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	annotations = append(annotations, queensRansomTimedBlockInitial(scene)...)
	for _, sensor := range scene.Sensors {
		key, err := sensor.sensorKey()
		if err != nil {
			return nil, nil, err
		}
		if key.Key != queensRansomMission && key.Key != queensRansomLower && key.Key != queensRansomTop {
			continue
		}
		var state missionSensorState
		switch sensor.Variant {
		case 2:
			state = ActorSensorState{}
		case 40:
			state = PerformanceSensorState{Command: &PerformanceCommand{Task: EmptyDefinitionHash, State: EmptyDefinitionHash},
				Arguments: resourcePointer([]PerformanceArgument{})}
		}
		if state != nil {
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: sensor.Name, Family: sensor.Variant, State: state})
		}
	}
	if scene.MapBubble == 12 {
		commands = append(commands, queensRansomLift(false), storySensorCommand{Role: 1, Registry: queensRansomLower,
			Name: "pf_tower_elevator._object_filter", Family: 33,
			State: ObjectFilterState{Predicates: []ObjectFilterPredicate{PlayerFilterPredicate{}}}})
		for _, device := range []struct {
			registry uint32
			name     string
			target   float32
		}{{queensRansomMission, "phase_lower_tower_elevator.invisible_device_networked", 0},
			{queensRansomLower, "o_gravlift_shield_controller", 1}} {
			commands = append(commands, storySensorCommand{Role: 1, Registry: device.registry, Name: device.name, Family: 4,
				State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{
					{Fields: &ObjectArgumentFields{Channel2Target: device.target}},
				}}})
		}
	}
	return annotations, commands, nil
}

type queensRansomObjective struct {
	ID, Name string
	Phase    int32
	Map      int32
	Target   SensorReference
}

var queensRansomObjectives = []queensRansomObjective{
	{"lower", "phase_lower_tower_main.pf_enter_lower_tower._player_objective", 0, 12, SensorReference{queensRansomMission, 29, 38}},
	{"clear", "phase_lower_tower_elevator.pf_eliminate_vanguard._player_objective", 1, 12, SensorReference{queensRansomLower, 1, 15}},
	{"lift", "phase_lower_tower_elevator.pf_tower_elevator._player_objective", 1, 12, SensorReference{queensRansomLower, 4, 17}},
	{"ascend", "phase_tower_cross.pf_ascend_tower._player_objective", 2, 24, SensorReference{queensRansomMission, 29, 40}},
	{"chasm", "phase_tower_cross.pf_cross_chasm._player_objective", 2, 24, SensorReference{queensRansomMission, 29, 41}},
	{"boss", "phase_tower_find.pf_find_boss._player_objective", 3, 24, SensorReference{queensRansomMission, 29, 43}},
	{"capture", "phase_tower_kill.pf_kill_boss._player_objective", 4, 24, SensorReference{queensRansomTop, 2, 21}},
}

func queensRansomObjectiveCommands(id string) ([]storySensorCommand, error) {
	var selected *queensRansomObjective
	for i := range queensRansomObjectives {
		if queensRansomObjectives[i].ID == id {
			selected = &queensRansomObjectives[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Queen's Ransom objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16,
		State: queensRansomLifetime(selected.Phase)}}
	for _, objective := range queensRansomObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(), MapBubble: selected.Map, Target: selected.Target})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: queensRansomMission,
			Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func queensRansomTriggerCommands(active ...string) []storySensorCommand {
	var commands []storySensorCommand
	for _, trigger := range queensRansomTriggers {
		enabled := false
		for _, name := range active {
			enabled = enabled || name == trigger.ID
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: queensRansomMission, Name: trigger.Name,
			Family: 29, State: TriggerInitialState{Enabled: enabled}})
	}
	return commands
}

func queensRansomCapture(snapshot map[string]any) ([]storySensorCommand, error) {
	epoch, present := snapshot["sceneEpoch"].(float64)
	if !present || epoch < 1 || epoch > math.MaxInt32 || math.Trunc(epoch) != epoch {
		return nil, fmt.Errorf("capture has no bounded Queen's Ransom scene generation")
	}
	// Own80fe77b3 binds F40:91 directly to8a595800:F2:21. Its AI interface
	// admits d5b8056c (ultra escape); selecting it as capture is reconstruction.
	return []storySensorCommand{{Role: 1, Registry: queensRansomTop, Name: "boss_capture_performance", Family: 40,
		State: PerformanceSensorState{Command: &PerformanceCommand{Task: 0xd5b8056c, State: 0x9a5f60c9, Generation: int32(epoch)},
			Arguments: resourcePointer([]PerformanceArgument{})}}}, nil
}

func queensRansomEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := queensRansomMusicCommands(command); handled {
		return commands, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0x532e5a33, command); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		commands, err := queensRansomObjectiveCommands(command.Objective)
		if err != nil {
			return nil, err
		}
		if snapshot["scene"] == "citadel" && snapshot["phase"] == "approach" && command.Objective == "lower" {
			// F16.MapBubble feeds native restriction/last-standing map matching
			// (00c08078), separately from spawn override/name and the F32
			// Juncture destination. Only this qualified current-map mismatch is
			// corrected here; it does not preload or admit the next scene.
			for index := range commands {
				life, ok := commands[index].State.(ActivityLifetimeState)
				if commands[index].Family == 16 && ok && life.Phase == ActivityLifetimePlaying {
					life.MapBubble = 4
					commands[index].State = life
				}
			}
		}
		return commands, nil
	}
	if command.Type != "encounter.activate" {
		return nil, nil
	}
	retry := strings.HasPrefix(command.Objective, "retry/")
	command.Objective = strings.TrimPrefix(command.Objective, "retry/")
	switch command.Objective {
	case "av/refresh", "av/retry":
		commands, err := queensRansomOptionalPopulation(snapshot, command.Objective == "av/retry")
		return append(commands, queensRansomAVTriggerCommands(snapshot)...), err
	case "approach":
		return queensRansomTriggerCommands("lower"), nil
	case "lower-clear":
		return queensRansomPopulationAttempt(command.Objective, snapshot, retry)
	case "upper-clear", "servitors":
		commands, err := queensRansomPopulationAttempt(command.Objective, snapshot, retry)
		return append(commands, queensRansomTimedBlockCommands(snapshot)...), err
	case "lift":
		return []storySensorCommand{queensRansomLift(true), queensRansomDevice(queensRansomLower, "o_gravlift_shield_controller", 0)}, nil
	case "ascend":
		commands := queensRansomTriggerCommands("ascend")
		if snapshot["scene"] == "juncture" {
			shieldTarget := float32(0)
			earnedAscend := snapshot["phase"] == "ascend" && snapshot["lowerCleared"] == true &&
				snapshot["liftActivated"] == true && snapshot["ascended"] != true && snapshot["completed"] != true
			if earnedAscend {
				// Native A0 blocks the beam entrance; the same motion1 update
				// used by the B1 trial permits ordinary passage and ascent.
				shieldTarget = 1
			}
			// Keep the already activated console enabled for its motion
			// consumer. A new scene must not update an old local device.
			if earnedAscend {
				// Reset starts this controller disabled. Earned ascent must
				// reconstruct its entity before applying its motion target.
				commands = append(commands, queensRansomLift(true))
			}
			commands = append(commands,
				queensRansomDevice(queensRansomLower, "o_gravlift_shield_controller", shieldTarget),
				queensRansomLiftBeam(),
				queensRansomDevice(queensRansomLower, "pf_tower_elevator._object", 1))
		}
		return commands, nil
	case "chasm":
		commands := queensRansomTriggerCommands("chasm")
		commands = append(commands, queensRansomTimedBlockCommands(snapshot)...)
		return commands, nil
	case "boss-approach":
		return append(queensRansomTriggerCommands("boss"), queensRansomTimedBlockCommands(snapshot)...), nil
	case "skolas":
		commands, err := queensRansomSkolas(false)
		return append(commands, queensRansomTimedBlockCommands(snapshot)...), err
	case "capture":
		commands, err := queensRansomCapture(snapshot)
		return append(commands, queensRansomTimedBlockCommands(snapshot)...), err
	default:
		return nil, fmt.Errorf("unknown Queen's Ransom encounter %q", command.Objective)
	}
}

func queensRansomDevice(registry uint32, name string, target float32) storySensorCommand {
	// Source808028fa names grav_lift_tower/dg_m09_bridgelock and the shield;
	// each selected component is808025e3/808028ef. Native motion is channel2.
	// Target polarity/physical passage remain native validation boundaries.
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}}}
}

// queensRansomLiftBeam enables only the earned Juncture lift. Native005bbea4
// applies channel0 separately from motion; the cold beam's zero-power argument
// remains unchanged until the accepted console interaction. The named group's
// native power and motion were0/1 during the blocked entry. Physical lift
// response after this source-owned update remains a native validation boundary.
func queensRansomLiftBeam() storySensorCommand {
	command := queensRansomDevice(queensRansomMission,
		"phase_lower_tower_elevator.invisible_device_networked", 1)
	command.DeviceTargets = []DeviceChannelTarget{
		{Channel: 0, Target: 1},
		{Channel: objectDeviceMotionChannel, Target: 1},
	}
	return command
}
