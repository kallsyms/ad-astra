package bap

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const (
	chamberNightMission    uint32 = 0x916e81ae
	chamberNightHelper     uint32 = 0xf385d0ca
	chamberNightHellmouth  uint32 = 0xbb01bfea
	chamberNightTemple     uint32 = 0x43f9e8c3
	chamberNightRitual     uint32 = 0xd53aaa20
	chamberNightGrave      uint32 = 0x7da1d57e
	chamberNightShardToken uint32 = 0x0aa54cc0
)

var chamberNightSelection = DirectorSelection{ActivityHash: 0xdd37b120, ActivityType: directorActivityTypeStory}

var chamberNightPhases = [...]uint32{0xf2f9cf42, 0xede8e4ab, 0xa203f88b, 0xc4c1c0b0, 0xebfa634c, 0x556750e7, 0x8f39eb09, 0x89cb52b4}

func chamberNightLifetime(index int32) ActivityLifetimeState {
	life := initialActivityLifetimeState(ActivityLifetimePlaying)
	life.PhaseIndex = index
	if index >= 0 && int(index) < len(chamberNightPhases) {
		life.PhaseHash = chamberNightPhases[index]
	}
	life.MapBubble = 2
	if index >= 1 && index <= 3 {
		life.MapBubble = 3
	} else if index >= 4 {
		life.MapBubble = 11
	}
	return life
}

func chamberNightDefinition() activityDefinition {
	spec := chamberNightSpec()
	adapter := spec.adapter()
	adapter.StartupPresentation = &missionStartupPresentationPolicy{AfterPlayingTicks: 25,
		InitialCommands: []storySensorCommand{
			primarySequenceCommand(chamberNightHelper, "seq_music_intro", 0),
			primarySequenceCommand(chamberNightHelper, "seq_d_o1_s02", 0),
		},
		Commands: []storySensorCommand{primarySequenceCommand(chamberNightHelper, "seq_d_o1_s01", 0)}}
	adapter.Startup = &destinationStartupDefinition{
		ObjectiveRegistry: chamberNightMission, ObjectiveName: "phase_2_hellmouth.obj_m5_multi_interact._player_objective",
		Playable:         WorldLoadReference{Unknown00: 1, Index: 8, Hash: EmptyDefinitionHash},
		InitialPhaseHash: chamberNightPhases[0], PlayablePhaseIndex: 0, PlayablePhaseHash: chamberNightPhases[0],
	}
	adapter.Cinematics = []missionCinematicDefinition{{
		Name: "chamber-night-gate", Registry: chamberNightMission,
		SensorName: "phase_cinematic.pf_cine_110a_mrt._cinematic",
		Scene:      WorldLoadReference{Unknown00: 1, Index: 25, Hash: EmptyDefinitionHash},
		// Source identifies the map3 movie state. Returning to its ordinary
		// state/default spawn is explicit reconstruction, not a borrowed spawn.
		Return:       resourcePointer(WorldLoadReference{Unknown00: 1, Index: 24, Hash: EmptyDefinitionHash}),
		RetiredEvent: "chamber-night.gate-cinematic-retired", PhaseIndex: 3, PhaseHash: chamberNightPhases[3],
	}}
	return activityDefinition{
		RespawnRestriction: earthMoonRespawnRestriction("chamber-night"),
		Checkpoints: spec.checkpointPolicy(chamberNightSelection, map[string]checkpointEncounter{
			"temple": {Scene: checkpointScenePolicy{Index: 24, Registry: storyCommonRegistry, EntryPhaseIndex: 3}, Phases: []string{"reach-grave"}},
			"grave":  {Scene: checkpointScenePolicy{Index: 88, Registry: storyCommonRegistry, EntryPhaseIndex: 4}, Phases: []string{"find-ritual", "kill-witches", "destroy-hive", "investigate-shard"}},
		}, 4*time.Second, chamberNightLifetime),
		Kind: "chamber-night", Catalog: "chamber-night", WorldCatalog: "moon_world", Destination: "moon",
		MissionLevel: 9, Adapter: adapter, StoryProtocol: true, Completes: true,
		PrimaryHostsPrivateAreas: true, PrimaryHostsPrivateGlobals: true, RewardItems: []uint16{},
		Global: ActivityGlobalDefinition{
			ActivityIndex: 177, ActivityIdentifier: "act_moon_m5_strength", BubbleCount: 15, DisabledBubbles: []int{0, 4},
			PrimaryChecksum: 0x281235cc, WorldChecksum: 0x4776b394,
			// Archer/default spawn is a reconstructed ordinary Director entry.
			InitialInsertion: 8, InitialSpawnHash: EmptyDefinitionHash, InitialVariables: missionObjectiveVariables(),
		},
	}
}

