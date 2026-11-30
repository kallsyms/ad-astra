package bap

import (
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	scourgeMission uint32 = 0x21d6e12f
	scourgeLair    uint32 = 0x993ee7f8
	scourgeDock    uint32 = 0x3a9ab084
	scourgeKetch   uint32 = 0x74ad1531
)

var scourgeOfWinterSelection = DirectorSelection{ActivityHash: 0xcaa57e4f, ActivityType: directorActivityTypeStory}

var scourgePhases = [...]string{
	"phase_thieves_den_hunt_kell", "phase_ketch_infiltrate", "phase_ketch_goto_throne",
	"phase_ketch_kill_captain", "phase_ketch_outro",
}

func scourgeLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(scourgePhases) {
		life.PhaseHash = authoredNameHash(scourgePhases[index])
	}
	life.MapBubble = 23
	if index == 1 {
		life.MapBubble = 6
	} else if index >= 2 {
		life.MapBubble = 11
	}
	return life
}

func scourgeOfWinterDefinition() activityDefinition {
	spec := scourgeOfWinterSpec()
	adapter := spec.adapter()
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: scourgeMission, ObjectiveName: "phase_thieves_den_hunt_kell.pf_goto_thieves_den._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 24, Hash: 0x2ea8fb98},
		InitialPhaseHash: authoredNameHash(scourgePhases[0]), PlayablePhaseIndex: 0, PlayablePhaseHash: authoredNameHash(scourgePhases[0]),
	}
	definition := activityDefinition{
		RespawnRestriction: &missionRespawnRestrictionPolicy{Evaluate: scourgeRespawnRestriction},
		Kind:               "scourge-of-winter", Catalog: "scourge-of-winter", WorldCatalog: "venus_world", Destination: "venus",
		MissionLevel: 14, StoryProtocol: true, Completes: true, Adapter: adapter,
		PrimaryHostsPrivateGlobals: true, PrimaryHostsPrivateAreas: true,
		Global: ActivityGlobalDefinition{
			ActivityIndex: 188, ActivityIdentifier: "act_venus_m06_ketch", BubbleCount: 29,
			DisabledBubbles: []int{14, 19}, PrimaryChecksum: 0xd348edf4, WorldChecksum: 0xe24950ec,
			// Resident24/default is a source-backed reconstructed entry. The
			// scenario header does not recover the retail insertion or spawn.
			InitialInsertion: 24, InitialSpawnHash: 0x2ea8fb98, InitialVariables: missionObjectiveVariables(),
		},
	}
	definition.Checkpoints = spec.checkpointPolicy(scourgeOfWinterSelection, map[string]checkpointEncounter{
		"lair":    {Scene: checkpointScenePolicy{Index: 184, Registry: storyCommonRegistry, EntryPhaseIndex: 0}, Phases: []string{"kell-guard"}},
		"cinders": {Scene: checkpointScenePolicy{Index: 48, Registry: storyCommonRegistry, EntryPhaseIndex: 1}, Phases: []string{"find-draksis", "storm-ketch", "assault-throne"}},
		"ketch":   {Scene: checkpointScenePolicy{Index: 88, Registry: storyCommonRegistry, EntryPhaseIndex: 2}, Phases: []string{"assault-throne", "kill-draksis"}},
	}, 4*time.Second, scourgeLifetime)
	return definition
}

func scourgeOfWinterSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "scourge-of-winter", Definition: game.ScourgeOfWinterDefinition,
		ResultsPhaseIndex: 4, Initialize: venusMarsPresentationInitializer(0x9ed3bc2b, scourgeInitialize), Effects: scourgeEffects}
	for _, route := range []struct {
		ID  string
		Map int32
	}{{"headlands", 3}, {"ember-caves", 9}, {"lair", 23}, {"cinders", 6}, {"ketch", 11}} {
		scene := authoredStrikeScene{ID: route.ID, Index: route.Map * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		seen := map[string]bool{}
		for _, cohort := range scourgeCohorts {
			if cohort.MapBubble != route.Map {
				continue
			}
			for _, group := range cohort.Groups {
				if !seen[group.Name] {
					seen[group.Name] = true
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: cohort.Registry, Name: group.Name, Family: 1})
				}
			}
		}
		for _, actor := range scourgeActors {
			if actor.Map == route.Map {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: actor.ID, Registry: actor.Registry,
					Name: actor.Name, Family: 2, CombatantHash: actor.Combatant})
			}
		}
		for _, trigger := range scourgeTriggers {
			if trigger.Map == route.Map {
				// These are private mission controllers reported on primary.
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID, Registry: trigger.Registry, Name: trigger.Name, Family: 29})
			}
		}
		for _, trigger := range scourgePresentationTriggerSources {
			for _, mapBubble := range trigger.Maps {
				if mapBubble == route.Map {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: trigger.ID,
						Registry: scourgeNarrative, Name: trigger.Name, Family: 29})
				}
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	return spec
}

type scourgeTrigger struct {
	ID, Name string
	Map      int32
	Registry uint32
}

var scourgeTriggers = []scourgeTrigger{
	{"lair-bottom", "pt_bottom", 23, scourgeLair},
	{"dock", "phase_ketch_infiltrate.pt_goto_dock", 6, scourgeMission},
	{"ketch-entry", "phase_ketch_infiltrate.pt_ketch", 11, scourgeMission},
	{"throne", "phase_ketch_goto_throne.pt_goto_throne", 11, scourgeMission},
}

