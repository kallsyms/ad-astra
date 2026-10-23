package bap

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	dreadPatrolMission uint32 = 0x2fe3797f
	dreadPatrolHunt    uint32 = 0x9eb9d975
	dreadPatrolBoss    uint32 = 0x08c75240
)

// Node234 is an installed Quest selection. Its category is preserved even
// though the ordinary authored mission protocol supplies its gameplay.
var dreadPatrolSelection = DirectorSelection{ActivityHash: 0x7c3c011b, ActivityType: 0x6b5d0665}

// Literal8080073f rows at scenario812700e8+0x760, stride8. Activation and
// finite release policy are reconstructed separately from these identities.
var dreadPatrolPhases = [...]uint32{0xa40d0385, 0x4b93fb3c, 0x1afbd269, 0x7bba5004, 0xfa677b6f}

func dreadPatrolLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex, life.PhaseHash, life.MapBubble = index, EmptyDefinitionHash, 1
	if index >= 0 && int(index) < len(dreadPatrolPhases) {
		life.PhaseHash = dreadPatrolPhases[index]
	}
	return life
}

func dreadPatrolDefinition() activityDefinition {
	spec := dreadPatrolSpec()
	adapter := spec.adapter()
	adapter.Input = dreadPatrolScoutInput(adapter.Input)
	adapter.Project = dreadPatrolInteractionProject(adapter.Project)
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: dreadPatrolMission, ObjectiveName: dreadPatrolObjectives[0].Name,
		Playable:         WorldLoadReference{Unknown00: 1, Index: 8, Hash: EmptyDefinitionHash},
		InitialPhaseHash: dreadPatrolPhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: dreadPatrolPhases[0],
	}
	return activityDefinition{
		Kind: "dread-patrol", Catalog: "dread-patrol", Destination: "dreadnaught",
		MissionLevel: 35, Mission: adapter, StoryProtocol: true, Completes: true,
		// Own every declared resource of the current private scene. A
		// placement's map=-1 remains scoped by its scene object table;
		// native Hull340/Hold149 do not load other scenes' resident globals.
		PrimaryHostsPrivateAreas: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 234, ActivityIdentifier: "quest_deadflower", BubbleCount: 20, DisabledBubbles: []int{7},
			// This installed Quest category still starts gameplay only after
			// the owned authored mission's Ready/Started publication boundary.
			GameplayClockInitiallyPaused: true,
			// Hull8/default admission and objective variables are reconstructed.
			// The installed initializer80a5ea2b declares only real0dfed454=-4.
			InitialInsertion: 8, InitialSpawnHash: EmptyDefinitionHash,
			PrimaryChecksum: 0xe2458ca0, WorldChecksum: 0x3608a83b,
			InitialVariables: append(missionObjectiveVariables(), ActivityVariable{
				Key: 0x0dfed454, Value: &ActivityVariableValue{Schema: activityVariableReal, Real: -4},
			}),
		},
		// The normal tutorial has ordinary race and hunt deaths in original
		// B2OVGD81NqI at522s and~799s; its final Champion retains a plain HUD.
		// Race/scout reconstruction remains a separate failure capability.
		RespawnRestriction: unrestrictedRespawnPolicy(),
		Checkpoints: spec.checkpointPolicy(dreadPatrolSelection, map[string]checkpointEncounter{
			"hull": {Scene: checkpointScenePolicy{Index: 8, Registry: storyCommonRegistry, EntryPhaseIndex: 0},
				Phases: []string{"plant0", "scout"}},
			"mausoleum": {Scene: checkpointScenePolicy{Index: 152, Registry: storyCommonRegistry, EntryPhaseIndex: 1},
				Phases: []string{"plant1", "race"}},
			"souls": {Scene: checkpointScenePolicy{Index: 72, Registry: storyCommonRegistry, EntryPhaseIndex: 3},
				Phases: []string{"plant2"}},
			"trench": {Scene: checkpointScenePolicy{Index: 128, Registry: storyCommonRegistry, EntryPhaseIndex: 4},
				Phases: []string{"hunt"}},
		}, 4*time.Second, dreadPatrolLifetime),
	}
}

type dreadPatrolBeaconDefinition struct {
	ID, Scene, Name string
	MapBubble       int32
	Position        [3]float32
}

