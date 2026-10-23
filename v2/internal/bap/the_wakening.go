package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	wakeningPhase     uint32 = 0xf8725c53
	wakeningNarrative uint32 = 0x995fbd7f
	wakeningTemple    uint32 = 0x52f0f353
	wakeningGrave     uint32 = 0x7da1d57c
	wakeningSelection uint32 = 0x1bf75a33
)

var theWakeningSelection = DirectorSelection{ActivityHash: 0xdd37b122, ActivityType: directorActivityTypeStory}

// Reconstructed own map6 startup: retained Anchor Light resident spawn row32
// is source-qualified by initial-anchor48-spawn-source.json (6d63a00d).
// No historical208 Current/Ready or floor observation is inferred.
const theWakeningInitialSpawn uint32 = 0x2ea8fb98

func theWakeningLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	// Exact six8080073f rows from scenario80d4c0a8+3c, not a startup capture.
	phases := [...]uint32{0xac6b7a55, 0x1dada1e2, 0x5cc885f2, 0x8e6f33e0, 0x3ac8ad7e, 0x65b41c6b}
	if index >= 0 && int(index) < len(phases) {
		life.PhaseHash = phases[index]
	}
	life.MapBubble = 6
	if index == 1 {
		life.MapBubble = 3
	} else if index > 1 {
		life.MapBubble = 10
	}
	return life
}

func theWakeningDefinition() activityDefinition {
	spec := theWakeningSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: wakeningPhase, ObjectiveName: "moon_m7_phase_launchtubes.sp_objective_goto._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 48, Hash: theWakeningInitialSpawn},
		InitialPhaseHash: 0xac6b7a55, PlayablePhaseIndex: 0, PlayablePhaseHash: 0xac6b7a55,
	}
	definition := activityDefinition{
		RespawnRestriction: earthMoonRespawnRestriction("the-wakening"),
		Kind:               "the-wakening", Catalog: "the-wakening", WorldCatalog: "moon_world", Destination: "moon",
		MissionLevel: 14, StoryProtocol: true, Completes: true, Mission: adapter,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true, RewardItems: []uint16{},
		Global: ActivityGlobalDefinition{
			ActivityIndex: 208, ActivityIdentifier: "act_moon_m7_selection", BubbleCount: 15, DisabledBubbles: []int{0, 4},
			// Native 272a78 compares header+8 for the primary/full resource;
			// scenario+2c is a different word and caused the captured Lime refusal.
			PrimaryChecksum: 0xf7aa543f, WorldChecksum: 0x4776b394,
			InitialInsertion: 48, InitialSpawnHash: theWakeningInitialSpawn, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(theWakeningSelection, map[string]checkpointEncounter{
		"temple":  {Scene: checkpointScenePolicy{Index: 24, Registry: storyCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"temple"}},
		"grave":   {Scene: checkpointScenePolicy{Index: 88, Registry: storyCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"grave", "grave-open"}},
		"chamber": {Scene: checkpointScenePolicy{Index: 80, Registry: storyCommonRegistry, EntryPhaseIndex: 3}, Phases: []string{"twist", "cave", "hall", "ogre", "wakers", "soul"}},
	}, 4*time.Second, theWakeningLifetime)
	return definition
}

func theWakeningSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "the-wakening", Definition: game.TheWakeningDefinition,
		ResultsPhaseIndex: 5, Initialize: theWakeningInitialize, Effects: theWakeningEffects}
	for _, mapBubble := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		id := fmt.Sprintf("route-%d", mapBubble)
		if mapBubble == 3 {
			id = "temple"
		} else if mapBubble == 11 {
			id = "grave"
		} else if mapBubble == 10 {
			id = "chamber"
		}
		scene := authoredStrikeScene{ID: id, Index: mapBubble * 8,
			Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}}
		if mapBubble == 3 {
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "temple_arrival", Registry: wakeningPhase,
				Name: "moon_m7_phase_launchtubes.sp_objective_goto._player_trigger", Family: 29})
		}
		if mapBubble == 10 {
			for _, trigger := range theWakeningApproaches {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID, Registry: wakeningSelection, Name: trigger.Name, Family: 29})
			}
			for _, actor := range theWakeningFixedActors {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: wakeningSelection,
					Name: actor.Name, Family: 2, CombatantHash: actor.Combatant})
			}
		}
		for _, route := range theWakeningAVRoutes {
			if route.MapBubble == mapBubble {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: route.ID, Registry: route.Registry, Name: route.Name, Family: 29})
			}
		}
		seen := map[string]bool{}
		for _, encounter := range theWakeningEncounters {
			if encounter.MapBubble != mapBubble {
				continue
			}
			for _, group := range encounter.Groups {
				if !seen[group.Name] {
					seen[group.Name] = true
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: encounter.Registry, Name: group.Name, Family: 1})
				}
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	spec.ActorCohorts = []authoredStrikeActorCohort{{ID: "wakers", Scene: "chamber", Actors: []string{"waker-a", "waker-b", "waker-c", "waker-d"}, RecoverCancelledCheckpoint: true}}
	return spec
}

