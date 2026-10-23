package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	enemyOfMyEnemyMission uint32 = 0xc4a08a41
	enemyOfMyEnemyHull    uint32 = 0x66bd8c9f
	enemyOfMyEnemyHold    uint32 = 0x1c988963
	enemyOfMyEnemyWall    uint32 = 0x14d44d70
)

var enemyOfMyEnemySelection = DirectorSelection{ActivityHash: 0xece80ead, ActivityType: directorActivityTypeStory}

func enemyOfMyEnemyDefinition() activityDefinition {
	spec := enemyOfMyEnemySpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: enemyOfMyEnemyMission,
		ObjectiveName:     "goto_hold_phase._pf_obj_weaken_cabal._player_objective",
		Playable:          WorldLoadReference{Unknown00: 1, Index: 8, Hash: EmptyDefinitionHash},
		InitialPhaseHash:  authoredNameHash("goto_hold_phase"), PlayablePhaseIndex: 0, PlayablePhaseHash: authoredNameHash("goto_hold_phase"),
	}
	return activityDefinition{
		Kind: "enemy-of-my-enemy", Catalog: "enemy-of-my-enemy", Destination: "dreadnaught",
		MissionLevel: 30, Mission: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 251, ActivityIdentifier: "mission_omen", BubbleCount: 20, DisabledBubbles: []int{7},
			// All nineteen installed states are private/playable. Hull8/default
			// insertion, phase ordinals, objective arrays and timers are reconstruction.
			InitialInsertion: 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xffe9828b, WorldChecksum: 0x3608a83b,
			InitialVariables: append(missionObjectiveVariables(), ActivityVariable{
				Key: 0x0dfed454, Value: &ActivityVariableValue{Schema: activityVariableReal, Real: -4},
			}),
		},
		RespawnRestriction: enemyOfMyEnemyRespawnRestriction(),
		Checkpoints: spec.checkpointPolicy(enemyOfMyEnemySelection, map[string]checkpointEncounter{
			"hull":      {Scene: checkpointScenePolicy{Index: 8, Registry: storyCommonRegistry, EntryPhaseIndex: 0}, Phases: []string{"weaken", "enter-hold"}},
			"hold":      {Scene: checkpointScenePolicy{Index: 96, Registry: storyCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"hold", "terminal", "wall"}},
			"mausoleum": {Scene: checkpointScenePolicy{Index: 152, Registry: storyCommonRegistry, EntryPhaseIndex: 4}, Phases: []string{"wall", "rupture", "first-statue", "other-statues", "approach", "contain", "enter-rupture", "echo"}},
		}, 4*time.Second, enemyOfMyEnemyLifetime),
	}
}

// Contemporary retail KGFaohW8WN0 at14s shows Hull Breach / Darkness Zone.
// Its enclosing route retains the restriction indicator through the ship,
// terminal and statue travel into the final Echo. Completed doors and scans
// therefore remain earned during reconstruction; travel is not an off switch.
func enemyOfMyEnemyRespawnRestriction() *missionRespawnRestrictionPolicy {
	return &missionRespawnRestrictionPolicy{Evaluate: func(view missionRespawnRestrictionContext) (int32, bool) {
		state := view.State
		if state["completed"] == true {
			return -1, false
		}
		phase, _ := state["phase"].(string)
		switch view.SceneIndex {
		case 8:
			if phase == "weaken" || phase == "enter-hold" && state["hullCleared"] == true {
				return 8, true
			}
		case 96:
			if state["hullCleared"] != true {
				break
			}
			if phase == "hold" || phase == "terminal" && state["holdCleared"] == true ||
				phase == "wall" && state["terminalScanned"] == true {
				return 96, true
			}
		case 152:
			if state["terminalScanned"] != true {
				break
			}
			switch phase {
			case "wall", "rupture", "first-statue":
				return 152, true
			case "other-statues", "approach", "contain", "enter-rupture":
				if state["firstStatueScanned"] == true {
					return 152, true
				}
			case "echo":
				if state["containmentCleared"] == true {
					return 152, true
				}
			}
		}
		return -1, false
	}}
}

func enemyOfMyEnemySpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "enemy-of-my-enemy", Definition: game.EnemyOfMyEnemyDefinition,
		ResultsPhaseIndex: 6, Initialize: enemyOfMyEnemyInitial, Effects: enemyOfMyEnemyEffects}
	for _, route := range []struct {
		id       string
		index    int32
		registry uint32
	}{
		{"hull", 8, enemyOfMyEnemyHull}, {"hold", 96, enemyOfMyEnemyHold}, {"mausoleum", 152, enemyOfMyEnemyWall},
	} {
		scene := authoredStrikeScene{ID: route.id, Index: route.index, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		scene.Bindings = append(scene.Bindings, enemyOfMyEnemyAVBindings(route.id)...)
		for _, encounter := range enemyOfMyEnemyEncounters {
			if encounter.MapBubble*8 != route.index {
				continue
			}
			for _, group := range encounter.Groups {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name,
					Registry: route.registry, Name: group.Name, Family: 1})
			}
		}
		if route.id == "hold" {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "terminal", Registry: enemyOfMyEnemyHold, Name: "gl_cabal_terminal", Family: 63})
		} else if route.id == "mausoleum" {
			for _, group := range enemyOfMyEnemyEchoAdds.Groups {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "optional:" + group.Name,
					Registry: enemyOfMyEnemyWall, Name: group.Name, Family: 1})
			}
			for _, row := range []struct {
				id, name string
				registry uint32
			}{
				{"wall", "wall_trigger", enemyOfMyEnemyWall},
				{"gate", "activate_rupture_phase.pt_gate", enemyOfMyEnemyMission},
				{"enter-gate", "activate_rupture_phase.pt_enter_gate", enemyOfMyEnemyMission},
			} {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: row.id, Registry: row.registry, Name: row.name, Family: 29})
			}
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "statue:first", Registry: enemyOfMyEnemyWall, Name: "gl_first_statue", Family: 63},
				authoredStrikeBinding{ID: "echo", Registry: enemyOfMyEnemyWall, Name: "_sq_echo__boss", Family: 2, CombatantHash: 0x46c5227b, RequireDeathWitness: true})
			for index := 0; index < 9; index++ {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: fmt.Sprintf("statue:%d", index), Registry: enemyOfMyEnemyWall, Name: fmt.Sprintf("gl_statues[%d]", index), Family: 63})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func enemyOfMyEnemyLifetime(phase int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = phase
	rows := []struct {
		name  string
		mapID int32
	}{
		{"goto_hold_phase", 1}, {"use_hold_computer_phase", 12}, {"goto_wall_phase", 12},
		{"activate_rupture_phase", 19}, {"contain_rupture_phase", 19}, {"kill_gatekeeper_phase", 19}, {"kill_gatekeeper_phase", 19},
	}
	if phase >= 0 && int(phase) < len(rows) {
		life.PhaseHash, life.MapBubble = authoredNameHash(rows[phase].name), rows[phase].mapID
	}
	return life
}

func enemyOfMyEnemyInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := enemyOfMyEnemyLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, enemyOfMyEnemyMission, enemyOfMyEnemyHull, enemyOfMyEnemyHold, enemyOfMyEnemyWall},
		Lifetime:   life, EnableTriggers: true,
	})
	if err != nil {
		return nil, nil, err
	}
	// Cold constructors allocate explicit states only; all scan/object/actor
	// authority starts disabled. Serving phase projection owns later changes.
	for _, controller := range scene.Sensors {
		if controller.Key != fmt.Sprintf("%08x", enemyOfMyEnemyMission) && controller.Key != fmt.Sprintf("%08x", enemyOfMyEnemyHold) && controller.Key != fmt.Sprintf("%08x", enemyOfMyEnemyWall) {
			continue
		}
		var state missionSensorState
		switch controller.Variant {
		case 2:
			state = ActorSensorState{}
		case 4:
			state = ObjectInitialState{}
		case 22:
			state = DeviceControllerState{}
		case 63:
			state = GhostLinkState{}
		}
		if state != nil {
			key, err := controller.sensorKey()
			if err != nil {
				return nil, nil, err
			}
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: controller.Name, Family: controller.Variant, State: state})
		}
	}
	presentation, err := stoppedSequenceInitialCommands(scene, enemyOfMyEnemyNarrative, enemyOfMyEnemySequenceNames...)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, presentation...)
	music, err := stoppedMusicInitialCommands(scene, enemyOfMyEnemyMission, "_music_score_omen")
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	return annotations, commands, nil
}

func enemyOfMyEnemyEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if command.Type == "encounter.activate" {
		if commands, handled, err := enemyOfMyEnemyMusicEffect(command.Objective); handled {
			return commands, err
		}
	}
	if commands, handled, err := enemyOfMyEnemyPresentation(command, state); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return enemyOfMyEnemyObjective(command.Objective, state)
	case "encounter.activate":
		return enemyOfMyEnemyPopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Enemy of My Enemy projection %s/%s", command.Type, command.Objective)
	}
}

func enemyOfMyEnemyObjective(id string, state map[string]any) ([]storySensorCommand, error) {
	rows := []struct {
		ids   []string
		name  string
		phase int32
	}{
		{[]string{"weaken"}, "goto_hold_phase._pf_obj_weaken_cabal._player_objective", 0},
		{[]string{"enter-hold"}, "goto_hold_phase._pf_obj_enter_ship._player_objective", 0},
		{[]string{"hold", "terminal"}, "use_hold_computer_phase._pf_obj_use_computer._player_objective", 1},
		{[]string{"wall"}, "goto_wall_phase._pf_obj_goto_wall._player_objective", 2},
		{[]string{"rupture"}, "activate_rupture_phase.pf_obj_scout_rupture._player_objective", 3},
		{[]string{"first-statue"}, "activate_rupture_phase.pf_obj_scan_first_statue._player_objective", 3},
		{[]string{"other-statues"}, "activate_rupture_phase.pf_obj_scan_other_statues._player_objective", 3},
		{[]string{"approach"}, "activate_rupture_phase.pf_obj_approach_rupture._player_objective", 3},
		{[]string{"contain"}, "contain_rupture_phase.pf_obj_contain_rupture._player_objective", 4},
		{[]string{"enter-rupture"}, "contain_rupture_phase.pf_obj_enter_rupture._player_objective", 4},
		{[]string{"echo"}, "kill_gatekeeper_phase.pf_obj_defeat_gatekeeper._player_objective", 5},
	}
	var activeName string
	var phase int32
	for _, row := range rows {
		for _, candidate := range row.ids {
			if candidate == id {
				activeName, phase = row.name, row.phase
			}
		}
	}
	if activeName == "" {
		return nil, fmt.Errorf("unknown Enemy of My Enemy objective %q", id)
	}
	mapID := enemyOfMyEnemyLifetime(phase).MapBubble
	switch state["scene"] {
	case "hull":
		mapID = 1
	case "hold":
		mapID = 12
	case "mausoleum":
		mapID = 19
	}
	scene, err := destinationPackageScene("enemy-of-my-enemy", mapID*8)
	if err != nil {
		return nil, err
	}
	life := enemyOfMyEnemyLifetime(phase)
	life.MapBubble = mapID
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life}}
	// Reset every local F32 presentation, including unused authored alternatives.
	// The next phase may be earned before its destination is actually admitted.
	for _, controller := range scene.Sensors {
		if controller.Key != fmt.Sprintf("%08x", enemyOfMyEnemyMission) || controller.Variant != 32 {
			continue
		}
		objective := initialPlayerObjectiveState()
		if controller.Name == activeName {
			objective.Phase = 3
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: enemyOfMyEnemyMission, Name: controller.Name, Family: 32, State: objective})
	}
	return commands, nil
}
