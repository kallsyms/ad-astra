package bap

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	rulingHouseMission  uint32 = 0x0f0a7e94
	rulingHouseGrottos  uint32 = 0x99f4fbfa
	rulingHouseRefinery uint32 = 0x61b048de
	rulingHouseCommand  uint32 = 0x66c01eb9
)

var rulingHouseSelection = DirectorSelection{ActivityHash: 0xa64dc3f8, ActivityType: directorActivityTypeStory}
var rulingHousePhases = [...]uint32{0x90445f6d, 0x6d8d461d, 0x00ff68f4, 0x43eacce8, 0x61f97d6a}

func rulingHouseLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	if phase >= 0 && int(phase) < len(rulingHousePhases) {
		life.PhaseHash = rulingHousePhases[phase]
	}
	life.MapBubble = 15
	if phase == 1 {
		life.MapBubble = 19
	} else if phase >= 2 {
		life.MapBubble = 4
	}
	return life
}

func rulingHouseDefinition() activityDefinition {
	spec := rulingHouseSpec()
	adapter := spec.adapter()
	adapter.Input = rulingHouseMonitorInput(adapter.Input)
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: rulingHouseMission,
		ObjectiveName:     "phase_hive_shore.obj_m7_o1a._player_objective",
		Playable:          WorldLoadReference{Unknown00: 1, Index: 120, Hash: EmptyDefinitionHash},
		InitialPhaseHash:  rulingHousePhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: rulingHousePhases[0],
	}
	d := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: rulingHouseRespawnRestriction},
		Kind:               "ruling-house", Catalog: "ruling-house", WorldCatalog: "patrol_world", Destination: "cosmodrome",
		MissionLevel: 20, StoryProtocol: true, Completes: true, Mission: adapter, RewardItems: []uint16{},
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 213, ActivityIdentifier: "mission_pact", BubbleCount: 22,
			PrimaryChecksum: 0xf4217952, WorldChecksum: 0xe354f1ea,
			// The Grottos opening/default insertion is reconstruction. The
			// initializer supplies the two source mock-objective arrays.
			InitialInsertion: 120, InitialSpawnHash: EmptyDefinitionHash, InitialVariables: missionObjectiveVariables(),
		},
	}
	d.Checkpoints = spec.checkpointPolicy(rulingHouseSelection, map[string]checkpointEncounter{
		"grottos":     {Scene: checkpointScenePolicy{Index: 120, Registry: storyCommonRegistry, EntryPhaseIndex: 0}, Phases: []string{"servitor-a"}},
		"refinery":    {Scene: checkpointScenePolicy{Index: 152, Registry: storyCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"servitor-b"}},
		"kings-watch": {Scene: checkpointScenePolicy{Index: 32, Registry: storyCommonRegistry, EntryPhaseIndex: 3}, Phases: []string{"reach-barons", "barons"}},
	}, 4*time.Second, rulingHouseLifetime)
	return d
}

func rulingHouseSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "ruling-house", Definition: game.RulingHouseDefinition,
		ResultsPhaseIndex: 4, Initialize: rulingHouseInitial, Effects: rulingHouseEffects}
	for m := int32(0); m < 22; m++ {
		id := fmt.Sprintf("route-%d", m)
		switch m {
		case 4:
			id = "kings-watch"
		case 15:
			id = "grottos"
		case 19:
			id = "refinery"
		case 20:
			id = "rocketyard"
		}
		scene := authoredStrikeScene{ID: id, Index: m * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		if m == 15 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "grottos", Registry: rulingHouseMission,
				Name: "phase_hive_shore.obj_m7_o1a._player_trigger", Family: 29})
		} else if m == 4 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "barons", Registry: rulingHouseMission,
				Name: "phase_command.obj_m7_o3b._player_trigger", Family: 29})
		}
		for _, encounter := range rulingHouseEncounters {
			if encounter.MapBubble != m {
				continue
			}
			for _, group := range encounter.Groups {
				bindingID := group.Name
				if group.Name == "sq_fallen_servitor" && encounter.ID == "servitor-a" {
					bindingID = "servitor-a"
				} else if group.Name == "sq_fallen_servitor" && encounter.ID == "servitor-b" {
					bindingID = "servitor-b"
				}
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: bindingID, Registry: encounter.Registry,
					Name: group.Name, Family: 1})
			}
		}
		for _, trigger := range rulingHouseAVTriggers {
			if trigger.Map == m {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID, Registry: trigger.Registry, Name: trigger.Name, Family: 29})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func rulingHouseInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := rulingHouseLifetime(0)
	life.MapBubble = scene.MapBubble
	states, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, rulingHouseMission, rulingHouseGrottos, rulingHouseRefinery, rulingHouseCommand},
		Lifetime:   life, EnableTriggers: false,
	})
	if err != nil {
		return nil, nil, err
	}
	stopped, err := stoppedSequenceInitialCommands(scene, rulingHouseMission, "seq_m_cue1", "seq_m_cue2", "seq_m_cue3")
	return states, append(commands, stopped...), err
}

