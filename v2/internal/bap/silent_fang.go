package bap

import (
	"fmt"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	silentFangMission      uint32 = 0xa1506a45
	silentFangBreach       uint32 = 0xbf1d6e1a
	silentFangHighway      uint32 = 0xbd3354e6
	silentFangInitialSpawn uint32 = 0x10ff7418
	silentFangHighwaySpawn uint32 = 0xe551b0d6
)

var silentFangSelection = DirectorSelection{ActivityHash: 0x22915411, ActivityType: directorActivityTypeStory}
var silentFangPhases = [...]uint32{0x92578b5c, 0xa97478c2, 0x6bd5fa0e, 0x6d6263b4}

func silentFangLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	if phase >= 0 && int(phase) < len(silentFangPhases) {
		life.PhaseHash = silentFangPhases[phase]
	}
	life.MapBubble = 12
	if phase == 1 {
		life.MapBubble = 3
	} else if phase >= 2 {
		life.MapBubble = 14
	}
	return life
}

func silentFangDefinition() activityDefinition {
	spec := silentFangSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: silentFangMission,
		ObjectiveName:     "phase_breach.cliff_trigger_volume_objective._player_objective",
		Playable:          WorldLoadReference{Unknown00: 1, Index: 96, Hash: silentFangInitialSpawn},
		InitialPhaseHash:  silentFangPhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: silentFangPhases[0],
	}
	d := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: silentFangRespawnRestriction},
		Kind:               "the-silent-fang", Catalog: "the-silent-fang", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		MissionLevel: 18, StoryProtocol: true, Completes: true, Adapter: adapter, RewardItems: []uint16{},
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 217, ActivityIdentifier: "quest_infidel", BubbleCount: 22,
			PrimaryChecksum: 0x7e013513, WorldChecksum: 0xe354f1ea,
			// Divide/source-named10ff is a reconstructed insertion. The exact
			// resident rows do not prove the original217 startup or safe floor.
			InitialInsertion: 96, InitialSpawnHash: silentFangInitialSpawn, InitialVariables: missionObjectiveVariables(),
		},
	}
	d.Checkpoints = spec.checkpointPolicy(silentFangSelection, map[string]checkpointEncounter{
		"highway": {Scene: checkpointScenePolicy{Index: 112, Registry: storyCommonRegistry,
			EntryPhaseIndex: 2, SpawnGroupName: silentFangHighwaySpawn}, Phases: []string{"reach-highway", "captain", "wave-1", "wave-2", "wave-3"}},
	}, 4*time.Second, silentFangLifetime)
	return d
}

func silentFangSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "the-silent-fang", Definition: game.SilentFangDefinition,
		ResultsPhaseIndex: 3, Initialize: silentFangInitial, Effects: silentFangEffects}
	for m := int32(0); m < 22; m++ {
		id := fmt.Sprintf("route-%d", m)
		switch m {
		case 3:
			id = "breach"
		case 12:
			id = "divide"
		case 14:
			id = "highway"
		}
		scene := authoredStrikeScene{ID: id, Index: m * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		if m == 3 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "breach", Registry: silentFangMission,
				Name: "phase_breach.cliff_trigger_volume_objective._player_trigger", Family: 29})
		} else if m == 14 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "highway", Registry: silentFangMission,
				Name: "phase_highway.cliff_trigger_volume_objective._player_trigger", Family: 29})
		}
		for _, encounter := range silentFangEncounters {
			if encounter.MapBubble != m {
				continue
			}
			for _, group := range encounter.Groups {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: encounter.Registry,
					Name: group.Name, Family: 1})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func silentFangInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := silentFangLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, silentFangMission, silentFangBreach, silentFangHighway},
		Lifetime:   life, EnableTriggers: false,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, sensor := range scene.Sensors {
		if sensor.Key != "bd3354e6" {
			continue
		}
		var value missionSensorState
		switch sensor.Variant {
		case 2:
			value = ActorSensorState{} // Pilots are not required kill quotas.
		case 28:
			value = PlayerMonitorState{Filter: nullSensorReference()}
		}
		if value != nil {
			commands = append(commands, storySensorCommand{Role: 1, Registry: silentFangHighway,
				Name: sensor.Name, Family: sensor.Variant, State: value})
		}
	}
	return annotations, commands, nil
}

