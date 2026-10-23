package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	gateLordMission         uint32 = 0xd6817c89
	gateLordCitadel         uint32 = 0xe7880c24
	gateLordCampus          uint32 = 0x0b2207ec
	gateLordSteps           uint32 = 0xe2e79d8e
	gateLordScanToken       uint32 = 0xaf82b1e0
	gateLordCheckpointSpawn uint32 = 0x2ea8fb98
)

var eyeGateLordSelection = DirectorSelection{ActivityHash: 0xcaa57e4e, ActivityType: directorActivityTypeStory}

var gateLordPhases = [...]string{
	"phase_complex_scan_node", "phase_southern_tides_goto", "phase_northern_tides_ascend_steps",
	"phase_northern_tides_boss", "phase_northern_tides_outro",
}

func gateLordLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(gateLordPhases) {
		life.PhaseHash = authoredNameHash(gateLordPhases[index])
	}
	life.MapBubble = 4
	if index == 1 {
		life.MapBubble = 21
	} else if index >= 2 {
		life.MapBubble = 13
	}
	return life
}

func eyeGateLordDefinition() activityDefinition {
	spec := eyeGateLordSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: gateLordMission, ObjectiveName: "phase_complex_scan_node.pf_vex_node01._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 24, Hash: 0x2ea8fb98},
		InitialPhaseHash: authoredNameHash(gateLordPhases[0]), PlayablePhaseIndex: 0, PlayablePhaseHash: authoredNameHash(gateLordPhases[0]),
	}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: gateLordRespawnRestriction},
		Kind:               "eye-of-a-gate-lord", Catalog: "eye-of-a-gate-lord", WorldCatalog: "venus_world", Destination: "venus",
		MissionLevel: 12, StoryProtocol: true, Completes: true, Mission: adapter,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 190, ActivityIdentifier: "act_venus_m07_northern_tides", BubbleCount: 29,
			DisabledBubbles: []int{14, 19}, PrimaryChecksum: 0x08235835, WorldChecksum: 0xe24950ec,
			// Headlands/default is a source-backed reconstructed opening. The
			// scenario header does not encode a retail insertion or safe floor.
			InitialInsertion: 24, InitialSpawnHash: 0x2ea8fb98, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(eyeGateLordSelection, map[string]checkpointEncounter{
		"campus": {Scene: checkpointScenePolicy{Index: 168, Registry: storyCommonRegistry, EntryPhaseIndex: 1, SpawnPointName: gateLordCheckpointSpawn}, Phases: []string{"clear-campus", "find-steps"}},
		"steps":  {Scene: checkpointScenePolicy{Index: 104, Registry: storyCommonRegistry, EntryPhaseIndex: 2, SpawnPointName: gateLordCheckpointSpawn}, Phases: []string{"ascend-steps", "summon", "kill-gate-lord"}},
	}, 4*time.Second, gateLordLifetime)
	return definition
}

func eyeGateLordSpec() authoredStrikeSpec {
	var scenes []authoredStrikeScene
	for _, route := range []struct {
		ID  string
		Map int32
	}{
		{"headlands", 3}, {"ember-caves", 9}, {"citadel", 4}, {"waking-ruins", 28}, {"campus", 21}, {"steps", 13},
	} {
		scene := authoredStrikeScene{ID: route.ID, Index: route.Map * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		if route.Map == 4 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "scan-node", Role: 2, Catalog: "venus_world", Registry: gateLordCitadel, Name: "pf_vex_node01._object", Family: 4, InteractionToken: gateLordScanToken},
				authoredStrikeBinding{ID: "conflux-guards", Role: 2, Catalog: "venus_world", Registry: gateLordCitadel, Name: "simple_south_minotaurs._squad[0]", Family: 1})
		}
		seen := map[string]bool{}
		for _, cohort := range gateLordCohorts {
			if cohort.MapBubble != route.Map || route.Map == 4 {
				continue
			}
			for _, group := range cohort.Groups {
				if !seen[group.Name] {
					seen[group.Name] = true
					id := "optional:" + group.Name
					if group.Name == "sq_north_tides_hydra" {
						id = "hydra"
					}
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: id, Registry: cohort.Registry, Name: group.Name, Family: 1})
				}
			}
		}
		for _, actor := range gateLordActors {
			if actor.Map == route.Map {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry, Name: actor.Name, Family: 2, CombatantHash: actor.Combatant})
			}
		}
		if route.Map == 13 {
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "steps-mid", Registry: gateLordSteps, Name: "pt_mid_stairs", Family: 29},
				authoredStrikeBinding{ID: "steps-top", Registry: gateLordSteps, Name: "pt_top_hill", Family: 29},
				authoredStrikeBinding{ID: "top-stairs", Registry: gateLordMission, Name: "phase_northern_tides_ascend_steps.pt_top_stairs", Family: 29},
				authoredStrikeBinding{ID: "pillar", Registry: gateLordMission, Name: "phase_northern_tides_boss.pf_boss_pillar.pm_volume", Family: 28})
		}
		for _, trigger := range gateLordPresentationTriggers {
			for _, mapBubble := range trigger.Maps {
				if route.Map == mapBubble {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID, Registry: gateLordNarrative, Name: trigger.Name, Family: 29})
				}
			}
		}
		scenes = append(scenes, scene)
	}
	return authoredStrikeSpec{Catalog: "eye-of-a-gate-lord", Definition: game.EyeGateLordDefinition,
		ResultsPhaseIndex: 4, Scenes: scenes,
		ActorCohorts: []authoredStrikeActorCohort{{ID: "transfer-gates", Scene: "campus",
			Actors: []string{"gate-pocket", "gate-01", "gate-02", "gate-03", "gate-05", "gate-06"}, TerminalClass: authoredStrikeActorCohortGateObject, RecoverCancelledCheckpoint: true}},
		Initialize: venusMarsPresentationInitializer(0x3854b365, gateLordInitialize), Effects: gateLordEffects}
}

func gateLordInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := gateLordLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		// Citadel resources belong to the public-world service. Its ordinary
		// constructor supplies their cold state; mission serving updates use Role2.
		Registries: []uint32{storyCommonRegistry, gateLordMission, gateLordCampus, gateLordSteps}, Lifetime: life,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, actor := range gateLordActors {
		if actor.Map == scene.MapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: actor.Registry, Name: actor.Name, Family: 2, State: ActorSensorState{}})
		}
	}
	if scene.MapBubble == 13 {
		commands = append(commands,
			storySensorCommand{Role: 1, Registry: gateLordMission, Name: "phase_northern_tides_ascend_steps.pt_top_stairs", Family: 29, State: TriggerInitialState{}},
			storySensorCommand{Role: 1, Registry: gateLordMission, Name: "phase_northern_tides_boss.pf_boss_pillar.pm_volume", Family: 28, State: PlayerMonitorState{Filter: nullSensorReference()}})
	}
	return annotations, commands, nil
}

func gateLordSceneMap(state map[string]any) int32 {
	switch state["scene"] {
	case "ember-caves":
		return 9
	case "citadel":
		return 4
	case "waking-ruins":
		return 28
	case "campus":
		return 21
	case "steps":
		return 13
	default:
		return 3
	}
}

func gateLordScanEnabled(state map[string]any) bool {
	cleared, _ := state["clearedGroups"].(map[string]any)
	return state["scene"] == "citadel" && cleared["conflux-guards"] == true && state["scanned"] != true && state["completed"] != true
}

func gateLordPlayerTokens(state map[string]any) storySensorCommand {
	tokens := []uint32{}
	if gateLordScanEnabled(state) {
		tokens = append(tokens, gateLordScanToken)
	}
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

func gateLordScanCommands(enabled bool) []storySensorCommand {
	filter := StorySensorKey{gateLordCitadel, 33, 54}
	object := initialFilteredInteraction(filter)
	object.Enabled = enabled
	return []storySensorCommand{
		{Role: 2, Registry: gateLordCitadel, Name: "pf_vex_node01._object_filter", Family: 33, State: interactionTokenFilter(gateLordScanToken)},
		{Role: 2, Registry: gateLordCitadel, Name: "pf_vex_node01._object", Family: 4, State: object},
	}
}

type gateLordObjective struct {
	ID, Name   string
	Phase, Map int32
	Point      int16
	Position   [3]float32
}

var gateLordObjectives = []gateLordObjective{
	{"scan-node", "phase_complex_scan_node.pf_vex_node01._player_objective", 0, 4, 26, [3]float32{133.69722, -103.39352, 58.051907}},
	{"find-steps", "phase_southern_tides_goto.pf_goto_northern_tides._player_objective", 1, 21, 28, [3]float32{594.33923, -172.78479, 18.632725}},
	{"ascend-steps", "phase_northern_tides_ascend_steps.pf_ascend_steps._player_objective", 2, 13, 32, [3]float32{772.5, -84.59999, 25.8}},
	{"summon", "phase_northern_tides_boss.pf_summon_gatekeeper._player_objective", 3, 13, 47, [3]float32{781.25, -87.75, 26.049337}},
	{"kill-gate-lord", "phase_northern_tides_boss.pf_kill_gatekeeper._player_objective", 3, 13, 47, [3]float32{781.25, -87.75, 26.049337}},
}

func gateLordObjectiveCommands(id string, state map[string]any) ([]storySensorCommand, error) {
	var selected *gateLordObjective
	for i := range gateLordObjectives {
		if gateLordObjectives[i].ID == id {
			selected = &gateLordObjectives[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Gate Lord objective %q", id)
	}
	life := gateLordLifetime(selected.Phase)
	life.MapBubble = gateLordSceneMap(state)
	gateLordApplyCheckpointSpawn(&life, state)
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life}, gateLordPlayerTokens(state)}
	for _, objective := range gateLordObjectives {
		value := initialPlayerObjectiveState()
		if objective.ID == id {
			value.Phase = 3
			value.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{gateLordMission, 44, objective.Point}, MapBubble: objective.Map, Position: objective.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: gateLordMission, Name: objective.Name, Family: 32, State: value})
	}
	return commands, nil
}

func gateLordApplyCheckpointSpawn(life *ActivityLifetimeState, state map[string]any) {
	index := int32(-1)
	if state["scene"] == "campus" && state["phase"] == "clear-campus" && state["scanned"] == true {
		index = 168
	} else if state["scene"] == "steps" && state["campusCleared"] == true {
		switch state["phase"] {
		case "ascend-steps", "summon", "kill-gate-lord":
			index = 104
		}
	}
	if index >= 0 && life.MapBubble == index>>3 {
		checkpointScenePolicy{Index: index, SpawnPointName: gateLordCheckpointSpawn}.applySpawnOverride(life)
	}
}

func gateLordEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled := gateLordAudioCommands(command, state); handled {
		return commands, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0x3854b365, command); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return gateLordObjectiveCommands(command.Objective, state)
	case "encounter.activate":
		return gateLordPopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Gate Lord projection %s", command.Type)
	}
}