func rulingHouseTriggers(snapshot map[string]any, grottos, barons bool) []storySensorCommand {
	// These are local placements, unlike the global objective controllers.
	// Never publish a trigger that the admitted scene does not contain.
	commands := rulingHouseAVTriggerCommands(snapshot)
	switch rulingHouseSceneMap(snapshot) {
	case 15:
		return append(commands, storySensorCommand{Role: 1, Registry: rulingHouseMission,
			Name: "phase_hive_shore.obj_m7_o1a._player_trigger", Family: 29,
			State: TriggerInitialState{Enabled: grottos}})
	case 4:
		return append(commands, storySensorCommand{Role: 1, Registry: rulingHouseMission,
			Name: "phase_command.obj_m7_o3b._player_trigger", Family: 29,
			State: TriggerInitialState{Enabled: barons}})
	default:
		return commands
	}
}

type rulingHouseObjective struct {
	ID, Name   string
	Phase, Map int32
	Target     SensorReference
}

var rulingHouseObjectives = []rulingHouseObjective{
	{"grottos", "phase_hive_shore.obj_m7_o1a._player_objective", 0, 15, SensorReference{rulingHouseMission, 29, 40}},
	{"servitor-a", "phase_hive_shore.obj_m7_o1b._player_objective", 0, 15, SensorReference{rulingHouseGrottos, 1, 9}},
	{"refinery", "phase_refinery.obj_m7_o2a._player_objective", 1, 19, SensorReference{rulingHouseMission, 58, 93}},
	{"servitor-b", "phase_refinery.obj_m7_o2b._player_objective", 1, 19, SensorReference{rulingHouseRefinery, 1, 8}},
	{"kings-watch", "phase_command.obj_m7_o3a._player_objective", 2, 4, SensorReference{rulingHouseMission, 58, 59}},
	{"barons-approach", "phase_command.obj_m7_o3b._player_objective", 2, 4, SensorReference{rulingHouseMission, 29, 47}},
	{"barons", "phase_command_boss.kill_generic_objective._player_objective", 3, 4, SensorReference{rulingHouseCommand, 1, 15}},
}

func rulingHouseSceneMap(snapshot map[string]any) int32 {
	switch snapshot["scene"] {
	case "grottos":
		return 15
	case "refinery":
		return 19
	case "rocketyard":
		return 20
	case "kings-watch":
		return 4
	}
	name, _ := snapshot["scene"].(string)
	index, err := strconv.Atoi(strings.TrimPrefix(name, "route-"))
	if err == nil && name == fmt.Sprintf("route-%d", index) && index >= 0 && index < 22 &&
		index != 4 && index != 15 && index != 19 && index != 20 {
		return int32(index)
	}
	return -1
}

func rulingHouseObjectiveCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	var selected *rulingHouseObjective
	for i := range rulingHouseObjectives {
		if rulingHouseObjectives[i].ID == id {
			selected = &rulingHouseObjectives[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown ruling house objective %q", id)
	}
	life := rulingHouseLifetime(selected.Phase)
	life.MapBubble = rulingHouseSceneMap(snapshot)
	if snapshot["scene"] == "" && (snapshot["phase"] == "loading" || snapshot["phase"] == "reach-grottos") {
		life.MapBubble = 15 // Ordinary startup publishes the opening objective before scene admission.
	}
	if life.MapBubble < 0 {
		return nil, fmt.Errorf("ruling house objective %q outside a declared scene", id)
	}
	commands := []storySensorCommand{
		{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: resourcePointer([]uint32{})},
	}
	for _, objective := range rulingHouseObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == id {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(),
				MapBubble: selected.Map, Target: selected.Target})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: rulingHouseMission,
			Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func rulingHouseEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := rulingHousePresentationCommands(command, snapshot); handled {
		return commands, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0x0f0a7e94, command); handled {
		return commands, err
	}
	if command.Type == "objective.activate" {
		return rulingHouseObjectiveCommands(command.Objective, snapshot)
	}
	if command.Type != "encounter.activate" {
		return nil, nil
	}
	if command.Objective == "monitors" {
		return rulingHouseMonitorCommands(snapshot), nil
	}
	if command.Objective == "population" || command.Objective == "retry-population" {
		commands, err := rulingHouseCurrentPopulation(snapshot, command.Objective == "retry-population")
		return append(commands, rulingHouseAVTriggerCommands(snapshot)...), err
	}
	switch command.Objective {
	case "travel", "finished", "refinery":
		return rulingHouseTriggers(snapshot, false, false), nil
	case "grottos":
		commands, err := rulingHouseCurrentPopulation(snapshot, false)
		return append(commands, rulingHouseTriggers(snapshot, true, false)...), err
	case "kings-watch":
		commands, err := rulingHouseCurrentPopulation(snapshot, false)
		return append(commands, rulingHouseTriggers(snapshot, false, true)...), err
	case "servitor-a", "servitor-b", "barons":
		commands, err := rulingHouseCurrentPopulation(snapshot, false)
		return append(commands, rulingHouseTriggers(snapshot, false, false)...), err
	default:
		return nil, fmt.Errorf("unknown ruling house effect %q", command.Objective)
	}
}