type chamberNightCrack struct {
	ID, Object, Filter string
	Index              int16
	Token              uint32
}

var chamberNightCracks = []chamberNightCrack{
	{"crack-a", "obj_m5_multi_placement._objects[0]", "obj_m5_multi_placement._object_filters[0]", 57, 0xe3541dc3},
	{"crack-b", "obj_m5_multi_placement._objects[1]", "obj_m5_multi_placement._object_filters[1]", 58, 0xef6113de},
}

func chamberNightSpec() authoredStrikeSpec {
	spec := authoredStrikeSpec{Catalog: "chamber-night", Definition: game.ChamberNightDefinition,
		ResultsPhaseIndex: 7, Initialize: chamberNightInitial, Effects: chamberNightEffects}
	for _, index := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		id := fmt.Sprintf("route-%d", index)
		switch index {
		case 2:
			id = "hellmouth"
		case 3:
			id = "temple"
		case 11:
			id = "grave"
		}
		scene := authoredStrikeScene{ID: id, Index: index * 8, Bindings: []authoredStrikeBinding{
			{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12},
		}}
		if index == 2 {
			for _, crack := range chamberNightCracks {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: crack.ID, Role: 2, Catalog: "moon_world",
					Registry: chamberNightHellmouth, Name: crack.Object, Family: 4, InteractionToken: crack.Token})
			}
		} else if index == 3 {
			for _, route := range chamberNightRoutes {
				if route.Registry == chamberNightTemple {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: route.ID, Registry: route.Registry, Name: route.Name, Family: 29})
				}
			}
			scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: "gate-approach", Registry: chamberNightMission,
				Name: "phase_3_launchtubes.pf_obj_cine_trigger._player_trigger", Family: 29})
		} else if index == 11 {
			for _, route := range chamberNightRoutes {
				if route.Registry == chamberNightGrave {
					scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: route.ID, Registry: route.Registry, Name: route.Name, Family: 29})
				}
			}
			scene.Bindings = append(scene.Bindings,
				authoredStrikeBinding{ID: "ritual-approach", Registry: chamberNightMission, Name: "phase_strength_start.pf_obj_ritual_trigger._player_trigger", Family: 29},
				authoredStrikeBinding{ID: "shard", Registry: chamberNightMission, Name: "phase_strength_complete.pf_placement_button_a._object", Family: 4, InteractionToken: chamberNightShardToken})
			for _, witch := range chamberNightWitches {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: witch.ID, Registry: chamberNightRitual,
					Name: witch.Name, Family: 2, CombatantHash: 0x5c8cc608})
			}
			for _, id := range []string{"wave-1", "wave-2", "wave-3"} {
				encounter := chamberNightEncounters[id]
				for _, group := range encounter.Groups {
					binding := authoredStrikeBinding{ID: group.Name, Registry: chamberNightRitual, Name: group.Name, Family: 1}
					if group.Name == "sq_minibosses" {
						binding.ID = "telthor"
						binding.QuestCombatantHash = 0x1ba8ebe4
						binding.QuestTerminalAfterQuota = true
					}
					scene.Bindings = append(scene.Bindings, binding)
				}
			}
		}
		for _, id := range chamberNightApproachOrder {
			encounter := chamberNightApproaches[id]
			if encounter.MapBubble != index {
				continue
			}
			for _, group := range encounter.Groups {
				scene.Bindings = append(scene.Bindings, authoredStrikeBinding{ID: group.Name, Registry: encounter.Registry, Name: group.Name, Family: 1})
			}
		}
		spec.Scenes = append(spec.Scenes, scene)
	}
	// Movie ownership has its own current manager and cannot borrow Temple's
	// Ready/Started. Its player binding uses the source common layout.
	spec.Scenes = append(spec.Scenes, authoredStrikeScene{ID: "gate-movie", Index: 25,
		Bindings: []authoredStrikeBinding{{ID: "player", Registry: storyCommonRegistry, Name: "players[0]", Family: 12}}})
	return spec
}