type wakeningApproach struct{ ID, Name string }

var theWakeningApproaches = []wakeningApproach{
	{"cave_approach", "pt_cave"}, {"hall_approach", "pt_hall"}, {"deck_approach", "pt_deck"},
}

func theWakeningTrigger(registry uint32, name string, enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 29, State: TriggerInitialState{Enabled: enabled}}
}

func theWakeningGateInitial(registry uint32, name string) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
		State: ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{
			Channel0Revision: 1, Channel0Target: 1, Channel2Revision: 1,
		}}}}}
}

func theWakeningInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	lifetime := theWakeningLifetime(0)
	lifetime.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, wakeningPhase, wakeningNarrative, wakeningTemple, wakeningGrave, wakeningSelection},
		Lifetime:   lifetime,
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.MapBubble == 3 {
		for _, name := range []string{"o_gate_intro", "o_gate_blocker", "o_gate_exit"} {
			commands = append(commands, theWakeningGateInitial(wakeningTemple, name))
		}
		commands = append(commands, theWakeningTrigger(wakeningPhase, "moon_m7_phase_launchtubes.sp_objective_goto._player_trigger", false))
	}
	if scene.MapBubble == 11 {
		for _, name := range []string{"o_gate_intro", "o_gate_selection", "o_gate_selection_b", "o_gate_rush"} {
			commands = append(commands, theWakeningGateInitial(wakeningGrave, name))
		}
	}
	if scene.MapBubble == 10 {
		for _, trigger := range theWakeningApproaches {
			commands = append(commands, theWakeningTrigger(wakeningSelection, trigger.Name, false))
		}
	}
	for _, route := range theWakeningAVRoutes {
		if route.MapBubble == scene.MapBubble {
			commands = append(commands, theWakeningTrigger(route.Registry, route.Name, false))
		}
	}
	return annotations, commands, nil
}

func theWakeningObjective(id string) ([]storySensorCommand, error) {
	active, phase, point, bubble, position := "moon_m7_phase_launchtubes.sp_objective_goto._player_objective", int32(1), int16(20), int32(3), [3]float32{274.25943, -103.7961, -40.76357}
	switch id {
	case "temple":
	case "selection":
		active, phase, point, bubble, position = "moon_m7_phase_selection.sp_objective_goto._player_objective", 2, 37, 10, [3]float32{-77.50012, -602.54517, -38.875}
	case "hall":
		active, phase, point, bubble, position = "moon_m7_phase_selection_hall.sp_objective_goto._player_objective", 3, 22, 10, [3]float32{-77.31033, -601.95233, -38.74269}
	case "soul":
		active, phase, point, bubble, position = "moon_m7_phase_selection_boss.sp_objective_kill._player_objective", 4, 26, 10, [3]float32{-77.50012, -602.54517, -38.875}
	default:
		return nil, fmt.Errorf("unknown Wakening objective %q", id)
	}
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: theWakeningLifetime(phase)}}
	for _, name := range []string{"moon_m7_phase_launchtubes.sp_objective_goto._player_objective",
		"moon_m7_phase_selection.sp_objective_goto._player_objective", "moon_m7_phase_selection_hall.sp_objective_goto._player_objective",
		"moon_m7_phase_selection_boss.sp_objective_kill._player_objective"} {
		state := initialPlayerObjectiveState()
		if name == active {
			state.Phase = 3
			state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{wakeningPhase, 44, point}, MapBubble: bubble, Position: position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: wakeningPhase, Name: name, Family: 32, State: state})
	}
	// No scan, pickup or final Square is introduced by the ordinary guides.
	tokens := []uint32{}
	return append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}), nil
}

func theWakeningEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := theWakeningAVPresentation(command, snapshot); handled {
		return commands, nil
	}
	if commands, handled := earthMoonPresentationCommands("the-wakening", command); handled {
		return commands, nil
	}
	if command.Type == "objective.activate" {
		return theWakeningObjective(command.Objective)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Wakening projection %s", command.Type)
	}
	return theWakeningAVPopulation(command.Objective, snapshot)
}