var dreadPatrolBeacons = []dreadPatrolBeaconDefinition{
	{"beacon0", "hull", "plant0sight_breach_phase._object", 1, [3]float32{52.679489, -204.625534, 15.945896}},
	{"beacon1", "mausoleum", "plant1_wall_phase._object", 19, [3]float32{161.035431, 78.511711, 11.739538}},
	{"beacon2", "souls", "plant2_core_phase._object", 9, [3]float32{298.72287, -75.14308, 21.85595}},
}

// Center of installed8127ccbc's F58:76 sighting volume. This is a HUD target,
// not a collision-qualified player placement or checkpoint spawn.
var dreadPatrolScoutWaypoint = [3]float32{2.1908543, -216.47192, 46.458508}

func dreadPatrolHuntPrefix(group, blight int) string {
	if group < 2 {
		return fmt.Sprintf("taken_hunt_shroud._blight_group[%d]._blight[%d]", group, blight)
	}
	return fmt.Sprintf("taken_hunt_shroud_ultra_group._blight[%d]", blight)
}

func dreadPatrolRaceName(gold bool, index int, member string) string {
	kind := "_patrol_race_trigger"
	if gold {
		kind += "_gold"
	}
	return fmt.Sprintf("race_wall_phase.quest_deadflower_race.%s[%d].%s", kind, index, member)
}

func dreadPatrolSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "dread-patrol", Definition: game.DreadPatrolDefinition,
		ResultsPhaseIndex: 5, Initialize: dreadPatrolInitialize, Effects: dreadPatrolEffects,
		Schedule: func(ctx context.Context, activity *activityInstance) { activity.scheduleDreadPatrolTimer(ctx) }}
	for _, bubble := range []int32{0, 1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19} {
		id := fmt.Sprintf("route-%d", bubble)
		switch bubble {
		case 1:
			id = "hull"
		case 9:
			id = "souls"
		case 16:
			id = "trench"
		case 19:
			id = "mausoleum"
		}
		scene := authoredStrikeScene{ID: id, Index: bubble * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		if bubble == 1 {
			for _, encounter := range dreadPatrolScoutEncounters {
				for _, group := range encounter.Groups {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
						ID: "scout:" + group.Name, Registry: encounter.Registry, Name: group.Name, Family: 1})
				}
			}
		}
		for _, beacon := range dreadPatrolBeacons {
			if beacon.MapBubble == bubble {
				// Source8127cce0 uses mode0 and no external filter/token.
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: beacon.ID,
					Registry: dreadPatrolMission, Name: beacon.Name, Family: 4})
			}
		}
		if bubble == 19 {
			for _, gold := range []bool{false, true} {
				count, kind := 17, "normal"
				if gold {
					count, kind = 3, "gold"
				}
				for index := 0; index < count; index++ {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
						ID: fmt.Sprintf("race-%s-%d", kind, index), Registry: dreadPatrolMission,
						Name: dreadPatrolRaceName(gold, index, "_player_trigger"), Family: 29})
				}
			}
		}
		if bubble == 16 {
			for group := 0; group < 3; group++ {
				for blight := 0; blight < 3; blight++ {
					prefix := dreadPatrolHuntPrefix(group, blight)
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{
						ID: prefix + "._blight", Registry: dreadPatrolHunt, Name: prefix + "._blight", Family: 4})
					for squad := 0; squad < 2; squad++ {
						if group == 2 && blight == 0 && squad == 1 {
							continue
						}
						name := fmt.Sprintf("%s._sq_taken[%d]", prefix, squad)
						binding := authoredStrikeBinding{ID: name, Registry: dreadPatrolHunt, Name: name, Family: 1}
						if group == 2 && blight == 0 {
							binding.QuestCombatantHash = dreadPatrolBoss
						}
						scene.Bindings = append(scene.Bindings, binding)
					}
				}
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

func dreadPatrolCurrent(state map[string]any) int32 {
	for _, scene := range dreadPatrolSpec().Scenes {
		if scene.ID == state["scene"] {
			return scene.Index
		}
	}
	return -1
}

func dreadPatrolInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := dreadPatrolLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, dreadPatrolMission, dreadPatrolHunt}, Lifetime: life,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, beacon := range dreadPatrolBeacons {
		if beacon.MapBubble == scene.MapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: dreadPatrolMission,
				Name: beacon.Name, Family: 4, State: initialIntrinsicInteraction(false)})
		}
	}
	music, err := stoppedMusicInitialCommands(scene, dreadPatrolMission, dreadPatrolMusicNames[:]...)
	if err != nil {
		return nil, nil, err
	}
	commands = append(commands, music...)
	if scene.MapBubble == 1 {
		commands = append(commands, dreadPatrolScoutMonitor(0))
	}
	if scene.MapBubble == 19 {
		commands = append(commands, dreadPatrolHaste(false))
	}
	if scene.MapBubble == 16 {
		commands = append(commands, dreadPatrolHuntMusicMonitor(0))
	}
	return annotations, commands, nil
}