func silentFangTriggers(breach, highway bool) []storySensorCommand {
	return []storySensorCommand{
		{Role: 1, Registry: silentFangMission, Name: "phase_breach.cliff_trigger_volume_objective._player_trigger", Family: 29,
			State: TriggerInitialState{Enabled: breach}},
		{Role: 1, Registry: silentFangMission, Name: "phase_highway.cliff_trigger_volume_objective._player_trigger", Family: 29,
			State: TriggerInitialState{Enabled: highway}},
	}
}

type silentFangObjective struct {
	ID, Name   string
	Phase, Map int32
	Target     SensorReference
}

var silentFangObjectives = []silentFangObjective{
	{"breach", "phase_breach.cliff_trigger_volume_objective._player_objective", 1, 3, SensorReference{silentFangMission, 29, 22}},
	{"highway", "phase_highway.cliff_trigger_volume_objective._player_objective", 2, 14, SensorReference{silentFangMission, 29, 23}},
	{"captain", "phase_highway.kill_captain_generic_objective._player_objective", 2, 14, SensorReference{silentFangHighway, 1, 1}},
	{"final-wave", "phase_highway.final_wave._player_objective", 2, 14, SensorReference{silentFangMission, 44, 26}},
}

func silentFangObjectiveCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	var selected *silentFangObjective
	for i := range silentFangObjectives {
		if silentFangObjectives[i].ID == id {
			selected = &silentFangObjectives[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Silent Fang objective %q", id)
	}
	life := silentFangLifetime(selected.Phase)
	life.MapBubble = silentFangSceneMap(snapshot)
	if id == "breach" && life.MapBubble != 3 {
		life.PhaseIndex, life.PhaseHash = 0, silentFangPhases[0]
	}
	if life.MapBubble == 14 && snapshot["highwayReached"] == true && snapshot["completed"] != true {
		checkpointScenePolicy{Index: 112, SpawnGroupName: silentFangHighwaySpawn}.applySpawnOverride(&life)
	}
	commands := []storySensorCommand{
		{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: resourcePointer([]uint32{})},
	}
	for _, objective := range silentFangObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(),
				MapBubble: selected.Map, Target: selected.Target})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: silentFangMission,
			Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func silentFangSceneMap(snapshot map[string]any) int32 {
	switch snapshot["scene"] {
	case "breach":
		return 3
	case "highway":
		return 14
	case "divide":
		return 12
	}
	name, ok := snapshot["scene"].(string)
	var mapBubble int32
	if ok {
		if count, err := fmt.Sscanf(name, "route-%d", &mapBubble); err == nil && count == 1 && mapBubble >= 0 && mapBubble < 22 {
			return mapBubble
		}
	}
	return 12
}

func silentFangEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" && command.Objective == "music/highway-stop" {
		// Secondary event chooses the authored ending and owns its45s Stop.
		return []storySensorCommand{stopSequenceCommand(silentFangMission, "music_cue1")}, nil
	}
	if command.Type == "encounter.activate" && command.Objective == "music/highway" {
		highway := snapshot["scene"] == "highway" || snapshot["scene"] == "" &&
			snapshot["needsRestore"] == true && snapshot["sceneToRestore"] == "highway"
		if !highway || snapshot["highwayReached"] != true || snapshot["musicMode"] != "highway" ||
			snapshot["completed"] == true || snapshot["interrupted"] == true {
			return nil, fmt.Errorf("unearned Silent Fang highway music")
		}
		return []storySensorCommand{primarySequenceCommand(silentFangMission, "music_cue1", 0)}, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0xa1506a45, command); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		return silentFangObjectiveCommands(command.Objective, snapshot)
	}
	if command.Type != "encounter.activate" {
		return nil, nil
	}
	id := strings.TrimSuffix(command.Objective, "-restore")
	retained := id != command.Objective
	switch id {
	case "travel", "finished":
		return silentFangTriggers(false, false), nil
	case "highway-approach":
		return silentFangTriggers(false, true), nil
	case "breach":
		commands, err := silentFangPopulation("breach", snapshot, retained)
		return append(commands, silentFangTriggers(snapshot["breachReached"] != true, false)...), err
	case "captain", "wave-1", "wave-2", "wave-3":
		commands, err := silentFangPopulation(id, snapshot, retained)
		return append(commands, silentFangTriggers(false, false)...), err
	default:
		return nil, fmt.Errorf("unknown Silent Fang effect %q", command.Objective)
	}
}