func chamberNightTrigger(name string, enabled bool) storySensorCommand {
	return storySensorCommand{Role: 1, Registry: chamberNightMission, Name: name, Family: 29, State: TriggerInitialState{Enabled: enabled}}
}

func chamberNightShard(enabled bool) []storySensorCommand {
	state := initialFilteredInteraction(StorySensorKey{chamberNightMission, 33, 34})
	state.Enabled = enabled
	return []storySensorCommand{
		{Role: 1, Registry: chamberNightMission, Name: "phase_strength_complete.pf_placement_button_a._object_filter", Family: 33, State: interactionTokenFilter(chamberNightShardToken)},
		{Role: 1, Registry: chamberNightMission, Name: "phase_strength_complete.pf_placement_button_a._object", Family: 4, State: state},
	}
}

func chamberNightCrackCommands(snapshot map[string]any, retire bool) []storySensorCommand {
	cleared, _ := snapshot["cracks"].(map[string]any)
	var commands []storySensorCommand
	for _, crack := range chamberNightCracks {
		state := initialFilteredInteraction(StorySensorKey{chamberNightHellmouth, 33, int(crack.Index)})
		state.Enabled = !retire && cleared[crack.ID] != true
		commands = append(commands,
			storySensorCommand{Role: 2, Registry: chamberNightHellmouth, Name: crack.Filter, Family: 33, State: interactionTokenFilter(crack.Token)},
			storySensorCommand{Role: 2, Registry: chamberNightHellmouth, Name: crack.Object, Family: 4, State: state})
	}
	return commands
}

func chamberNightInitial(scene packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
	life := chamberNightLifetime(0)
	life.MapBubble = scene.MapBubble
	annotations, commands, err := authoredStrikeBaseline(scene, authoredStrikeInitialPolicy{
		Registries: []uint32{storyCommonRegistry, chamberNightMission, chamberNightHelper, chamberNightTemple, chamberNightRitual, chamberNightGrave, 0xf385d0ca},
		Lifetime:   life, EnableTriggers: false,
	})
	if err != nil {
		return nil, nil, err
	}
	// Override the baseline constructor itself: initialization intentionally
	// keeps the first owned state for a controller and ignores later duplicates.
	for i := range commands {
		if commands[i].Family != 29 {
			continue
		}
		for _, route := range chamberNightRoutes {
			if commands[i].Registry == route.Registry && commands[i].Name == route.Name {
				commands[i].State = TriggerInitialState{Enabled: true}
			}
		}
	}
	for _, sensor := range scene.Sensors {
		if sensor.Variant != 4 {
			continue
		}
		key, err := sensor.sensorKey()
		if err != nil {
			return nil, nil, err
		}
		if key.Key == chamberNightTemple || key.Key == chamberNightGrave ||
			key.Key == chamberNightRitual && slices.Contains(chamberNightRitualObjects, sensor.Name) ||
			key.Key == chamberNightMission && sensor.Name == "phase_cinematic.o_door_device" {
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key, Name: sensor.Name, Family: 4, State: ObjectInitialState{Enabled: true}})
		}
	}
	if scene.MapBubble == 11 && scene.StateIndex == 0 {
		commands = append(commands, chamberNightShard(false)...)
		for _, witch := range chamberNightWitches {
			commands = append(commands, storySensorCommand{Role: 1, Registry: chamberNightRitual, Name: witch.Name, Family: 2, State: ActorSensorState{Enabled: false}})
		}
	}
	return annotations, commands, nil
}