type dreadPatrolObjectiveDefinition struct {
	Phase, Name string
	Index       int32
}

var dreadPatrolObjectives = []dreadPatrolObjectiveDefinition{
	{"plant0", "plant0sight_breach_phase.plant_beacon0._player_objective", 0},
	{"scout", "plant0sight_breach_phase.patrol_sighting0._player_objective", 0},
	{"plant1", "plant1_wall_phase.plant_beacon1._player_objective", 1},
	{"race", "race_wall_phase.quest_deadflower_race._player_objective", 2},
	{"plant2", "plant2_core_phase.plant_beacon2._player_objective", 3},
	{"hunt", "takenhunt_shroud_phase.patrol_taken_hunt_shroud._player_objective", 4},
}

func dreadPatrolObjective(state map[string]any) []storySensorCommand {
	phase, _ := state["phase"].(string)
	index := int32(5)
	var commands []storySensorCommand
	for _, row := range dreadPatrolObjectives {
		objective := initialPlayerObjectiveState()
		if row.Phase == phase {
			index, objective.Phase = row.Index, 3
			if phase == "scout" {
				objective.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 3,
					Source: nullSensorReference(), Target: nullSensorReference(), MapBubble: 1, Position: dreadPatrolScoutWaypoint})
			}
			for beaconIndex, beacon := range dreadPatrolBeacons {
				if phase == fmt.Sprintf("plant%d", beaconIndex) {
					objective.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 3,
						Source: nullSensorReference(), Target: nullSensorReference(), MapBubble: beacon.MapBubble, Position: beacon.Position})
				}
			}
			if phase == "race" {
				charge, _ := state["raceCharge"].(float64)
				objective.Completed, objective.Required = resourcePointer(int32(charge)), resourcePointer(int32(game.DreadPatrolRaceTarget))
			}
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: dreadPatrolMission, Name: row.Name, Family: 32, State: objective})
	}
	life := dreadPatrolLifetime(index)
	if current := dreadPatrolCurrent(state); current >= 0 {
		life.MapBubble = current / 8
	}
	return append(commands, storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life})
}

func dreadPatrolEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled, err := dreadPatrolMusicCommands(command, state); handled {
		return commands, err
	}
	if commands, handled, err := dreadPatrolPresentation(command, state); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return dreadPatrolObjective(state), nil
	case "encounter.activate":
		commands, err := dreadPatrolPopulation(state, command.Objective == "retry" || command.Objective == "committed-retry")
		if command.Objective == "committed-retry" {
			for index := range commands {
				if commands[index].Registry == dreadPatrolHullPopulation && commands[index].Family == 1 && commands[index].ResumeAllocation {
					commands[index].ResumeAllocation = false
					commands[index].Restart = true
				}
			}
		}
		return commands, err
	default:
		return nil, fmt.Errorf("unsupported Dread Patrol projection %s", command.Type)
	}
}

func (activity *activityInstance) scheduleDreadPatrolTimer(ctx context.Context) {
	if activity.game == nil {
		return
	}
	state := activity.game.Snapshot().State
	key := ""
	if state["phase"] == "scout" && state["scene"] == "hull" && state["scoutInside"] == true {
		key = "scoutDeadline"
	} else if state["phase"] == "race" && state["scene"] == "mausoleum" {
		key = "raceDeadline"
	}
	at, valid := state[key].(float64)
	if !valid || at <= 0 || at > 9007199254740991 || math.IsNaN(at) || math.IsInf(at, 0) || math.Trunc(at) != at ||
		state["interrupted"] == true || state["completed"] == true {
		activity.scheduleMissionDeadline(ctx, nil, activity.scheduleDreadPatrolTimer)
		return
	}
	activity.scheduleMissionDeadline(ctx, &missionDeadline{At: int64(at), RequiredStreams: []int{0}, Event: game.Event{
		ID:   fmt.Sprintf("dread-patrol/timer/%v/%v/%v/%d", state["sceneEpoch"], state["observationEpoch"], state["timerRevision"], int64(at)),
		Type: "dread-patrol.timer.elapsed", Data: map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"],
			"observationEpoch": state["observationEpoch"], "deadline": at, "revision": state["timerRevision"]},
	}}, activity.scheduleDreadPatrolTimer)
}