func scourgeTriggerCommands(mapBubble int32, active map[string]bool) []storySensorCommand {
	var commands []storySensorCommand
	for _, trigger := range scourgeTriggers {
		if trigger.Map == mapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: trigger.Registry, Name: trigger.Name, Family: 29,
				State: TriggerInitialState{Enabled: active[trigger.ID]}})
		}
	}
	return commands
}

func scourgePlayerTokens() storySensorCommand {
	// The installed path has spatial gates and combat, no Ghost interaction.
	// Clear phase authorization explicitly; never infer a token from a marker.
	tokens := []uint32{}
	return storySensorCommand{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens}
}

func scourgeDoor(mapBubble int32, target float32) storySensorCommand {
	name := "phase_ketch_infiltrate.o_door"
	if mapBubble == 11 {
		name = "phase_ketch_kill_captain.o_door"
	}
	// Both placements use80fe17a4 ordinal5/runtime808028ef. Motion belongs
	// to Family4 channel2. Passage target1 remains a native-validation demand.
	return storySensorCommand{Role: 1, Registry: scourgeMission, Name: name, Family: 4,
		DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: target}}}
}

func scourgeInitialize(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := scourgeLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, scourgeMission, scourgeLair, scourgeDock, scourgeKetch}, Lifetime: life,
	})
	if err != nil {
		return nil, nil, err
	}
	if scene.StateIndex == 0 {
		stopped, err := stoppedSequenceInitialCommands(scene, scourgeNarrative,
			"venus_m06_intro_music", "venus_m06_music_cue1", "venus_m06_music_cue2", "venus_m06_music_ascent")
		if err != nil {
			return nil, nil, err
		}
		commands = append(commands, stopped...)
	}
	for _, actor := range scourgeActors {
		if actor.Map == scene.MapBubble {
			commands = append(commands, storySensorCommand{Role: 1, Registry: actor.Registry, Name: actor.Name, Family: 2, State: ActorSensorState{}})
		}
	}
	if scene.MapBubble == 6 || scene.MapBubble == 11 {
		door := scourgeDoor(scene.MapBubble, 0)
		state, err := (ObjectInitialState{Enabled: true}).withDeviceChannelTargets(door.DeviceTargets)
		if err != nil {
			return nil, nil, err
		}
		// Cold initialization applies typed State, not a serving merge.
		door.State, door.DeviceTargets = state, nil
		commands = append(commands, door)
	}
	return annotations, commands, nil
}

type scourgeObjective struct {
	ID, Name   string
	Phase, Map int32
	Point      int16
	Position   [3]float32
}

var scourgeObjectives = []scourgeObjective{
	{"hideout", "phase_thieves_den_hunt_kell.pf_goto_thieves_den._player_objective", 0, 23, 46, [3]float32{-194.778183, 574.675537, 85.499283}},
	{"kell-guard", "phase_thieves_den_hunt_kell.pf_kill_kell._player_objective", 0, 23, 46, [3]float32{-194.778183, 574.675537, 85.499283}},
	{"find-draksis", "phase_ketch_infiltrate.pf_goto_dock._player_objective", 1, 6, 29, [3]float32{-148.821396, 650.184265, 98.863564}},
	{"storm-ketch", "phase_ketch_infiltrate.pf_infiltrate_ketch._player_objective", 1, 6, 30, [3]float32{-255.613998, 905.387024, 91.680328}},
	{"assault-throne", "phase_ketch_goto_throne.pf_goto_throne._player_objective", 2, 11, 26, [3]float32{-103.618378, 744.049377, 107.264145}},
	{"kill-draksis", "phase_ketch_kill_captain.pf_kill_captain._player_objective", 3, 11, 35, [3]float32{-73.114243, 706.594971, 109.260696}},
}

func scourgeSceneMap(state map[string]any) int32 {
	switch state["scene"] {
	case "ember-caves":
		return 9
	case "lair":
		return 23
	case "cinders":
		return 6
	case "ketch":
		return 11
	default:
		return 3
	}
}

func scourgeObjectiveCommands(id string, state map[string]any) ([]storySensorCommand, error) {
	var selected *scourgeObjective
	for i := range scourgeObjectives {
		if scourgeObjectives[i].ID == id {
			selected = &scourgeObjectives[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Scourge objective %q", id)
	}
	life := scourgeLifetime(selected.Phase)
	// HUD destination does not establish native residency or checkpoint map.
	life.MapBubble = scourgeSceneMap(state)
	commands := []storySensorCommand{{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: life}, scourgePlayerTokens()}
	for _, objective := range scourgeObjectives {
		value := initialPlayerObjectiveState()
		if objective.ID == id {
			value.Phase = 3
			value.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(),
				Target: SensorReference{scourgeMission, 44, objective.Point}, MapBubble: objective.Map, Position: objective.Position})
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: scourgeMission, Name: objective.Name, Family: 32, State: value})
	}
	return commands, nil
}

func scourgeEffects(command game.Command, state map[string]any) ([]storySensorCommand, error) {
	if commands, handled := scourgeAudioCommands(command, state); handled {
		return commands, nil
	}
	if commands, handled, err := venusMarsPresentationCommands(0x9ed3bc2b, command); handled {
		return commands, err
	}
	switch command.Type {
	case "objective.activate":
		return scourgeObjectiveCommands(command.Objective, state)
	case "encounter.activate":
		return scourgePopulation(command.Objective, state)
	default:
		return nil, fmt.Errorf("unsupported Scourge projection %s", command.Type)
	}
}