// The persistent ritual presentation and gates are explicit source objects.
// Named damage/explosion effect producers retain their authored defaults.
var chamberNightRitualObjects = []string{
	"o_gate_intro", "o_gate_swords", "o_gate_selection", "o_gate_rush",
	"o_ghost_horiz_a", "o_ghost_horiz_b", "o_ghost_horiz_c", "o_orb",
	"o_laser_main", "o_laser_a", "o_laser_b", "o_laser_c",
	"specops_moon_anomaly.o_darkness", "specops_moon_anomaly.o_traveler_shard", "specops_moon_anomaly.o_wizard_aura",
}

func chamberNightEarnedGates(snapshot map[string]any) []storySensorCommand {
	if snapshot["movieRetired"] != true {
		return nil
	}
	var commands []storySensorCommand
	open := func(registry uint32, name string) {
		commands = append(commands, storySensorCommand{Role: 1, Registry: registry, Name: name, Family: 4,
			DeviceTargets: []DeviceChannelTarget{{Channel: objectDeviceMotionChannel, Target: 1}}})
	}
	// Every listed gate has source DeviceGroup component0. Target1 is an
	// earned passage reconstruction; unchanged sibling gates retain defaults.
	if snapshot["scene"] == "temple" {
		for _, name := range []string{"o_gate_intro", "o_gate_blocker", "o_gate_exit"} {
			open(chamberNightTemple, name)
		}
	} else if snapshot["scene"] == "grave" {
		for _, name := range []string{"o_m3_doors", "o_gate_intro"} {
			open(chamberNightGrave, name)
		}
		open(chamberNightRitual, "o_gate_intro")
	}
	return commands
}

type chamberNightObjective struct {
	ID, Name string
	Phase    int32
}

var chamberNightObjectives = []chamberNightObjective{
	{"cracks", "phase_2_hellmouth.obj_m5_multi_interact._player_objective", 0},
	{"temple", "phase_goto_launchtubes.pf_objective_goto._player_objective", 1},
	{"gate", "phase_3_launchtubes.pf_obj_cine_trigger._player_objective", 2},
	{"grave", "phase_goto_strength.pf_objective_goto._player_objective", 4},
	{"ritual", "phase_strength_start.pf_obj_ritual_trigger._player_objective", 5},
	{"witches", "phase_4_strength.pf_gen_obj_jammer._player_objective", 6},
	{"hive", "phase_4_strength.pf_objective_kill._player_objective", 6},
	{"shard", "phase_strength_complete.pf_objective_button_a._player_objective", 7},
}

func chamberNightWitchCount(snapshot map[string]any) int32 {
	cleared, _ := snapshot["clearedActors"].(map[string]any)
	var count int32
	for _, witch := range chamberNightWitches {
		if cleared[witch.ID] == true {
			count++
		}
	}
	return count
}

func chamberNightObjectiveCommands(id string, snapshot map[string]any) ([]storySensorCommand, error) {
	var selected *chamberNightObjective
	for i := range chamberNightObjectives {
		if chamberNightObjectives[i].ID == id {
			selected = &chamberNightObjectives[i]
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("unknown Chamber of Night objective %s", id)
	}
	var tokens []uint32
	cleared, _ := snapshot["cracks"].(map[string]any)
	if id == "cracks" {
		for _, crack := range chamberNightCracks {
			if cleared[crack.ID] != true {
				tokens = append(tokens, crack.Token)
			}
		}
	}
	if id == "shard" {
		tokens = append(tokens, chamberNightShardToken)
	}
	commands := []storySensorCommand{
		{Role: 1, Registry: storyCommonRegistry, Name: "lifetime", Family: 16, State: chamberNightLifetime(selected.Phase)},
		{Role: 1, Registry: storyCommonRegistry, Name: "players[0]", Family: 12, PlayerTokens: &tokens},
	}
	for _, objective := range chamberNightObjectives {
		state := initialPlayerObjectiveState()
		if objective.ID == "witches" && (snapshot["ritualReached"] == true || snapshot["witchesCleared"] == true) {
			// Retain earned progress when defense retires the Witch objective.
			state.Completed = resourcePointer(chamberNightWitchCount(snapshot))
			state.Required = resourcePointer(int32(len(chamberNightWitches)))
		}
		if objective.ID == id {
			state.Phase = 3
			if id == "cracks" {
				var points []ObjectiveWaypoint
				for i, crack := range chamberNightCracks {
					if cleared[crack.ID] != true {
						points = append(points, ObjectiveWaypoint{Kind: 8, Source: nullSensorReference(), MapBubble: 2, Target: SensorReference{chamberNightHellmouth, 4, int16(55 + i)}})
					}
				}
				state.Waypoints = objectiveWaypoints(points...)
				state.Completed, state.Required = resourcePointer(int32(len(chamberNightCracks)-len(tokens))), resourcePointer(int32(2))
			} else {
				point := [3]float32{192.809402, -75.407883, -66.902534}
				mapBubble := int32(11)
				if selected.Phase <= 2 {
					point = [3]float32{269.948303, -228.139908, -2.549446}
					mapBubble = 3
				}
				state.Waypoints = objectiveWaypoints(ObjectiveWaypoint{Kind: 1, Source: nullSensorReference(), MapBubble: mapBubble, Position: point, Target: nullSensorReference()})
			}
		}
		commands = append(commands, storySensorCommand{Role: 1, Registry: chamberNightMission, Name: objective.Name, Family: 32, State: state})
	}
	return commands, nil
}

func chamberNightEffects(command game.Command, snapshot map[string]any) ([]storySensorCommand, error) {
	if commands, handled := earthMoonPresentationCommands("chamber-night", command); handled {
		return commands, nil
	}
	if command.Type == "objective.activate" {
		return chamberNightObjectiveCommands(command.Objective, snapshot)
	}
	if command.Type != "encounter.activate" {
		return nil, fmt.Errorf("unsupported Chamber of Night command %s", command.Type)
	}
	if strings.HasPrefix(command.Objective, "recover-actor/") {
		return chamberNightRecoverActorCommands(strings.TrimPrefix(command.Objective, "recover-actor/"), snapshot)
	}
	restoring := strings.HasPrefix(command.Objective, "restore-")
	id := strings.TrimPrefix(command.Objective, "restore-")
	if _, exists := chamberNightApproaches[id]; exists {
		commands, err := chamberNightApproachCommands(id, snapshot, false)
		if restoring {
			chamberNightResumeCommands(commands)
		}
		return commands, err
	}
	if _, exists := chamberNightEncounters[id]; exists {
		commands, err := chamberNightWaveCommands(id, snapshot, false)
		if err != nil {
			return nil, err
		}
		retired, err := chamberNightWitchCommands(snapshot, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, retired...)
		commands = append(commands, chamberNightShard(false)...)
		if restoring {
			chamberNightResumeCommands(commands)
		}
		return append(commands, chamberNightEarnedGates(snapshot)...), nil
	}
	var commands []storySensorCommand
	switch id {
	case "witch-progress":
		// Only a newly earned distinct Witch death requests this sparse update.
		// Counter progress must not reactivate a retired presentation owner.
		return []storySensorCommand{{Role: 1, Registry: chamberNightMission, Family: 32,
			Name:  "phase_4_strength.pf_gen_obj_jammer._player_objective",
			State: PlayerObjectiveState{OmitPhase: true, Completed: resourcePointer(chamberNightWitchCount(snapshot))}}}, nil
	case "recover-telthor":
		encounter := chamberNightEncounters["wave-3"]
		encounter.Groups = encounter.Groups[:1]
		return missionEncounterCommands("chamber-night", encounter, false)
	case "music/2", "music/32":
		mask := uint32(2)
		if id == "music/32" {
			mask = 32
		}
		return []storySensorCommand{primarySequenceCommand(chamberNightHelper, "seq_strength_music", 0, mask)}, nil
	case "music/stop":
		// Own native secondary switches to the ending after its authored4s delay,
		// then stops its music target at20s. The server adds no release timer.
		return []storySensorCommand{stopSequenceCommand(chamberNightHelper, "seq_strength_music")}, nil
	case "routes-temple", "routes-grave":
		registry := chamberNightTemple
		if id == "routes-grave" {
			registry = chamberNightGrave
		}
		for _, route := range chamberNightRoutes {
			if route.Registry == registry {
				commands = append(commands, primarySensorCommand(route.Registry, route.Name, 29, TriggerInitialState{Enabled: true}))
			}
		}
	case "cracks", "cracks-finished":
		return chamberNightCrackCommands(snapshot, id == "cracks-finished"), nil
	case "gate":
		commands = append(commands, chamberNightTrigger("phase_3_launchtubes.pf_obj_cine_trigger._player_trigger", true))
	case "temple-open":
		commands = append(commands, chamberNightTrigger("phase_3_launchtubes.pf_obj_cine_trigger._player_trigger", false))
	case "ritual-approach":
		commands = append(commands, chamberNightTrigger("phase_strength_start.pf_obj_ritual_trigger._player_trigger", true))
		commands = append(commands, chamberNightShard(false)...)
	case "witches":
		batch, err := chamberNightWitchCommands(snapshot, false)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
		commands = append(commands, chamberNightTrigger("phase_strength_start.pf_obj_ritual_trigger._player_trigger", false))
		commands = append(commands, chamberNightShard(false)...)
	case "shard", "cleanup", "checkpoint-reset":
		for _, id := range []string{"wave-1", "wave-2", "wave-3"} {
			batch, err := chamberNightWaveCommands(id, snapshot, true)
			if err != nil {
				return nil, err
			}
			commands = append(commands, batch...)
		}
		batch, err := chamberNightWitchCommands(snapshot, true)
		if err != nil {
			return nil, err
		}
		commands = append(commands, batch...)
		if id != "checkpoint-reset" {
			// Completion/eligibility stops replenishment while retaining allocated adds.
			for i := range commands {
				commands[i].Restart = false
			}
		}
		if id == "cleanup" || id == "checkpoint-reset" {
			for _, stage := range chamberNightApproachOrder {
				batch, err := chamberNightApproachCommands(stage, snapshot, true)
				if err != nil {
					return nil, err
				}
				if id == "cleanup" {
					for i := range batch {
						batch[i].Restart = false
					}
				}
				commands = append(commands, batch...)
			}
		}
		commands = append(commands, chamberNightShard(id == "shard")...)
	default:
		return nil, fmt.Errorf("unknown Chamber of Night encounter %s", command.Objective)
	}
	if restoring {
		chamberNightResumeCommands(commands)
	}
	return append(commands, chamberNightEarnedGates(snapshot)...), nil
}

// These volumes are independently joined in chamber-night-av-source.json.
// Their first earned scene admission rearms an already-inside player; Resume
// leaves their published activation age alone.
type chamberNightRoute struct {
	ID, Name  string
	Registry  uint32
	MapBubble int32
}

var chamberNightRoutes = []chamberNightRoute{
	{"temple-signal", "pt_hp_1_thrall", chamberNightTemple, 3},
	{"temple-court", "pt_spawn_courtlow", chamberNightTemple, 3},
	{"temple-seeder", "pt_tube", chamberNightTemple, 3},
	{"temple-exit", "pt_exit", chamberNightTemple, 3},
	{"grave-tower", "pt_obj", chamberNightGrave, 11},
	{"grave-guard", "pt_guard_entry", chamberNightGrave, 11},
}
var chamberNightApproachOrder = []string{"temple-gate", "temple-court", "temple-tube", "temple-exit", "grave-cave", "grave-tower", "grave-guard"}
